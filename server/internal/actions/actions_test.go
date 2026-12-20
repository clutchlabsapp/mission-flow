package actions

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/dbtest"
	"github.com/clutchlabsapp/mission-flow/server/internal/migrate"
)

func testDB(t *testing.T) *db.DB {
	t.Helper()
	d := dbtest.Empty(t)
	if _, err := migrate.Run(context.Background(), d, migrate.All()); err != nil {
		t.Fatal(err)
	}
	return d
}

type clock struct{ at time.Time }

func (c *clock) now() time.Time { return c.at }

func payment() *Action {
	return &Action{PluginID: "shop", ConnectionID: "pay", AccountID: "acct-1", Kind: "payment", Code: "abc",
		Expected: map[string]any{"amount": "25.00", "currency": "USD"}, EntryID: db.NewID()}
}

func TestAnActionMovesOnlyForward(t *testing.T) {
	ctx := context.Background()
	c := &clock{at: time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)}
	var heard []Status
	s := Store{DB: testDB(t), Now: c.now, OnChange: func(_ context.Context, a Action) { heard = append(heard, a.Status) }}

	a := payment()
	if err := s.Create(ctx, a); err != nil {
		t.Fatal(err)
	}
	if err := s.Move(ctx, a, Change{To: Pending, ExternalID: "ORDER-1", RedirectURL: "https://pay.example/1"}); err != nil {
		t.Fatal(err)
	}
	// Checked and still waiting: no new step, no news.
	c.at = c.at.Add(time.Minute)
	if err := s.Move(ctx, a, Change{To: Pending, By: "check"}); err != nil {
		t.Fatal(err)
	}
	if err := s.Move(ctx, a, Change{To: Completed, Actual: map[string]any{"amount": "25.00"}, By: "webhook"}); err != nil {
		t.Fatal(err)
	}
	if err := s.Move(ctx, a, Change{To: Pending}); !errors.Is(err, ErrBadMove) {
		t.Fatalf("completed back to pending: %v", err)
	}

	got, err := s.Get(ctx, a.ID)
	if err != nil || got == nil {
		t.Fatal(got, err)
	}
	if got.Status != Completed || got.ExternalID != "ORDER-1" || got.RedirectURL != "https://pay.example/1" ||
		got.Actual["amount"] != "25.00" || got.Expected["currency"] != "USD" || got.EntryID != a.EntryID {
		t.Fatalf("saved %+v", got)
	}
	if len(got.Steps) != 3 || got.Steps[2].By != "webhook" {
		t.Fatalf("steps %+v", got.Steps)
	}
	if len(heard) != 2 || heard[1] != Completed {
		t.Fatalf("heard %v", heard)
	}

	found, err := s.ByExternal(ctx, "shop", "pay", "ORDER-1")
	if err != nil || len(found) != 1 {
		t.Fatal(found, err)
	}
	if found, _ := s.ForEntry(ctx, a.EntryID); len(found) != 1 {
		t.Fatal(found)
	}
}

func TestTwoChangesAtOnceCantBothWin(t *testing.T) {
	ctx := context.Background()
	s := Store{DB: testDB(t)}
	a := payment()
	if err := s.Create(ctx, a); err != nil {
		t.Fatal(err)
	}
	stale := *a
	if err := s.Move(ctx, a, Change{To: Pending, ExternalID: "ORDER-1"}); err != nil {
		t.Fatal(err)
	}
	if err := s.Move(ctx, &stale, Change{To: Failed}); !errors.Is(err, ErrMoved) {
		t.Fatalf("stale move: %v", err)
	}
	got, _ := s.Get(ctx, a.ID)
	if got.Status != Pending {
		t.Fatal(got.Status)
	}
}

func TestDueAsksLessOftenAsActionsAge(t *testing.T) {
	ctx := context.Background()
	start := time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)
	c := &clock{at: start}
	s := Store{DB: testDB(t), Now: c.now}
	young, old, done := payment(), payment(), payment()
	for _, a := range []*Action{young, old, done} {
		if err := s.Create(ctx, a); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Move(ctx, done, Change{To: Failed}); err != nil {
		t.Fatal(err)
	}

	c.at = start.Add(time.Minute)
	if due, _ := s.Due(ctx, 10); len(due) != 0 {
		t.Fatalf("a minute in: %d due", len(due))
	}
	c.at = start.Add(3 * time.Minute)
	if due, _ := s.Due(ctx, 10); len(due) != 2 {
		t.Fatalf("three minutes in: %d due", len(due))
	}

	// Two hours on, one was just checked: it waits fifteen minutes.
	c.at = start.Add(2 * time.Hour)
	if err := s.Move(ctx, old, Change{To: Created, By: "check"}); err != nil {
		t.Fatal(err)
	}
	c.at = start.Add(2*time.Hour + 5*time.Minute)
	due, _ := s.Due(ctx, 10)
	if len(due) != 1 || due[0].ID != young.ID {
		t.Fatalf("two hours in: %+v", due)
	}
}
