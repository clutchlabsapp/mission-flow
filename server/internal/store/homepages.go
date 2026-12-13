package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
)

// HomeLayouts are the column arrangements a home page can have. Each name
// is its columns' widths, in percent, left to right.
var HomeLayouts = []string{"100", "50-50", "33-33-33", "25-25-25-25", "20-80", "80-20", "30-70", "70-30", "20-60-20", "25-50-25"}

// HomeColumns is how many columns a layout has, or 0 for no such layout.
func HomeColumns(layout string) int {
	for _, l := range HomeLayouts {
		if l == layout {
			return strings.Count(l, "-") + 1
		}
	}
	return 0
}

// HomeItemType is what a piece of a home page shows.
type HomeItemType string

const (
	// HomeView is a saved view's rows.
	HomeView HomeItemType = "view"
	// HomeDashboard is a dashboard's tiles.
	HomeDashboard HomeItemType = "dashboard"
	// HomeForm is a public form, filled in from the home page.
	HomeForm HomeItemType = "form"
	// HomeNewRecord is a blank record of one object, to fill in and save.
	HomeNewRecord HomeItemType = "newRecord"
)

func (k *HomeItemType) UnmarshalJSON(data []byte) error {
	return meta.DecodeEnum(data, k, HomeView, HomeDashboard, HomeForm, HomeNewRecord)
}

// HomeItem is one piece of a home page.
type HomeItem struct {
	Type HomeItemType `json:"type"`
	// Ref is the view, dashboard or form's id, or for a new record the
	// object's API name.
	Ref string `json:"ref"`
	// Title falls back to the name of what Ref names.
	Title *string `json:"title,omitempty"`
	// Rows is how many of a view's rows show, 1 to 50.
	Rows int `json:"rows,omitempty"`
}

const defaultHomeRows = 10

func (h *HomeItem) UnmarshalJSON(data []byte) error {
	type plain HomeItem
	var value plain
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	if value.Type == "" {
		return &meta.DecodeError{Reason: "Value required for key 'type'."}
	}
	value.Ref = strings.TrimSpace(value.Ref)
	if value.Ref == "" {
		return &meta.DecodeError{Reason: "Value required for key 'ref'."}
	}
	if value.Type != HomeNewRecord {
		if _, err := uuid.Parse(value.Ref); err != nil {
			return &meta.DecodeError{Reason: "'" + value.Ref + "' is not a valid id."}
		}
		value.Ref = strings.ToUpper(value.Ref)
	}
	if value.Title != nil {
		if t := strings.TrimSpace(*value.Title); t == "" {
			value.Title = nil
		} else {
			value.Title = &t
		}
	}
	if value.Type == HomeView {
		if value.Rows == 0 {
			value.Rows = defaultHomeRows
		}
		value.Rows = min(max(value.Rows, 1), 50)
	} else {
		value.Rows = 0
	}
	*h = HomeItem(value)
	return nil
}

// HomePage is what people see first after signing in: columns of views,
// dashboards and forms. Each profile can be given one; everyone else sees
// the default.
type HomePage struct {
	ID          string
	Name        string
	Description *string
	Layout      string
	// Regions are the layout's columns, left to right, each a list of items
	// from top to bottom.
	Regions   [][]HomeItem
	IsDefault bool
	// Profiles are the profiles that see this page.
	Profiles  []string
	CreatedBy *string
	CreatedAt *time.Time
	UpdatedAt *time.Time
}

// FitRegions gives the page exactly one region per column of its layout:
// missing ones are empty, and the items of any beyond the last move into it.
func (p *HomePage) FitRegions() {
	n := HomeColumns(p.Layout)
	if n == 0 {
		return
	}
	regions := make([][]HomeItem, n)
	for i, region := range p.Regions {
		at := min(i, n-1)
		regions[at] = append(regions[at], region...)
	}
	for i := range regions {
		if regions[i] == nil {
			regions[i] = []HomeItem{}
		}
	}
	p.Regions = regions
}

const homePageColumns = `id, name, description, layout, regions, is_default, created_by, created_at, updated_at`

func scanHomePage(scan func(...any) error) (HomePage, error) {
	var (
		p                HomePage
		id, createdBy    db.NullID
		regions          []byte
		created, updated db.NullTime
	)
	if err := scan(&id, &p.Name, &p.Description, &p.Layout, &regions, &p.IsDefault, &createdBy, &created, &updated); err != nil {
		return p, err
	}
	p.ID, p.CreatedBy, p.CreatedAt, p.UpdatedAt = id.ID, createdBy.Ptr(), created.Ptr(), updated.Ptr()
	p.Profiles = []string{}
	return p, json.Unmarshal(regions, &p.Regions)
}

// homePageProfiles is each page's profiles.
func homePageProfiles(ctx context.Context, d *db.DB) (map[string][]string, error) {
	rows, err := d.Read.QueryContext(ctx, `SELECT home_page_id, profile_id FROM home_page_profiles`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string][]string{}
	for rows.Next() {
		var page, profile db.NullID
		if err := rows.Scan(&page, &profile); err != nil {
			return nil, err
		}
		out[page.ID] = append(out[page.ID], profile.ID)
	}
	return out, rows.Err()
}

// HomePages is every home page, the default first, then by name.
func HomePages(ctx context.Context, d *db.DB) ([]HomePage, error) {
	rows, err := d.Read.QueryContext(ctx, `SELECT `+homePageColumns+` FROM home_pages ORDER BY is_default DESC, name, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []HomePage{}
	for rows.Next() {
		p, err := scanHomePage(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	profiles, err := homePageProfiles(ctx, d)
	if err != nil {
		return nil, err
	}
	for i := range out {
		if list := profiles[out[i].ID]; list != nil {
			out[i].Profiles = list
		}
	}
	return out, nil
}

// HomePageByID is one home page, or nil if there is none.
func HomePageByID(ctx context.Context, d *db.DB, id string) (*HomePage, error) {
	if _, err := uuid.Parse(id); err != nil {
		return nil, nil
	}
	return oneHomePage(ctx, d, `SELECT `+homePageColumns+` FROM home_pages WHERE id = $1`, d.ID(id))
}

// HomePageFor is the home page a profile sees: its own, or else the
// default. Nil when there is neither.
func HomePageFor(ctx context.Context, d *db.DB, profileID *string) (*HomePage, error) {
	if profileID != nil && db.ValidID(*profileID) {
		p, err := oneHomePage(ctx, d, `SELECT `+prefixed("h.", homePageColumns)+` FROM home_pages h
			JOIN home_page_profiles a ON a.home_page_id = h.id WHERE a.profile_id = $1`, d.ID(*profileID))
		if p != nil || err != nil {
			return p, err
		}
	}
	return oneHomePage(ctx, d, `SELECT `+homePageColumns+` FROM home_pages WHERE is_default = $1 ORDER BY id LIMIT 1`, true)
}

func prefixed(prefix, columns string) string {
	parts := strings.Split(columns, ", ")
	for i := range parts {
		parts[i] = prefix + parts[i]
	}
	return strings.Join(parts, ", ")
}

func oneHomePage(ctx context.Context, d *db.DB, query string, args ...any) (*HomePage, error) {
	p, err := scanHomePage(d.Read.QueryRowContext(ctx, query, args...).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	rows, err := d.Read.QueryContext(ctx, `SELECT profile_id FROM home_page_profiles WHERE home_page_id = $1`, d.ID(p.ID))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var profile db.NullID
		if err := rows.Scan(&profile); err != nil {
			return nil, err
		}
		p.Profiles = append(p.Profiles, profile.ID)
	}
	return &p, rows.Err()
}

// SaveHomePage inserts a page without an id, giving it one, or updates one
// with. Its profiles move to it from any page that had them, and making it
// the default makes the old default an ordinary page.
func SaveHomePage(ctx context.Context, d *db.DB, p *HomePage) error {
	p.FitRegions()
	if p.Regions == nil {
		p.Regions = [][]HomeItem{}
	}
	regions, err := json.Marshal(p.Regions)
	if err != nil {
		return err
	}
	tx, err := d.Write.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	now := time.Now()
	if p.IsDefault {
		if _, err := tx.ExecContext(ctx, `UPDATE home_pages SET is_default = $1`, false); err != nil {
			return err
		}
	}
	if p.ID == "" {
		var createdBy any
		if p.CreatedBy != nil {
			createdBy = d.ID(*p.CreatedBy)
		}
		p.ID, p.CreatedAt = db.NewID(), &now
		_, err = tx.ExecContext(ctx, `INSERT INTO home_pages (`+homePageColumns+`) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $8)`,
			d.ID(p.ID), p.Name, p.Description, p.Layout, string(regions), p.IsDefault, createdBy, d.Time(now))
	} else {
		_, err = tx.ExecContext(ctx, `UPDATE home_pages SET name = $1, description = $2, layout = $3, regions = $4,
			is_default = $5, updated_at = $6 WHERE id = $7`,
			p.Name, p.Description, p.Layout, string(regions), p.IsDefault, d.Time(now), d.ID(p.ID))
	}
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM home_page_profiles WHERE home_page_id = $1`, d.ID(p.ID)); err != nil {
		return err
	}
	seen := map[string]bool{}
	profiles := []string{}
	for _, profile := range p.Profiles {
		profile = strings.ToUpper(profile)
		if seen[profile] || !db.ValidID(profile) {
			continue
		}
		seen[profile] = true
		profiles = append(profiles, profile)
		if _, err := tx.ExecContext(ctx, `DELETE FROM home_page_profiles WHERE profile_id = $1`, d.ID(profile)); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO home_page_profiles (profile_id, home_page_id) VALUES ($1, $2)`,
			d.ID(profile), d.ID(p.ID)); err != nil {
			return err
		}
	}
	p.Profiles, p.UpdatedAt = profiles, &now
	return tx.Commit()
}

// DeleteHomePage removes a home page. Its profiles see the default.
func DeleteHomePage(ctx context.Context, d *db.DB, id string) error {
	_, err := d.Write.ExecContext(ctx, `DELETE FROM home_pages WHERE id = $1`, d.ID(id))
	return err
}
