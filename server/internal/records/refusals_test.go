package records

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
)

func TestMoreRequestsOnRecordsAreRefused(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	s := f.as(meID, nil)
	if _, err := s.SearchAll(ctx, strings.Repeat("x", searchAllTermLength+1)); api.StatusOf(err) != 400 {
		t.Errorf("a long search: %v", err)
	}
	exec(t, f.d, `UPDATE users SET is_active = $1 WHERE id = $2`, false, otherID)
	if err := s.requireUser(ctx, f.d.Read, otherID); err == nil {
		t.Error("an inactive person became an owner")
	}
}

func TestASlowWriteIsLogged(t *testing.T) {
	f := newFixture(t)
	var log bytes.Buffer
	s := f.as(meID, nil)
	s.Lag, s.Log = time.Nanosecond, slog.New(slog.NewTextHandler(&log, nil))
	if err := s.Write(context.Background(), "save", func(*db.Tx) error { return nil }); err != nil || !strings.Contains(log.String(), "A save took") {
		t.Errorf("%v, log %s", err, log.String())
	}
}

func TestOnlySoManyRollupProblemsAreKept(t *testing.T) {
	f := newFixture(t)
	kept := 0
	for range 2 {
		if err := updateSettings(context.Background(), f.d, func(_ *[]PendingRecount, all *[]RollupProblem) {
			kept = len(*all)
			*all = make([]RollupProblem, MaxRollupProblems+5)
		}); err != nil {
			t.Fatal(err)
		}
	}
	if kept != MaxRollupProblems {
		t.Errorf("kept %d", kept)
	}
}

func TestAMomentIsNotComparedWithWords(t *testing.T) {
	at := meta.FieldDef{APIName: "at", Label: "At", Type: meta.TypeDatetime}
	_, err := MatchFilter(meta.ViewFilter{Field: "at", Op: meta.OpEq, Value: "soon"}, "2026-01-01T00:00:00Z", at)
	if api.StatusOf(err) != 400 {
		t.Errorf("at soon: %v", err)
	}
}

func TestAFileThatVanishesAsItIsAttachedIsAnError(t *testing.T) {
	f := newFixture(t)
	if f.d.Flavor == db.Postgres {
		t.Skip("the trigger is SQLite's")
	}
	exec(t, f.d, `CREATE TRIGGER vanish AFTER INSERT ON file_links BEGIN DELETE FROM file_links WHERE id = NEW.id; END`)
	_, err := f.as(meID, nil).Attach(context.Background(), f.schemas["account"], f.mine, pdf("x"))
	if err == nil || !strings.Contains(err.Error(), "could not be read back") {
		t.Errorf("attached a file that is gone: %v", err)
	}
	if n := countRows(t, f, `SELECT COUNT(*) FROM files`); n != 0 {
		t.Errorf("%d files kept", n)
	}
}
