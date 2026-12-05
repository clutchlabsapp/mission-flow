package serve

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/clutchlabsapp/mission-flow/server-go/internal/db"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/dbtest"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/migrate"
)

func TestUpkeepPrunesOldEventsUntilStopped(t *testing.T) {
	d := dbtest.Empty(t)
	ctx, cancel := context.WithCancel(context.Background())
	if _, err := migrate.Run(ctx, d, migrate.All()); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Write.ExecContext(ctx, `INSERT INTO events (occurred_at, object_api_name, type, record_id, actor_kind, data)
		VALUES ($1, 'x', 'created', $2, 'system', '{}')`, d.Time(time.Now().AddDate(0, 0, -30)), db.NewID()); err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() {
		upkeep(ctx, d, 7, slog.New(slog.NewTextHandler(io.Discard, nil)), time.Millisecond, time.Hour)
		close(done)
	}()
	deadline := time.Now().Add(5 * time.Second)
	for {
		var n int
		d.Read.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM events`).Scan(&n)
		if n == 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the old event was not pruned")
		}
		time.Sleep(10 * time.Millisecond)
	}
	cancel()
	<-done
}
