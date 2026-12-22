package builtin

import (
	"context"
	"io"
	"io/fs"
	"log/slog"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/cipher"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/dbtest"
	"github.com/clutchlabsapp/mission-flow/server/internal/migrate"
	"github.com/clutchlabsapp/mission-flow/server/internal/objects"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins"
)

// An install or update the database interrupts is said, and done by the
// next start.
func TestBuiltinPluginsAreFinishedByTheNextStart(t *testing.T) {
	ctx := context.Background()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	d := dbtest.Empty(t)
	if _, err := migrate.Run(ctx, d, migrate.All()); err != nil {
		t.Fatal(err)
	}
	on := func(d *db.DB) plugins.Installer {
		return plugins.Installer{DB: d, Objects: objects.Admin{DB: d, Cipher: &cipher.Cipher{}, Log: log}}
	}
	sweep := func(name string) {
		dbtest.Take(t, d).Sweep(t, dbtest.SweepOptions{Name: name, Finish: func(d *db.DB) string {
			if err := Install(ctx, on(d), log); err != nil {
				return err.Error()
			}
			for _, name := range Names {
				release, _ := Release(name)
				if p, err := on(d).Find(ctx, name); err != nil || p == nil || p.Commit != release.Commit {
					return name + " is not up to date"
				}
			}
			return ""
		}}, func(d *db.DB) dbtest.Outcome { return dbtest.Outcome{Failed: Install(ctx, on(d), log) != nil} })
	}
	sweep("installing")
	if err := Install(ctx, on(d), log); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Write.Exec(`UPDATE plugins SET commit_hash = 'old'`); err != nil {
		t.Fatal(err)
	}
	sweep("updating")
}

type withoutPayPal struct{ fs.FS }

func (f withoutPayPal) Open(name string) (fs.File, error) {
	if strings.HasPrefix(name, "paypal") {
		return nil, fs.ErrNotExist
	}
	return f.FS.Open(name)
}

// One plugin that can't be read is reported and doesn't stop the others.
func TestABrokenBuiltinPluginDoesNotStopTheRest(t *testing.T) {
	ctx := context.Background()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	files = withoutPayPal{embedded}
	t.Cleanup(func() { files = embedded })
	if _, err := Release("paypal"); err == nil {
		t.Error("a missing plugin was read")
	}
	if _, err := Release("../paypal"); err == nil {
		t.Error("a folder outside was read")
	}
	d := dbtest.Empty(t)
	if _, err := migrate.Run(ctx, d, migrate.All()); err != nil {
		t.Fatal(err)
	}
	i := plugins.Installer{DB: d, Objects: objects.Admin{DB: d, Cipher: &cipher.Cipher{}, Log: log}}
	if err := Install(ctx, i, log); err == nil {
		t.Error("the broken plugin was not reported")
	}
	if p, err := i.Find(ctx, "square"); err != nil || p == nil {
		t.Errorf("Square was not installed: %v", err)
	}
}
