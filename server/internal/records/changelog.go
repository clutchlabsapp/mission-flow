package records

import (
	"context"
	"sort"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/cipher"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/sqlq"
)

// ChangeLog writes a change to the event feed and the field history. It
// must be given the transaction the record was written on: that is what
// makes a rolled-back save leave no event behind.
type ChangeLog struct {
	DB     sqlq.Querier
	Flavor db.Flavor
	Cipher *cipher.Cipher
	Schema meta.ObjectSchema
}

// Record writes the change to both logs, with one timestamp, keeping
// encrypted fields encrypted as the record does. A nil change writes
// nothing.
func (l ChangeLog) Record(ctx context.Context, change *Change) error {
	if change == nil {
		return nil
	}
	at := time.Now()
	data, err := l.Cipher.SealRecord(change.Data, l.Schema)
	if err != nil {
		return err
	}
	var prior meta.Data
	if change.Prior != nil {
		if prior, err = l.Cipher.SealRecord(change.Prior, l.Schema); err != nil {
			return err
		}
	}
	if err := l.event(ctx, at, change, data, prior); err != nil {
		return err
	}
	return l.history(ctx, at, change, data, prior)
}

func (l ChangeLog) event(ctx context.Context, at time.Time, change *Change, data, prior meta.Data) error {
	encoded, err := jsonMarshal(data)
	if err != nil {
		return err
	}
	var priorArg any
	if prior != nil {
		raw, err := jsonMarshal(prior)
		if err != nil {
			return err
		}
		priorArg = string(raw)
	}
	_, err = l.DB.ExecContext(ctx, `INSERT INTO events
		(occurred_at, object_api_name, type, record_id, actor_kind, actor_id, owner_id, data, prior, via_plugin)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
		l.Flavor.Time(at), change.Object, string(change.Kind), l.Flavor.ID(change.RecordID),
		string(change.Actor.Kind), l.idArg(change.Actor.ID), l.idArg(change.OwnerID), string(encoded), priorArg,
		change.Actor.Via)
	return err
}

// history is the permanent audit trail. A create or delete is one row
// holding a snapshot; an update is a row per tracked field that changed,
// plus one when the owner moved.
func (l ChangeLog) history(ctx context.Context, at time.Time, change *Change, data, prior meta.Data) error {
	type row struct {
		changeType string
		field      *string
		delta      meta.Data
	}
	var rows []row
	switch change.Kind {
	case Created:
		rows = append(rows, row{"created", nil, meta.Data{"new": l.snapshot(data)}})
	case Deleted:
		rows = append(rows, row{"deleted", nil, meta.Data{"old": l.snapshot(data)}})
	case Updated:
		for _, key := range sortedKeys(prior) {
			field, ok := l.Schema.Field(key)
			if !ok || !field.TracksHistory() {
				continue
			}
			name := key
			rows = append(rows, row{"updated", &name, meta.Data{"old": prior[key], "new": data[key]}})
		}
		if change.OwnerMoved {
			rows = append(rows, row{"ownerChanged", nil, meta.Data{"old": idValue(change.PriorOwnerID), "new": idValue(change.OwnerID)}})
		}
	}
	for _, r := range rows {
		delta, err := jsonMarshal(r.delta)
		if err != nil {
			return err
		}
		if _, err := l.DB.ExecContext(ctx, `INSERT INTO field_history
			(changed_at, object_api_name, record_id, change_type, field_api_name, delta, actor_kind, actor_id, via_plugin)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
			l.Flavor.Time(at), change.Object, l.Flavor.ID(change.RecordID), r.changeType, r.field,
			string(delta), string(change.Actor.Kind), l.idArg(change.Actor.ID), change.Actor.Via); err != nil {
			return err
		}
	}
	return nil
}

// snapshot is the tracked fields that hold a value, so it reads as "these
// were set" rather than as a copy of the schema.
func (l ChangeLog) snapshot(data meta.Data) meta.Data {
	result := meta.Data{}
	for _, field := range l.Schema.TrackedFields() {
		if value := data[field.APIName]; !meta.IsBlank(value) {
			result[field.APIName] = value
		}
	}
	return result
}

func (l ChangeLog) idArg(id *string) any {
	if id == nil {
		return nil
	}
	return l.Flavor.ID(*id)
}

func idValue(id *string) any {
	if id == nil {
		return nil
	}
	return *id
}

func sortedKeys(data meta.Data) []string {
	keys := make([]string, 0, len(data))
	for key := range data {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
