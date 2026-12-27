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
	"github.com/clutchlabsapp/mission-flow/server/internal/jobs"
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
		if !checks(l, schema.APIName) {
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

// checks is whether the plugin checks object's records before they're
// saved: it names the object, or asks for every object it may change.
func checks(l *plugins.Loaded, object string) bool {
	names := l.Manifest.Logic.BeforeSave
	if slices.Contains(names, object) {
		return true
	}
	return slices.Contains(names, plugins.AnyObject) && Caller(l).Object(object).Edit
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
	cursorKey = plugins.EventCursorKey
	maxEvents = 20
)

// EventsJob is the scheduled job that hands plugins the changes they
// listen for.
const EventsJob = "plugin.events"

// Events delivers waiting events to every active plugin that listens.
func (r *Runner) Events(ctx context.Context) error {
	active, err := r.Active(ctx)
	if err != nil {
		return err
	}
	var failed error
	for _, l := range active {
		if len(l.Manifest.Logic.Events) == 0 {
			continue
		}
		if err := r.deliverEvents(ctx, l); err != nil {
			r.warn("plugin events not delivered", l.Manifest.ID, err)
			failed = fmt.Errorf("%s: %w", l.Manifest.Name, err)
		}
	}
	return failed
}

// Jobs is a scheduled job for each schedule an active plugin has, for the
// scheduler. One for every minute or hour runs that often from when the
// plugin is installed; a daily one at 2 am in the organization's time zone.
func (r *Runner) Jobs(ctx context.Context) ([]jobs.Job, error) {
	active, err := r.Active(ctx)
	if err != nil {
		return nil, err
	}
	var list []jobs.Job
	for _, l := range active {
		for _, s := range l.Manifest.Logic.Schedules {
			schedule := jobs.Every(time.Hour)
			switch s.Every {
			case plugins.EveryMinute:
				schedule = jobs.Every(time.Minute)
			case plugins.EveryDay:
				schedule = jobs.DailyAt("02:00")
			}
			list = append(list, jobs.Job{
				ID:          "plugin." + l.Manifest.ID + "." + s.Name,
				Name:        s.Name,
				Description: "Runs the plugin's " + s.Name + " schedule.",
				Source:      l.Manifest.Name,
				Default:     schedule,
				Run:         func(ctx context.Context) error { return r.runSchedule(ctx, l, s) },
			})
		}
	}
	return list, nil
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
	// Every object it may read: the feed leaves out what it can't.
	objects := l.Manifest.Logic.Events
	if slices.Contains(objects, plugins.AnyObject) {
		objects = nil
	}
	page, err := feed.Read(ctx, events.Query{After: cursor, Limit: maxEvents, Objects: objects})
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

// runSchedule runs one of a plugin's schedules.
func (r *Runner) runSchedule(ctx context.Context, l *plugins.Loaded, s plugins.Schedule) error {
	_, err := r.run(ctx, l, "schedules."+s.Name, "schedules."+s.Name, nil, r.hosts(l, Caller(l), readWrite, nil), ScheduleTime)
	return err
}
