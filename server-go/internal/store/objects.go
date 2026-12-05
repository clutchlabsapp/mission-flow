package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/clutchlabsapp/mission-flow/server-go/internal/db"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/meta"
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
	return schemas, rows.Err()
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
