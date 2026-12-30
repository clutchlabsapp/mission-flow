package serve

import (
	"bytes"
	"context"
	"log/slog"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/cipher"
	"github.com/clutchlabsapp/mission-flow/server/internal/config"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/dbtest"
	"github.com/clutchlabsapp/mission-flow/server/internal/migrate"
	"github.com/clutchlabsapp/mission-flow/server/internal/seed"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// A first start the database interrupts says so, and the next start
// completes it. A start makes over a thousand database calls, so this tries
// a spread of them.
func TestAnInterruptedFirstStartIsFinishedByTheNext(t *testing.T) {
	ctx := context.Background()
	d := dbtest.Empty(t)
	if _, err := migrate.Run(ctx, d, migrate.All()); err != nil {
		t.Fatal(err)
	}
	log := &bytes.Buffer{}
	boot := func(d *db.DB) error {
		_, _, err := Boot(ctx, &Prepared{Config: config.Config{}, DB: d, Cipher: &cipher.Cipher{}},
			&seed.Admin{Email: "admin@example.org", Password: "correct-horse-9"}, slog.New(slog.NewTextHandler(log, &slog.HandlerOptions{Level: slog.LevelWarn})))
		return err
	}
	dbtest.Take(t, d).Sweep(t, dbtest.SweepOptions{
		Name:       "first start",
		Every:      61,
		MaySwallow: []string{"CREATE INDEX"},
		Finish: func(d *db.DB) string {
			if err := boot(d); err != nil {
				return err.Error()
			}
			schemas, err := store.Schemas(ctx, d)
			if err != nil || len(schemas) != len(seed.Objects()) {
				return "starter objects are missing"
			}
			if admin, err := store.UserByEmail(ctx, d, "admin@example.org"); err != nil || admin == nil || !admin.IsAdmin {
				return "there is no administrator"
			}
			return ""
		},
	}, func(d *db.DB) dbtest.Outcome {
		log.Reset()
		err := boot(d)
		// A built-in plugin that can't be installed doesn't stop the
		// server: the warning is how it says so, whatever the error's words.
		said := bytes.Contains(log.Bytes(), []byte("injected")) || bytes.Contains(log.Bytes(), []byte("a built-in plugin couldn't be installed"))
		return dbtest.Outcome{Failed: err != nil || said}
	})
}
