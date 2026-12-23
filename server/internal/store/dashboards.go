package store

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/must"
)

// TileKind is how a tile draws its view's numbers.
type TileKind string

const (
	// TileMetric is one big number: the view's total.
	TileMetric TileKind = "metric"
	// TileGauge is one number against a target.
	TileGauge  TileKind = "gauge"
	TileBar    TileKind = "bar"
	TileColumn TileKind = "column"
	TileLine   TileKind = "line"
	TilePie    TileKind = "pie"
	TileDonut  TileKind = "donut"
	// TileTable is the view's own table.
	TileTable TileKind = "table"
)

func (k *TileKind) UnmarshalJSON(data []byte) error {
	return meta.DecodeEnum(data, k, TileMetric, TileGauge, TileBar, TileColumn, TileLine, TilePie, TileDonut, TileTable)
}

// Charts is true for the kinds that draw a view's groups.
func (k TileKind) Charts() bool {
	switch k {
	case TileBar, TileColumn, TileLine, TilePie, TileDonut:
		return true
	}
	return false
}

// Tile is a view on a dashboard, and what to draw from it.
type Tile struct {
	ID     string `json:"id"`
	ViewID string `json:"viewId"`
	// Title falls back to the view's name when empty.
	Title *string  `json:"title,omitempty"`
	Kind  TileKind `json:"kind"`
	// Measure is the figure drawn: an aggregate's key, or count.
	Measure string `json:"measure"`
	// Target is what a gauge measures against.
	Target *float64 `json:"target,omitempty"`
	// Width is in columns of a four-column grid.
	Width int `json:"width"`
}

func (t *Tile) UnmarshalJSON(data []byte) error {
	type plain Tile
	value := plain{Kind: TileMetric, Measure: "count", Width: 1}
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	if value.ViewID == "" {
		return &meta.DecodeError{Reason: "Value required for key 'viewId'."}
	}
	if value.ID == "" {
		value.ID = db.NewID()
	}
	value.ID, value.ViewID = strings.ToUpper(value.ID), strings.ToUpper(value.ViewID)
	value.Width = min(max(value.Width, 1), 4)
	*t = Tile(value)
	return nil
}

// Dashboard is a page of tiles. It holds no data of its own: every number
// on it comes from a view, run as whoever is looking.
type Dashboard struct {
	ID                string
	Name              string
	Description       *string
	Tiles             []Tile
	Visibility        ViewVisibility
	VisibleToProfiles []string
	CreatedBy         *string
	CreatedAt         *time.Time
	UpdatedAt         *time.Time
}

const dashboardColumns = `id, name, description, tiles, visibility, visible_to_profiles, created_by, created_at, updated_at`

func scanDashboard(scan db.Scan) (Dashboard, error) {
	var (
		b                Dashboard
		id, createdBy    db.NullID
		tiles, profiles  []byte
		created, updated db.NullTime
		visibility       string
	)
	if err := scan(&id, &b.Name, &b.Description, &tiles, &visibility, &profiles, &createdBy, &created, &updated); err != nil {
		return b, err
	}
	b.ID, b.CreatedBy, b.Visibility = id.ID, createdBy.Ptr(), ViewVisibility(visibility)
	b.CreatedAt, b.UpdatedAt = created.Ptr(), updated.Ptr()
	if err := json.Unmarshal(tiles, &b.Tiles); err != nil {
		return b, err
	}
	err := json.Unmarshal(profiles, &b.VisibleToProfiles)
	return b, err
}

// Dashboards is every dashboard, by name.
func Dashboards(ctx context.Context, d *db.DB) ([]Dashboard, error) {
	return db.List(ctx, d.Read, scanDashboard, `SELECT `+dashboardColumns+` FROM dashboards ORDER BY name, id`)
}

// DashboardByID is one dashboard, or nil if there is none.
func DashboardByID(ctx context.Context, d *db.DB, id string) (*Dashboard, error) {
	if !db.ValidID(id) {
		return nil, nil
	}
	return db.One(ctx, d.Read, scanDashboard, `SELECT `+dashboardColumns+` FROM dashboards WHERE id = $1`, d.ID(id))
}

// SaveDashboard inserts a dashboard without an id, giving it one, or
// updates one with.
func SaveDashboard(ctx context.Context, d *db.DB, b *Dashboard) error {
	if b.Tiles == nil {
		b.Tiles = []Tile{}
	}
	tiles := must.Get(json.Marshal(b.Tiles))
	profileIDs := make([]string, len(b.VisibleToProfiles))
	for i, profile := range b.VisibleToProfiles {
		profileIDs[i] = strings.ToUpper(profile)
	}
	b.VisibleToProfiles = profileIDs
	profiles := must.Get(json.Marshal(profileIDs))
	now := time.Now()
	var err error
	if b.ID == "" {
		var createdBy any
		if b.CreatedBy != nil {
			createdBy = d.ID(*b.CreatedBy)
		}
		b.ID, b.CreatedAt = db.NewID(), &now
		_, err = d.Write.ExecContext(ctx, `INSERT INTO dashboards (`+dashboardColumns+`)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $8)`,
			d.ID(b.ID), b.Name, b.Description, string(tiles), string(b.Visibility), string(profiles), createdBy, d.Time(now))
	} else {
		_, err = d.Write.ExecContext(ctx, `UPDATE dashboards SET name = $1, description = $2, tiles = $3, visibility = $4,
			visible_to_profiles = $5, updated_at = $6 WHERE id = $7`,
			b.Name, b.Description, string(tiles), string(b.Visibility), string(profiles), d.Time(now), d.ID(b.ID))
	}
	b.UpdatedAt = &now
	return err
}

// DeleteDashboard removes a dashboard.
func DeleteDashboard(ctx context.Context, d *db.DB, id string) error {
	_, err := d.Write.ExecContext(ctx, `DELETE FROM dashboards WHERE id = $1`, d.ID(id))
	return err
}
