package dbtest

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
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

// Fault fails one database call, counting from 1. Nothing fails at 0.
type Fault struct {
	mu     sync.Mutex
	at     int
	calls  int
	paused bool
	hit    string
}

// step counts a call, and fails it if its turn has come.
func (f *Fault) step(what string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.paused {
		return nil
	}
	f.calls++
	if f.calls != f.at {
		return nil
	}
	f.hit = strings.Join(strings.Fields(what), " ")
	return ErrInjected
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
	// MayKeep lists tables a failed run may still change, such as a log of
	// attempts.
	MayKeep []string
}

// Snapshot is a copy of a SQLite database, to run work on without changing
// the original.
type Snapshot struct {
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

// Sweep runs work on copies of the snapshot, failing each of its database
// calls in turn. Every run must report its failure, change nothing, and give
// back its connections.
func (s *Snapshot) Sweep(t testing.TB, options SweepOptions, work func(d *db.DB) Outcome) {
	t.Helper()
	if s == nil {
		return
	}
	run := func(at int) (Outcome, *Fault, []string, string) {
		fault := &Fault{at: at}
		d := s.open(t, fault)
		defer d.Close()
		outcome := work(d)
		held := stillInUse(d)
		fault.pause()
		if held != "" {
			// A held writer would block the comparison below.
			return outcome, fault, nil, held
		}
		if options.Finish != nil {
			if fault.Hit() != "" {
				if wrong := options.Finish(d); wrong != "" {
					outcome.Problem += " the next run did not finish the work: " + wrong
				}
			}
			return outcome, fault, nil, ""
		}
		after := contents(t, d)
		if s.state == nil {
			clean := s.open(t, &Fault{})
			s.state = contents(t, clean)
			clean.Close()
		}
		var changed []string
		for _, table := range slices.Sorted(maps.Keys(after)) {
			if after[table] != s.state[table] && !slices.Contains(options.MayKeep, table) {
				changed = append(changed, table)
			}
		}
		return outcome, fault, changed, ""
	}
	const most = 400
	for tried, at := 0, 1; tried < most; tried, at = tried+1, at+max(options.Every, 1) {
		outcome, fault, changed, held := run(at)
		hit := fault.Hit()
		if hit == "" {
			// Nothing broke, so it must have worked: work that fails anyway
			// would hide every failure after that point.
			if outcome.Failed || outcome.Problem != "" {
				t.Errorf("%s: failed with a working database: %s", options.Name, outcome.Problem)
			}
			return
		}
		where := fmt.Sprintf("%s: failing call %d, %.160s", options.Name, at, hit)
		if held != "" {
			t.Errorf("%s: left a database connection in use (%s)", where, held)
		}
		if outcome.Problem != "" {
			t.Errorf("%s: %s", where, outcome.Problem)
		}
		swallow := slices.ContainsFunc(options.MaySwallow, func(part string) bool { return strings.Contains(hit, part) })
		if !outcome.Failed && !swallow {
			t.Errorf("%s: the failure was not reported", where)
		}
		if outcome.Failed && len(changed) > 0 {
			t.Errorf("%s: reported failure, but changed %s", where, strings.Join(changed, ", "))
		}
	}
	t.Errorf("%s: more than %d database calls", options.Name, most)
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
	return &faultyRows{Rows: rows, fault: c.fault, query: query}, nil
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
}

func (r *faultyRows) Next(into []driver.Value) error {
	if !r.begun {
		r.begun = true
		if err := r.fault.step("reading rows of " + r.query); err != nil {
			return err
		}
	}
	return r.Rows.Next(into)
}

func (r *faultyRows) ColumnTypeDatabaseTypeName(index int) string {
	if typed, ok := r.Rows.(driver.RowsColumnTypeDatabaseTypeName); ok {
		return typed.ColumnTypeDatabaseTypeName(index)
	}
	return ""
}
