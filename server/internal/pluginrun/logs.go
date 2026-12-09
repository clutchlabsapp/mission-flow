package pluginrun

import (
	"context"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins/jsvm"
)

// keepLogs is how many lines each plugin's log keeps; older ones go.
const keepLogs = 500

// LogLine is one line a plugin logged, or a failure.
type LogLine struct {
	ID      int64     `json:"id"`
	At      time.Time `json:"at"`
	Hook    string    `json:"hook"`
	Level   string    `json:"level"`
	Message string    `json:"message"`
}

type logBatch struct {
	pluginID, hook string
	logs           []jsvm.Log
}

// queueLogs hands lines to the log writer. If it is far behind, they are
// dropped rather than holding up the plugin.
func (r *Runner) queueLogs(b logBatch) {
	if len(b.logs) == 0 {
		return
	}
	r.logOnce.Do(func() {
		r.logQueue = make(chan logBatch, 1000)
		go func() {
			for b := range r.logQueue {
				if err := r.writeLogs(context.Background(), b.pluginID, b.hook, b.logs); err != nil {
					r.warn("plugin logs not kept", b.pluginID, err)
				}
				r.pending.Done()
			}
		}()
	})
	r.pending.Add(1)
	select {
	case r.logQueue <- b:
	default:
		r.pending.Done()
		r.warn("plugin logs dropped", b.pluginID, nil)
	}
}

// FlushLogs waits until every queued line is written.
func (r *Runner) FlushLogs() { r.pending.Wait() }

func (r *Runner) writeLogs(ctx context.Context, pluginID, hook string, logs []jsvm.Log) error {
	if len(logs) == 0 {
		return nil
	}
	now := r.DB.Time(time.Now())
	for _, line := range logs {
		if _, err := r.DB.Write.ExecContext(ctx, `INSERT INTO plugin_logs (plugin_id, at, hook, level, message)
			VALUES ($1, $2, $3, $4, $5)`, pluginID, now, hook, line.Level, line.Message); err != nil {
			return err
		}
	}
	_, err := r.DB.Write.ExecContext(ctx, `DELETE FROM plugin_logs WHERE plugin_id = $1 AND id < (
		SELECT MIN(id) FROM (SELECT id FROM plugin_logs WHERE plugin_id = $1 ORDER BY id DESC LIMIT $2) newest)`,
		pluginID, keepLogs)
	return err
}

// Logs are a plugin's latest lines, newest first.
func Logs(ctx context.Context, d *db.DB, pluginID string, limit int) ([]LogLine, error) {
	rows, err := d.Read.QueryContext(ctx, `SELECT id, at, hook, level, message FROM plugin_logs
		WHERE plugin_id = $1 ORDER BY id DESC LIMIT $2`, pluginID, min(max(limit, 1), keepLogs))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	lines := []LogLine{}
	for rows.Next() {
		var line LogLine
		var at db.NullTime
		if err := rows.Scan(&line.ID, &at, &line.Hook, &line.Level, &line.Message); err != nil {
			return nil, err
		}
		line.At = at.Time
		lines = append(lines, line)
	}
	return lines, rows.Err()
}
