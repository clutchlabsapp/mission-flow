// Package db opens the database the server keeps everything in: SQLite by
// default, or Postgres when DATABASE_URL points at one.
package db

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	_ "github.com/jackc/pgx/v5/stdlib"
	_ "modernc.org/sqlite"

	"github.com/clutchlabsapp/mission-flow/server/internal/must"
	"github.com/clutchlabsapp/mission-flow/server/internal/startup"
)

// Flavor is which engine is behind the connection.
type Flavor string

const (
	Postgres Flavor = "postgres"
	SQLite   Flavor = "sqlite"
)

// DefaultURL is used when DATABASE_URL is unset: a SQLite file beside
// wherever the server was started.
const DefaultURL = "sqlite://mission-flow.sqlite"

// DB is an open database. Reads and writes go to separate pools because
// SQLite allows one writer at a time: giving it one connection makes writers
// queue in Go instead of failing with "database is locked". On Postgres both
// are the same pool.
type DB struct {
	Flavor Flavor
	Read   *Pool
	Write  *Pool
	// after is what waits for the transaction to commit, inside InTx.
	after *[]func(*DB)
}

// SQLitePath is the file a SQLite URL points at, or "" when the URL is not
// SQLite. sqlite://relative.sqlite is relative to the working directory;
// sqlite:///absolute/path.sqlite is absolute.
func SQLitePath(databaseURL string) string {
	path, ok := strings.CutPrefix(databaseURL, "sqlite:")
	if !ok {
		return ""
	}
	return strings.TrimPrefix(path, "//")
}

// Open connects to the database a URL names.
func Open(ctx context.Context, databaseURL string) (*DB, error) {
	if path := SQLitePath(databaseURL); path != "" {
		return openSQLite(ctx, path)
	}
	return openPostgres(ctx, databaseURL)
}

// Close closes both pools.
func (d *DB) Close() error {
	if d.Write != d.Read {
		d.Write.Close()
	}
	return d.Read.Close()
}

// sqlitePragmas are set on every connection. WAL lets reads carry on while a
// write is in progress; busy_timeout waits for a lock instead of failing at
// once; foreign keys are on so references are enforced.
var sqlitePragmas = []string{"journal_mode(WAL)", "busy_timeout(5000)", "foreign_keys(1)", "synchronous(NORMAL)"}

// SQLiteURI is the file: URI SQLite opens a path by. An absolute path is
// escaped, so a folder with a space, or a Windows drive letter, opens:
// C:\Users\Jane Doe\x.sqlite is file:///C:/Users/Jane%20Doe/x.sqlite.
func SQLiteURI(path string) string {
	if !filepath.IsAbs(path) {
		return "file:" + path
	}
	slashed := filepath.ToSlash(path)
	if !strings.HasPrefix(slashed, "/") {
		slashed = "/" + slashed
	}
	return (&url.URL{Scheme: "file", Path: slashed}).String()
}

// SQLiteDSNs are the connection strings for a file's reading and writing
// pools. A writer takes its lock as its transaction begins.
func SQLiteDSNs(path string) (read, write string) {
	query := url.Values{}
	for _, pragma := range sqlitePragmas {
		query.Add("_pragma", pragma)
	}
	read = SQLiteURI(path) + "?" + query.Encode()
	return read, read + "&_txlock=immediate"
}

func openSQLite(ctx context.Context, path string) (*DB, error) {
	if err := requireWritableFolder(path); err != nil {
		return nil, err
	}
	readDSN, writeDSN := SQLiteDSNs(path)
	// Opening only names the driver; the ping below is what connects.
	write := must.Get(sql.Open("sqlite", writeDSN))
	write.SetMaxOpenConns(1)
	read := must.Get(sql.Open("sqlite", readDSN))
	d := &DB{Flavor: SQLite, Read: &Pool{DB: read}, Write: &Pool{DB: write}}
	// The writer connects first, so WAL is switched on before any reader opens.
	if err := write.PingContext(ctx); err != nil {
		d.Close()
		return nil, fmt.Errorf("opening SQLite at %s: %w", path, err)
	}
	return d, nil
}

func openPostgres(ctx context.Context, databaseURL string) (*DB, error) {
	pool := must.Get(sql.Open("pgx", databaseURL)) // names the driver; the ping reads the address
	if err := pool.PingContext(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("connecting to Postgres: %w", err)
	}
	both := &Pool{DB: pool}
	return &DB{Flavor: Postgres, Read: both, Write: both}, nil
}

// requireWritableFolder fails with a plain explanation when SQLite could not
// write its file and journal, which otherwise surfaces as a bare "unable to
// open database file" — typically a host folder bind-mounted into a container.
func requireWritableFolder(path string) error {
	folder := filepath.Dir(path)
	probe, err := os.CreateTemp(folder, ".mission-flow-write-check-*")
	if err == nil {
		probe.Close()
		os.Remove(probe.Name())
		return nil
	}
	message := fmt.Sprintf("Cannot write to %s, where the SQLite database %s lives.", folder, path)
	if uid := os.Getuid(); uid >= 0 {
		message += fmt.Sprintf(" The app runs as user ID %d. Give that user the folder"+
			" (for a bind-mounted host folder: sudo chown -R %d:%d <host folder>),"+
			" use a named volume, or point DATABASE_URL somewhere writable."+
			" In Docker, leaving out --user (compose: user:) lets the image fix the folder"+
			" itself; set PUID and PGID to choose who owns it.", uid, uid, os.Getgid())
	} else {
		message += " Give this user the folder, or point DATABASE_URL somewhere writable."
	}
	return startup.Error(message)
}
