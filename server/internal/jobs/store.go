package jobs

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/must"
)

// read is every saved job's state.
func (s *Scheduler) read(ctx context.Context) (map[string]*state, error) {
	rows, err := s.DB.Read.QueryContext(ctx, `SELECT job_id, paused, schedule, last_started, last_finished,
		last_status, last_error, last_duration_ms, next_run, updated_at FROM scheduled_jobs`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	states := map[string]*state{}
	for rows.Next() {
		var id string
		var schedule []byte
		var started, finished, next, updated db.NullTime
		var status, message sql.NullString
		var duration sql.NullInt64
		st := &state{stored: true}
		if err := rows.Scan(&id, &st.paused, &schedule, &started, &finished, &status, &message, &duration, &next, &updated); err != nil {
			return nil, err
		}
		if len(schedule) > 0 && string(schedule) != "null" {
			var custom Schedule
			if json.Unmarshal(schedule, &custom) == nil && custom.Check() == nil {
				st.custom = &custom
			}
		}
		st.lastStarted, st.lastFinished, st.next, st.saved = started.Time, finished.Time, next.Time, updated.Time
		st.lastStatus, st.lastError = status.String, message.String
		st.lastDuration = time.Duration(duration.Int64) * time.Millisecond
		states[id] = st
	}
	return states, rows.Err()
}

// saveRun writes how a run went, leaving what an admin set alone.
func (s *Scheduler) saveRun(ctx context.Context, id string, st state) error {
	_, err := s.DB.Write.ExecContext(ctx, `INSERT INTO scheduled_jobs
		(job_id, paused, last_started, last_finished, last_status, last_error, last_duration_ms, next_run, updated_at)
		VALUES ($1, FALSE, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (job_id) DO UPDATE SET last_started = excluded.last_started, last_finished = excluded.last_finished,
		last_status = excluded.last_status, last_error = excluded.last_error, last_duration_ms = excluded.last_duration_ms,
		next_run = excluded.next_run, updated_at = excluded.updated_at`,
		id, s.DB.Time(st.lastStarted), s.DB.Time(st.lastFinished), st.lastStatus, st.lastError,
		st.lastDuration.Milliseconds(), s.DB.Time(st.next), s.DB.Time(st.lastFinished))
	return err
}

// saveSettings writes what an admin set: paused and the job's own schedule.
func (s *Scheduler) saveSettings(ctx context.Context, id string, st state, at time.Time) error {
	var schedule any
	if st.custom != nil {
		raw := must.Get(json.Marshal(st.custom))
		schedule = string(raw)
	}
	_, err := s.DB.Write.ExecContext(ctx, `INSERT INTO scheduled_jobs (job_id, paused, schedule, next_run, updated_at)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (job_id) DO UPDATE SET paused = excluded.paused, schedule = excluded.schedule,
		next_run = excluded.next_run, updated_at = excluded.updated_at`,
		id, st.paused, schedule, s.DB.Time(st.next), s.DB.Time(at))
	return err
}
