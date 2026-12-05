package events

import (
	"context"
	"time"

	"github.com/clutchlabsapp/mission-flow/server-go/internal/db"
)

// Prune deletes events older than the retention window. The feed is a
// delivery queue, not the audit trail: a consumer down for longer needs a
// full resync, not a catch-up.
func Prune(ctx context.Context, d *db.DB, days int) (int64, error) {
	cutoff := time.Now().Add(-time.Duration(days) * 24 * time.Hour)
	result, err := d.Write.ExecContext(ctx, `DELETE FROM events WHERE occurred_at < $1`, d.Time(cutoff))
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}
