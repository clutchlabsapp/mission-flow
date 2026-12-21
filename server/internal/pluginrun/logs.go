package pluginrun

import (
	"context"
	"strings"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins/jsvm"
)

// callPrefix starts the hook of a line that records a call to an endpoint.
// They are kept and shown apart, so a busy endpoint cannot push the lines
// the code logged out of the plugin's log.
const callPrefix = "calls."

// keepLogs is how many lines each plugin's log keeps, and how many of its
// endpoints' calls; older ones go.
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
	of := ofKind(strings.HasPrefix(hook, callPrefix))
	_, err := r.DB.Write.ExecContext(ctx, `DELETE FROM plugin_logs WHERE plugin_id = $1 AND `+of+` AND id < (
		SELECT MIN(id) FROM (SELECT id FROM plugin_logs WHERE plugin_id = $1 AND `+of+` ORDER BY id DESC LIMIT $2) newest)`,
		pluginID, keepLogs)
	return err
}

// ofKind is the condition for lines that record endpoint calls, or for all
// the others.
func ofKind(calls bool) string {
	if calls {
		return "hook LIKE '" + callPrefix + "%'"
	}
	return "hook NOT LIKE '" + callPrefix + "%'"
}

// Logs are the latest lines a plugin's code logged, newest first.
func Logs(ctx context.Context, d *db.DB, pluginID string, limit int) ([]LogLine, error) {
	return readLogs(ctx, d, pluginID, false, limit)
}

// Calls are the latest calls to a plugin's endpoints, newest first. Each
// line's hook is the endpoint's id.
func Calls(ctx context.Context, d *db.DB, pluginID string, limit int) ([]LogLine, error) {
	lines, err := readLogs(ctx, d, pluginID, true, limit)
	for i := range lines {
		lines[i].Hook = strings.TrimPrefix(lines[i].Hook, callPrefix)
	}
	return lines, err
}

func readLogs(ctx context.Context, d *db.DB, pluginID string, calls bool, limit int) ([]LogLine, error) {
	rows, err := d.Read.QueryContext(ctx, `SELECT id, at, hook, level, message FROM plugin_logs
		WHERE plugin_id = $1 AND `+ofKind(calls)+` ORDER BY id DESC LIMIT $2`, pluginID, min(max(limit, 1), keepLogs))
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
