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
	"github.com/clutchlabsapp/mission-flow/server/internal/must"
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

// PageKind is what a page is: a home page or a sidebar.
type PageKind string

const (
	// PageHome is what people see first after signing in: columns of views,
	// dashboards and forms.
	PageHome PageKind = "home"
	// PageSidebar is the groups of links down the left of every screen.
	PageSidebar PageKind = "sidebar"
)

// profileColumn is the column of profiles that points at a page of a kind.
func (k PageKind) profileColumn() string {
	if k == PageSidebar {
		return "sidebar_id"
	}
	return "home_page_id"
}

// Page is a home page or a sidebar. It is built once and shared by the
// profiles that point at it; a profile pointing at none of a kind gets that
// kind's default.
type Page struct {
	ID          string
	Kind        PageKind
	Name        string
	Description *string
	// Layout and Regions are a home page's: its columns, left to right,
	// each a list of items from top to bottom.
	Layout  string
	Regions [][]HomeItem
	// Groups are a sidebar's links.
	Groups    []NavGroup
	IsDefault bool
	// Profiles are the profiles that use this page.
	Profiles  []string
	CreatedBy *string
	CreatedAt *time.Time
	UpdatedAt *time.Time
}

// FitRegions gives a home page exactly one region per column of its layout:
// missing ones are empty, and the items of any beyond the last move into it.
func (p *Page) FitRegions() {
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

const pageColumns = `id, kind, name, description, layout, content, is_default, created_by, created_at, updated_at`

func scanPage(scan func(...any) error) (Page, error) {
	var (
		p                Page
		id, createdBy    db.NullID
		layout           sql.NullString
		content          []byte
		created, updated db.NullTime
	)
	if err := scan(&id, &p.Kind, &p.Name, &p.Description, &layout, &content, &p.IsDefault, &createdBy, &created, &updated); err != nil {
		return p, err
	}
	p.ID, p.Layout, p.CreatedBy, p.CreatedAt, p.UpdatedAt = id.ID, layout.String, createdBy.Ptr(), created.Ptr(), updated.Ptr()
	p.Profiles = []string{}
	if p.Kind == PageSidebar {
		p.Groups = []NavGroup{}
		return p, json.Unmarshal(content, &p.Groups)
	}
	p.Regions = [][]HomeItem{}
	return p, json.Unmarshal(content, &p.Regions)
}

// pageProfiles is the profiles pointing at each page of a kind.
func pageProfiles(ctx context.Context, d *db.DB, kind PageKind) (map[string][]string, error) {
	column := kind.profileColumn()
	rows, err := d.Read.QueryContext(ctx, `SELECT id, `+column+` FROM profiles WHERE `+column+` IS NOT NULL ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string][]string{}
	for rows.Next() {
		var profile, page db.NullID
		if err := rows.Scan(&profile, &page); err != nil {
			return nil, err
		}
		out[page.ID] = append(out[page.ID], profile.ID)
	}
	return out, rows.Err()
}

// Pages is every page of a kind, the default first, then by name.
func Pages(ctx context.Context, d *db.DB, kind PageKind) ([]Page, error) {
	rows, err := d.Read.QueryContext(ctx, `SELECT `+pageColumns+` FROM pages WHERE kind = $1 ORDER BY is_default DESC, name, id`, string(kind))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Page{}
	for rows.Next() {
		p, err := scanPage(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	profiles, err := pageProfiles(ctx, d, kind)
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

// PageByID is one page of a kind, or nil if there is none.
func PageByID(ctx context.Context, d *db.DB, kind PageKind, id string) (*Page, error) {
	if !db.ValidID(id) {
		return nil, nil
	}
	return onePage(ctx, d, `SELECT `+pageColumns+` FROM pages WHERE id = $1 AND kind = $2`, d.ID(id), string(kind))
}

// PageFor is the page of a kind a profile uses: the one it points at, or
// else the default. Nil when there is neither.
func PageFor(ctx context.Context, d *db.DB, kind PageKind, profileID *string) (*Page, error) {
	if profileID != nil && db.ValidID(*profileID) {
		p, err := onePage(ctx, d, `SELECT `+prefixed("g.", pageColumns)+` FROM pages g
			JOIN profiles p ON p.`+kind.profileColumn()+` = g.id WHERE p.id = $1`, d.ID(*profileID))
		if p != nil || err != nil {
			return p, err
		}
	}
	return onePage(ctx, d, `SELECT `+pageColumns+` FROM pages WHERE kind = $1 AND is_default = $2 ORDER BY id LIMIT 1`, string(kind), true)
}

func prefixed(prefix, columns string) string {
	parts := strings.Split(columns, ", ")
	for i := range parts {
		parts[i] = prefix + parts[i]
	}
	return strings.Join(parts, ", ")
}

func onePage(ctx context.Context, d *db.DB, query string, args ...any) (*Page, error) {
	p, err := scanPage(d.Read.QueryRowContext(ctx, query, args...).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	rows, err := d.Read.QueryContext(ctx, `SELECT id FROM profiles WHERE `+p.Kind.profileColumn()+` = $1 ORDER BY name`, d.ID(p.ID))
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

// SavePage inserts a page without an id, giving it one, or updates one
// with. Its profiles move to it from any page of its kind that had them,
// and making it the default makes the old default of its kind an ordinary
// page.
func SavePage(ctx context.Context, d *db.DB, p *Page) error {
	var content any
	var layout *string
	if p.Kind == PageSidebar {
		if p.Groups == nil {
			p.Groups = []NavGroup{}
		}
		for i := range p.Groups {
			p.Groups[i].Title = strings.TrimSpace(p.Groups[i].Title)
			if p.Groups[i].Items == nil {
				p.Groups[i].Items = []NavItem{}
			}
		}
		p.Layout, content = "", p.Groups
	} else {
		p.Kind = PageHome
		p.FitRegions()
		if p.Regions == nil {
			p.Regions = [][]HomeItem{}
		}
		layout, content = &p.Layout, p.Regions
	}
	raw := must.Get(json.Marshal(content))
	tx, err := d.Write.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	now := time.Now()
	if p.IsDefault {
		// Two default saves at once take turns, so the second clears the
		// first's page too, new ones included. SQLite writes one at a time.
		if d.Flavor == db.Postgres {
			if _, err := tx.ExecContext(ctx, `LOCK TABLE pages IN SHARE ROW EXCLUSIVE MODE`); err != nil {
				return err
			}
		}
		if _, err := tx.ExecContext(ctx, `UPDATE pages SET is_default = $1 WHERE kind = $2`, false, string(p.Kind)); err != nil {
			return err
		}
	}
	if p.ID == "" {
		var createdBy any
		if p.CreatedBy != nil {
			createdBy = d.ID(*p.CreatedBy)
		}
		p.ID, p.CreatedAt = db.NewID(), &now
		_, err = tx.ExecContext(ctx, `INSERT INTO pages (`+pageColumns+`) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $9)`,
			d.ID(p.ID), string(p.Kind), p.Name, p.Description, layout, string(raw), p.IsDefault, createdBy, d.Time(now))
	} else {
		_, err = tx.ExecContext(ctx, `UPDATE pages SET name = $1, description = $2, layout = $3, content = $4,
			is_default = $5, updated_at = $6 WHERE id = $7 AND kind = $8`,
			p.Name, p.Description, layout, string(raw), p.IsDefault, d.Time(now), d.ID(p.ID), string(p.Kind))
	}
	if err != nil {
		return err
	}
	column := p.Kind.profileColumn()
	if _, err := tx.ExecContext(ctx, `UPDATE profiles SET `+column+` = NULL WHERE `+column+` = $1`, d.ID(p.ID)); err != nil {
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
		if _, err := tx.ExecContext(ctx, `UPDATE profiles SET `+column+` = $1 WHERE id = $2`, d.ID(p.ID), d.ID(profile)); err != nil {
			return err
		}
	}
	p.Profiles, p.UpdatedAt = profiles, &now
	return tx.Commit()
}

// DeletePage removes a page. Its profiles get the default of its kind.
func DeletePage(ctx context.Context, d *db.DB, kind PageKind, id string) error {
	_, err := d.Write.ExecContext(ctx, `DELETE FROM pages WHERE id = $1 AND kind = $2`, d.ID(id), string(kind))
	return err
}
