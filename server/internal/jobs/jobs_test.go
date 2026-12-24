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

func TestRepeatsCountFromTheirStart(t *testing.T) {
	chicago, _ := time.LoadLocation("America/Chicago")
	at := func(text string) time.Time {
		when, err := time.ParseInLocation("2006-01-02 15:04:05", text, chicago)
		if err != nil {
			t.Fatal(err)
		}
		return when
	}
	cases := []struct {
		count       int
		unit        string
		start       string
		after, want string
	}{
		// Not started yet, and just started.
		{3, Days, "2026-12-25T09:00", "2026-12-20 10:00:00", "2026-12-25 09:00:00"},
		{3, Days, "2026-12-25T09:00", "2026-12-25 09:00:00", "2026-12-28 09:00:00"},
		// A long run, or a day off, doesn't move the ones after it.
		{15, Minutes, "2026-12-01T09:05", "2026-12-20 10:07:30", "2026-12-20 10:20:00"},
		{6, Hours, "2026-12-01T09:00", "2026-12-20 21:00:01", "2026-12-21 03:00:00"},
		{7, Days, "2026-12-02T02:45", "2026-12-20 00:00:00", "2026-12-23 02:45:00"},
		{2, Days, "2020-01-01T23:59", "2026-12-20 00:00:00", "2026-12-21 23:59:00"},
		// Clocks go forward on 14 March 2027, and back on 7 November.
		{1, Days, "2027-01-01T09:00", "2027-03-13 09:00:00", "2027-03-14 09:00:00"},
		{1, Days, "2027-01-01T09:00", "2027-03-14 09:00:00", "2027-03-15 09:00:00"},
		{1, Days, "2027-06-01T09:00", "2027-11-07 09:00:00", "2027-11-08 09:00:00"},
		{12, Hours, "2027-03-13T09:00", "2027-03-13 21:00:00", "2027-03-14 10:00:00"},
	}
	for _, c := range cases {
		s := Schedule{Kind: Repeat, Count: c.count, Unit: c.unit, Start: c.start}
		if err := s.Check(); err != nil {
			t.Errorf("%+v: %v", s, err)
		}
		if got := s.Next(at(c.after), chicago); !got.Equal(at(c.want)) {
			t.Errorf("%+v after %s: %s, want %s", s, c.after, got.In(chicago), c.want)
		}
	}
	for _, bad := range []Schedule{{Kind: Repeat, Unit: Days, Start: "2026-12-25T09:00"},
		{Kind: Repeat, Count: 10_001, Unit: Days, Start: "2026-12-25T09:00"},
		{Kind: Repeat, Count: 1, Unit: "seconds", Start: "2026-12-25T09:00"},
		{Kind: Repeat, Count: 1, Unit: Days, Start: "09:00"}, {Kind: Repeat, Count: 1, Unit: Days, Start: "0001-01-01T09:00"}} {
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

	// A repeat waits for its start, is remembered, and keeps to its times.
	if got, err := s.Update(ctx, "upkeep", Change{Schedule: &Schedule{Kind: Repeat, Count: 2, Unit: Hours, Start: "2026-12-20T13:00"}}); err != nil ||
		!got.NextRun.Equal(time.Date(2026, 12, 20, 13, 0, 0, 0, time.UTC)) {
		t.Fatalf("a repeat: %+v %v", got, err)
	}
	if got, err := newScheduler().Get(ctx, "upkeep"); err != nil || got.Schedule.Start != "2026-12-20T13:00" || got.Schedule.Unit != Hours {
		t.Fatalf("a repeat read back: %+v %v", got, err)
	}
	if _, err := s.Update(ctx, "upkeep", Change{Schedule: &Schedule{Kind: Interval, Seconds: 60}}); err != nil {
		t.Fatal(err)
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
