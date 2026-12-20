package builtin

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/cipher"
	"github.com/clutchlabsapp/mission-flow/server/internal/dbtest"
	"github.com/clutchlabsapp/mission-flow/server/internal/migrate"
	"github.com/clutchlabsapp/mission-flow/server/internal/objects"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins"
)

func TestBuiltinPluginsArriveOffAndStayUpToDate(t *testing.T) {
	ctx := context.Background()
	d := dbtest.Empty(t)
	if _, err := migrate.Run(ctx, d, migrate.All()); err != nil {
		t.Fatal(err)
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	i := plugins.Installer{DB: d, Objects: objects.Admin{DB: d, Cipher: &cipher.Cipher{}, Log: log}}
	if err := Install(ctx, i, log); err != nil {
		t.Fatal(err)
	}
	for _, name := range Names {
		p, err := i.Find(ctx, name)
		if err != nil || p == nil || !p.IsActive || p.Enabled || !p.BuiltIn || p.Manifest.Payments == nil {
			t.Fatalf("%s installed as %+v (%v)", name, p, err)
		}
		if code, err := i.LoadCode(ctx, name); err != nil || code == nil || code.Logic == "" {
			t.Fatalf("%s code: %v", name, err)
		}
	}

	// Turned on, a later start leaves it on and unchanged.
	if _, err := i.SetEnabled(ctx, "paypal", true); err != nil {
		t.Fatal(err)
	}
	if err := Install(ctx, i, log); err != nil {
		t.Fatal(err)
	}
	if p, _ := i.Find(ctx, "paypal"); !p.Enabled {
		t.Error("a later start turned PayPal off")
	}

	// A copy that differs from the one installed replaces it, still on.
	if _, err := d.Write.Exec(`UPDATE plugins SET commit_hash = 'old', version = '0.9.0' WHERE plugin_id = 'paypal'`); err != nil {
		t.Fatal(err)
	}
	if err := Install(ctx, i, log); err != nil {
		t.Fatal(err)
	}
	release, _ := Release("paypal")
	if p, _ := i.Find(ctx, "paypal"); p.Commit != release.Commit || p.Version != release.Manifest.Version || !p.Enabled {
		t.Errorf("after an update: %s %s on=%v", p.Commit, p.Version, p.Enabled)
	}

	// Built-in plugins are turned off, not removed.
	if _, _, err := i.Remove(ctx, "square", false); !hasStatus(err, http.StatusConflict) {
		t.Errorf("removing a built-in plugin: %v", err)
	}
}

func hasStatus(err error, status int) bool {
	abort, ok := err.(api.Abort)
	return ok && abort.Status == status
}
