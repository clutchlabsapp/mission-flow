package serve

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/app"
	"github.com/clutchlabsapp/mission-flow/server/internal/cipher"
	"github.com/clutchlabsapp/mission-flow/server/internal/config"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/dbtest"
	"github.com/clutchlabsapp/mission-flow/server/internal/migrate"
)

func TestUpkeepPrunesOldEvents(t *testing.T) {
	d := dbtest.Empty(t)
	ctx := context.Background()
	if _, err := migrate.Run(ctx, d, migrate.All()); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Write.ExecContext(ctx, `INSERT INTO events (occurred_at, object_api_name, type, record_id, actor_kind, data)
		VALUES ($1, 'x', 'created', $2, 'system', '{}')`, d.Time(time.Now().AddDate(0, 0, -30)), db.NewID()); err != nil {
		t.Fatal(err)
	}
	if err := upkeep(ctx, d, 7, slog.New(slog.NewTextHandler(io.Discard, nil))); err != nil {
		t.Fatal(err)
	}
	var n int
	d.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM events`).Scan(&n)
	if n != 0 {
		t.Fatal("the old event was not pruned")
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	s := scheduler(&Prepared{DB: d, Config: config.Config{EventRetentionDays: 7}}, app.New(config.Config{}, d, &cipher.Cipher{}, log))
	list, err := s.Sources[0](ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, job := range list {
		if job.ID == upkeepJob {
			if err := job.Run(ctx); err != nil {
				t.Error(err)
			}
		}
	}
}
