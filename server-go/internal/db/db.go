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
	Read   *sql.DB
	Write  *sql.DB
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
// once; foreign keys are on because the Swift server had them on.
var sqlitePragmas = []string{"journal_mode(WAL)", "busy_timeout(5000)", "foreign_keys(1)", "synchronous(NORMAL)"}

func openSQLite(ctx context.Context, path string) (*DB, error) {
	if err := requireWritableFolder(path); err != nil {
		return nil, err
	}
	query := url.Values{}
	for _, pragma := range sqlitePragmas {
		query.Add("_pragma", pragma)
	}
	dsn := "file:" + path + "?" + query.Encode()

	write, err := sql.Open("sqlite", dsn+"&_txlock=immediate")
	if err != nil {
		return nil, err
	}
	write.SetMaxOpenConns(1)
	read, err := sql.Open("sqlite", dsn)
	if err != nil {
		write.Close()
		return nil, err
	}
	d := &DB{Flavor: SQLite, Read: read, Write: write}
	// The writer connects first, so WAL is switched on before any reader opens.
	if err := write.PingContext(ctx); err != nil {
		d.Close()
		return nil, fmt.Errorf("opening SQLite at %s: %w", path, err)
	}
	return d, nil
}

func openPostgres(ctx context.Context, databaseURL string) (*DB, error) {
	pool, err := sql.Open("pgx", withDefaultSSLMode(databaseURL))
	if err != nil {
		return nil, err
	}
	if err := pool.PingContext(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("connecting to Postgres: %w", err)
	}
	return &DB{Flavor: Postgres, Read: pool, Write: pool}, nil
}

// withDefaultSSLMode turns TLS off unless the URL asks for it, as the Swift
// server always did.
func withDefaultSSLMode(databaseURL string) string {
	parsed, err := url.Parse(databaseURL)
	if err != nil || parsed.Query().Has("sslmode") {
		return databaseURL
	}
	query := parsed.Query()
	query.Set("sslmode", "disable")
	parsed.RawQuery = query.Encode()
	return parsed.String()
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
	return StartupError(message)
}

// StartupError is a reason the server cannot start, said as it is.
type StartupError string

func (e StartupError) Error() string { return string(e) }
