package pluginrun

import (
	"cmp"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/mail"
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
	"github.com/clutchlabsapp/mission-flow/server/internal/ratelimit"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// Limits on what plugins keep and find.
const (
	maxFind       = 200
	maxStateKeys  = 1000
	maxViewerKeys = 100
	maxStateValue = 64 << 10
	maxKeyLength  = 200
	// sharedPrefix starts the keys the plugin's background code keeps;
	// viewerPrefix those a screen keeps for each person.
	sharedPrefix = "kv."
	viewerPrefix = "viewer."
)

// A screen's web requests, per person and plugin.
const (
	screenFetchLimit  = 30
	screenFetchWindow = 10 * time.Minute
)

// readOnly hosts are for code that runs while a record is being saved: it
// may look, but not write, send or reach the web, which could wait on the
// save it is part of.
type mode int

const (
	readOnly mode = iota
	readWrite
)

// onScreen is a person using one of a plugin's screens, or calling one of
// its endpoints with their API token. What the code does
// there it does for them: email goes only from accounts they may use and
// is sent as them, values it keeps are theirs alone, and it reaches the
// web only if the screen asks to, a limited number of times.
type onScreen struct {
	viewer *auth.Context
	screen *plugins.Screen
}

// hosts are the functions a plugin's code may call, acting as caller. Only
// what its permissions allow is there; the record service checks again.
// With a screen, caller is the viewer through the plugin.
func (r *Runner) hosts(l *plugins.Loaded, caller *auth.Context, m mode, on *onScreen) map[string]jsvm.Host {
	return r.hostsHolding(l, caller, m, on, r.newHeld())
}

// hostsHolding is hosts for a run that starts with files open.
func (r *Runner) hostsHolding(l *plugins.Loaded, caller *auth.Context, m mode, on *onScreen, open *held) map[string]jsvm.Host {
	service := r.Service(caller)
	// A screen's own keys are each viewer's; the shared ones it only reads.
	ownKeys, ownLimit := sharedPrefix, maxStateKeys
	if on != nil {
		ownKeys, ownLimit = viewerPrefix+on.viewer.UserID+".", maxViewerKeys
	}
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
		"records.deletable": func(context.Context, json.RawMessage) (any, error) {
			names := []string{}
			for _, object := range l.Deletable {
				if caller.Object(object).Delete {
					names = append(names, object)
				}
			}
			return names, nil
		},
		"store.get": func(ctx context.Context, raw json.RawMessage) (any, error) {
			return r.getState(ctx, l, ownKeys, raw)
		},
		"store.getShared": func(ctx context.Context, raw json.RawMessage) (any, error) {
			return r.getState(ctx, l, sharedPrefix, raw)
		},
	}
	r.fileHosts(h, l, caller, m, open)
	r.schemaHosts(h, caller)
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
	h["records.delete"] = func(ctx context.Context, raw json.RawMessage) (any, error) {
		var object, id string
		if err := args(raw, &object, &id); err != nil {
			return nil, err
		}
		schema, err := r.schema(ctx, caller, object)
		if err != nil {
			return nil, err
		}
		return nil, service.Delete(ctx, schema, id)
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
		return nil, r.setState(ctx, l.Manifest.ID, ownKeys+key, value, ownKeys, ownLimit)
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
				// TrackReplies lets matchReply find the record from a reply.
				TrackReplies bool `json:"trackReplies"`
			}
			if err := args(raw, &message); err != nil {
				return nil, err
			}
			if message.TrackReplies && (message.Object == "" || message.RecordID == "") {
				return nil, errors.New("trackReplies needs the object and recordId that replies belong to")
			}
			if message.Object != "" && message.RecordID != "" {
				// A message listed on a record needs that record to be
				// one the code may read.
				schema, err := r.schema(ctx, caller, message.Object)
				if err != nil {
					return nil, err
				}
				if _, err := service.Get(ctx, schema, message.RecordID); err != nil {
					return nil, err
				}
			}
			return r.sendEmail(ctx, l, on, message.From, message.To, message.Subject, message.Body, message.Object, message.RecordID, message.TrackReplies)
		}
		h["email.matchReply"] = func(ctx context.Context, raw json.RawMessage) (any, error) {
			var reply struct {
				Text string `json:"text"`
				From string `json:"from"`
			}
			if err := args(raw, &reply); err != nil {
				return nil, err
			}
			return r.matchReply(ctx, l, caller, reply.Text, reply.From)
		}
	}
	if len(l.Manifest.Connections) > 0 {
		h["connections.get"] = func(ctx context.Context, raw json.RawMessage) (any, error) {
			var id string
			if err := args(raw, &id); err != nil {
				return nil, err
			}
			return r.connectionInfo(ctx, l, id)
		}
	}
	hosts := webHosts(l.Manifest)
	// Screens run for whoever views them, so only background code uses
	// connections' keys.
	connected := len(l.Manifest.Connections) > 0 && on == nil
	if (len(hosts) > 0 && (on == nil || on.screen.Fetch)) || connected {
		h["http.fetch"] = func(ctx context.Context, raw json.RawMessage) (any, error) {
			var url string
			var options fetchOptions
			if err := args(raw, &url, &options); err != nil {
				return nil, err
			}
			options.open = open
			if options.Connection != "" {
				if !connected {
					return nil, errors.New("only background code can use a connection's keys")
				}
				return r.connectedFetch(ctx, l, url, options)
			}
			if len(hosts) == 0 || (on != nil && !on.screen.Fetch) {
				return nil, errors.New("this plugin may only make web requests through its connections")
			}
			if on != nil {
				if !r.screenFetches().Allow(l.Manifest.ID + "\x00" + on.viewer.UserID) {
					return nil, fmt.Errorf("this screen made more than %d web requests in %d minutes; try again later",
						screenFetchLimit, int(screenFetchWindow.Minutes()))
				}
				method := cmp.Or(strings.ToUpper(options.Method), http.MethodGet)
				r.queueLogs(logBatch{pluginID: l.Manifest.ID, hook: "screens." + on.screen.ID, logs: []jsvm.Log{{Level: "info",
					Message: fmt.Sprintf("Web request for %s (%s): %s %s", on.viewer.Name, on.viewer.UserID, method, url)}}})
			}
			return r.fetch(ctx, hosts, url, options)
		}
	}
	return h
}

// screenFetches counts screens' web requests.
func (r *Runner) screenFetches() *ratelimit.Limiter {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.fetchLimit == nil {
		r.fetchLimit = &ratelimit.Limiter{Limit: screenFetchLimit, Window: screenFetchWindow}
	}
	return r.fetchLimit
}

// getState reads a kept value under prefix.
func (r *Runner) getState(ctx context.Context, l *plugins.Loaded, prefix string, raw json.RawMessage) (any, error) {
	var key string
	if err := args(raw, &key); err != nil {
		return nil, err
	}
	value, err := r.state(ctx, l.Manifest.ID, prefix+key)
	if value == nil || err != nil {
		return nil, err
	}
	return value, nil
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
// from address given, or else the first by name. From a screen, only the
// accounts the viewer may send from count, and the message is theirs.
func (r *Runner) sendEmail(ctx context.Context, l *plugins.Loaded, on *onScreen, from, to, subject, body, object, recordID string, trackReplies bool) (any, error) {
	if err := email.CheckMessage(to, subject, body); err != nil {
		return nil, err
	}
	accounts, err := email.Store{DB: r.DB, Cipher: r.Cipher}.Accounts(ctx)
	if err != nil {
		return nil, err
	}
	var chosen *email.Account
	for i, a := range accounts {
		if on != nil && !a.MayUse(on.viewer.IsAdmin, on.viewer.ProfileID) {
			continue
		}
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
	sender := l.UserID
	if on != nil {
		sender = on.viewer.UserID
	}
	m := &email.Message{AccountID: &chosen.ID, FromAddress: chosen.FromAddress, ToAddress: to, Subject: subject,
		Body: body, CreatedBy: &sender}
	if object != "" && recordID != "" {
		m.ObjectAPIName, m.RecordID = &object, &recordID
	}
	if trackReplies {
		m.TrackReplies(l.Manifest.ID)
	}
	if err := r.QueueEmail(ctx, m); err != nil {
		return nil, err
	}
	return map[string]string{"id": m.ID}, nil
}

// matchedReply is the record a reply belongs to.
type matchedReply struct {
	Object   string `json:"object"`
	RecordID string `json:"recordId"`
	// SenderKnown is the reply coming from the address the message went to.
	SenderKnown bool `json:"senderKnown"`
}

// matchReply finds the record behind a reply to an email this plugin sent
// with trackReplies. Nil when it isn't one, or the record is gone or not
// one the code may read.
func (r *Runner) matchReply(ctx context.Context, l *plugins.Loaded, caller *auth.Context, text, from string) (any, error) {
	found, err := email.Outbox{DB: r.DB}.MatchReply(ctx, l.Manifest.ID, text)
	if err != nil || found == nil || found.ObjectAPIName == nil || found.RecordID == nil {
		return nil, err
	}
	schema, err := r.schema(ctx, caller, *found.ObjectAPIName)
	if err == nil {
		_, err = r.Service(caller).Get(ctx, schema, *found.RecordID)
	}
	var abort api.Abort
	if errors.As(err, &abort) && (abort.Status == http.StatusNotFound || abort.Status == http.StatusForbidden) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	sender := strings.TrimSpace(from)
	if parsed, err := mail.ParseAddress(from); err == nil {
		sender = parsed.Address
	}
	// Anyone it went to, copies included, is someone it was sent to.
	known := slices.ContainsFunc(slices.Concat(found.To(), found.Cc, found.Bcc), func(to string) bool { return strings.EqualFold(sender, to) })
	return matchedReply{Object: *found.ObjectAPIName, RecordID: *found.RecordID, SenderKnown: known}, nil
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

// setState saves a value, refusing a new key past limit keys starting with
// prefix (limit 0: no limit).
func (r *Runner) setState(ctx context.Context, pluginID, key string, value json.RawMessage, prefix string, limit int) error {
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
		if err := r.DB.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM plugin_state
			WHERE plugin_id = $1 AND SUBSTR(key, 1, $2) = $3`, pluginID, len(prefix), prefix).Scan(&count); err != nil {
			return err
		}
		if count >= limit {
			if prefix == sharedPrefix {
				return fmt.Errorf("a plugin may keep at most %d values", limit)
			}
			return fmt.Errorf("a plugin may keep at most %d values for each person", limit)
		}
	}
	_, err = r.DB.Write.ExecContext(ctx, `INSERT INTO plugin_state (id, plugin_id, key, value, updated_at)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (plugin_id, key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
		r.DB.ID(db.NewID()), pluginID, key, string(value), now)
	return err
}

// claimState moves a value from old to new only if no one else has, so two
// servers never both run the same schedule or event.
func (r *Runner) claimState(ctx context.Context, pluginID, key string, old, new json.RawMessage) (bool, error) {
	var result sql.Result
	var err error
	if old == nil {
		result, err = r.DB.Write.ExecContext(ctx, `INSERT INTO plugin_state (id, plugin_id, key, value, updated_at)
			VALUES ($1, $2, $3, $4, $5) ON CONFLICT (plugin_id, key) DO NOTHING`,
			r.DB.ID(db.NewID()), pluginID, key, string(new), r.DB.Time(time.Now()))
	} else {
		result, err = r.DB.Write.ExecContext(ctx, `UPDATE plugin_state SET value = $1, updated_at = $2
		WHERE plugin_id = $3 AND key = $4 AND value = $5`, string(new), r.DB.Time(time.Now()), pluginID, key, string(old))
	}
	if err != nil {
		return false, err
	}
	n, err := result.RowsAffected()
	return n == 1, err
}
