package forms

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
)

// EventObject is what entry changes are filed under in the change feed,
// beside the objects' record changes, so an integration reacts to a new
// entry or a status change the way it reacts to a record.
const EventObject = "formEntry"

type change string

const (
	created change = "created"
	updated change = "updated"
	deleted change = "deleted"
)

// EventData is an entry as the change feed carries it.
func EventData(form Form, entry Entry) meta.Data {
	return meta.Data{
		"formId": form.ID, "form": form.Slug, "status": entry.Status,
		"submittedAt": api.Time{Time: entry.SubmittedAt}, "answers": entry.Data,
	}
}

func feed(ctx context.Context, tx *sql.Tx, d *db.DB, kind change, form Form, entry Entry, actor auth.Actor, prior meta.Data) error {
	data, err := json.Marshal(EventData(form, entry))
	if err != nil {
		return err
	}
	var priorArg, actorArg any
	if prior != nil {
		raw, err := json.Marshal(prior)
		if err != nil {
			return err
		}
		priorArg = string(raw)
	}
	if actor.ID != nil {
		actorArg = d.ID(*actor.ID)
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO events
		(occurred_at, object_api_name, type, record_id, actor_kind, actor_id, owner_id, data, prior)
		VALUES ($1, $2, $3, $4, $5, $6, NULL, $7, $8)`,
		d.Time(time.Now()), EventObject, string(kind), d.ID(entry.ID), string(actor.Kind), actorArg, string(data), priorArg)
	return err
}
