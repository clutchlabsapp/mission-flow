package forms

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/clutchlabsapp/mission-flow/server/internal/db"
)

const columnList = `id, name, slug, object_api_name, definition, is_active, owner_id, created_by, created_at, updated_at`

func scan(row func(...any) error) (Form, error) {
	var (
		f                    Form
		id, owner, createdBy db.NullID
		definition           []byte
		created, updated     db.NullTime
	)
	if err := row(&id, &f.Name, &f.Slug, &f.ObjectAPIName, &definition, &f.IsActive, &owner, &createdBy, &created, &updated); err != nil {
		return f, err
	}
	f.ID, f.OwnerID, f.CreatedBy = id.ID, owner.Ptr(), createdBy.Ptr()
	f.CreatedAt, f.UpdatedAt = created.Ptr(), updated.Ptr()
	return f, json.Unmarshal(definition, &f.Definition)
}

func one(ctx context.Context, d *db.DB, where string, arg any) (*Form, error) {
	f, err := scan(d.Read.QueryRowContext(ctx, `SELECT `+columnList+` FROM forms WHERE `+where, arg).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &f, nil
}

// List is every form, by name.
func List(ctx context.Context, d *db.DB) ([]Form, error) {
	rows, err := d.Read.QueryContext(ctx, `SELECT `+columnList+` FROM forms ORDER BY name, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Form{}
	for rows.Next() {
		f, err := scan(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

// ByID is one form, or nil.
func ByID(ctx context.Context, d *db.DB, id string) (*Form, error) {
	if _, err := uuid.Parse(id); err != nil {
		return nil, nil
	}
	return one(ctx, d, "id = $1", d.ID(id))
}

// BySlug is the form at a link, or nil.
func BySlug(ctx context.Context, d *db.DB, slug string) (*Form, error) {
	return one(ctx, d, "slug = $1", slug)
}

// SlugTaken is true when another form already uses the link.
func SlugTaken(ctx context.Context, d *db.DB, slug, exceptID string) (bool, error) {
	f, err := BySlug(ctx, d, slug)
	return f != nil && f.ID != exceptID, err
}

// Save inserts a form without an id, giving it one, or updates one with.
func Save(ctx context.Context, d *db.DB, f *Form) error {
	if f.Definition.Sections == nil {
		f.Definition.Sections = []Section{}
	}
	definition, err := json.Marshal(f.Definition)
	if err != nil {
		return err
	}
	var owner any
	if f.OwnerID != nil {
		owner = d.ID(*f.OwnerID)
	}
	now := time.Now()
	if f.ID == "" {
		var createdBy any
		if f.CreatedBy != nil {
			createdBy = d.ID(*f.CreatedBy)
		}
		f.ID, f.CreatedAt = db.NewID(), &now
		_, err = d.Write.ExecContext(ctx, `INSERT INTO forms (`+columnList+`)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $9)`,
			d.ID(f.ID), f.Name, f.Slug, f.ObjectAPIName, string(definition), f.IsActive, owner, createdBy, d.Time(now))
	} else {
		_, err = d.Write.ExecContext(ctx, `UPDATE forms SET name = $1, slug = $2, object_api_name = $3, definition = $4,
			is_active = $5, owner_id = $6, updated_at = $7 WHERE id = $8`,
			f.Name, f.Slug, f.ObjectAPIName, string(definition), f.IsActive, owner, d.Time(now), d.ID(f.ID))
	}
	f.UpdatedAt = &now
	return err
}

// Delete removes a form. Its entries are records, and stay.
func Delete(ctx context.Context, d *db.DB, id string) error {
	_, err := d.Write.ExecContext(ctx, `DELETE FROM forms WHERE id = $1`, d.ID(id))
	return err
}
