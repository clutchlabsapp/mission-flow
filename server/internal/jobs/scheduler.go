package jobs

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sort"
	"sync"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/db"
)

// System is the Source of jobs built into MissionFlow.
const System = "MissionFlow"

// A Job is one piece of background work that runs on a schedule.
type Job struct {
	// ID is stable across restarts, such as "email.send" or
	// "plugin.<plugin id>.<schedule name>".
	ID          string
	Name        string
	Description string
	// Source is System or the name of the plugin the job comes from.
	Source  string
	Default Schedule
	// RunAtStart runs the job as soon as the server starts, rather than
	// waiting for its first scheduled time. A run that was due while the
	// server was off runs at start either way.
	RunAtStart bool
	Run        func(ctx context.Context) error
}

// A Source lists jobs. It is asked again from time to time, so jobs from a
// plugin come and go as the plugin is installed and removed.
type Source func(ctx context.Context) ([]Job, error)

// Errors for admin actions.
var (
	ErrUnknownJob = errors.New("no such job")
	ErrRunning    = errors.New("the job is running now")
)

// Scheduler runs jobs on their schedules. Only one copy of the server runs
// it, so jobs need no lock beyond this process.
type Scheduler struct {
	DB      *db.DB
	Log     *slog.Logger
	Now     func() time.Time
	Zone    func() *time.Location
	Sources []Source

	mu      sync.Mutex
	jobs    map[string]Job
	states  map[string]*state
	loaded  bool
	refresh time.Time
	wake    chan struct{}
	running sync.WaitGroup
}

// state is what the scheduler knows about a job. It is kept here and
// written to scheduled_jobs, so a restart remembers it.
type state struct {
	paused       bool
	custom       *Schedule
	lastStarted  time.Time
	lastFinished time.Time
	lastStatus   string
	lastError    string
	lastDuration time.Duration
	next         time.Time

	running bool
	once    bool // run once even though paused
	again   bool // asked for while running: run again straight after
	saved   time.Time
	stored  bool
}

// How often sources are asked for their jobs, how long the loop sleeps at
// most, and how often a quick job's runs are written down when nothing
// about them changed.
const (
	refreshEvery = 30 * time.Second
	longestSleep = 30 * time.Second
	saveEvery    = time.Minute
)

func (s *Scheduler) now() time.Time {
	if s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

func (s *Scheduler) zone() *time.Location {
	if s.Zone != nil {
		if loc := s.Zone(); loc != nil {
			return loc
		}
	}
	return time.UTC
}

func (s *Scheduler) init() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Log == nil {
		s.Log = slog.Default()
	}
	if s.wake == nil {
		s.wake = make(chan struct{}, 1)
		s.jobs = map[string]Job{}
		s.states = map[string]*state{}
	}
}

func (s *Scheduler) poke() {
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

// Run runs due jobs until ctx ends, then waits for running ones to stop.
func (s *Scheduler) Run(ctx context.Context) {
	s.init()
	timer := time.NewTimer(0)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			s.running.Wait()
			return
		case <-timer.C:
		case <-s.wake:
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
		}
		timer.Reset(s.Tick(ctx))
	}
}

// Tick starts every job that is due and says how long until the next one.
func (s *Scheduler) Tick(ctx context.Context) time.Duration {
	s.init()
	if err := s.load(ctx, false); err != nil {
		s.Log.Warn("scheduled jobs could not be read", "error", err)
		return longestSleep
	}
	now := s.now()
	s.mu.Lock()
	defer s.mu.Unlock()
	wait := longestSleep
	for id, job := range s.jobs {
		st := s.states[id]
		if st.running {
			continue
		}
		if st.paused && !st.once {
			continue
		}
		if until := st.next.Sub(now); until > 0 {
			wait = min(wait, until)
			continue
		}
		s.start(ctx, job, st, now)
	}
	return max(wait, time.Second)
}

// load asks the sources for their jobs and, the first time, reads what
// was saved about them. force asks the sources even if it was recent.
func (s *Scheduler) load(ctx context.Context, force bool) error {
	s.mu.Lock()
	due := force || !s.loaded || s.now().Sub(s.refresh) >= refreshEvery
	s.mu.Unlock()
	if !due {
		return nil
	}
	var all []Job
	for _, source := range s.Sources {
		jobs, err := source(ctx)
		if err != nil {
			s.Log.Warn("a job source failed", "error", err)
			continue
		}
		all = append(all, jobs...)
	}
	var saved map[string]*state
	s.mu.Lock()
	loaded := s.loaded
	s.mu.Unlock()
	if !loaded {
		var err error
		if saved, err = s.read(ctx); err != nil {
			return err
		}
	}

	now := s.now()
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.loaded {
		for id, st := range saved {
			s.states[id] = st
		}
		s.loaded = true
	}
	s.refresh = now
	jobs := make(map[string]Job, len(all))
	for _, job := range all {
		if job.Run == nil || job.Default.Check() != nil {
			s.Log.Warn("a job was left out", "job", job.ID)
			continue
		}
		jobs[job.ID] = job
		st := s.states[job.ID]
		if st == nil {
			st = &state{}
			s.states[job.ID] = st
		}
		if st.next.IsZero() {
			st.next = s.firstRun(job, st, now)
		}
	}
	s.jobs = jobs
	return nil
}

func (s *Scheduler) firstRun(job Job, st *state, now time.Time) time.Time {
	if job.RunAtStart {
		return now
	}
	return scheduleOf(job, st).Next(now, s.zone())
}

func scheduleOf(job Job, st *state) Schedule {
	if st.custom != nil {
		return *st.custom
	}
	return job.Default
}

// start runs a job in its own goroutine. s.mu is held.
func (s *Scheduler) start(ctx context.Context, job Job, st *state, now time.Time) {
	st.running, st.once, st.again = true, false, false
	st.lastStarted = now
	s.running.Add(1)
	go func() {
		defer s.running.Done()
		err := safely(ctx, job)
		s.finish(ctx, job, err)
	}()
}

func safely(ctx context.Context, job Job) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("the job crashed: %v", r)
		}
	}()
	return job.Run(ctx)
}

func (s *Scheduler) finish(ctx context.Context, job Job, err error) {
	now := s.now()
	s.mu.Lock()
	st := s.states[job.ID]
	st.running = false
	st.lastFinished = now
	st.lastDuration = now.Sub(st.lastStarted)
	status, message := "ok", ""
	if err != nil {
		status, message = "failed", err.Error()
		if len(message) > 1000 {
			message = message[:1000]
		}
		s.Log.Warn("a scheduled job failed", "job", job.ID, "error", err)
	}
	changed := status != st.lastStatus || message != st.lastError
	st.lastStatus, st.lastError = status, message
	st.next = scheduleOf(job, st).Next(now, s.zone())
	if st.again {
		st.again, st.next = false, now
	}
	write := !st.stored || changed || now.Sub(st.saved) >= saveEvery || scheduleOf(job, st).Calendar()
	row := *st
	if write {
		st.stored, st.saved = true, now
	}
	s.mu.Unlock()
	if write && ctx.Err() == nil {
		if err := s.saveRun(context.WithoutCancel(ctx), job.ID, row); err != nil {
			s.Log.Warn("a job's run could not be saved", "job", job.ID, "error", err)
		}
	}
	s.poke()
}

// Status is a job as the Scheduled jobs page shows it.
type Status struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	Description string     `json:"description"`
	Source      string     `json:"source"`
	Schedule    Schedule   `json:"schedule"`
	Default     Schedule   `json:"default"`
	Custom      bool       `json:"custom"`
	Paused      bool       `json:"paused"`
	Running     bool       `json:"running"`
	LastStarted *time.Time `json:"lastStarted"`
	LastStatus  string     `json:"lastStatus,omitempty"`
	LastError   string     `json:"lastError,omitempty"`
	DurationMs  int64      `json:"durationMs"`
	NextRun     *time.Time `json:"nextRun"`
}

// List is every job, MissionFlow's first, then by name.
func (s *Scheduler) List(ctx context.Context) ([]Status, error) {
	s.init()
	if err := s.load(ctx, true); err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	list := make([]Status, 0, len(s.jobs))
	for id, job := range s.jobs {
		list = append(list, s.status(job, s.states[id]))
	}
	sort.Slice(list, func(i, j int) bool {
		a, b := list[i], list[j]
		if (a.Source == System) != (b.Source == System) {
			return a.Source == System
		}
		if a.Source != b.Source {
			return a.Source < b.Source
		}
		return a.Name < b.Name
	})
	return list, nil
}

// Get is one job's status.
func (s *Scheduler) Get(ctx context.Context, id string) (Status, error) {
	s.init()
	if err := s.load(ctx, false); err != nil {
		return Status{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	job, ok := s.jobs[id]
	if !ok {
		return Status{}, ErrUnknownJob
	}
	return s.status(job, s.states[id]), nil
}

func (s *Scheduler) status(job Job, st *state) Status {
	status := Status{
		ID: job.ID, Name: job.Name, Description: job.Description, Source: job.Source,
		Schedule: scheduleOf(job, st), Default: job.Default, Custom: st.custom != nil,
		Paused: st.paused, Running: st.running, LastStatus: st.lastStatus, LastError: st.lastError,
		DurationMs: st.lastDuration.Milliseconds(),
	}
	if !st.lastStarted.IsZero() {
		at := st.lastStarted
		status.LastStarted = &at
	}
	if !st.paused && !st.next.IsZero() {
		at := st.next
		status.NextRun = &at
	}
	return status
}

// Change is what an admin changes about a job. Nil leaves a part as is.
type Change struct {
	Paused   *bool     `json:"paused"`
	Schedule *Schedule `json:"schedule"`
	// Reset goes back to the job's own schedule.
	Reset bool `json:"reset"`
}

// Update pauses, resumes or reschedules a job.
func (s *Scheduler) Update(ctx context.Context, id string, change Change) (Status, error) {
	if change.Schedule != nil {
		if err := change.Schedule.Check(); err != nil {
			return Status{}, err
		}
	}
	s.init()
	if err := s.load(ctx, false); err != nil {
		return Status{}, err
	}
	now := s.now()
	s.mu.Lock()
	job, ok := s.jobs[id]
	if !ok {
		s.mu.Unlock()
		return Status{}, ErrUnknownJob
	}
	st := s.states[id]
	before := *st
	retime := false
	if change.Paused != nil && *change.Paused != st.paused {
		st.paused = *change.Paused
		retime = !st.paused
	}
	if change.Reset && st.custom != nil {
		st.custom, retime = nil, true
	} else if change.Schedule != nil {
		custom := *change.Schedule
		st.custom, retime = &custom, true
	}
	if retime {
		st.next = scheduleOf(job, st).Next(now, s.zone())
	}
	row := *st
	st.stored = true
	status := s.status(job, st)
	s.mu.Unlock()
	if err := s.saveSettings(ctx, id, row, now); err != nil {
		// Not saved, so not changed.
		s.mu.Lock()
		st.paused, st.custom, st.next, st.stored = before.paused, before.custom, before.next, before.stored
		s.mu.Unlock()
		return Status{}, err
	}
	s.poke()
	return status, nil
}

// RunNow runs a job straight away, once, even if it is paused.
func (s *Scheduler) RunNow(ctx context.Context, id string) (Status, error) {
	s.init()
	if err := s.load(ctx, false); err != nil {
		return Status{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	job, ok := s.jobs[id]
	if !ok {
		return Status{}, ErrUnknownJob
	}
	st := s.states[id]
	if st.running {
		return Status{}, ErrRunning
	}
	st.once, st.next = true, s.now()
	s.poke()
	return s.status(job, st), nil
}

// Soon asks for a job to run as soon as it can, such as email sending when
// a message is queued. It does nothing for a paused job, and a job that is
// running runs again when it finishes.
func (s *Scheduler) Soon(id string) {
	s.init()
	s.mu.Lock()
	defer s.mu.Unlock()
	st := s.states[id]
	if st == nil || st.paused {
		return
	}
	if st.running {
		st.again = true
		return
	}
	st.next = s.now()
	s.poke()
}

// Rescheduled works out again when daily and weekly jobs next run, after
// the organization's time zone changes.
func (s *Scheduler) Rescheduled() {
	s.init()
	now := s.now()
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, job := range s.jobs {
		st := s.states[id]
		if schedule := scheduleOf(job, st); schedule.Calendar() && !st.running {
			st.next = schedule.Next(now, s.zone())
		}
	}
	s.poke()
}
