// Package migrate builds and updates the database's tables.
//
// It keeps the Swift server's record of what has run, the _fluent_migrations
// table, under the same names, so a database either server made can be opened
// by the other and only what is missing runs.
package migrate

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/clutchlabsapp/mission-flow/server-go/internal/db"
)

// Migration is one named step. Name is the Swift type's name, such as
// "App.CreateSchema", because that is what the log records.
type Migration struct {
	Name    string
	Prepare func(ctx context.Context, tx *Tx) error
}

// Tx is one migration's transaction: it runs whole or not at all.
type Tx struct {
	*sql.Tx
	DB *db.DB
}

// Exec runs statements in order, stopping at the first that fails.
func (tx *Tx) Exec(ctx context.Context, statements ...string) error {
	for _, statement := range statements {
		if _, err := tx.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("%w\n%s", err, statement)
		}
	}
	return nil
}

// Create creates tables.
func (tx *Tx) Create(ctx context.Context, tables ...Table) error {
	for _, table := range tables {
		if err := tx.Exec(ctx, table.CreateSQL(tx.DB.Flavor)); err != nil {
			return err
		}
	}
	return nil
}

// logTable is Fluent's own record of the migrations that have run.
var logTable = Table{
	Name: "_fluent_migrations",
	Columns: []Column{
		IDColumn,
		{Name: "name", Type: Text, Required: true},
		{Name: "batch", Type: Int, Required: true},
		{Name: "created_at", Type: DateTime},
		{Name: "updated_at", Type: DateTime},
	},
	Unique: [][]string{{"name"}},
}

func ensureLog(ctx context.Context, d *db.DB) error {
	statement := logTable.CreateSQL(d.Flavor)
	statement = "CREATE TABLE IF NOT EXISTS" + statement[len("CREATE TABLE"):]
	_, err := d.Write.ExecContext(ctx, statement)
	return err
}

func applied(ctx context.Context, d *db.DB) (map[string]bool, error) {
	rows, err := d.Read.QueryContext(ctx, `SELECT name FROM _fluent_migrations`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	done := map[string]bool{}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		done[name] = true
	}
	return done, rows.Err()
}

// Pending lists the migrations that have not run yet, in order.
func Pending(ctx context.Context, d *db.DB, migrations []Migration) ([]Migration, error) {
	if err := ensureLog(ctx, d); err != nil {
		return nil, err
	}
	done, err := applied(ctx, d)
	if err != nil {
		return nil, err
	}
	var pending []Migration
	for _, migration := range migrations {
		if !done[migration.Name] {
			pending = append(pending, migration)
		}
	}
	return pending, nil
}

// Run applies what is pending, each in its own transaction, logging them all
// under one new batch number as Fluent did. It returns the names applied.
func Run(ctx context.Context, d *db.DB, migrations []Migration) ([]string, error) {
	pending, err := Pending(ctx, d, migrations)
	if err != nil || len(pending) == 0 {
		return nil, err
	}
	var batch int64
	if err := d.Write.QueryRowContext(ctx, `SELECT COALESCE(MAX(batch), 0) + 1 FROM _fluent_migrations`).Scan(&batch); err != nil {
		return nil, err
	}
	var names []string
	for _, migration := range pending {
		if err := runOne(ctx, d, migration, batch); err != nil {
			return names, fmt.Errorf("migration %s: %w", migration.Name, err)
		}
		names = append(names, migration.Name)
	}
	return names, nil
}

func runOne(ctx context.Context, d *db.DB, migration Migration, batch int64) error {
	sqlTx, err := d.Write.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer sqlTx.Rollback()
	tx := &Tx{Tx: sqlTx, DB: d}
	if err := migration.Prepare(ctx, tx); err != nil {
		return err
	}
	now := d.Time(time.Now())
	if _, err := sqlTx.ExecContext(ctx,
		`INSERT INTO _fluent_migrations (id, name, batch, created_at, updated_at) VALUES ($1, $2, $3, $4, $5)`,
		db.NewID(), migration.Name, batch, now, now); err != nil {
		return err
	}
	return sqlTx.Commit()
}
