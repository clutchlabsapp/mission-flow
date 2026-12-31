package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/must"
)

// ViewVisibility is who besides its maker may open a view.
type ViewVisibility string

const (
	// ViewPrivate is its maker only, and administrators.
	ViewPrivate ViewVisibility = "private"
	// ViewShared is anyone who can read the object.
	ViewShared ViewVisibility = "shared"
	// ViewProfiles is anyone who can read the object and has one of the
	// view's profiles.
	ViewProfiles ViewVisibility = "profiles"
)

func (v *ViewVisibility) UnmarshalJSON(data []byte) error {
	return meta.DecodeEnum(data, v, ViewPrivate, ViewShared, ViewProfiles)
}

// SavedView is one saved question about an object. An object's list
// screen runs one, a report is one summarized, and a dashboard tile draws
// one.
type SavedView struct {
	ID                string
	Name              string
	Description       *string
	ObjectAPIName     string
	Definition        meta.ViewDef
	Visibility        ViewVisibility
	VisibleToProfiles []string
	// IsDefault is the view the object's list screen opens on; one per object.
	IsDefault bool
	CreatedBy *string
	CreatedAt *time.Time
	UpdatedAt *time.Time
}

const viewColumns = `id, name, description, object_api_name, definition, visibility, visible_to_profiles,
	is_default, created_by, created_at, updated_at`

func scanView(scan db.Scan) (SavedView, error) {
	var (
		v                  SavedView
		id, createdBy      db.NullID
		definition, groups []byte
		created, updated   db.NullTime
		visibility         string
	)
	if err := scan(&id, &v.Name, &v.Description, &v.ObjectAPIName, &definition, &visibility, &groups,
		&v.IsDefault, &createdBy, &created, &updated); err != nil {
		return v, err
	}
	v.ID, v.CreatedBy, v.Visibility = id.ID, createdBy.Ptr(), ViewVisibility(visibility)
	v.CreatedAt, v.UpdatedAt = created.Ptr(), updated.Ptr()
	if err := json.Unmarshal(definition, &v.Definition); err != nil {
		return v, err
	}
	if err := json.Unmarshal(groups, &v.VisibleToProfiles); err != nil {
		return v, err
	}
	return v, nil
}

// Views is every view, or one object's when object is not empty, by name.
func Views(ctx context.Context, d *db.DB, object string) ([]SavedView, error) {
	query := `SELECT ` + viewColumns + ` FROM views`
	var args []any
	if object != "" {
		query += ` WHERE object_api_name = $1`
		args = append(args, object)
	}
	return db.List(ctx, d.Read, scanView, query+` ORDER BY name, id`, args...)
}

// ViewByID is one view, or nil if there is none.
func ViewByID(ctx context.Context, d *db.DB, id string) (*SavedView, error) {
	if !db.ValidID(id) {
		return nil, nil
	}
	return db.One(ctx, d.Read, scanView, `SELECT `+viewColumns+` FROM views WHERE id = $1`, d.ID(id))
}

// SaveView inserts a view without an id, giving it one, or updates one
// with. Setting a default clears the object's other default first.
func SaveView(ctx context.Context, d *db.DB, v *SavedView) error {
	tx, err := d.Write.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	now := time.Now()
	definition := must.Get(json.Marshal(v.Definition))
	// Profile ids are kept uppercase, as ids are everywhere, so they compare.
	profileIDs := make([]string, len(v.VisibleToProfiles))
	for i, profile := range v.VisibleToProfiles {
		profileIDs[i] = strings.ToUpper(profile)
	}
	v.VisibleToProfiles = profileIDs
	profiles := must.Get(json.Marshal(v.VisibleToProfiles))
	v.ObjectAPIName = v.Definition.ObjectAPIName
	if v.IsDefault {
		if _, err := tx.ExecContext(ctx, `UPDATE views SET is_default = $1 WHERE object_api_name = $2`,
			false, v.ObjectAPIName); err != nil {
			return err
		}
	}
	if v.ID == "" {
		v.ID, v.CreatedAt = db.NewID(), &now
		_, err = tx.ExecContext(ctx, `INSERT INTO views (`+viewColumns+`)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $10)`,
			d.ID(v.ID), v.Name, v.Description, v.ObjectAPIName, string(definition), string(v.Visibility),
			string(profiles), v.IsDefault, d.OptionalID(v.CreatedBy), d.Time(now))
	} else {
		_, err = tx.ExecContext(ctx, `UPDATE views SET name = $1, description = $2, object_api_name = $3, definition = $4,
			visibility = $5, visible_to_profiles = $6, is_default = $7, updated_at = $8 WHERE id = $9`,
			v.Name, v.Description, v.ObjectAPIName, string(definition), string(v.Visibility), string(profiles),
			v.IsDefault, d.Time(now), d.ID(v.ID))
	}
	if err != nil {
		return err
	}
	v.UpdatedAt = &now
	return tx.Commit()
}

// PinnedViews is the view each person pinned on each object's list, by the
// object's API name.
func PinnedViews(ctx context.Context, d *db.DB, userID string) (map[string]string, error) {
	pinned := map[string]string{}
	if !db.ValidID(userID) {
		return pinned, nil
	}
	var raw []byte
	err := d.Read.QueryRowContext(ctx, `SELECT pinned_views FROM users WHERE id = $1`, d.ID(userID)).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && raw == nil) {
		return pinned, nil
	}
	if err != nil {
		return nil, err
	}
	return pinned, json.Unmarshal(raw, &pinned)
}

// PinView makes a view the one a person's list of its object opens on.
// An empty viewID takes the pin off that object.
func PinView(ctx context.Context, d *db.DB, userID, object, viewID string) error {
	pinned, err := PinnedViews(ctx, d, userID)
	if err != nil {
		return err
	}
	if viewID == "" {
		delete(pinned, object)
	} else {
		pinned[object] = strings.ToUpper(viewID)
	}
	raw := must.Get(json.Marshal(pinned))
	_, err = d.Write.ExecContext(ctx, `UPDATE users SET pinned_views = $1 WHERE id = $2`, string(raw), d.ID(userID))
	return err
}

// DeleteView removes a view.
func DeleteView(ctx context.Context, d *db.DB, id string) error {
	_, err := d.Write.ExecContext(ctx, `DELETE FROM views WHERE id = $1`, d.ID(id))
	return err
}

// EnsureDefaultView gives an object its first view, "All <plural>", newest
// first, with the columns its layout lists (or its first five fields),
// unless it already has a default. Every object opens on a view, so the
// list screen never meets one without.
func EnsureDefaultView(ctx context.Context, d *db.DB, schema meta.ObjectSchema) error {
	var existing int
	if err := d.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM views WHERE object_api_name = $1 AND is_default = $2`,
		schema.APIName, true).Scan(&existing); err != nil || existing > 0 {
		return err
	}
	layout, err := DefaultLayout(ctx, d, schema.APIName)
	if err != nil {
		return err
	}
	var columns []string
	if layout != nil {
		columns = layout.ListViewColumns
	}
	if len(columns) == 0 {
		for _, field := range schema.Fields {
			if len(columns) == 5 {
				break
			}
			columns = append(columns, field.APIName)
		}
	}
	definition := meta.NewViewDef(schema.APIName, columns)
	definition.Sorts = []meta.ViewSort{{Field: "updatedAt", Direction: meta.Desc}}
	definition.RowLimit = 50
	return SaveView(ctx, d, &SavedView{Name: "All " + schema.LabelPlural, Definition: definition,
		Visibility: ViewShared, IsDefault: true})
}
