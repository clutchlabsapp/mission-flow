package app

import (
	"net/http"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/forms"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// Home pages are what people see first: a layout of columns holding views,
// dashboards, public forms and new-record forms. Administrators build them
// and give each profile one; everyone else sees the default.
func (a *App) homeRoutes(router *api.Router) {
	pages := arranged{app: a, kind: store.PageHome, missing: api.Fail(http.StatusNotFound, "Home page not found"),
		target: "homePage", created: store.AuditHomePageCreated, updated: store.AuditHomePageUpdated, deleted: store.AuditHomePageDeleted,
		summarize: summarizeHomePage, apply: a.applyHomePageInput}
	router.Handle("GET /api/home", a.myHome)
	router.Handle("GET /api/admin/home-pages", pages.list)
	router.Handle("POST /api/admin/home-pages", pages.create)
	router.Handle("GET /api/admin/home-pages/{id}", pages.show)
	router.Handle("PATCH /api/admin/home-pages/{id}", pages.update)
	router.Handle("DELETE /api/admin/home-pages/{id}", pages.delete)
}

type homePageSummary struct {
	ID          string             `json:"id"`
	Name        string             `json:"name"`
	Description *string            `json:"description,omitempty"`
	Layout      string             `json:"layout"`
	Regions     [][]store.HomeItem `json:"regions"`
	IsDefault   bool               `json:"isDefault"`
	Profiles    []string           `json:"profiles"`
	UpdatedAt   *api.Time          `json:"updatedAt,omitempty"`
}

func summarizeHomePage(p store.Page) any {
	return homePageSummary{ID: p.ID, Name: p.Name, Description: p.Description, Layout: p.Layout, Regions: p.Regions,
		IsDefault: p.IsDefault, Profiles: p.Profiles, UpdatedAt: api.TimeOf(p.UpdatedAt)}
}

type homePageInput struct {
	Name        string             `json:"name"`
	Description *string            `json:"description"`
	Layout      string             `json:"layout"`
	Regions     [][]store.HomeItem `json:"regions"`
	IsDefault   bool               `json:"isDefault"`
	Profiles    []string           `json:"profiles"`
}

// applyHomePageInput reads and checks a page. Each item must name something
// that exists; who may see it is decided whenever someone opens the page.
func (a *App) applyHomePageInput(r *http.Request, _ *auth.Context, p *store.Page) error {
	var input homePageInput
	if err := api.DecodeRequired(r, &input, "name", "layout", "regions"); err != nil {
		return err
	}
	if strings.TrimSpace(input.Name) == "" {
		return api.Fail(http.StatusBadRequest, "A home page needs a name")
	}
	if store.HomeColumns(input.Layout) == 0 {
		return api.Fail(http.StatusBadRequest, "Unknown layout '"+input.Layout+"'")
	}
	ctx := r.Context()
	for _, region := range input.Regions {
		for _, item := range region {
			exists, err := a.homeItemExists(r, item)
			if err != nil {
				return err
			}
			if !exists {
				return api.Fail(http.StatusBadRequest, "The page names a "+homeItemNoun(item.Type)+" that does not exist")
			}
		}
	}
	for _, id := range input.Profiles {
		profile, err := store.ProfileByID(ctx, a.DB, id)
		if err != nil {
			return err
		}
		if profile == nil {
			return api.Fail(http.StatusBadRequest, "The page names a profile that does not exist")
		}
	}
	p.Layout, p.Regions = input.Layout, input.Regions
	describePage(p, input.Name, input.Description, input.IsDefault, input.Profiles)
	return nil
}

func homeItemNoun(t store.HomeItemType) string {
	switch t {
	case store.HomeNewRecord:
		return "object"
	default:
		return string(t)
	}
}

func (a *App) homeItemExists(r *http.Request, item store.HomeItem) (bool, error) {
	ctx := r.Context()
	switch item.Type {
	case store.HomeView:
		v, err := store.ViewByID(ctx, a.DB, item.Ref)
		return v != nil, err
	case store.HomeDashboard:
		b, err := store.DashboardByID(ctx, a.DB, item.Ref)
		return b != nil, err
	case store.HomeForm:
		f, err := forms.ByID(ctx, a.DB, item.Ref)
		return f != nil, err
	case store.HomeNewRecord:
		s, err := store.Schema(ctx, a.DB, item.Ref)
		return s != nil, err
	}
	return false, nil
}

// homeItemOut is an item as the person opening the page sees it, with what
// the browser needs to draw it.
type homeItemOut struct {
	Type store.HomeItemType `json:"type"`
	Ref  string             `json:"ref"`
	Rows int                `json:"rows,omitempty"`
	// Name is the title to show: the item's own, or what it names.
	Name string `json:"name"`
	// Object is a view's object, or the object a new record is of.
	Object string `json:"object,omitempty"`
	// Slug is a form's address.
	Slug string `json:"slug,omitempty"`
}

type homeOut struct {
	ID      string          `json:"id"`
	Name    string          `json:"name"`
	Layout  string          `json:"layout"`
	Regions [][]homeItemOut `json:"regions"`
}

// myHome is the caller's home page, holding only what they may see. Nil
// when there is no page for them. Whoever sets up home pages can ask for any
// with ?page=, to see it before giving it to anyone.
func (a *App) myHome(r *http.Request) (any, error) {
	caller, err := auth.Require(r)
	if err != nil {
		return nil, err
	}
	var p *store.Page
	if id := r.URL.Query().Get("page"); id != "" {
		if !caller.Can(meta.AdminLook) {
			return nil, errForbidden
		}
		if p, err = store.PageByID(r.Context(), a.DB, store.PageHome, id); err == nil && p == nil {
			err = api.Fail(http.StatusNotFound, "Home page not found")
		}
	} else {
		p, err = store.PageFor(r.Context(), a.DB, store.PageHome, caller.ProfileID)
	}
	if err != nil || p == nil {
		return nil, err
	}
	out := homeOut{ID: p.ID, Name: p.Name, Layout: p.Layout, Regions: make([][]homeItemOut, len(p.Regions))}
	for i, region := range p.Regions {
		out.Regions[i] = []homeItemOut{}
		for _, item := range region {
			shown, err := a.homeItemFor(r, caller, item)
			if err != nil {
				return nil, err
			}
			if shown != nil {
				out.Regions[i] = append(out.Regions[i], *shown)
			}
		}
	}
	return out, nil
}

// homeItemFor is an item as the caller sees it, or nil when they may not.
func (a *App) homeItemFor(r *http.Request, caller *auth.Context, item store.HomeItem) (*homeItemOut, error) {
	ctx := r.Context()
	out := homeItemOut{Type: item.Type, Ref: item.Ref, Rows: item.Rows}
	switch item.Type {
	case store.HomeView:
		v, err := store.ViewByID(ctx, a.DB, item.Ref)
		if err != nil {
			return nil, err
		}
		if open, err := a.canOpenView(ctx, v, caller); err != nil || !open {
			return nil, err
		}
		out.Name, out.Object = v.Name, v.ObjectAPIName
	case store.HomeDashboard:
		b, err := store.DashboardByID(ctx, a.DB, item.Ref)
		if err != nil || b == nil || !sharedWith(caller, b.Visibility, b.VisibleToProfiles, b.CreatedBy) {
			return nil, err
		}
		out.Name = b.Name
	case store.HomeForm:
		f, err := forms.ByID(ctx, a.DB, item.Ref)
		if err != nil || f == nil || !f.IsActive {
			return nil, err
		}
		out.Name, out.Slug = f.Name, f.Slug
	case store.HomeNewRecord:
		s, err := store.Schema(ctx, a.DB, item.Ref)
		if err != nil || s == nil || !caller.Object(s.APIName).Create {
			return nil, err
		}
		out.Name, out.Object = "New "+s.Label, s.APIName
	default:
		return nil, nil
	}
	if item.Title != nil {
		out.Name = *item.Title
	}
	return &out, nil
}
