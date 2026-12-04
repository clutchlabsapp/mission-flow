package migrate

import (
	"context"
	"database/sql"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/clutchlabsapp/mission-flow/server-go/internal/db"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/meta"
)

// createRecordCounters backs auto-numbered fields.
var createRecordCounters = Migration{Name: "App.CreateRecordCounters", Prepare: func(ctx context.Context, tx *Tx) error {
	return tx.Create(ctx, Table{
		Name:   "record_counters",
		Unique: [][]string{{"object_api_name", "field_api_name"}},
		Columns: []Column{
			{Name: "object_api_name", Type: Text, Required: true},
			{Name: "field_api_name", Type: Text, Required: true},
			{Name: "issued", Type: Int, Required: true},
		},
	})
}}

// createSearchIndex makes SQLite's search table. Postgres gets the trigram
// extension instead, which needs a privilege the database may not grant;
// search still works without it, by scanning, so a refusal is only a warning.
var createSearchIndex = Migration{Name: "App.CreateSearchIndex", Prepare: func(ctx context.Context, tx *Tx) error {
	if tx.DB.Flavor == db.SQLite {
		// The trigram tokenizer makes MATCH a substring search rather than
		// whole words.
		return tx.Exec(ctx, "CREATE VIRTUAL TABLE IF NOT EXISTS record_search\n"+
			"USING fts5(record_id UNINDEXED, object_api_name UNINDEXED, body, tokenize='trigram')")
	}
	// A failed statement spoils a Postgres transaction, so it is fenced off.
	if err := tx.Exec(ctx, "SAVEPOINT pg_trgm"); err != nil {
		return err
	}
	if err := tx.Exec(ctx, "CREATE EXTENSION IF NOT EXISTS pg_trgm"); err != nil {
		slog.Warn("pg_trgm is unavailable, so search will scan", "error", err)
		return tx.Exec(ctx, "ROLLBACK TO SAVEPOINT pg_trgm")
	}
	return tx.Exec(ctx, "RELEASE SAVEPOINT pg_trgm")
}}

// createBranding holds the app's name, logo and palettes, in one row.
var createBranding = Migration{Name: "App.CreateBranding", Prepare: func(ctx context.Context, tx *Tx) error {
	return tx.Create(ctx, Table{Name: "branding", Columns: []Column{
		IDColumn,
		{Name: "app_name", Type: Text, Required: true},
		{Name: "default_mode", Type: Text, Required: true},
		{Name: "light", Type: JSON, Required: true},
		{Name: "dark", Type: JSON, Required: true},
		{Name: "logo", Type: Bytes},
		{Name: "logo_type", Type: Text},
		{Name: "updated_at", Type: DateTime},
	}})
}}

// createViews turns reports into views: saved definitions that also drive
// each object's list screen. Saved reports become shared views, and each
// existing object gets the default view its list screen now opens on.
func createViews(ensureDefaultViews func(context.Context, *Tx) error) Migration {
	return Migration{Name: "App.CreateViews", Prepare: func(ctx context.Context, tx *Tx) error {
		err := tx.Create(ctx, Table{Name: "views", Columns: columns([]Column{
			IDColumn,
			{Name: "name", Type: Text, Required: true},
			{Name: "description", Type: Text},
			{Name: "object_api_name", Type: Text, Required: true},
			{Name: "definition", Type: JSON, Required: true},
			{Name: "visibility", Type: Text, Required: true},
			{Name: "visible_to_profiles", Type: UUIDList, Required: true},
			{Name: "is_default", Type: Bool, Required: true, Default: "FALSE"},
			{Name: "created_by", Type: UUID},
		}, timestamps())})
		if err != nil {
			return err
		}
		if err := tx.Exec(ctx, "CREATE INDEX views_object_idx ON views (object_api_name)"); err != nil {
			return err
		}
		if err := moveReportsToViews(ctx, tx); err != nil {
			return err
		}
		if err := tx.Exec(ctx, `DROP TABLE "reports"`); err != nil {
			return err
		}
		return ensureDefaultViews(ctx, tx)
	}}
}

func moveReportsToViews(ctx context.Context, tx *Tx) error {
	rows, err := tx.QueryContext(ctx, `SELECT id, name, description, definition, created_by FROM reports`)
	if err != nil {
		return err
	}
	type report struct {
		id, name, definition   string
		description, createdBy sql.NullString
	}
	var reports []report
	for rows.Next() {
		var r report
		if err := rows.Scan(&r.id, &r.name, &r.description, &r.definition, &r.createdBy); err != nil {
			rows.Close()
			return err
		}
		reports = append(reports, r)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}

	noProfiles := "[]"
	if tx.DB.Flavor == db.Postgres {
		noProfiles = "{}"
	}
	now := tx.DB.Time(time.Now())
	for _, r := range reports {
		// Decoded and encoded again, as Swift did, so the defaults are filled in.
		var definition meta.ViewDef
		if err := json.Unmarshal([]byte(r.definition), &definition); err != nil {
			return err
		}
		encoded, err := json.Marshal(definition)
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO views
			(id, name, description, object_api_name, definition, visibility, visible_to_profiles, is_default, created_by, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, 'shared', $6, $7, $8, $9, $10)`,
			tx.DB.ID(r.id), r.name, r.description, definition.ObjectAPIName, string(encoded),
			noProfiles, false, r.createdBy, now, now)
		if err != nil {
			return err
		}
	}
	return nil
}

// createDashboards makes dashboards: pages of tiles, each a saved view drawn
// as a figure.
var createDashboards = Migration{Name: "App.CreateDashboards", Prepare: func(ctx context.Context, tx *Tx) error {
	return tx.Create(ctx, Table{Name: "dashboards", Columns: columns([]Column{
		IDColumn,
		{Name: "name", Type: Text, Required: true},
		{Name: "description", Type: Text},
		{Name: "tiles", Type: JSON, Required: true},
		{Name: "visibility", Type: Text, Required: true},
		{Name: "visible_to_profiles", Type: UUIDList, Required: true},
		{Name: "created_by", Type: UUID},
	}, timestamps())})
}}
