package app

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"sort"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/forms"
	"github.com/clutchlabsapp/mission-flow/server/internal/help"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/pluginrun"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// The sidebar: each profile's groups of links, which administrators can
// arrange, and the pages each person pins above them. Every link is checked
// against the person looking, so nobody sees a link they could not open.
func (a *App) navRoutes(router *api.Router) {
	router.Handle("GET /api/nav", a.myNav)
	router.Handle("PUT /api/nav/pins", a.savePins)
	router.Handle("GET /api/admin/profiles/{id}/nav", a.profileNav)
	router.Handle("PUT /api/admin/profiles/{id}/nav", a.saveProfileNav)
	router.Handle("DELETE /api/admin/profiles/{id}/nav", a.resetProfileNav)
}

// navLink is a sidebar link as one person sees it. To is a path in the app;
// Href an address opened in a new tab.
type navLink struct {
	Type  store.NavItemType `json:"type"`
	Ref   string            `json:"ref"`
	Title string            `json:"title"`
	To    string            `json:"to,omitempty"`
	Href  string            `json:"href,omitempty"`
}

type navGroupOut struct {
	Title string    `json:"title"`
	Items []navLink `json:"items"`
}

var navPageTitles = map[string]string{"home": "Home", "views": "Views", "dashboards": "Dashboards", "help": "Help"}
var navPagePaths = map[string]string{"home": "/", "views": "/views", "dashboards": "/dashboards", "help": "/help"}

// navReader resolves links for one person, reading each kind of thing once.
type navReader struct {
	a      *App
	ctx    context.Context
	viewer *auth.Context

	schemas    map[string]meta.ObjectSchema
	ordered    []meta.ObjectSchema
	views      map[string]store.SavedView
	dashboards map[string]store.Dashboard
	forms      map[string]forms.Form
	pages      map[string]help.Page
	screens    []pluginrun.ScreenLink
	loaded     map[string]bool
}

func (a *App) navReader(ctx context.Context, viewer *auth.Context) *navReader {
	return &navReader{a: a, ctx: ctx, viewer: viewer, loaded: map[string]bool{}}
}

// load reads one kind of thing the first time a link needs it.
func (n *navReader) load(kind string) error {
	if n.loaded[kind] {
		return nil
	}
	n.loaded[kind] = true
	switch kind {
	case "objects":
		all, err := store.Schemas(n.ctx, n.a.DB)
		if err != nil {
			return err
		}
		n.schemas = map[string]meta.ObjectSchema{}
		for _, s := range all {
			n.schemas[s.APIName] = s
		}
		// The order the standard sidebar lists them in: by display
		// order, unset last, then by plural label.
		order := func(s meta.ObjectSchema) int {
			if s.DisplayOrder == nil {
				return int(^uint(0) >> 1)
			}
			return *s.DisplayOrder
		}
		sort.SliceStable(all, func(i, j int) bool {
			if order(all[i]) != order(all[j]) {
				return order(all[i]) < order(all[j])
			}
			return all[i].LabelPlural < all[j].LabelPlural
		})
		n.ordered = all
	case "views":
		all, err := store.Views(n.ctx, n.a.DB, "")
		if err != nil {
			return err
		}
		n.views = map[string]store.SavedView{}
		for _, v := range all {
			n.views[strings.ToUpper(v.ID)] = v
		}
	case "dashboards":
		all, err := store.Dashboards(n.ctx, n.a.DB)
		if err != nil {
			return err
		}
		n.dashboards = map[string]store.Dashboard{}
		for _, b := range all {
			n.dashboards[strings.ToUpper(b.ID)] = b
		}
	case "forms":
		all, err := forms.List(n.ctx, n.a.DB)
		if err != nil {
			return err
		}
		n.forms = map[string]forms.Form{}
		for _, f := range all {
			n.forms[strings.ToUpper(f.ID)] = f
		}
	case "help":
		all, err := help.All(n.ctx, n.a.DB)
		if err != nil {
			return err
		}
		n.pages = map[string]help.Page{}
		for _, p := range all {
			n.pages[strings.ToUpper(p.ID)] = p
		}
	case "screens":
		if n.a.Plugins == nil {
			return nil
		}
		links, err := n.a.Plugins.ScreenLinks(n.ctx, n.viewer)
		if err != nil {
			return err
		}
		n.screens = links
	}
	return nil
}

// link is an item as the viewer sees it, or nil when they may not open it
// or it is gone.
func (n *navReader) link(item store.NavItem) (*navLink, error) {
	out := navLink{Type: item.Type, Ref: item.Ref}
	switch item.Type {
	case store.NavPage:
		out.Title, out.To = navPageTitles[item.Ref], navPagePaths[item.Ref]
	case store.NavObject:
		if err := n.load("objects"); err != nil {
			return nil, err
		}
		s, ok := n.schemas[item.Ref]
		if !ok || !n.viewer.Object(s.APIName).Read {
			return nil, nil
		}
		out.Title, out.To = s.LabelPlural, "/o/"+s.APIName
	case store.NavRecord:
		if err := n.load("objects"); err != nil {
			return nil, err
		}
		object, id, _ := strings.Cut(item.Ref, "/")
		s, ok := n.schemas[object]
		if !ok || !n.viewer.Object(s.APIName).Read {
			return nil, nil
		}
		record, err := n.a.newRecordService(n.viewer).Get(n.ctx, s, id)
		var abort api.Abort
		if errors.As(err, &abort) {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}
		out.Title, out.To = meta.DisplayString(record.Data[s.NameField]), "/o/"+s.APIName+"/"+record.ID
		if out.Title == "" {
			out.Title = s.Label
		}
	case store.NavView:
		if err := n.load("views"); err != nil {
			return nil, err
		}
		v, ok := n.views[item.Ref]
		if !ok || !viewVisible(v, n.viewer) || !viewReadable(v.Definition, n.viewer) {
			return nil, nil
		}
		out.Title, out.To = v.Name, "/views/"+v.ID
	case store.NavDashboard:
		if err := n.load("dashboards"); err != nil {
			return nil, err
		}
		b, ok := n.dashboards[item.Ref]
		if !ok || !sharedWith(n.viewer, b.Visibility, b.VisibleToProfiles, b.CreatedBy) {
			return nil, nil
		}
		out.Title, out.To = b.Name, "/dashboards/"+b.ID
	case store.NavForm:
		if err := n.load("forms"); err != nil {
			return nil, err
		}
		f, ok := n.forms[item.Ref]
		if !ok || !f.IsActive {
			return nil, nil
		}
		// A form's page has no sidebar, so it opens in a tab of its own.
		out.Title, out.Href = f.Name, "/f/"+url.PathEscape(f.Slug)
	case store.NavHelp:
		if err := n.load("help"); err != nil {
			return nil, err
		}
		p, ok := n.pages[item.Ref]
		if !ok || (p.AdminOnly && !n.viewer.IsAdmin) {
			return nil, nil
		}
		out.Title, out.To = p.Title, "/help/"+p.Slug
	case store.NavScreen:
		if err := n.load("screens"); err != nil {
			return nil, err
		}
		for _, s := range n.screens {
			if s.Plugin+"/"+s.Screen == item.Ref {
				out.Title, out.To = s.Title, "/p/"+s.Plugin+"/"+s.Screen
			}
		}
		if out.To == "" {
			return nil, nil
		}
	case store.NavLink:
		out.Href = item.Ref
	default:
		return nil, nil
	}
	if item.Title != nil {
		out.Title = *item.Title
	}
	return &out, nil
}

// standard is the sidebar a profile has until an administrator arranges
// one: home, the objects marked for navigation, plugin screens, then views,
// dashboards and help.
func (n *navReader) standard() ([]store.NavGroup, error) {
	if err := n.load("objects"); err != nil {
		return nil, err
	}
	if err := n.load("screens"); err != nil {
		return nil, err
	}
	page := func(ref string) store.NavItem { return store.NavItem{Type: store.NavPage, Ref: ref} }
	objects := []store.NavItem{}
	for _, s := range n.ordered {
		if s.ShowInNavigation && n.viewer.Object(s.APIName).Read {
			objects = append(objects, store.NavItem{Type: store.NavObject, Ref: s.APIName})
		}
	}
	screens := []store.NavItem{}
	for _, s := range n.screens {
		screens = append(screens, store.NavItem{Type: store.NavScreen, Ref: s.Plugin + "/" + s.Screen})
	}
	groups := []store.NavGroup{}
	for _, g := range []store.NavGroup{
		{Items: []store.NavItem{page("home")}},
		{Title: "Objects", Items: objects},
		{Title: "Plugins", Items: screens},
		{Title: "Analyze", Items: []store.NavItem{page("views"), page("dashboards"), page("help")}},
	} {
		if len(g.Items) > 0 {
			groups = append(groups, g)
		}
	}
	return groups, nil
}

// groups are the links the viewer may open, leaving out groups with none.
func (n *navReader) groups(groups []store.NavGroup) ([]navGroupOut, error) {
	out := []navGroupOut{}
	for _, g := range groups {
		links, err := n.links(g.Items)
		if err != nil {
			return nil, err
		}
		if len(links) > 0 {
			out = append(out, navGroupOut{Title: g.Title, Items: links})
		}
	}
	return out, nil
}

func (n *navReader) links(items []store.NavItem) ([]navLink, error) {
	out := []navLink{}
	for _, item := range items {
		link, err := n.link(item)
		if err != nil {
			return nil, err
		}
		if link != nil {
			out = append(out, *link)
		}
	}
	return out, nil
}

type myNavOut struct {
	Groups []navGroupOut `json:"groups"`
	Pins   []navLink     `json:"pins"`
}

// myNav is the caller's sidebar: their profile's, or the standard one, and
// their pins.
func (a *App) myNav(r *http.Request) (any, error) {
	caller, err := auth.Require(r)
	if err != nil {
		return nil, err
	}
	reader := a.navReader(r.Context(), caller)
	var groups []store.NavGroup
	if caller.ProfileID != nil {
		if groups, err = store.ProfileNav(r.Context(), a.DB, *caller.ProfileID); err != nil {
			return nil, err
		}
	}
	if groups == nil {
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
	return a.navReader(r.Context(), caller).links(pins)
}

// profileViewer is someone with the profile and no more: how the profile's
// people see the sidebar.
func profileViewer(p *store.Profile) *auth.Context {
	id := p.ID
	return &auth.Context{ProfileID: &id, Permissions: p.Permissions}
}

type profileNavOut struct {
	// Custom is false while the profile has the standard sidebar.
	Custom bool             `json:"custom"`
	Groups []store.NavGroup `json:"groups"`
	// Options is everything the profile's people may open, for the
	// builder to offer. Objects they cannot read are not among them.
	Options []navLink `json:"options"`
}

// profileNav is a profile's sidebar for the builder, and what can go in it.
func (a *App) profileNav(r *http.Request) (any, error) {
	p, err := a.findProfile(r)
	if err != nil {
		return nil, err
	}
	reader := a.navReader(r.Context(), profileViewer(p))
	out := profileNavOut{}
	if out.Groups, err = store.ProfileNav(r.Context(), a.DB, p.ID); err != nil {
		return nil, err
	}
	out.Custom = out.Groups != nil
	if !out.Custom {
		if out.Groups, err = reader.standard(); err != nil {
			return nil, err
		}
	}
	if out.Options, err = reader.options(); err != nil {
		return nil, err
	}
	return out, nil
}

// options are all the links the viewer could have, for the builder.
func (n *navReader) options() ([]navLink, error) {
	items := []store.NavItem{}
	for _, page := range store.NavPages {
		items = append(items, store.NavItem{Type: store.NavPage, Ref: page})
	}
	for _, kind := range []string{"objects", "views", "dashboards", "forms", "help", "screens"} {
		if err := n.load(kind); err != nil {
			return nil, err
		}
	}
	for _, s := range n.ordered {
		items = append(items, store.NavItem{Type: store.NavObject, Ref: s.APIName})
	}
	add := func(kind store.NavItemType, ids []string) {
		sort.Strings(ids)
		for _, id := range ids {
			items = append(items, store.NavItem{Type: kind, Ref: id})
		}
	}
	add(store.NavView, keys(n.views))
	add(store.NavDashboard, keys(n.dashboards))
	add(store.NavForm, keys(n.forms))
	add(store.NavHelp, keys(n.pages))
	for _, s := range n.screens {
		items = append(items, store.NavItem{Type: store.NavScreen, Ref: s.Plugin + "/" + s.Screen})
	}
	links, err := n.links(items)
	if err != nil {
		return nil, err
	}
	// Within each kind, by title, so the builder's lists read in order.
	rank := map[store.NavItemType]int{}
	for i, kind := range []store.NavItemType{store.NavPage, store.NavObject, store.NavView, store.NavDashboard, store.NavForm, store.NavHelp, store.NavScreen} {
		rank[kind] = i
	}
	sort.SliceStable(links, func(i, j int) bool {
		if links[i].Type != links[j].Type {
			return rank[links[i].Type] < rank[links[j].Type]
		}
		if links[i].Type == store.NavPage || links[i].Type == store.NavObject {
			return false
		}
		return strings.ToLower(links[i].Title) < strings.ToLower(links[j].Title)
	})
	return links, nil
}

func keys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

const maxNavGroups, maxNavGroupItems = 30, 100

// saveProfileNav sets a profile's sidebar. Every link must be one the
// profile's people can open.
func (a *App) saveProfileNav(r *http.Request) (any, error) {
	p, err := a.findProfile(r)
	if err != nil {
		return nil, err
	}
	var body struct {
		Groups []store.NavGroup `json:"groups"`
	}
	if err := api.DecodeRequired(r, &body); err != nil {
		return nil, err
	}
	if len(body.Groups) > maxNavGroups {
		return nil, api.Fail(http.StatusBadRequest, "A sidebar can have up to 30 groups")
	}
	reader := a.navReader(r.Context(), profileViewer(p))
	for _, g := range body.Groups {
		if len(g.Items) > maxNavGroupItems {
			return nil, api.Fail(http.StatusBadRequest, "A group can have up to 100 links")
		}
		for _, item := range g.Items {
			if item.Type == store.NavRecord {
				return nil, api.Fail(http.StatusBadRequest, "Records can be pinned, but not put in a profile's sidebar")
			}
			link, err := reader.link(item)
			if err != nil {
				return nil, err
			}
			if link == nil {
				return nil, api.Fail(http.StatusBadRequest, a.cannotOpen(r.Context(), p, item))
			}
		}
	}
	if err := store.SaveProfileNav(r.Context(), a.DB, p.ID, body.Groups); err != nil {
		return nil, err
	}
	a.Audit(r, store.AuditProfileNavUpdated, AuditOptions{Target: "profile", TargetID: p.ID,
		Detail: map[string]any{"name": p.Name, "groups": len(body.Groups)}})
	return a.profileNav(r)
}

// cannotOpen says why a profile's people cannot have a link.
func (a *App) cannotOpen(ctx context.Context, p *store.Profile, item store.NavItem) string {
	if item.Type == store.NavObject {
		if s, err := store.Schema(ctx, a.DB, item.Ref); err == nil && s != nil {
			return p.Name + " can't read " + s.LabelPlural + ", so it can't be in their sidebar"
		}
		return "There is no object '" + item.Ref + "'"
	}
	return "The sidebar names a " + string(item.Type) + " that " + p.Name + " can't open, or that was deleted"
}

// resetProfileNav gives a profile the standard sidebar again.
func (a *App) resetProfileNav(r *http.Request) (any, error) {
	p, err := a.findProfile(r)
	if err != nil {
		return nil, err
	}
	if err := store.ResetProfileNav(r.Context(), a.DB, p.ID); err != nil {
		return nil, err
	}
	a.Audit(r, store.AuditProfileNavReset, AuditOptions{Target: "profile", TargetID: p.ID, Detail: map[string]any{"name": p.Name}})
	return a.profileNav(r)
}
