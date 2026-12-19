package records

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"sort"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/sqlq"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// Some roll-ups have to be worked out for every record of an object at
// once: a new one, one whose settings changed, one an admin asks to
// recalculate, and, each night, those whose filters compare with today.
// That is queued in a setting, so it survives a restart, and worked through
// in the background a batch at a time.

const (
	pendingSetting  = "rollups.pending"
	problemsSetting = "rollups.problems"
	nightlySetting  = "rollups.nightly"
	// MaxRollupProblems is how many problems are kept, newest first.
	MaxRollupProblems = 50
)

// PendingRecount is one roll-up being worked out for every record of an
// object: After is the last record done, in id order.
type PendingRecount struct {
	Object string `json:"object"`
	Field  string `json:"field"`
	After  string `json:"after,omitempty"`
	Done   int    `json:"done"`
	// Since is when it was queued, which tells a job queued again apart.
	Since time.Time `json:"since"`
}

// RollupProblem is a record whose roll-up couldn't be saved, because one of
// its rules or a plugin's check refused the new value. It keeps the old one.
type RollupProblem struct {
	Object   string    `json:"object"`
	Field    string    `json:"field"`
	RecordID string    `json:"recordId"`
	Name     string    `json:"name"`
	Message  string    `json:"message"`
	At       time.Time `json:"at"`
}

// RollupState is what the background recounting is doing.
type RollupState struct {
	Pending  []PendingRecount `json:"pending"`
	Problems []RollupProblem  `json:"problems"`
}

// ReadRollupState reads the queue and the problems.
func ReadRollupState(ctx context.Context, d *db.DB) (RollupState, error) {
	state := RollupState{Pending: []PendingRecount{}, Problems: []RollupProblem{}}
	if _, _, _, err := store.Setting(ctx, d, pendingSetting, &state.Pending); err != nil {
		return state, err
	}
	if _, _, _, err := store.Setting(ctx, d, problemsSetting, &state.Problems); err != nil {
		return state, err
	}
	if state.Pending == nil {
		state.Pending = []PendingRecount{}
	}
	if state.Problems == nil {
		state.Problems = []RollupProblem{}
	}
	return state, nil
}

// QueueRecount asks for roll-ups to be worked out for every record of
// object, starting again from the first if one was already under way. Its
// old problems are dropped: the recount finds them again if they remain.
func QueueRecount(ctx context.Context, d *db.DB, object string, fields []string) error {
	if len(fields) == 0 {
		return nil
	}
	return updateSettings(ctx, d, func(pending *[]PendingRecount, problems *[]RollupProblem) {
		queued := map[string]bool{}
		for _, field := range fields {
			queued[field] = true
		}
		kept := (*pending)[:0]
		for _, p := range *pending {
			if p.Object != object || !queued[p.Field] {
				kept = append(kept, p)
			}
		}
		for _, field := range fields {
			kept = append(kept, PendingRecount{Object: object, Field: field, Since: time.Now()})
		}
		*pending = kept
		*problems = withoutProblems(*problems, func(p RollupProblem) bool { return p.Object == object && queued[p.Field] })
	})
}

func withoutProblems(problems []RollupProblem, drop func(RollupProblem) bool) []RollupProblem {
	kept := []RollupProblem{}
	for _, p := range problems {
		if !drop(p) {
			kept = append(kept, p)
		}
	}
	return kept
}

// updateSettings reads, changes and writes the queue and the problems in
// one transaction, so the worker moving on and an admin queueing more
// can't overwrite each other.
func updateSettings(ctx context.Context, d *db.DB, change func(*[]PendingRecount, *[]RollupProblem)) error {
	tx, err := d.Write.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	read := func(name string, into any) error {
		query := `SELECT value FROM settings WHERE name = $1`
		if d.Flavor == db.Postgres {
			query += ` FOR UPDATE`
		}
		var raw []byte
		err := tx.QueryRowContext(ctx, query, name).Scan(&raw)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		return json.Unmarshal(raw, into)
	}
	pending, problems := []PendingRecount{}, []RollupProblem{}
	if err := read(pendingSetting, &pending); err != nil {
		return err
	}
	if err := read(problemsSetting, &problems); err != nil {
		return err
	}
	change(&pending, &problems)
	if len(problems) > MaxRollupProblems {
		problems = problems[:MaxRollupProblems]
	}
	now := time.Now()
	if err := store.SaveSetting(ctx, tx, d, pendingSetting, pending, nil, now); err != nil {
		return err
	}
	if err := store.SaveSetting(ctx, tx, d, problemsSetting, problems, nil, now); err != nil {
		return err
	}
	return tx.Commit()
}

// RollupWorker works through the queue, and queues the dated roll-ups each
// night.
type RollupWorker struct {
	DB  *db.DB
	Log *slog.Logger
	// Service is the record service acting as the system, with plugins'
	// checks, made fresh for each record.
	Service func() *Service
	// Batch is how many records are read from the database at a time.
	Batch int
	// Budget is roughly how long one tick works before letting go.
	Budget time.Duration
	Now    func() time.Time
}

// Run ticks every interval until ctx ends.
func (w RollupWorker) Run(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		if err := w.Tick(ctx); err != nil && ctx.Err() == nil {
			w.Log.Warn("roll-up recount failed; it will try again", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (w RollupWorker) now() time.Time {
	if w.Now != nil {
		return w.Now()
	}
	return time.Now()
}

// Tick queues tonight's dated roll-ups if that hasn't been done today, then
// works through the queue until it is empty or the budget is spent.
func (w RollupWorker) Tick(ctx context.Context) error {
	if err := w.nightly(ctx); err != nil {
		return err
	}
	started := w.now()
	budget := w.Budget
	if budget <= 0 {
		budget = 5 * time.Second
	}
	for w.now().Sub(started) < budget {
		more, err := w.step(ctx)
		if err != nil || !more {
			return err
		}
	}
	return nil
}

// nightly queues every roll-up whose filters compare with today, once per
// day, counted in UTC like the filters themselves.
func (w RollupWorker) nightly(ctx context.Context) error {
	today := w.now().UTC().Format(meta.DateLayout)
	var last string
	if _, _, _, err := store.Setting(ctx, w.DB, nightlySetting, &last); err != nil {
		return err
	}
	if last == today {
		return nil
	}
	schemas, err := store.Schemas(ctx, w.DB)
	if err != nil {
		return err
	}
	for _, schema := range schemas {
		var dated []string
		for _, field := range schema.RollupFields() {
			if field.Rollup.Dated() {
				dated = append(dated, field.APIName)
			}
		}
		if err := QueueRecount(ctx, w.DB, schema.APIName, dated); err != nil {
			return err
		}
	}
	return store.SaveSetting(ctx, w.DB.Write, w.DB, nightlySetting, today, nil, w.now())
}

// step recounts one batch of the first queued roll-up, and says whether
// there is more to do.
func (w RollupWorker) step(ctx context.Context) (bool, error) {
	state, err := ReadRollupState(ctx, w.DB)
	if err != nil || len(state.Pending) == 0 {
		return false, err
	}
	job := state.Pending[0]
	list, err := store.Schemas(ctx, w.DB)
	if err != nil {
		return false, err
	}
	var schema meta.ObjectSchema
	ok := false
	for _, s := range list {
		if s.APIName == job.Object {
			schema, ok = s, true
		}
	}
	field, isField := schema.Field(job.Field)
	if !ok || !isField || field.Type != meta.TypeRollup || field.Rollup == nil {
		// The object or the roll-up went since it was queued.
		return true, w.finish(ctx, job, "", 0, true)
	}
	batch := w.Batch
	if batch <= 0 {
		batch = 200
	}
	query := sqlq.Q("SELECT id FROM records WHERE object_api_name = ", sqlq.Arg(job.Object), " AND deleted_at IS NULL")
	if job.After != "" {
		query = sqlq.Q(query, " AND id > ", sqlq.Arg(w.DB.Flavor.ID(job.After)))
	}
	ids, err := w.ids(ctx, sqlq.Q(query, " ORDER BY id LIMIT ", sqlq.Arg(batch)))
	if err != nil {
		return false, err
	}
	only := map[string]bool{job.Field: true}
	var problems []RollupProblem
	var recovered []string
	for _, id := range ids {
		service := w.Service()
		err := service.Write(ctx, "roll-up recount on "+job.Object, func(tx *sql.Tx) error {
			return service.recount(ctx, tx, schema, id, only)
		})
		var failure api.ValidationFailure
		switch {
		case errors.As(err, &failure):
			problems = append(problems, w.problem(ctx, schema, field, id, failure))
		case err != nil:
			return false, err
		default:
			recovered = append(recovered, id)
		}
	}
	last := job.After
	if len(ids) > 0 {
		last = ids[len(ids)-1]
	}
	done := len(ids) < batch
	if err := w.finish(ctx, job, last, len(ids), done, problems...); err != nil {
		return false, err
	}
	if len(recovered) > 0 {
		fixed := map[string]bool{}
		for _, id := range recovered {
			fixed[id] = true
		}
		if err := updateSettings(ctx, w.DB, func(_ *[]PendingRecount, all *[]RollupProblem) {
			*all = withoutProblems(*all, func(p RollupProblem) bool {
				return p.Object == job.Object && p.Field == job.Field && fixed[p.RecordID]
			})
		}); err != nil {
			return false, err
		}
	}
	return true, nil
}

func (w RollupWorker) ids(ctx context.Context, query sqlq.Frag) ([]string, error) {
	rows, err := query.Query(ctx, w.DB.Read)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// problem describes a record whose rule refused its new roll-up value.
func (w RollupWorker) problem(ctx context.Context, schema meta.ObjectSchema, field meta.FieldDef, id string, failure api.ValidationFailure) RollupProblem {
	problem := RollupProblem{Object: schema.APIName, Field: field.APIName, RecordID: id, Message: failure.Error(), At: w.now()}
	w.Log.Warn("a roll-up's new value was refused; the record keeps its old one",
		"object", schema.APIName, "field", field.APIName, "record", id, "reason", problem.Message)
	if rows, err := liveByIDs(ctx, w.DB.Read, w.DB.Flavor, schema.APIName, []string{id}); err == nil && len(rows) == 1 {
		problem.Name = meta.DisplayString(w.Service().Cipher.OpenRecord(rows[0].Data, schema)[schema.NameField])
	}
	return problem
}

// finish moves a job on past last, or takes it off the queue when done,
// and keeps the problems found, newest first. The job is matched by object
// and field and only moved on if it wasn't queued again meanwhile.
func (w RollupWorker) finish(ctx context.Context, job PendingRecount, last string, count int, done bool, found ...RollupProblem) error {
	return updateSettings(ctx, w.DB, func(pending *[]PendingRecount, problems *[]RollupProblem) {
		for i, p := range *pending {
			if p.Object != job.Object || p.Field != job.Field {
				continue
			}
			if !p.Since.Equal(job.Since) || p.After != job.After {
				break // queued again: start over, as asked
			}
			if done {
				*pending = append((*pending)[:i], (*pending)[i+1:]...)
			} else {
				(*pending)[i].After, (*pending)[i].Done = last, p.Done+count
			}
			break
		}
		if len(found) == 0 {
			return
		}
		replaced := map[string]bool{}
		for _, p := range found {
			replaced[p.RecordID] = true
		}
		rest := withoutProblems(*problems, func(p RollupProblem) bool {
			return p.Object == job.Object && p.Field == job.Field && replaced[p.RecordID]
		})
		sort.SliceStable(found, func(i, j int) bool { return found[i].At.After(found[j].At) })
		*problems = append(found, rest...)
	})
}
