package store

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/testdb"
)

func TestTimeZoneIsSavedAndUsed(t *testing.T) {
	ctx := context.Background()
	d := testdb.Migrated(t)
	t.Cleanup(func() { meta.SetZone(time.UTC) })

	if name, err := TimeZone(ctx, d); err != nil || name != "UTC" {
		t.Fatalf("before any is saved: %q, %v", name, err)
	}
	for _, bad := range []string{"", "Local", "Mars/Olympus"} {
		if err := SaveTimeZone(ctx, d, bad); !errors.Is(err, ErrUnknownTimeZone) {
			t.Errorf("%q: %v", bad, err)
		}
	}
	if err := SaveTimeZone(ctx, d, "America/Chicago"); err != nil {
		t.Fatal(err)
	}
	if meta.Zone().String() != "America/Chicago" {
		t.Fatalf("zone in use: %s", meta.Zone())
	}
	meta.SetZone(time.UTC)
	if err := LoadTimeZone(ctx, d); err != nil || meta.Zone().String() != "America/Chicago" {
		t.Fatalf("loaded: %s, %v", meta.Zone(), err)
	}
}
