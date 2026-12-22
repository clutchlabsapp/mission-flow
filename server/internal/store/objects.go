package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/must"
)

// Schema is an active object's definition, or nil if there is none. Read on
// every request, so an administrator's change shows at once.
func Schema(ctx context.Context, d *db.DB, apiName string) (*meta.ObjectSchema, error) {
	var raw []byte
	err := d.Read.QueryRowContext(ctx,
		`SELECT schema FROM object_definitions WHERE api_name = $1 AND is_active = $2`, apiName, true).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var schema meta.ObjectSchema
	if err := json.Unmarshal(raw, &schema); err != nil {
		return nil, err
	}
	// A first or last roll-up shows as the field it takes, which is on
	// another object.
	for _, field := range schema.RollupFields() {
		if field.Rollup.PicksOne() {
			all, err := Schemas(ctx, d)
			if err != nil {
				return nil, err
			}
			for _, linked := range all {
				if linked.APIName == apiName {
					return &linked, nil
				}
			}
		}
	}
	return &schema, nil
}

// Schemas is every active object, by API name.
func Schemas(ctx context.Context, d *db.DB) ([]meta.ObjectSchema, error) {
	rows, err := d.Read.QueryContext(ctx,
		`SELECT schema FROM object_definitions WHERE is_active = $1 ORDER BY api_name`, true)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var schemas []meta.ObjectSchema
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		var schema meta.ObjectSchema
		if err := json.Unmarshal(raw, &schema); err != nil {
			return nil, err
		}
		schemas = append(schemas, schema)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	meta.LinkRollups(schemas)
	return schemas, nil
}

// DefaultLayout is an object's layout, the default one first, or nil if it
// has none yet.
func DefaultLayout(ctx context.Context, d *db.DB, objectAPIName string) (*meta.LayoutDef, error) {
	var raw []byte
	err := d.Read.QueryRowContext(ctx,
		`SELECT definition FROM page_layouts WHERE object_api_name = $1 ORDER BY is_default DESC LIMIT 1`, objectAPIName).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var layout meta.LayoutDef
	if err := json.Unmarshal(raw, &layout); err != nil {
		return nil, err
	}
	return &layout, nil
}

// LayoutSummary is one saved layout on the admin list.
type LayoutSummary struct {
	ID            string `json:"id"`
	ObjectAPIName string `json:"objectApiName"`
	Name          string `json:"name"`
	IsDefault     bool   `json:"isDefault"`
}

// Layouts is every saved layout, by object.
func Layouts(ctx context.Context, d *db.DB) ([]LayoutSummary, error) {
	rows, err := d.Read.QueryContext(ctx, `SELECT id, object_api_name, name, is_default FROM page_layouts ORDER BY object_api_name, name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []LayoutSummary{}
	for rows.Next() {
		var row LayoutSummary
		var id db.NullID
		if err := rows.Scan(&id, &row.ObjectAPIName, &row.Name, &row.IsDefault); err != nil {
			return nil, err
		}
		row.ID = id.ID
		list = append(list, row)
	}
	return list, rows.Err()
}

// SaveLayout replaces an object's default layout, or makes its first.
func SaveLayout(ctx context.Context, d *db.DB, objectAPIName, name string, layout meta.LayoutDef) error {
	encoded := must.Get(json.Marshal(layout))
	now := d.Time(time.Now())
	result, err := d.Write.ExecContext(ctx, `UPDATE page_layouts SET definition = $1, updated_at = $2
		WHERE id = (SELECT id FROM page_layouts WHERE object_api_name = $3 ORDER BY is_default DESC LIMIT 1)`,
		string(encoded), now, objectAPIName)
	if err != nil {
		return err
	}
	if n, err := result.RowsAffected(); err != nil || n > 0 {
		return err
	}
	_, err = d.Write.ExecContext(ctx, `INSERT INTO page_layouts (id, object_api_name, name, is_default, definition, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $6)`, d.ID(db.NewID()), objectAPIName, name, true, string(encoded), now)
	return err
}
