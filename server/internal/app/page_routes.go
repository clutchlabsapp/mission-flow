package app

import (
	"net/http"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// arranged is the routes for one kind of page administrators arrange and
// give to profiles: home pages, in home_routes.go, and sidebars, in
// sidebar_routes.go. Both are listed, saved and audited alike. What each
// holds, and what makes one valid, is its own.
type arranged struct {
	app  *App
	kind store.PageKind
	// missing is the answer when there is no such page.
	missing error
	// target is what the audit log calls it, and the rest what happened to it.
	target                    string
	created, updated, deleted string
	// summarize is a page as the API returns it.
	summarize func(p store.Page) any
	// apply reads the request into a page, and refuses one that isn't valid.
	apply func(r *http.Request, caller *auth.Context, p *store.Page) error
}

func (s arranged) list(r *http.Request) (any, error) {
	if _, err := auth.RequireType(r, meta.AdminLook); err != nil {
		return nil, err
	}
	pages, err := store.Pages(r.Context(), s.app.DB, s.kind)
	if err != nil {
		return nil, err
	}
	out := make([]any, len(pages))
	for i, p := range pages {
		out[i] = s.summarize(p)
	}
	return out, nil
}

func (s arranged) find(r *http.Request) (*store.Page, *auth.Context, error) {
	caller, err := auth.RequireType(r, meta.AdminLook)
	if err != nil {
		return nil, nil, err
	}
	p, err := store.PageByID(r.Context(), s.app.DB, s.kind, r.PathValue("id"))
	if err == nil && p == nil {
		err = s.missing
	}
	return p, caller, err
}

func (s arranged) show(r *http.Request) (any, error) {
	p, _, err := s.find(r)
	if err != nil {
		return nil, err
	}
	return s.summarize(*p), nil
}

func (s arranged) create(r *http.Request) (any, error) {
	caller, err := auth.RequireType(r, meta.AdminLook)
	if err != nil {
		return nil, err
	}
	return s.save(r, caller, &store.Page{Kind: s.kind, CreatedBy: &caller.UserID}, s.created)
}

func (s arranged) update(r *http.Request) (any, error) {
	p, caller, err := s.find(r)
	if err != nil {
		return nil, err
	}
	return s.save(r, caller, p, s.updated)
}

func (s arranged) save(r *http.Request, caller *auth.Context, p *store.Page, action string) (any, error) {
	if err := s.apply(r, caller, p); err != nil {
		return nil, err
	}
	if err := store.SavePage(r.Context(), s.app.DB, p); err != nil {
		return nil, err
	}
	s.app.Audit(r, action, AuditOptions{Target: s.target, TargetID: p.ID,
		Detail: map[string]any{"name": p.Name, "default": p.IsDefault, "profiles": p.Profiles}})
	return s.summarize(*p), nil
}

func (s arranged) delete(r *http.Request) (any, error) {
	p, _, err := s.find(r)
	if err != nil {
		return nil, err
	}
	if err := store.DeletePage(r.Context(), s.app.DB, s.kind, p.ID); err != nil {
		return nil, err
	}
	s.app.Audit(r, s.deleted, AuditOptions{Target: s.target, TargetID: p.ID, Detail: map[string]any{"name": p.Name}})
	return nil, nil
}

// describePage sets what every kind of page has.
func describePage(p *store.Page, name string, description *string, isDefault bool, profiles []string) {
	p.Name, p.Description, p.IsDefault, p.Profiles = strings.TrimSpace(name), description, isDefault, profiles
	if p.Profiles == nil {
		p.Profiles = []string{}
	}
}
