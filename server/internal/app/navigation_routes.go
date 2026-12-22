package app

import (
	"net/http"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/forms"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

func (a *App) navigationRoutes(router *api.Router) {
	router.Handle("GET /api/navigation", a.navigation)
}

// navigationItem is one named thing the search box can jump to.
type navigationItem struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	ObjectAPIName string `json:"objectApiName,omitempty"`
	Detail        string `json:"detail,omitempty"`
	// CanEdit is whether a view or dashboard may be changed by the caller.
	CanEdit bool `json:"canEdit,omitempty"`
	// NoEntries is a form the caller may edit but not see the entries of.
	NoEntries bool `json:"noEntries,omitempty"`
}

// navigation lists the named pages behind the search box's "go to"
// results: views, dashboards and help pages the caller may open, and for
// admins the users, profiles, groups, home pages, sidebars and fields their
// admin permission types open. Objects and
// plugin screens the web app already has. Each list goes through the same
// checks as the page it leads to, so nothing appears that would not open.
type navigation struct {
	Views      []navigationItem `json:"views"`
	Dashboards []navigationItem `json:"dashboards"`
	Help       []navigationItem `json:"help"`
	Forms      []navigationItem `json:"forms"`
	Users      []navigationItem `json:"users"`
	Profiles   []navigationItem `json:"profiles"`
	Groups     []navigationItem `json:"groups"`
	Fields     []navigationItem `json:"fields"`
	HomePages  []navigationItem `json:"homePages"`
	Sidebars   []navigationItem `json:"sidebars"`
}

func (a *App) navigation(r *http.Request) (any, error) {
	caller, err := auth.Require(r)
	if err != nil {
		return nil, err
	}
	ctx := r.Context()
	out := navigation{
		Views: []navigationItem{}, Dashboards: []navigationItem{}, Help: []navigationItem{},
		Forms: []navigationItem{}, Users: []navigationItem{}, Profiles: []navigationItem{}, Groups: []navigationItem{}, Fields: []navigationItem{},
		HomePages: []navigationItem{}, Sidebars: []navigationItem{},
	}

	views, err := store.Views(ctx, a.DB, "")
	if err != nil {
		return nil, err
	}
	for _, v := range views {
		if open, err := a.canOpenView(ctx, &v, caller); err != nil {
			return nil, err
		} else if open {
			out.Views = append(out.Views, navigationItem{
				ID: v.ID, Name: v.Name, ObjectAPIName: v.ObjectAPIName, CanEdit: summarizeView(v, caller).CanEdit,
			})
		}
	}
	dashboards, err := store.Dashboards(ctx, a.DB)
	if err != nil {
		return nil, err
	}
	for _, b := range dashboards {
		if sharedWith(caller, b.Visibility, b.VisibleToProfiles, b.CreatedBy) {
			out.Dashboards = append(out.Dashboards, navigationItem{ID: b.ID, Name: b.Name, CanEdit: summarizeDashboard(b, caller).CanEdit})
		}
	}
	pages, _, err := a.readableHelp(r)
	if err != nil {
		return nil, err
	}
	for _, p := range pages {
		out.Help = append(out.Help, navigationItem{ID: p.Slug, Name: p.Title})
	}
	all, err := forms.List(ctx, a.DB)
	if err != nil {
		return nil, err
	}
	for _, f := range all {
		// Whoever builds forms may edit one without seeing its entries.
		sees, edits := f.EntriesOpenTo(caller), caller.Can(meta.AdminForms)
		if sees || edits {
			out.Forms = append(out.Forms, navigationItem{ID: f.ID, Name: f.Name, CanEdit: edits, NoEntries: !sees})
		}
	}
	// The rest are Setup's, each for the types that open its page.
	if caller.Can(meta.AdminUsers, meta.AdminProfiles) {
		users, err := store.Users(ctx, a.DB)
		if err != nil {
			return nil, err
		}
		for _, u := range users {
			detail := u.Email
			if !u.IsActive {
				detail += " · inactive"
			}
			out.Users = append(out.Users, navigationItem{ID: u.ID, Name: u.Name, Detail: detail})
		}
	}
	if caller.Can(meta.AdminProfiles) {
		profiles, err := store.Profiles(ctx, a.DB)
		if err != nil {
			return nil, err
		}
		for _, p := range profiles {
			out.Profiles = append(out.Profiles, navigationItem{ID: p.ID, Name: p.Name})
		}
	}
	if caller.Can(meta.AdminUsers) {
		groups, err := store.Groups(ctx, a.DB)
		if err != nil {
			return nil, err
		}
		for _, g := range groups {
			out.Groups = append(out.Groups, navigationItem{ID: g.ID, Name: g.Name})
		}
	}
	if caller.Can(meta.AdminLook) {
		for _, kind := range []store.PageKind{store.PageHome, store.PageSidebar} {
			pages, err := store.Pages(ctx, a.DB, kind)
			if err != nil {
				return nil, err
			}
			into := &out.HomePages
			if kind == store.PageSidebar {
				into = &out.Sidebars
			}
			for _, p := range pages {
				*into = append(*into, navigationItem{ID: p.ID, Name: p.Name})
			}
		}
	}
	if caller.Can(meta.AdminData) {
		schemas, err := store.Schemas(ctx, a.DB)
		if err != nil {
			return nil, err
		}
		for _, schema := range schemas {
			for _, field := range schema.Fields {
				out.Fields = append(out.Fields, navigationItem{
					ID: field.APIName, Name: field.Label, ObjectAPIName: schema.APIName, Detail: string(field.Type),
				})
			}
		}
	}
	return out, nil
}
