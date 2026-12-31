package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/url"
	"strings"

	"github.com/google/uuid"

	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/must"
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
var NavPages = []string{"home", "entries", "views", "dashboards", "help"}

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
	if len(value.Ref) > MaxNavRef {
		return &meta.DecodeError{Reason: "A link's address must be under 2,000 characters."}
	}
	if value.Title != nil {
		if title := strings.TrimSpace(*value.Title); title == "" {
			value.Title = nil
		} else if len([]rune(title)) > MaxNavTitle {
			return &meta.DecodeError{Reason: "A link's title must be 200 characters or fewer."}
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
	// Key names this title in the app's own words, so a sidebar the app
	// builds itself can be read in the language the person chose. json:"-"
	// keeps it off the wire: a heading someone types is their own wording,
	// never something to look up in a catalog.
	Key string `json:"-"`
}

// MaxNavTitle and MaxNavRef keep a sidebar link, or a pin, small: each is
// read on every page load.
const (
	MaxNavTitle = 200
	MaxNavRef   = 2000
)

// MaxPins is how many pages one person can pin.
const MaxPins = 50

// UserPins are the pages a person pinned, in their order.
func UserPins(ctx context.Context, d *db.DB, userID string) ([]NavItem, error) {
	pins := []NavItem{}
	if !db.ValidID(userID) {
		return pins, nil
	}
	var raw []byte
	err := d.Read.QueryRowContext(ctx, `SELECT pinned_sidebar FROM users WHERE id = $1`, d.ID(userID)).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && raw == nil) {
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
	raw := must.Get(json.Marshal(pins))
	_, err := d.Write.ExecContext(ctx, `UPDATE users SET pinned_sidebar = $1 WHERE id = $2`, string(raw), d.ID(userID))
	return err
}
