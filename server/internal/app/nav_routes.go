package app

import (
	"net/http"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// The sidebar: groups of links that administrators arrange and share among
// profiles, and the pages each person pins above them. Every link is checked
// against the person looking, so nobody sees a link they could not open.
func (a *App) navRoutes(router *api.Router) {
	router.Handle("GET /api/nav", a.myNav)
	router.Handle("PUT /api/nav/pins", a.together((*App).savePins))
	router.Handle("GET /api/admin/sidebars", a.listSidebars)
	router.Handle("POST /api/admin/sidebars", a.createSidebar)
	router.Handle("GET /api/admin/sidebar-options", a.sidebarOptions)
	router.Handle("GET /api/admin/sidebars/{id}", a.showSidebar)
	router.Handle("PATCH /api/admin/sidebars/{id}", a.updateSidebar)
	router.Handle("DELETE /api/admin/sidebars/{id}", a.deleteSidebar)
}

type myNavOut struct {
	Groups []navGroupOut `json:"groups"`
	Pins   []navLink     `json:"pins"`
}

// myNav is the caller's sidebar: their profile's, else the default one,
// else the standard one; and their pins.
func (a *App) myNav(r *http.Request) (any, error) {
	caller, err := auth.Require(r)
	if err != nil {
		return nil, err
	}
	words, err := a.wordsFor(r)
	if err != nil {
		return nil, err
	}
	reader := a.navReader(r.Context(), caller)
	reader.words = words
	var groups []store.NavGroup
	sidebar, err := store.PageFor(r.Context(), a.DB, store.PageSidebar, caller.ProfileID)
	if err != nil {
		return nil, err
	}
	if sidebar != nil {
		groups = sidebar.Groups
	} else {
		if groups, err = reader.standard(); err != nil {
			return nil, err
		}
	}
	out := myNavOut{}
	if out.Groups, err = reader.groups(groups); err != nil {
		return nil, err
	}
	pins, err := store.UserPins(r.Context(), a.DB, caller.UserID)
	if err != nil {
		return nil, err
	}
	if out.Pins, err = reader.links(pins); err != nil {
		return nil, err
	}
	return out, nil
}

// savePins replaces the caller's pins, in the order given. A pin they can
// no longer open is not shown, and goes the next time they change their pins.
func (a *App) savePins(r *http.Request) (any, error) {
	caller, err := auth.Require(r)
	if err != nil {
		return nil, err
	}
	if caller.IsToken() {
		return nil, api.Fail(http.StatusForbidden, "Pins belong to people, not API tokens")
	}
	var body struct {
		Pins []store.NavItem `json:"pins"`
	}
	if err := api.DecodeRequired(r, &body); err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	pins := []store.NavItem{}
	for _, p := range body.Pins {
		key := string(p.Type) + ":" + p.Ref
		if !seen[key] {
			seen[key] = true
			pins = append(pins, p)
		}
	}
	if len(pins) > store.MaxPins {
		return nil, api.Fail(http.StatusBadRequest, "You can pin up to 50 pages")
	}
	if err := store.SaveUserPins(r.Context(), a.DB, caller.UserID, pins); err != nil {
		return nil, err
	}
	pinsWords, pinsErr := a.wordsFor(r)
	if pinsErr != nil {
		return nil, pinsErr
	}
	pinsReader := a.navReader(r.Context(), caller)
	pinsReader.words = pinsWords
	return pinsReader.links(pins)
}
