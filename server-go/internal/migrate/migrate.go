// Package migrate builds and updates the database's tables. Each step runs
// once, and schema_migrations records which have.
package migrate

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/clutchlabsapp/mission-flow/server-go/internal/db"
)

// Migration is one named step, such as "0001_initial". The name is what is
// recorded, so it never changes once shipped.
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

// logTable records the migrations that have run.
var logTable = Table{
	Name: "schema_migrations",
	Columns: []Column{
		{Name: "name", Type: Text, Required: true},
		{Name: "applied_at", Type: DateTime, Required: true},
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
	rows, err := d.Read.QueryContext(ctx, `SELECT name FROM schema_migrations`)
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

// Run applies what is pending, each in its own transaction, and returns the
// names applied.
func Run(ctx context.Context, d *db.DB, migrations []Migration) ([]string, error) {
	pending, err := Pending(ctx, d, migrations)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, migration := range pending {
		if err := runOne(ctx, d, migration); err != nil {
			return names, fmt.Errorf("migration %s: %w", migration.Name, err)
		}
		names = append(names, migration.Name)
	}
	return names, nil
}

func runOne(ctx context.Context, d *db.DB, migration Migration) error {
	sqlTx, err := d.Write.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer sqlTx.Rollback()
	tx := &Tx{Tx: sqlTx, DB: d}
	if err := migration.Prepare(ctx, tx); err != nil {
		return err
	}
	if _, err := sqlTx.ExecContext(ctx, `INSERT INTO schema_migrations (name, applied_at) VALUES ($1, $2)`,
		migration.Name, d.Time(time.Now())); err != nil {
		return err
	}
	return sqlTx.Commit()
}
