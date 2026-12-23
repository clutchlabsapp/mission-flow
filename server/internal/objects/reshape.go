package objects

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"

	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/must"
	"github.com/clutchlabsapp/mission-flow/server/internal/sqlq"
)

// A field's values are kept in more places than its records: each record's
// history and the change feed hold copies. When a field is deleted, renamed,
// converted or encrypted, every copy changes with it, in one pass.

// place is where a copy of a value is kept.
type place struct {
	// Record is the id of the record, when it is the record itself rather
	// than its history or the change feed.
	Record string
	// Deleted is a record in the recycle bin.
	Deleted bool
}

// fieldChange is what happens to one field's stored values.
type fieldChange struct {
	// to is the name the values are kept under; blank deletes them.
	to string
	// value works out the new value; nil keeps it.
	value func(at place, value any) (any, error)
}

// batchSize is how many rows are held in memory at a time.
const batchSize = 500

// reshape carries out the changes, by field name, on every copy of an
// object's values. It returns how many stored rows changed.
func (e Encryption) reshape(ctx context.Context, object string, changes map[string]fieldChange) (int, error) {
	if len(changes) == 0 {
		return 0, nil
	}
	if e.Flavor == db.Postgres {
		// Nothing may be saved in the old shape behind the pass. SQLite
		// takes one writer at a time anyway.
		if _, err := e.DB.ExecContext(ctx, "LOCK TABLE records, events, field_history IN SHARE ROW EXCLUSIVE MODE"); err != nil {
			return 0, err
		}
	}
	apply := func(at place, data map[string]any) (map[string]any, bool, error) {
		result, touched := map[string]any{}, false
		for key, value := range data {
			c, ok := changes[key]
			if !ok {
				result[key] = value
				continue
			}
			if c.to == "" {
				touched = true
				continue
			}
			next := value
			if c.value != nil {
				var err error
				if next, err = c.value(at, value); err != nil {
					return nil, false, err
				}
			}
			result[c.to] = next
			touched = touched || c.to != key || !reflect.DeepEqual(next, value)
		}
		return result, touched, nil
	}
	changed := 0
	// Records: straight to the column, so updated_at is left alone.
	n, err := e.each(ctx, sqlq.Text(`SELECT id, data, CASE WHEN deleted_at IS NULL THEN NULL ELSE '1' END
		FROM records WHERE object_api_name = ?`, object), true,
		func(r storedRow) (sqlq.Frag, error) {
			next, touched, err := apply(place{Record: r.uuid, Deleted: len(r.b) > 0}, r.a)
			if err != nil || !touched {
				return sqlq.Frag{}, err
			}
			return sqlq.Text("UPDATE records SET data = ? WHERE id = ?", string(must.Get(json.Marshal(next))), r.id), nil
		})
	if err != nil {
		return changed, err
	}
	changed += n
	// Events: the record as it was, and before.
	n, err = e.each(ctx, sqlq.Text("SELECT id, data, prior FROM events WHERE object_api_name = ?", object), false,
		func(r storedRow) (sqlq.Frag, error) {
			nextData, dataTouched, err := apply(place{}, r.a)
			if err != nil {
				return sqlq.Frag{}, err
			}
			var priorArg any
			priorTouched := false
			var prior map[string]any
			if len(r.b) > 0 {
				if err := json.Unmarshal(r.b, &prior); err != nil {
					return sqlq.Frag{}, fmt.Errorf("the change feed's event %v can't be read: %w", r.id, err)
				}
			}
			if prior != nil {
				var nextPrior map[string]any
				if nextPrior, priorTouched, err = apply(place{}, prior); err != nil {
					return sqlq.Frag{}, err
				}
				priorArg = string(must.Get(json.Marshal(nextPrior)))
			}
			if !dataTouched && !priorTouched {
				return sqlq.Frag{}, nil
			}
			return sqlq.Text("UPDATE events SET data = ?, prior = ? WHERE id = ?",
				string(must.Get(json.Marshal(nextData))), priorArg, r.id), nil
		})
	if err != nil {
		return changed, err
	}
	changed += n
	// History: a field's row holds bare values under old and new; a created
	// or deleted row holds a snapshot of the record there.
	n, err = e.each(ctx, sqlq.Text("SELECT id, delta, field_api_name FROM field_history WHERE object_api_name = ?", object), false,
		func(r storedRow) (sqlq.Frag, error) {
			name := string(r.b)
			c, ours := changes[name]
			if name != "" && !ours {
				return sqlq.Frag{}, nil
			}
			if ours && c.to == "" {
				return sqlq.Text("DELETE FROM field_history WHERE id = ?", r.id), nil
			}
			touched := ours && c.to != name
			for _, side := range []string{"old", "new"} {
				value, ok := r.a[side]
				if !ok {
					continue
				}
				if snapshot, isMap := value.(map[string]any); name == "" && isMap {
					next, changed, err := apply(place{}, snapshot)
					if err != nil {
						return sqlq.Frag{}, err
					}
					if changed {
						r.a[side], touched = next, true
					}
				} else if ours && c.value != nil {
					next, err := c.value(place{}, value)
					if err != nil {
						return sqlq.Frag{}, err
					}
					if !reflect.DeepEqual(next, value) {
						r.a[side], touched = next, true
					}
				}
			}
			if !touched {
				return sqlq.Frag{}, nil
			}
			var field any
			if ours {
				field = c.to
			}
			return sqlq.Text("UPDATE field_history SET delta = ?, field_api_name = ? WHERE id = ?",
				string(must.Get(json.Marshal(r.a))), field, r.id), nil
		})
	return changed + n, err
}

// storedRow is a row with a JSON object in it.
type storedRow struct {
	// id is ready to use in a query; uuid is a record's id as text.
	id   any
	uuid string
	a    map[string]any
	b    []byte
}

// each reads rows of (id, JSON object, extra column), a batch at a time in
// id order, and runs the update each one asks for. Records have uuid ids,
// the logs numbered ones. A batch is read in full before its updates: an
// engine may not take a write while a read on the same transaction is open.
func (e Encryption) each(ctx context.Context, query sqlq.Frag, uuidIDs bool, update func(storedRow) (sqlq.Frag, error)) (int, error) {
	changed := 0
	var after any
	for {
		page := sqlq.Q(query, " ORDER BY id LIMIT ", sqlq.Arg(batchSize))
		if after != nil {
			page = sqlq.Q(query, " AND id > ", sqlq.Arg(after), " ORDER BY id LIMIT ", sqlq.Arg(batchSize))
		}
		batch, err := e.batch(ctx, page, uuidIDs)
		if err != nil {
			return changed, err
		}
		for _, r := range batch {
			if r.a == nil {
				continue
			}
			statement, err := update(r)
			if err != nil {
				return changed, err
			}
			if statement.IsEmpty() {
				continue
			}
			if _, err := statement.Exec(ctx, e.DB); err != nil {
				return changed, err
			}
			changed++
		}
		if len(batch) < batchSize {
			return changed, nil
		}
		after = batch[len(batch)-1].id
	}
}

func (e Encryption) batch(ctx context.Context, query sqlq.Frag, uuidIDs bool) ([]storedRow, error) {
	rows, err := query.Query(ctx, e.DB)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var all []storedRow
	for rows.Next() {
		var (
			uuid   db.NullID
			number int64
			a, b   []byte
		)
		target := any(&number)
		if uuidIDs {
			target = &uuid
		}
		if err := rows.Scan(target, &a, &b); err != nil {
			return nil, err
		}
		r := storedRow{id: number, b: b}
		if uuidIDs {
			r.id, r.uuid = e.Flavor.ID(uuid.ID), uuid.ID
		}
		// Values that can't be read stop the work: carrying on would leave
		// them under a key about to be thrown away.
		if len(a) > 0 {
			if err := json.Unmarshal(a, &r.a); err != nil {
				return nil, fmt.Errorf("the stored values of %v can't be read: %w", r.id, err)
			}
		}
		all = append(all, r)
	}
	return all, rows.Err()
}
