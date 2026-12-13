package pluginrun

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/events"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins/jsvm"
)

// savedRecord is what beforeSave receives about the record.
type savedRecord struct {
	Object string    `json:"object"`
	ID     *string   `json:"id"`
	IsNew  bool      `json:"isNew"`
	Data   meta.Data `json:"data"`
	// Previous are the values before this save; null for a new record.
	Previous meta.Data `json:"previous"`
}

// saveContext is who is saving.
type saveContext struct {
	User saveUser `json:"user"`
}

type saveUser struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// verdict is what beforeSave may return.
type verdict struct {
	Changes meta.Data        `json:"changes"`
	Errors  []api.FieldError `json:"errors"`
}

// BeforeSave passes a record about to be saved to each plugin that checks
// its object, in turn. Each sees the changes the ones before it made. A
// plugin may change values or return errors; one that fails or runs out of
// time stops the save, so a broken check cannot let bad data through.
func (r *Runner) BeforeSave(ctx context.Context, caller *auth.Context, schema meta.ObjectSchema, recordID string,
	before, after meta.Data) (meta.Data, error) {
	active, err := r.Active(ctx)
	if err != nil {
		return nil, err
	}
	var changes meta.Data
	current := after
	for _, l := range active {
		if !slices.Contains(l.Manifest.Logic.BeforeSave, schema.APIName) {
			continue
		}
		record := savedRecord{Object: schema.APIName, IsNew: recordID == "", Data: current, Previous: before}
		if recordID != "" {
			record.ID = &recordID
		}
		who := saveContext{User: saveUser{ID: caller.UserID, Name: caller.Name, Email: caller.Email}}
		value, err := r.run(ctx, l, "beforeSave", "beforeSave", []any{record, who},
			r.hosts(l, Caller(l), readOnly, nil), BeforeSaveTime)
		if err != nil {
			return nil, failed(l, err)
		}
		v, err := readVerdict(value)
		if err != nil {
			return nil, failed(l, err)
		}
		if len(v.Errors) > 0 {
			return nil, api.ValidationFailure{Errors: fieldErrors(schema, v.Errors)}
		}
		if len(v.Changes) == 0 {
			continue
		}
		if changes == nil {
			changes, current = meta.Data{}, clone(current)
		}
		for key, value := range v.Changes {
			changes[key], current[key] = value, value
		}
	}
	return changes, nil
}

// readVerdict reads what beforeSave returned: nothing, changes and errors,
// or the errors of a ValidationError it threw.
func readVerdict(value json.RawMessage) (verdict, error) {
	var v verdict
	if len(value) == 0 || string(value) == "null" {
		return v, nil
	}
	var thrown map[string]json.RawMessage
	if json.Unmarshal(value, &thrown) == nil {
		if errs, ok := thrown[jsvm.Validation]; ok {
			return v, json.Unmarshal(errs, &v.Errors)
		}
	}
	if err := json.Unmarshal(value, &v); err != nil {
		return v, fmt.Errorf("beforeSave must return { changes, errors } or nothing")
	}
	return v, nil
}

// fieldErrors keeps a plugin's errors fit to show: one naming a field the
// object does not have is shown for the record as a whole.
func fieldErrors(schema meta.ObjectSchema, errs []api.FieldError) []api.FieldError {
	out := make([]api.FieldError, 0, len(errs))
	for _, e := range errs {
		if e.Field != nil {
			if _, ok := schema.Field(*e.Field); !ok {
				e.Field = nil
			}
		}
		if e.Message == "" {
			e.Message = "The record is not valid"
		}
		out = append(out, e)
	}
	return out
}

func clone(data meta.Data) meta.Data {
	out := meta.Data{}
	for key, value := range data {
		out[key] = value
	}
	return out
}

// Keys in plugin_state for the worker's own bookkeeping.
const (
	cursorKey   = plugins.EventCursorKey
	schedulePre = "schedule."
	maxEvents   = 20
)

// Start runs plugins' events and schedules until ctx ends, checking every
// interval.
func (r *Runner) Start(ctx context.Context, interval time.Duration) {
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				r.Tick(ctx, time.Now())
			}
		}
	}()
}

// Tick delivers waiting events and runs the schedules that are due.
func (r *Runner) Tick(ctx context.Context, now time.Time) {
	active, err := r.Active(ctx)
	if err != nil {
		r.warn("plugins not loaded", "", err)
		return
	}
	for _, l := range active {
		if len(l.Manifest.Logic.Events) > 0 {
			if err := r.deliverEvents(ctx, l); err != nil {
				r.warn("plugin events not delivered", l.Manifest.ID, err)
			}
		}
		for _, s := range l.Manifest.Logic.Schedules {
			if err := r.runSchedule(ctx, l, s, now); err != nil {
				r.warn("plugin schedule not run", l.Manifest.ID, err)
			}
		}
	}
}

func (r *Runner) warn(what, pluginID string, err error) {
	if r.Log != nil {
		r.Log.Warn(what, "plugin", pluginID, "error", err)
	}
}

// deliverEvents passes the changes to the plugin's objects since it last
// looked to its onEvent, one at a time. A plugin is not told of its own
// changes, so it cannot set itself off. Events are claimed before they
// run: one that fails is logged, not retried.
func (r *Runner) deliverEvents(ctx context.Context, l *plugins.Loaded) error {
	caller := Caller(l)
	feed := events.Feed{DB: r.DB, Cipher: r.Cipher, Caller: caller, Lag: r.Lag}
	raw, err := r.state(ctx, l.Manifest.ID, cursorKey)
	if err != nil {
		return err
	}
	if raw == nil {
		// The first look starts from now, not from every change ever kept.
		start, err := feed.Cursor(ctx)
		if err != nil {
			return err
		}
		_, err = r.claimState(ctx, l.Manifest.ID, cursorKey, nil, json.RawMessage(strconv.FormatInt(start, 10)))
		return err
	}
	cursor, err := strconv.ParseInt(string(raw), 10, 64)
	if err != nil {
		return err
	}
	page, err := feed.Read(ctx, events.Query{After: cursor, Limit: maxEvents, Objects: l.Manifest.Logic.Events})
	if err != nil {
		return err
	}
	for _, event := range page.Events {
		next := json.RawMessage(strconv.FormatInt(event.ID, 10))
		claimed, err := r.claimState(ctx, l.Manifest.ID, cursorKey, raw, next)
		if err != nil || !claimed {
			return err // another server has it
		}
		raw = next
		if event.ActorID != nil && *event.ActorID == l.UserID {
			continue
		}
		r.run(ctx, l, "onEvent", "onEvent", []any{event}, r.hosts(l, caller, readWrite, nil), EventTime) //nolint:errcheck // logged
	}
	// Events the plugin cannot see still move the cursor on.
	if page.Cursor > cursor {
		_, err = r.claimState(ctx, l.Manifest.ID, cursorKey, raw, json.RawMessage(strconv.FormatInt(page.Cursor, 10)))
	}
	return err
}

// runSchedule runs schedules.<name> once its hour or day has passed since
// the last run. A new schedule waits one period before its first run.
func (r *Runner) runSchedule(ctx context.Context, l *plugins.Loaded, s plugins.Schedule, now time.Time) error {
	key := schedulePre + s.Name
	raw, err := r.state(ctx, l.Manifest.ID, key)
	if err != nil {
		return err
	}
	stamp, _ := json.Marshal(now.UTC().Format(time.RFC3339))
	if raw == nil {
		_, err := r.claimState(ctx, l.Manifest.ID, key, nil, stamp)
		return err
	}
	var last time.Time
	var text string
	if json.Unmarshal(raw, &text) == nil {
		last, _ = time.Parse(time.RFC3339, text)
	}
	period := time.Hour
	if s.Every == plugins.EveryDay {
		period = 24 * time.Hour
	}
	if now.Sub(last) < period {
		return nil
	}
	claimed, err := r.claimState(ctx, l.Manifest.ID, key, raw, stamp)
	if err != nil || !claimed {
		return err
	}
	r.run(ctx, l, "schedules."+s.Name, "schedules."+s.Name, nil, r.hosts(l, Caller(l), readWrite, nil), ScheduleTime) //nolint:errcheck // logged
	return nil
}
