package jobs

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/dbtest"
	"github.com/clutchlabsapp/mission-flow/server/internal/migrate"
)

func TestSchedulesFindTheirNextRun(t *testing.T) {
	chicago, _ := time.LoadLocation("America/Chicago")
	// 11 pm in Chicago on Friday 18 December 2026 is 5 am UTC on Saturday.
	after := time.Date(2026, 12, 19, 5, 0, 0, 0, time.UTC)
	cases := []struct {
		schedule Schedule
		want     time.Time
	}{
		{Every(time.Hour), after.Add(time.Hour)},
		{DailyAt("23:30"), time.Date(2026, 12, 19, 5, 30, 0, 0, time.UTC)},
		{DailyAt("00:05"), time.Date(2026, 12, 19, 6, 5, 0, 0, time.UTC)},
		{DailyAt("23:00"), time.Date(2026, 12, 20, 5, 0, 0, 0, time.UTC)},
		{Schedule{Kind: Weekly, At: "09:00", Weekday: 1}, time.Date(2026, 12, 21, 15, 0, 0, 0, time.UTC)},
		{Schedule{Kind: Weekly, At: "23:30", Weekday: 5}, time.Date(2026, 12, 19, 5, 30, 0, 0, time.UTC)},
	}
	for _, c := range cases {
		if got := c.schedule.Next(after, chicago); !got.Equal(c.want) {
			t.Errorf("%+v: got %s, want %s", c.schedule, got, c.want)
		}
	}
	for _, bad := range []Schedule{{Kind: Interval, Seconds: 1}, {Kind: Daily, At: "9am"}, {Kind: Daily, At: "25:00"},
		{Kind: Weekly, At: "09:00", Weekday: 7}, {Kind: "monthly"}} {
		if !errors.Is(bad.Check(), ErrBadSchedule) {
			t.Errorf("%+v was allowed", bad)
		}
	}
}

func testDB(t *testing.T) *db.DB {
	t.Helper()
	d := dbtest.Empty(t)
	if _, err := migrate.Run(context.Background(), d, migrate.All()); err != nil {
		t.Fatal(err)
	}
	return d
}

type fakeClock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *fakeClock) Now() time.Time      { c.mu.Lock(); defer c.mu.Unlock(); return c.now }
func (c *fakeClock) Add(d time.Duration) { c.mu.Lock(); c.now = c.now.Add(d); c.mu.Unlock() }

// tick runs one pass and waits for the jobs it started.
func tick(s *Scheduler) {
	s.Tick(context.Background())
	s.running.Wait()
}

func TestJobsRunOnScheduleAndRememberWhatAdminsSet(t *testing.T) {
	ctx := context.Background()
	d := testDB(t)
	clk := &fakeClock{now: time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)}
	var sent, swept atomic.Int32
	fail := atomic.Bool{}
	source := func(context.Context) ([]Job, error) {
		return []Job{
			{ID: "email.send", Name: "Send email", Source: System, Default: Every(30 * time.Second), RunAtStart: true,
				Run: func(context.Context) error {
					sent.Add(1)
					if fail.Load() {
						return errors.New("no account")
					}
					return nil
				}},
			{ID: "upkeep", Name: "Clean up", Source: System, Default: Every(time.Hour),
				Run: func(context.Context) error { swept.Add(1); return nil }},
		}, nil
	}
	newScheduler := func() *Scheduler {
		return &Scheduler{DB: d, Now: clk.Now, Sources: []Source{source}}
	}
	s := newScheduler()

	tick(s)
	if sent.Load() != 1 || swept.Load() != 0 {
		t.Fatalf("at start: sent %d, swept %d", sent.Load(), swept.Load())
	}
	clk.Add(30 * time.Second)
	fail.Store(true)
	tick(s)
	if got, _ := s.Get(ctx, "email.send"); sent.Load() != 2 || got.LastStatus != "failed" || got.LastError != "no account" {
		t.Fatalf("second run: sent %d, %+v", sent.Load(), got)
	}

	paused := true
	if _, err := s.Update(ctx, "email.send", Change{Paused: &paused}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Update(ctx, "upkeep", Change{Schedule: &Schedule{Kind: Interval, Seconds: 60}}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Update(ctx, "upkeep", Change{Schedule: &Schedule{Kind: Interval, Seconds: 1}}); !errors.Is(err, ErrBadSchedule) {
		t.Fatalf("a one-second schedule: %v", err)
	}
	clk.Add(time.Minute)
	tick(s)
	if sent.Load() != 2 || swept.Load() != 1 {
		t.Fatalf("paused and rescheduled: sent %d, swept %d", sent.Load(), swept.Load())
	}
	if _, err := s.RunNow(ctx, "email.send"); err != nil {
		t.Fatal(err)
	}
	tick(s)
	if sent.Load() != 3 {
		t.Fatalf("run now while paused: sent %d", sent.Load())
	}
	clk.Add(time.Minute)
	tick(s)
	if sent.Load() != 3 {
		t.Fatalf("still paused after running once: sent %d", sent.Load())
	}

	// A restart remembers the pause and the schedule, and runs a job whose
	// time passed while the server was off.
	clk.Add(2 * time.Hour)
	s = newScheduler()
	list, err := s.List(ctx)
	if err != nil || len(list) != 2 {
		t.Fatalf("list: %+v, %v", list, err)
	}
	if !list[1].Paused || list[1].NextRun != nil || list[0].Schedule.Seconds != 60 || !list[0].Custom {
		t.Fatalf("after a restart: %+v", list)
	}
	tick(s)
	if sent.Load() != 3 || swept.Load() != 3 {
		t.Fatalf("after a restart: sent %d, swept %d", sent.Load(), swept.Load())
	}
	if got, _ := s.Update(ctx, "upkeep", Change{Reset: true}); got.Custom || got.Schedule.Seconds != 3600 {
		t.Fatalf("reset: %+v", got)
	}
	if _, err := s.RunNow(ctx, "nothing"); !errors.Is(err, ErrUnknownJob) {
		t.Fatalf("unknown job: %v", err)
	}
}

func TestACrashingJobIsRecordedAsFailed(t *testing.T) {
	ctx := context.Background()
	s := &Scheduler{DB: testDB(t), Sources: []Source{func(context.Context) ([]Job, error) {
		return []Job{{ID: "bad", Name: "Bad", Default: Every(time.Minute), RunAtStart: true,
			Run: func(context.Context) error { panic("oops") }}}, nil
	}}}
	tick(s)
	if got, _ := s.Get(ctx, "bad"); got.LastStatus != "failed" || got.LastError != "the job crashed: oops" {
		t.Fatalf("%+v", got)
	}
}

// A job still runs when its place can't be saved; the log says so.
func TestAJobWhosePlaceCannotBeSavedIsLogged(t *testing.T) {
	ctx := context.Background()
	d := testDB(t)
	var log bytes.Buffer
	s := &Scheduler{DB: d, Log: slog.New(slog.NewTextHandler(&log, nil)), Sources: []Source{func(context.Context) ([]Job, error) {
		return []Job{{ID: "a", Name: "A", Default: Every(time.Minute), RunAtStart: true, Run: func(context.Context) error { return d.Close() }}}, nil
	}}}
	tick(s)
	if !strings.Contains(log.String(), "a job's run could not be saved") {
		t.Errorf("log: %s", log.String())
	}
	if _, err := (&Scheduler{DB: d}).Get(ctx, "a"); err == nil {
		t.Error("found a job with the database gone")
	}
}
