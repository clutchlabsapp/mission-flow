package app

import (
	"context"
	"net/http"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/must"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

type sidebarSummary struct {
	ID          string           `json:"id"`
	Name        string           `json:"name"`
	Description *string          `json:"description,omitempty"`
	Groups      []store.NavGroup `json:"groups"`
	IsDefault   bool             `json:"isDefault"`
	Profiles    []string         `json:"profiles"`
	UpdatedAt   *api.Time        `json:"updatedAt,omitempty"`
}

func summarizeSidebar(p store.Page) sidebarSummary {
	return sidebarSummary{ID: p.ID, Name: p.Name, Description: p.Description, Groups: p.Groups, IsDefault: p.IsDefault,
		Profiles: p.Profiles, UpdatedAt: api.TimeOf(p.UpdatedAt)}
}

func (a *App) listSidebars(r *http.Request) (any, error) {
	if _, err := auth.RequireType(r, meta.AdminLook); err != nil {
		return nil, err
	}
	pages, err := store.Pages(r.Context(), a.DB, store.PageSidebar)
	if err != nil {
		return nil, err
	}
	out := make([]sidebarSummary, len(pages))
	for i, p := range pages {
		out[i] = summarizeSidebar(p)
	}
	return out, nil
}

func (a *App) findSidebar(r *http.Request) (*store.Page, *auth.Context, error) {
	caller, err := auth.RequireType(r, meta.AdminLook)
	if err != nil {
		return nil, nil, err
	}
	p, err := store.PageByID(r.Context(), a.DB, store.PageSidebar, r.PathValue("id"))
	if err == nil && p == nil {
		err = api.Fail(http.StatusNotFound, "Sidebar not found")
	}
	return p, caller, err
}

func (a *App) showSidebar(r *http.Request) (any, error) {
	p, _, err := a.findSidebar(r)
	if err != nil {
		return nil, err
	}
	return summarizeSidebar(*p), nil
}

func (a *App) createSidebar(r *http.Request) (any, error) {
	caller, err := auth.RequireType(r, meta.AdminLook)
	if err != nil {
		return nil, err
	}
	p := store.Page{Kind: store.PageSidebar, CreatedBy: &caller.UserID}
	if err := a.applySidebarInput(r, caller, &p); err != nil {
		return nil, err
	}
	if err := store.SavePage(r.Context(), a.DB, &p); err != nil {
		return nil, err
	}
	a.Audit(r, store.AuditSidebarCreated, AuditOptions{Target: "sidebar", TargetID: p.ID,
		Detail: map[string]any{"name": p.Name, "default": p.IsDefault, "profiles": p.Profiles}})
	return summarizeSidebar(p), nil
}

func (a *App) updateSidebar(r *http.Request) (any, error) {
	p, caller, err := a.findSidebar(r)
	if err != nil {
		return nil, err
	}
	if err := a.applySidebarInput(r, caller, p); err != nil {
		return nil, err
	}
	if err := store.SavePage(r.Context(), a.DB, p); err != nil {
		return nil, err
	}
	a.Audit(r, store.AuditSidebarUpdated, AuditOptions{Target: "sidebar", TargetID: p.ID,
		Detail: map[string]any{"name": p.Name, "default": p.IsDefault, "profiles": p.Profiles}})
	return summarizeSidebar(*p), nil
}

func (a *App) deleteSidebar(r *http.Request) (any, error) {
	p, _, err := a.findSidebar(r)
	if err != nil {
		return nil, err
	}
	if err := store.DeletePage(r.Context(), a.DB, store.PageSidebar, p.ID); err != nil {
		return nil, err
	}
	a.Audit(r, store.AuditSidebarDeleted, AuditOptions{Target: "sidebar", TargetID: p.ID, Detail: map[string]any{"name": p.Name}})
	return nil, nil
}

const maxNavGroups, maxNavGroupItems = 30, 100

type sidebarInput struct {
	Name        string           `json:"name"`
	Description *string          `json:"description"`
	Groups      []store.NavGroup `json:"groups"`
	IsDefault   bool             `json:"isDefault"`
	Profiles    []string         `json:"profiles"`
}

// applySidebarInput reads and checks a sidebar. Each link must be one that
// at least one of the profiles using it can open: its own profiles, or, for
// the default, any profile.
func (a *App) applySidebarInput(r *http.Request, caller *auth.Context, p *store.Page) error {
	var input sidebarInput
	if err := api.DecodeRequired(r, &input, "name", "groups"); err != nil {
		return err
	}
	if strings.TrimSpace(input.Name) == "" {
		return api.Fail(http.StatusBadRequest, "A sidebar needs a name")
	}
	if len(input.Groups) > maxNavGroups {
		return api.Fail(http.StatusBadRequest, "A sidebar can have up to 30 groups")
	}
	ctx := r.Context()
	all, err := store.Profiles(ctx, a.DB)
	if err != nil {
		return err
	}
	byID := map[string]store.Profile{}
	for _, profile := range all {
		byID[strings.ToUpper(profile.ID)] = profile
	}
	var audience []store.Profile
	for _, id := range input.Profiles {
		profile, ok := byID[strings.ToUpper(id)]
		if !ok {
			return api.Fail(http.StatusBadRequest, "The sidebar names a profile that does not exist")
		}
		audience = append(audience, profile)
	}
	if input.IsDefault {
		audience = all
	}
	readers := make([]*navReader, len(audience))
	for i := range audience {
		readers[i] = a.profileReader(ctx, &audience[i])
	}
	anyone := a.navReader(ctx, arranger(caller))
	for _, g := range input.Groups {
		if len(g.Items) > maxNavGroupItems {
			return api.Fail(http.StatusBadRequest, "A group can have up to 100 links")
		}
		for _, item := range g.Items {
			if item.Type == store.NavRecord {
				return api.Fail(http.StatusBadRequest, "Records can be pinned, but not put in a shared sidebar")
			}
			if item.Type == store.NavLink {
				continue
			}
			ok, err := opens(anyone, readers, item)
			if err != nil {
				return err
			}
			if !ok {
				return a.cannotOpen(ctx, len(readers) > 0, item)
			}
		}
	}
	p.Name, p.Description, p.Groups = strings.TrimSpace(input.Name), input.Description, input.Groups
	p.IsDefault, p.Profiles = input.IsDefault, input.Profiles
	if p.Profiles == nil {
		p.Profiles = []string{}
	}
	return nil
}

// opens is whether any of readers can open an item; with no readers, whether
// it exists at all.
func opens(anyone *navReader, readers []*navReader, item store.NavItem) (bool, error) {
	if len(readers) == 0 {
		link, err := anyone.link(item)
		return link != nil, err
	}
	for _, reader := range readers {
		link, err := reader.link(item)
		if err != nil || link != nil {
			return link != nil, err
		}
	}
	return false, nil
}

// cannotOpen says why a link can't be in a sidebar.
func (a *App) cannotOpen(ctx context.Context, forProfiles bool, item store.NavItem) error {
	s, err := store.Schema(ctx, a.DB, item.Ref)
	if err != nil {
		return err
	}
	refuse := func(why string) error { return api.Fail(http.StatusBadRequest, why) }
	switch {
	case item.Type == store.NavObject && s == nil:
		return refuse("There is no object '" + item.Ref + "'")
	case item.Type == store.NavObject:
		return refuse("None of the profiles using this sidebar can read " + s.LabelPlural)
	case forProfiles:
		return refuse("The sidebar names a " + string(item.Type) + " that none of its profiles can open, or that was deleted")
	default:
		return refuse("The sidebar names a " + string(item.Type) + " that does not exist")
	}
}

// sidebarOption is a link the builder can offer, with the profiles whose
// people can open it. An object no profile can read is not offered.
type sidebarOption struct {
	navLink
	Profiles []string `json:"profiles"`
}

type sidebarOptionsOut struct {
	Options []sidebarOption `json:"options"`
	// Standard is the sidebar everyone has until one is set up, to start from.
	Standard []store.NavGroup `json:"standard"`
}

// sidebarOptions is everything a sidebar can link to, and who can open each.
func (a *App) sidebarOptions(r *http.Request) (any, error) {
	caller, err := auth.RequireType(r, meta.AdminLook)
	if err != nil {
		return nil, err
	}
	ctx := r.Context()
	// Whoever arranges sidebars may not read every object themselves.
	everything := a.navReader(ctx, arranger(caller))
	links, err := everything.options()
	if err != nil {
		return nil, err
	}
	profiles, err := store.Profiles(ctx, a.DB)
	if err != nil {
		return nil, err
	}
	who := map[string][]string{}
	for i := range profiles {
		theirs, err := a.profileReader(ctx, &profiles[i]).options()
		if err != nil {
			return nil, err
		}
		for _, l := range theirs {
			key := string(l.Type) + ":" + l.Ref
			who[key] = append(who[key], profiles[i].ID)
		}
	}
	out := sidebarOptionsOut{Options: []sidebarOption{}}
	for _, l := range links {
		holders := who[string(l.Type)+":"+l.Ref]
		if l.Type == store.NavObject && len(holders) == 0 {
			continue
		}
		if holders == nil {
			holders = []string{}
		}
		out.Options = append(out.Options, sidebarOption{navLink: l, Profiles: holders})
	}
	out.Standard = must.Get(everything.standard()) // all it reads was read above
	return out, nil
}
