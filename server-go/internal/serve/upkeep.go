package serve

import (
	"context"
	"log/slog"
	"time"

	"github.com/clutchlabsapp/mission-flow/server-go/internal/db"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/events"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/store"
)

// upkeep prunes old events and expired sessions every hour until ctx ends.
// The first pass waits a while, so a server started only to be stopped
// again does no work.
func upkeep(ctx context.Context, d *db.DB, retentionDays int, log *slog.Logger, first, every time.Duration) {
	timer := time.NewTimer(first)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		}
		if n, err := events.Prune(ctx, d, retentionDays); err != nil {
			log.Warn("event pruning failed", "error", err)
		} else if n > 0 {
			log.Info("pruned events", "count", n, "olderThanDays", retentionDays)
		}
		if err := store.DeleteExpiredSessions(ctx, d); err != nil {
			log.Warn("session cleanup failed", "error", err)
		}
		timer.Reset(every)
	}
}
