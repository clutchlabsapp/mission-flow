package objects

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"

	"github.com/clutchlabsapp/mission-flow/server/internal/cipher"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/must"
	"github.com/clutchlabsapp/mission-flow/server/internal/sqlq"
)

// Encryption rewrites stored values when encryption changes: a field
// switched on or off, or everything moved to a new key. Every copy is
// rewritten — records (deleted ones too, so a restore brings back the right
// form), field history and the event feed — so none is left in the old form.
// Give it the transaction the schema is saved on, so the two always agree.
type Encryption struct {
	DB     sqlq.Querier
	Flavor db.Flavor
	Cipher *cipher.Cipher
}

// Encrypt seals these fields' stored values. It returns how many stored
// rows changed.
func (e Encryption) Encrypt(ctx context.Context, schema meta.ObjectSchema, fields []string) (int, error) {
	return e.rewrite(ctx, schema, fields, func(value any, field string) (any, error) {
		return e.Cipher.Seal(value, schema.APIName, field)
	})
}

// Decrypt opens these fields' stored values. One that will not open is
// left sealed rather than lost.
func (e Encryption) Decrypt(ctx context.Context, schema meta.ObjectSchema, fields []string) (int, error) {
	return e.rewrite(ctx, schema, fields, func(value any, field string) (any, error) {
		return e.Cipher.Open(value, schema.APIName, field), nil
	})
}

// Rekey moves every value sealed under the previous key onto the current
// one. A value no loaded key opens is left as it is.
func (e Encryption) Rekey(ctx context.Context, schemas []meta.ObjectSchema) (int, error) {
	changed := 0
	for _, schema := range schemas {
		var fields []string
		for _, field := range schema.EncryptedFields() {
			fields = append(fields, field.APIName)
		}
		n, err := e.rewrite(ctx, schema, fields, func(value any, field string) (any, error) {
			if cipher.KeyID(value) == "" || e.Cipher.IsCurrent(value) {
				return value, nil
			}
			opened := e.Cipher.Open(value, schema.APIName, field)
			if cipher.KeyID(opened) != "" {
				return value, nil
			}
			return e.Cipher.Seal(opened, schema.APIName, field)
		})
		if err != nil {
			return changed, err
		}
		changed += n
	}
	return changed, nil
}

type change func(value any, field string) (any, error)

func (e Encryption) rewrite(ctx context.Context, schema meta.ObjectSchema, fields []string, fn change) (int, error) {
	if len(fields) == 0 {
		return 0, nil
	}
	wanted := map[string]bool{}
	for _, field := range fields {
		wanted[field] = true
	}
	apply := func(data map[string]any) (map[string]any, bool, error) {
		result, touched := map[string]any{}, false
		for key, value := range data {
			result[key] = value
			if !wanted[key] {
				continue
			}
			next, err := fn(value, key)
			if err != nil {
				return nil, false, err
			}
			if !reflect.DeepEqual(next, value) {
				result[key], touched = next, true
			}
		}
		return result, touched, nil
	}
	changed := 0
	// Records: straight to the column, so updated_at is left alone.
	n, err := e.each(ctx, sqlq.Text("SELECT id, data, NULL FROM records WHERE object_api_name = ?", schema.APIName), true,
		func(id any, data map[string]any, _ []byte) (sqlq.Frag, error) {
			next, touched, err := apply(data)
			if err != nil || !touched {
				return sqlq.Frag{}, err
			}
			return sqlq.Text("UPDATE records SET data = ? WHERE id = ?", string(must.Get(json.Marshal(next))), id), nil
		})
	if err != nil {
		return changed, err
	}
	changed += n
	// Events: the record as it was, and before.
	n, err = e.each(ctx, sqlq.Text("SELECT id, data, prior FROM events WHERE object_api_name = ?", schema.APIName), false,
		func(id any, data map[string]any, rawPrior []byte) (sqlq.Frag, error) {
			nextData, dataTouched, err := apply(data)
			if err != nil {
				return sqlq.Frag{}, err
			}
			var priorArg any
			priorTouched := false
			var prior map[string]any
			if len(rawPrior) > 0 {
				if err := json.Unmarshal(rawPrior, &prior); err != nil {
					return sqlq.Frag{}, fmt.Errorf("the change feed's event %v can't be read: %w", id, err)
				}
			}
			if prior != nil {
				var nextPrior map[string]any
				if nextPrior, priorTouched, err = apply(prior); err != nil {
					return sqlq.Frag{}, err
				}
				priorArg = string(must.Get(json.Marshal(nextPrior)))
			}
			if !dataTouched && !priorTouched {
				return sqlq.Frag{}, nil
			}
			return sqlq.Text("UPDATE events SET data = ?, prior = ? WHERE id = ?",
				string(must.Get(json.Marshal(nextData))), priorArg, id), nil
		})
	if err != nil {
		return changed, err
	}
	changed += n
	// History: a field's row holds bare values under old and new; a created
	// or deleted row holds a snapshot of the record there.
	n, err = e.each(ctx, sqlq.Text("SELECT id, delta, field_api_name FROM field_history WHERE object_api_name = ?", schema.APIName), false,
		func(id any, delta map[string]any, field []byte) (sqlq.Frag, error) {
			name := string(field)
			touched := false
			for _, side := range []string{"old", "new"} {
				value, ok := delta[side]
				if !ok {
					continue
				}
				if name != "" {
					if !wanted[name] {
						continue
					}
					next, err := fn(value, name)
					if err != nil {
						return sqlq.Frag{}, err
					}
					if !reflect.DeepEqual(next, value) {
						delta[side], touched = next, true
					}
				} else if snapshot, ok := value.(map[string]any); ok {
					next, changed, err := apply(snapshot)
					if err != nil {
						return sqlq.Frag{}, err
					}
					if changed {
						delta[side], touched = next, true
					}
				}
			}
			if !touched {
				return sqlq.Frag{}, nil
			}
			return sqlq.Text("UPDATE field_history SET delta = ? WHERE id = ?",
				string(must.Get(json.Marshal(delta))), id), nil
		})
	return changed + n, err
}

// each reads rows of (id, JSON object, extra column) and runs the update
// each one asks for. Records have uuid ids, the logs numbered ones. The rows
// are read in full first: an engine may not take a write while a read on
// the same transaction is open.
func (e Encryption) each(ctx context.Context, query sqlq.Frag, uuidIDs bool,
	update func(id any, a map[string]any, b []byte) (sqlq.Frag, error)) (int, error) {
	rows, err := query.Query(ctx, e.DB)
	if err != nil {
		return 0, err
	}
	type row struct {
		id any
		a  map[string]any
		b  []byte
	}
	var all []row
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
			rows.Close()
			return 0, err
		}
		r := row{id: number, b: b}
		if uuidIDs {
			r.id = e.Flavor.ID(uuid.ID)
		}
		// Values that can't be read stop the work: carrying on would leave
		// them under a key about to be thrown away.
		if len(a) > 0 {
			if err := json.Unmarshal(a, &r.a); err != nil {
				rows.Close()
				return 0, fmt.Errorf("the stored values of %v can't be read: %w", r.id, err)
			}
		}
		if r.a != nil {
			all = append(all, r)
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}
	changed := 0
	for _, r := range all {
		statement, err := update(r.id, r.a, r.b)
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
	return changed, nil
}
