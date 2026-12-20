// Package events is the change feed integrations poll, and its upkeep.
package events

import (
	"context"
	"encoding/json"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/cipher"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/forms"
	"github.com/clutchlabsapp/mission-flow/server/internal/formula"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
	"github.com/clutchlabsapp/mission-flow/server/internal/sqlq"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// Event is one record or form entry change as a feed consumer sees it.
type Event struct {
	ID         int64    `json:"id"`
	OccurredAt api.Time `json:"occurredAt"`
	Object     string   `json:"object"`
	Type       string   `json:"type"`
	RecordID   string   `json:"recordId"`
	ActorKind  string   `json:"actorKind"`
	ActorID    *string  `json:"actorId,omitempty"`
	// ViaPlugin is the plugin whose screen the change was made through.
	ViaPlugin *string   `json:"viaPlugin,omitempty"`
	Data      meta.Data `json:"data"`
	// Prior holds the old values of the fields that changed, on updates.
	Prior meta.Data `json:"prior,omitempty"`
}

// Page is a poll's events and where to start the next one.
type Page struct {
	Events []Event `json:"events"`
	// Cursor is passed back as after on the next poll; unchanged when
	// nothing arrived.
	Cursor  int64 `json:"cursor"`
	HasMore bool  `json:"hasMore"`
}

// Feed reads the event log for one caller.
//
// The log is ordered by ids handed out at insert, but rows become visible
// when their transaction commits, and those orders differ: a consumer could
// read event 8, move on, and never see 7 land a moment later. So an event
// is readable only once it is older than Lag, and the write path warns when
// a write outlasts that window.
type Feed struct {
	DB     *db.DB
	Cipher *cipher.Cipher
	Caller *auth.Context
	Lag    time.Duration
}

// Query is one poll.
type Query struct {
	After   int64
	Limit   int
	Objects []string
	Types   []string
}

func (f Feed) readableBefore() any { return f.DB.Time(time.Now().Add(-f.Lag)) }

// Cursor is the newest readable id, for a consumer that wants to start from
// now rather than replay everything kept.
func (f Feed) Cursor(ctx context.Context) (int64, error) {
	var cursor int64
	err := f.DB.Read.QueryRowContext(ctx, `SELECT COALESCE(MAX(id), 0) FROM events WHERE occurred_at < $1`,
		f.readableBefore()).Scan(&cursor)
	return cursor, err
}

// Read is the events after the cursor, filtered exactly as the record API
// is: an event never shows an object, record or field the caller could not
// read directly.
func (f Feed) Read(ctx context.Context, q Query) (Page, error) {
	limit := q.Limit
	if limit == 0 {
		limit = 100
	}
	limit = min(max(limit, 1), 1000)
	where := []sqlq.Frag{sqlq.Text("id > ? AND occurred_at < ?", q.After, f.readableBefore())}
	if in := inList("object_api_name", q.Objects); !in.IsEmpty() {
		where = append(where, in)
	}
	if in := inList("type", q.Types); !in.IsEmpty() {
		where = append(where, in)
	}
	// One row past the limit says whether another page waits, without a count.
	rows, err := sqlq.Q(`SELECT id, occurred_at, object_api_name, type, record_id, actor_kind, actor_id, owner_id, data, prior, via_plugin
		FROM events WHERE `, sqlq.Join(" AND ", where), " ORDER BY id LIMIT ", sqlq.Arg(limit+1)).Query(ctx, f.DB.Read)
	if err != nil {
		return Page{}, err
	}
	defer rows.Close()

	schemas, err := f.schemas(ctx)
	if err != nil {
		return Page{}, err
	}
	page := Page{Events: []Event{}, Cursor: q.After}
	user := formula.User{ID: f.Caller.UserID, Name: f.Caller.Name, Email: f.Caller.Email, IsAdmin: f.Caller.IsAdmin}
	read := 0
	var formsByID map[string]forms.Form
	for rows.Next() {
		if read == limit {
			page.HasMore = true
			break
		}
		read++
		var (
			e                      Event
			at                     db.NullTime
			recordID, actor, owner db.NullID
			data, prior            []byte
		)
		if err := rows.Scan(&e.ID, &at, &e.Object, &e.Type, &recordID, &e.ActorKind, &actor, &owner, &data, &prior, &e.ViaPlugin); err != nil {
			return Page{}, err
		}
		// The cursor moves past events the caller cannot see, so a hidden
		// event never stalls the feed.
		page.Cursor = max(page.Cursor, e.ID)
		e.OccurredAt, e.RecordID, e.ActorID = api.Time{Time: at.Time}, recordID.ID, actor.Ptr()
		// Form entries belong to no object, and only administrators see them.
		if e.Object == forms.EventObject {
			if !f.Caller.IsAdmin {
				continue
			}
			if err := entryEvent(&e, data, prior); err != nil {
				return Page{}, err
			}
			if err := f.openEntry(ctx, &e, &formsByID); err != nil {
				return Page{}, err
			}
			page.Events = append(page.Events, e)
			continue
		}
		// A deleted object's events can no longer be checked, so they are
		// skipped rather than leaked.
		schema, known := schemas[e.Object]
		if !known || !f.Caller.Object(e.Object).Read {
			continue
		}
		var stored meta.Data
		if err := json.Unmarshal(data, &stored); err != nil {
			return Page{}, err
		}
		// Access rules are checked against the record as the event saw it.
		if !records.Visible(f.Caller, schema, records.Stored{ID: e.RecordID, Object: e.Object, OwnerID: owner.Ptr(), Data: stored}) {
			continue
		}
		// Formulas are worked out as on a record read, so the payload
		// matches what the record API returns.
		e.Data = f.readable(schema, formula.Computed(schema, f.Cipher.OpenRecord(stored, schema), user, nil))
		if prior != nil {
			var before meta.Data
			if err := json.Unmarshal(prior, &before); err != nil {
				return Page{}, err
			}
			if before != nil {
				e.Prior = f.readable(schema, f.Cipher.OpenRecord(before, schema))
			}
		}
		page.Events = append(page.Events, e)
	}
	return page, rows.Err()
}

// entryEvent is a form entry's event as it was written.
func entryEvent(e *Event, data, prior []byte) error {
	if err := json.Unmarshal(data, &e.Data); err != nil {
		return err
	}
	if prior == nil {
		return nil
	}
	return json.Unmarshal(prior, &e.Prior)
}

// readable drops hidden fields and keys no longer in the schema. Unlike a
// record read it keeps only the keys the event carried, so prior still
// means "the fields that changed".
func (f Feed) readable(schema meta.ObjectSchema, data meta.Data) meta.Data {
	out := meta.Data{}
	for key, value := range data {
		if _, ok := schema.Field(key); ok && f.Caller.FieldAccess(schema.APIName, key) != meta.FieldHidden {
			out[key] = value
		}
	}
	return out
}

func (f Feed) schemas(ctx context.Context) (map[string]meta.ObjectSchema, error) {
	list, err := store.Schemas(ctx, f.DB)
	if err != nil {
		return nil, err
	}
	out := make(map[string]meta.ObjectSchema, len(list))
	for _, schema := range list {
		out[schema.APIName] = schema
	}
	return out, nil
}

func inList(column string, values []string) sqlq.Frag {
	if len(values) == 0 {
		return sqlq.Frag{}
	}
	args := make([]sqlq.Frag, len(values))
	for i, value := range values {
		args[i] = sqlq.Arg(value)
	}
	return sqlq.Q(column+" IN (", sqlq.Join(", ", args), ")")
}

// openEntry opens the encrypted answers in an entry's event, loading the
// forms the first time one is needed. A deleted form's answers stay sealed.
func (f Feed) openEntry(ctx context.Context, e *Event, byID *map[string]forms.Form) error {
	if *byID == nil {
		all, err := forms.List(ctx, f.DB)
		if err != nil {
			return err
		}
		*byID = make(map[string]forms.Form, len(all))
		for _, form := range all {
			(*byID)[form.ID] = form
		}
	}
	id, _ := e.Data["formId"].(string)
	form, found := (*byID)[id]
	if !found {
		return nil
	}
	e.Data = forms.OpenEvent(f.Cipher, form, e.Data)
	return nil
}
