package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
)

// NavItemType is what a sidebar link opens.
type NavItemType string

const (
	// NavPage is one of the app's own pages, named in NavPages.
	NavPage NavItemType = "page"
	// NavObject is an object's list of records, by API name.
	NavObject NavItemType = "object"
	// NavView, NavDashboard and NavForm are a saved view, a dashboard and a
	// form from Setup › Forms, by id.
	NavView      NavItemType = "view"
	NavDashboard NavItemType = "dashboard"
	NavForm      NavItemType = "form"
	// NavScreen is a plugin's screen, as "plugin/screen".
	NavScreen NavItemType = "screen"
	// NavHelp is a help page, by id.
	NavHelp NavItemType = "help"
	// NavLink is any web address, opened in a new tab.
	NavLink NavItemType = "link"
	// NavRecord is one record, as "object/id". Only pins hold records.
	NavRecord NavItemType = "record"
)

// NavPages are the app's own pages a sidebar can link to.
var NavPages = []string{"home", "views", "dashboards", "help"}

func (k *NavItemType) UnmarshalJSON(data []byte) error {
	return meta.DecodeEnum(data, k, NavPage, NavObject, NavView, NavDashboard, NavForm, NavScreen, NavHelp, NavLink, NavRecord)
}

// NavItem is one link in the sidebar.
type NavItem struct {
	Type NavItemType `json:"type"`
	Ref  string      `json:"ref"`
	// Title replaces the name of what Ref names. A link needs one.
	Title *string `json:"title,omitempty"`
}

func (n *NavItem) UnmarshalJSON(data []byte) error {
	type plain NavItem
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
	if value.Title != nil {
		if title := strings.TrimSpace(*value.Title); title == "" {
			value.Title = nil
		} else {
			value.Title = &title
		}
	}
	bad := func() error {
		return &meta.DecodeError{Reason: "'" + value.Ref + "' is not a valid " + string(value.Type) + "."}
	}
	switch value.Type {
	case NavPage:
		if !contains(NavPages, value.Ref) {
			return bad()
		}
	case NavView, NavDashboard, NavForm, NavHelp:
		if _, err := uuid.Parse(value.Ref); err != nil {
			return bad()
		}
		value.Ref = strings.ToUpper(value.Ref)
	case NavScreen:
		if plugin, screen, ok := strings.Cut(value.Ref, "/"); !ok || plugin == "" || screen == "" {
			return bad()
		}
	case NavRecord:
		object, id, ok := strings.Cut(value.Ref, "/")
		if _, err := uuid.Parse(id); !ok || object == "" || err != nil {
			return bad()
		}
		value.Ref = object + "/" + strings.ToUpper(id)
	case NavLink:
		u, err := url.Parse(value.Ref)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return &meta.DecodeError{Reason: "A link must be a web address starting with http:// or https://."}
		}
		if value.Title == nil {
			return &meta.DecodeError{Reason: "A link needs a title."}
		}
	}
	*n = NavItem(value)
	return nil
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

// NavGroup is a titled run of links. A blank title shows no heading.
type NavGroup struct {
	Title string    `json:"title"`
	Items []NavItem `json:"items"`
}

// MaxPins is how many pages one person can pin.
const MaxPins = 50

// ProfileNav is a profile's own sidebar, or nil when it uses the standard one.
func ProfileNav(ctx context.Context, d *db.DB, profileID string) ([]NavGroup, error) {
	if !db.ValidID(profileID) {
		return nil, nil
	}
	var raw []byte
	err := d.Read.QueryRowContext(ctx, `SELECT nav_groups FROM profile_navs WHERE profile_id = $1`, d.ID(profileID)).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	groups := []NavGroup{}
	return groups, json.Unmarshal(raw, &groups)
}

// SaveProfileNav sets a profile's own sidebar.
func SaveProfileNav(ctx context.Context, d *db.DB, profileID string, groups []NavGroup) error {
	if groups == nil {
		groups = []NavGroup{}
	}
	for i := range groups {
		groups[i].Title = strings.TrimSpace(groups[i].Title)
		if groups[i].Items == nil {
			groups[i].Items = []NavItem{}
		}
	}
	return upsertJSON(ctx, d, "profile_navs", "profile_id", "nav_groups", profileID, groups)
}

// ResetProfileNav gives a profile the standard sidebar again.
func ResetProfileNav(ctx context.Context, d *db.DB, profileID string) error {
	_, err := d.Write.ExecContext(ctx, `DELETE FROM profile_navs WHERE profile_id = $1`, d.ID(profileID))
	return err
}

// UserPins are the pages a person pinned, in their order.
func UserPins(ctx context.Context, d *db.DB, userID string) ([]NavItem, error) {
	pins := []NavItem{}
	if !db.ValidID(userID) {
		return pins, nil
	}
	var raw []byte
	err := d.Read.QueryRowContext(ctx, `SELECT pins FROM user_pins WHERE user_id = $1`, d.ID(userID)).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return pins, nil
	}
	if err != nil {
		return nil, err
	}
	return pins, json.Unmarshal(raw, &pins)
}

// SaveUserPins replaces a person's pins.
func SaveUserPins(ctx context.Context, d *db.DB, userID string, pins []NavItem) error {
	if pins == nil {
		pins = []NavItem{}
	}
	return upsertJSON(ctx, d, "user_pins", "user_id", "pins", userID, pins)
}

// upsertJSON sets the one row a key has in a table holding a JSON value.
func upsertJSON(ctx context.Context, d *db.DB, table, key, column, id string, value any) error {
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	tx, err := d.Write.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	now := d.Time(time.Now())
	res, err := tx.ExecContext(ctx, `UPDATE `+table+` SET `+column+` = $1, updated_at = $2 WHERE `+key+` = $3`, string(raw), now, d.ID(id))
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil {
		return err
	} else if n == 0 {
		if _, err := tx.ExecContext(ctx, `INSERT INTO `+table+` (`+key+`, `+column+`, created_at, updated_at) VALUES ($1, $2, $3, $3)`,
			d.ID(id), string(raw), now); err != nil {
			return err
		}
	}
	return tx.Commit()
}
