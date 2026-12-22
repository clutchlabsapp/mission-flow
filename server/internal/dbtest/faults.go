package dbtest

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/db"
)

// Tests for what happens when the database fails. Sweep runs a piece of work
// over and over, each time on a fresh copy of the database with one more of
// its database calls allowed before one fails: the first run fails at the
// first call, the next at the second, until a run needs no more calls.

// ErrInjected is the failure a Fault causes.
var ErrInjected = errors.New("injected database failure")

// Kind is a way a database call can go wrong.
type Kind string

const (
	// Fails returns an error.
	Fails Kind = "failing"
	// Misshapen answers a query with a column too many, so no row can be
	// read into what the code expects.
	Misshapen Kind = "misshaping"
	// Damaged cuts short the JSON a query reads.
	Damaged Kind = "damaging"
)

// Fault breaks one database call, counting from 1 the calls its kind can
// break. Nothing breaks at 0.
type Fault struct {
	kind   Kind
	mu     sync.Mutex
	at     int
	calls  int
	paused bool
	hit    string
	// watch notes the path to every call of every kind, breaking none.
	watch bool
	paths map[Kind][]string
}

// broken is every path to a database call a sweep has broken: the kind and
// the functions that led to it.
var broken sync.Map

// path is how the code got to a database call, as its own functions and
// lines, without the libraries between them or the test that began it.
func path() string {
	var callers [64]uintptr
	frames := runtime.CallersFrames(callers[:runtime.Callers(3, callers[:])])
	var b strings.Builder
	for {
		frame, more := frames.Next()
		if strings.Contains(frame.Function, "mission-flow/") && !strings.Contains(frame.Function, "/dbtest.") &&
			!strings.HasSuffix(frame.File, "_test.go") {
			fmt.Fprintf(&b, "%s:%d ", frame.Function, frame.Line)
		}
		if !more {
			return b.String()
		}
	}
}

// step counts a call, and fails it if its turn has come.
func (f *Fault) step(what string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if (f.kind == Fails || f.watch) && f.turn(Fails, what) {
		return ErrInjected
	}
	return nil
}

// breaks counts a call another kind of fault can break, and says whether
// its turn has come.
func (f *Fault) breaks(kind Kind, what string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return (f.kind == kind || f.watch) && f.turn(kind, what)
}

// turn counts a call. f.mu is held.
func (f *Fault) turn(kind Kind, what string) bool {
	if f.paused {
		return false
	}
	if f.watch {
		f.paths[kind] = append(f.paths[kind], path())
		return false
	}
	f.calls++
	if f.calls != f.at {
		return false
	}
	f.hit = strings.Join(strings.Fields(what), " ")
	broken.Store(string(kind)+path(), true)
	return true
}

// Hit is the call that failed, or empty if none has.
func (f *Fault) Hit() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.hit
}

func (f *Fault) pause() {
	f.mu.Lock()
	f.paused = true
	f.mu.Unlock()
}

// Outcome is how one run of the work went.
type Outcome struct {
	// Failed is whether the work reported the failure.
	Failed bool
	// Noted is whether it carried on without something it can do without,
	// and logged that.
	Noted bool
	// Partly is whether it said that part of the work was saved.
	Partly bool
	// Problem is anything else wrong with the run, such as a panic.
	Problem string
}

// Sweep options.
type SweepOptions struct {
	// Name says what the work is, in failures.
	Name string
	// MaySwallow lists parts of statements whose failure the work may carry
	// on after, because what they save is not essential.
	MaySwallow []string
	// Finish is for background work, which may save part of what it does as
	// long as its next run completes it. It runs after each failed run, on
	// the same database, now working; it does the work again and says what
	// is wrong with the result, if anything.
	Finish func(d *db.DB) string
	// Every tries only one call in so many, for long work.
	Every int
	// Parallel runs several copies of the work at once. It must share
	// nothing between runs.
	Parallel bool
	// MayKeep lists tables a failed run may still change, such as a log of
	// attempts.
	MayKeep []string
}

// Snapshot is a copy of a SQLite database, to run work on without changing
// the original.
type Snapshot struct {
	mu     sync.Mutex
	path   string
	folder string
	copies int
	state  map[string]string
}

// Take copies a database. It is nil on Postgres, where Sweep does nothing.
func Take(t testing.TB, d *db.DB) *Snapshot {
	t.Helper()
	if d.Flavor != db.SQLite {
		return nil
	}
	folder, err := os.MkdirTemp("", "mf-sweep-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(folder) })
	s := &Snapshot{path: filepath.Join(folder, "snapshot.sqlite"), folder: folder}
	if _, err := d.Read.Exec("VACUUM INTO '" + s.path + "'"); err != nil {
		t.Fatal(err)
	}
	return s
}

// open is a fresh copy whose calls go through the fault.
func (s *Snapshot) open(t testing.TB, fault *Fault) *db.DB {
	t.Helper()
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.openCopy(t, fault)
}

func (s *Snapshot) openCopy(t testing.TB, fault *Fault) *db.DB {
	t.Helper()
	data, err := os.ReadFile(s.path)
	if err != nil {
		t.Fatal(err)
	}
	s.copies++
	path := filepath.Join(s.folder, fmt.Sprintf("copy-%d.sqlite", s.copies))
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	base, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer base.Close()
	readDSN, writeDSN := db.SQLiteDSNs(path)
	d := &db.DB{Flavor: db.SQLite,
		Read:  &db.Pool{DB: sql.OpenDB(faultyConnector{base.Driver(), readDSN, fault})},
		Write: &db.Pool{DB: sql.OpenDB(faultyConnector{base.Driver(), writeDSN, fault})}}
	d.Write.SetMaxOpenConns(1)
	if err := d.Write.Ping(); err != nil {
		t.Fatal(err)
	}
	return d
}

// Sweep runs work on copies of the snapshot, breaking each of its database
// calls in turn, in each way a Fault can. Every run must report its failure,
// change nothing, and give back its connections.
func (s *Snapshot) Sweep(t testing.TB, options SweepOptions, work func(d *db.DB) Outcome) {
	t.Helper()
	if s == nil {
		return
	}
	for _, how := range []Kind{Fails, Misshapen, Damaged} {
		s.sweep(t, how, options, work)
	}
}

// SweepNew is Sweep for only the calls reached by a path that no sweep has
// broken yet, for work like some already swept.
func (s *Snapshot) SweepNew(t testing.TB, options SweepOptions, work func(d *db.DB) Outcome) {
	t.Helper()
	if s == nil {
		return
	}
	watched := &Fault{watch: true, paths: map[Kind][]string{}}
	d := s.open(t, watched)
	outcome := work(d)
	watched.pause()
	d.Close()
	if outcome.Failed || outcome.Problem != "" {
		t.Errorf("%s: failed with a working database: %s", options.Name, outcome.Problem)
		return
	}
	for _, how := range []Kind{Fails, Misshapen, Damaged} {
		for i, path := range watched.paths[how] {
			if _, done := broken.Load(string(how) + path); done {
				continue
			}
			if r := s.run(t, &Fault{at: i + 1, kind: how}, options, work); r.hit != "" {
				r.check(t, options)
			}
		}
	}
}

func (s *Snapshot) sweep(t testing.TB, how Kind, options SweepOptions, work func(d *db.DB) Outcome) {
	t.Helper()
	const most = 400
	// Runs with nothing in common go side by side.
	together := 1
	if options.Parallel {
		together = min(runtime.GOMAXPROCS(0), 8)
	}
	for tried, at := 0, 1; tried < most; tried += together {
		results := make([]result, together)
		var wait sync.WaitGroup
		for i := range results {
			fault := &Fault{at: at, kind: how}
			wait.Go(func() { results[i] = s.run(t, fault, options, work) })
			at += max(options.Every, 1)
		}
		wait.Wait()
		for _, r := range results {
			if r.hit == "" {
				// Nothing broke, so it must have worked: work that fails
				// anyway would hide every failure after that point.
				if r.Failed || r.Problem != "" {
					t.Errorf("%s: failed with a working database: %s", options.Name, r.Problem)
				}
				return
			}
			r.check(t, options)
		}
	}
	t.Errorf("%s: more than %d database calls", options.Name, most)
}

// result is how a run went with one call broken.
type result struct {
	Outcome
	fault *Fault
	// hit is the call that broke; empty if the run made too few calls.
	hit     string
	held    string
	changed []string
}

func (s *Snapshot) run(t testing.TB, fault *Fault, options SweepOptions, work func(d *db.DB) Outcome) result {
	t.Helper()
	before := s.contents(t)
	d := s.open(t, fault)
	defer d.Close()
	r := result{Outcome: work(d), fault: fault, held: stillInUse(d)}
	fault.pause()
	r.hit = fault.Hit()
	if r.held != "" {
		// A held writer would block the comparison below.
		return r
	}
	if options.Finish != nil {
		if r.hit != "" {
			if wrong := options.Finish(d); wrong != "" {
				r.Problem += " the next run did not finish the work: " + wrong
			}
		}
		return r
	}
	after := contents(t, d)
	for _, table := range slices.Sorted(maps.Keys(after)) {
		if after[table] != before[table] && !slices.Contains(options.MayKeep, table) {
			r.changed = append(r.changed, table)
		}
	}
	return r
}

func (r result) check(t testing.TB, options SweepOptions) {
	t.Helper()
	where := fmt.Sprintf("%s: %s call %d, %.160s", options.Name, r.fault.kind, r.fault.at, r.hit)
	if r.held != "" {
		t.Errorf("%s: left a database connection in use (%s)", where, r.held)
	}
	if r.Problem != "" {
		t.Errorf("%s: %s", where, r.Problem)
	}
	swallow := slices.ContainsFunc(options.MaySwallow, func(part string) bool { return strings.Contains(r.hit, part) })
	if !r.Failed && !r.Noted && !swallow {
		t.Errorf("%s: the failure was not reported", where)
	}
	if r.Failed && !r.Partly && len(r.changed) > 0 {
		t.Errorf("%s: reported failure, but changed %s", where, strings.Join(r.changed, ", "))
	}
}

// Refuses runs work that should be turned down, on a working copy of the
// database, and checks that it changes nothing if it is.
func (s *Snapshot) Refuses(t testing.TB, options SweepOptions, work func(d *db.DB) Outcome) {
	t.Helper()
	if s == nil {
		return
	}
	r := s.run(t, &Fault{}, options, work)
	if r.held != "" {
		t.Errorf("%s: left a database connection in use (%s)", options.Name, r.held)
	}
	if r.Problem != "" {
		t.Errorf("%s: %s", options.Name, r.Problem)
	}
	if r.Failed && len(r.changed) > 0 {
		t.Errorf("%s: refused, but changed %s", options.Name, strings.Join(r.changed, ", "))
	}
}

// contents is what the snapshot holds.
func (s *Snapshot) contents(t testing.TB) map[string]string {
	t.Helper()
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.state == nil {
		clean := s.openCopy(t, &Fault{})
		s.state = contents(t, clean)
		clean.Close()
	}
	return s.state
}

// stillInUse waits a moment for connections to come back.
func stillInUse(d *db.DB) string {
	for range 50 {
		if d.Read.Stats().InUse == 0 && d.Write.Stats().InUse == 0 {
			return ""
		}
		time.Sleep(2 * time.Millisecond)
	}
	return fmt.Sprintf("%d reading, %d writing", d.Read.Stats().InUse, d.Write.Stats().InUse)
}

// contents is every table's rows, as a hash of each table.
func contents(t testing.TB, d *db.DB) map[string]string {
	t.Helper()
	rows, err := d.Read.Query(`SELECT name FROM sqlite_master WHERE type = 'table' AND name NOT LIKE 'sqlite_%'`)
	if err != nil {
		t.Fatal(err)
	}
	var tables []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatal(err)
		}
		tables = append(tables, name)
	}
	rows.Close()
	out := map[string]string{}
	for _, table := range tables {
		rows, err := d.Read.Query(`SELECT * FROM "` + table + `"`)
		if err != nil {
			t.Fatal(err)
		}
		columns, _ := rows.Columns()
		values, into := make([]any, len(columns)), make([]any, len(columns))
		for i := range values {
			into[i] = &values[i]
		}
		var lines []string
		for rows.Next() {
			if err := rows.Scan(into...); err != nil {
				t.Fatal(err)
			}
			lines = append(lines, fmt.Sprintf("%q", values))
		}
		rows.Close()
		slices.Sort(lines)
		out[table] = fmt.Sprintf("%x", sha256.Sum256([]byte(strings.Join(lines, "\n"))))
	}
	return out
}

// The driver below passes everything to SQLite's own, after asking the fault.

type faultyConnector struct {
	base  driver.Driver
	dsn   string
	fault *Fault
}

func (c faultyConnector) Driver() driver.Driver { return c.base }

func (c faultyConnector) Connect(context.Context) (driver.Conn, error) {
	conn, err := c.base.Open(c.dsn)
	if err != nil {
		return nil, err
	}
	return &faultyConn{conn, c.fault}, nil
}

type faultyConn struct {
	driver.Conn
	fault *Fault
}

func (c *faultyConn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	if err := c.fault.step(query); err != nil {
		return nil, err
	}
	return c.Conn.(driver.ExecerContext).ExecContext(ctx, query, args)
}

func (c *faultyConn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	if err := c.fault.step(query); err != nil {
		return nil, err
	}
	rows, err := c.Conn.(driver.QueryerContext).QueryContext(ctx, query, args)
	if err != nil {
		return nil, err
	}
	out := &faultyRows{Rows: rows, fault: c.fault, query: query}
	if c.fault.kind == Misshapen || c.fault.watch {
		// Only a query with a row to read can be misread.
		out.first = make([]driver.Value, len(rows.Columns()))
		out.firstErr = rows.Next(out.first)
		out.misshapen = out.firstErr == nil && c.fault.breaks(Misshapen, query)
	}
	return out, nil
}

func (c *faultyConn) PrepareContext(ctx context.Context, query string) (driver.Stmt, error) {
	if err := c.fault.step("prepare " + query); err != nil {
		return nil, err
	}
	return c.Conn.(driver.ConnPrepareContext).PrepareContext(ctx, query)
}

func (c *faultyConn) BeginTx(ctx context.Context, options driver.TxOptions) (driver.Tx, error) {
	if err := c.fault.step("begin"); err != nil {
		return nil, err
	}
	tx, err := c.Conn.(driver.ConnBeginTx).BeginTx(ctx, options)
	if err != nil {
		return nil, err
	}
	return faultyTx{tx, c.fault}, nil
}

type faultyTx struct {
	driver.Tx
	fault *Fault
}

// Commit rolls back when it fails, as a database does.
func (t faultyTx) Commit() error {
	if err := t.fault.step("commit"); err != nil {
		return errors.Join(err, t.Tx.Rollback())
	}
	return t.Tx.Commit()
}

// faultyRows can also fail while its rows are being read: once, at the
// first.
type faultyRows struct {
	driver.Rows
	fault *Fault
	query string
	begun bool
	// misshapen adds a column; seen is whether the query's JSON has been
	// counted, and damaged whether it is being cut short.
	misshapen, seen, damaged bool
	// first is a row read ahead, and firstErr how reading it went.
	first    []driver.Value
	firstErr error
}

func (r *faultyRows) Columns() []string {
	columns := r.Rows.Columns()
	if r.misshapen {
		return append(slices.Clone(columns), "extra")
	}
	return columns
}

func (r *faultyRows) Next(into []driver.Value) error {
	if !r.begun {
		r.begun = true
		if err := r.fault.step("reading rows of " + r.query); err != nil {
			return err
		}
	}
	if r.first != nil {
		copy(into, r.first)
		r.first = nil
		if r.firstErr != nil {
			return r.firstErr
		}
	} else if err := r.Rows.Next(into[:len(r.Rows.Columns())]); err != nil {
		return err
	}
	for i, value := range into {
		text, ok := value.(string)
		if raw, is := value.([]byte); is {
			text, ok = string(raw), true
		}
		if !ok || len(text) < 2 || (text[0] != '{' && text[0] != '[') || !json.Valid([]byte(text)) {
			continue
		}
		if !r.seen {
			r.seen, r.damaged = true, r.fault.breaks(Damaged, r.query)
		}
		if r.damaged {
			into[i] = text[:len(text)-1]
		}
	}
	return nil
}

func (r *faultyRows) ColumnTypeDatabaseTypeName(index int) string {
	if typed, ok := r.Rows.(driver.RowsColumnTypeDatabaseTypeName); ok {
		return typed.ColumnTypeDatabaseTypeName(index)
	}
	return ""
}
