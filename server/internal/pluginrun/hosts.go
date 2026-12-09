package pluginrun

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/email"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins/jsvm"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// Limits on what plugins keep and find.
const (
	maxFind       = 200
	maxStateKeys  = 1000
	maxStateValue = 64 << 10
	maxKeyLength  = 200
)

// readOnly hosts are for code that runs while a record is being saved: it
// may look, but not write, send or reach the web, which could wait on the
// save it is part of.
type mode int

const (
	readOnly mode = iota
	readWrite
)

// hosts are the functions a plugin's code may call, acting as caller. Only
// what its permissions allow is there; the record service checks again.
func (r *Runner) hosts(l *plugins.Loaded, caller *auth.Context, m mode) map[string]jsvm.Host {
	service := r.Service(caller)
	h := map[string]jsvm.Host{
		"records.find": func(ctx context.Context, raw json.RawMessage) (any, error) {
			var object string
			var query records.ListQuery
			if err := args(raw, &object, &query); err != nil {
				return nil, err
			}
			schema, err := r.schema(ctx, caller, object)
			if err != nil {
				return nil, err
			}
			if query.PageSize <= 0 {
				query.PageSize = 50
			}
			query.PageSize = min(query.PageSize, maxFind)
			return service.List(ctx, schema, query)
		},
		"records.get": func(ctx context.Context, raw json.RawMessage) (any, error) {
			var object, id string
			if err := args(raw, &object, &id); err != nil {
				return nil, err
			}
			schema, err := r.schema(ctx, caller, object)
			if err != nil {
				return nil, err
			}
			return service.Get(ctx, schema, id)
		},
		"store.get": func(ctx context.Context, raw json.RawMessage) (any, error) {
			var key string
			if err := args(raw, &key); err != nil {
				return nil, err
			}
			value, err := r.state(ctx, l.Manifest.ID, "kv."+key)
			if value == nil || err != nil {
				return nil, err
			}
			return value, nil
		},
	}
	if m == readOnly {
		return h
	}
	h["records.create"] = func(ctx context.Context, raw json.RawMessage) (any, error) {
		var object string
		var data meta.Data
		if err := args(raw, &object, &data); err != nil {
			return nil, err
		}
		schema, err := r.schema(ctx, caller, object)
		if err != nil {
			return nil, err
		}
		return service.Create(ctx, schema, data, nil)
	}
	h["records.update"] = func(ctx context.Context, raw json.RawMessage) (any, error) {
		var object, id string
		var data meta.Data
		if err := args(raw, &object, &id, &data); err != nil {
			return nil, err
		}
		schema, err := r.schema(ctx, caller, object)
		if err != nil {
			return nil, err
		}
		return service.Update(ctx, schema, id, data, nil)
	}
	h["store.set"] = func(ctx context.Context, raw json.RawMessage) (any, error) {
		var key string
		var value json.RawMessage
		if err := args(raw, &key, &value); err != nil {
			return nil, err
		}
		if key == "" || len(key) > maxKeyLength {
			return nil, fmt.Errorf("a key is 1 to %d characters", maxKeyLength)
		}
		if len(value) > maxStateValue {
			return nil, fmt.Errorf("a stored value may be at most %d KB", maxStateValue>>10)
		}
		return nil, r.setState(ctx, l.Manifest.ID, "kv."+key, value, maxStateKeys)
	}
	if slices.Contains(l.Manifest.Permissions, "email.send") && r.QueueEmail != nil {
		h["email.send"] = func(ctx context.Context, raw json.RawMessage) (any, error) {
			var message struct {
				From     string `json:"from"`
				To       string `json:"to"`
				Subject  string `json:"subject"`
				Body     string `json:"body"`
				Object   string `json:"object"`
				RecordID string `json:"recordId"`
			}
			if err := args(raw, &message); err != nil {
				return nil, err
			}
			return r.sendEmail(ctx, l, message.From, message.To, message.Subject, message.Body, message.Object, message.RecordID)
		}
	}
	if hosts := webHosts(l.Manifest); len(hosts) > 0 {
		h["http.fetch"] = func(ctx context.Context, raw json.RawMessage) (any, error) {
			var url string
			var options fetchOptions
			if err := args(raw, &url, &options); err != nil {
				return nil, err
			}
			return r.fetch(ctx, hosts, url, options)
		}
	}
	return h
}

// args reads a call's arguments, in order, into targets. Missing ones stay
// as they are.
func args(raw json.RawMessage, targets ...any) error {
	var list []json.RawMessage
	if err := json.Unmarshal(raw, &list); err != nil {
		return errors.New("the arguments are not a list")
	}
	for i, target := range targets {
		if i >= len(list) || string(list[i]) == "null" {
			continue
		}
		if err := json.Unmarshal(list[i], target); err != nil {
			return fmt.Errorf("argument %d: %v", i+1, err)
		}
	}
	return nil
}

// schema is an active object the caller may read.
func (r *Runner) schema(ctx context.Context, caller *auth.Context, object string) (meta.ObjectSchema, error) {
	schema, err := store.Schema(ctx, r.DB, object)
	if err != nil {
		return meta.ObjectSchema{}, err
	}
	if schema == nil || !caller.Object(object).Read {
		return meta.ObjectSchema{}, api.Fail(http.StatusForbidden, "This plugin may not use "+object)
	}
	return *schema, nil
}

// sendEmail queues a message from an active account: the one with the
// from address given, or else the first by name.
func (r *Runner) sendEmail(ctx context.Context, l *plugins.Loaded, from, to, subject, body, object, recordID string) (any, error) {
	if err := email.CheckMessage(to, subject, body); err != nil {
		return nil, err
	}
	accounts, err := email.Store{DB: r.DB, Cipher: r.Cipher}.Accounts(ctx)
	if err != nil {
		return nil, err
	}
	var chosen *email.Account
	for i, a := range accounts {
		if a.IsActive && a.IsReady() && (from == "" || strings.EqualFold(a.FromAddress, from)) {
			chosen = &accounts[i]
			break
		}
	}
	if chosen == nil {
		if from != "" {
			return nil, fmt.Errorf("no email account sends from %s", from)
		}
		return nil, errors.New("no email account is set up to send")
	}
	m := &email.Message{AccountID: &chosen.ID, FromAddress: chosen.FromAddress, ToAddress: to, Subject: subject,
		Body: body, CreatedBy: &l.UserID}
	if object != "" && recordID != "" {
		m.ObjectAPIName, m.RecordID = &object, &recordID
	}
	if err := r.QueueEmail(ctx, m); err != nil {
		return nil, err
	}
	return map[string]string{"id": m.ID}, nil
}

// state is a value a plugin saved, or nil.
func (r *Runner) state(ctx context.Context, pluginID, key string) (json.RawMessage, error) {
	var value []byte
	err := r.DB.Read.QueryRowContext(ctx, `SELECT value FROM plugin_state WHERE plugin_id = $1 AND key = $2`,
		pluginID, key).Scan(&value)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return value, err
}

// setState saves a value, refusing a new key past limit keys (0: none).
func (r *Runner) setState(ctx context.Context, pluginID, key string, value json.RawMessage, limit int) error {
	if len(value) == 0 {
		value = json.RawMessage("null")
	}
	now := r.DB.Time(time.Now())
	result, err := r.DB.Write.ExecContext(ctx, `UPDATE plugin_state SET value = $1, updated_at = $2
		WHERE plugin_id = $3 AND key = $4`, string(value), now, pluginID, key)
	if err != nil {
		return err
	}
	if n, _ := result.RowsAffected(); n > 0 {
		return nil
	}
	if limit > 0 {
		var count int
		if err := r.DB.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM plugin_state WHERE plugin_id = $1`, pluginID).
			Scan(&count); err != nil {
			return err
		}
		if count >= limit {
			return fmt.Errorf("a plugin may keep at most %d values", limit)
		}
	}
	_, err = r.DB.Write.ExecContext(ctx, `INSERT INTO plugin_state (id, plugin_id, key, value, updated_at)
		VALUES ($1, $2, $3, $4, $5)`, r.DB.ID(db.NewID()), pluginID, key, string(value), now)
	return err
}

// claimState moves a value from old to new only if no one else has, so two
// servers never both run the same schedule or event.
func (r *Runner) claimState(ctx context.Context, pluginID, key string, old, new json.RawMessage) (bool, error) {
	if old == nil {
		if err := r.setState(ctx, pluginID, key, new, 0); err != nil {
			return false, nil // another server made it first
		}
		return true, nil
	}
	result, err := r.DB.Write.ExecContext(ctx, `UPDATE plugin_state SET value = $1, updated_at = $2
		WHERE plugin_id = $3 AND key = $4 AND value = $5`, string(new), r.DB.Time(time.Now()), pluginID, key, string(old))
	if err != nil {
		return false, err
	}
	n, err := result.RowsAffected()
	return n == 1, err
}
