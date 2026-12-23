package app

import (
	"context"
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

// navLink is a sidebar link as one person sees it. To is a path in the app;
// Href an address opened in a new tab. TitleKey, when set, names a title the
// app itself wrote, which the web renders in the person's language; a title
// with no key is a name someone gave a thing, and is shown as typed.
type navLink struct {
	Type     store.NavItemType `json:"type"`
	Ref      string            `json:"ref"`
	Title    string            `json:"title"`
	TitleKey string            `json:"titleKey,omitempty"`
	To       string            `json:"to,omitempty"`
	Href     string            `json:"href,omitempty"`
}

type navGroupOut struct {
	Title    string    `json:"title"`
	TitleKey string    `json:"titleKey,omitempty"`
	Items    []navLink `json:"items"`
}

// navPages are the sidebar's own pages: what each is called, where it opens,
// and the key for the name the app uses. Title is the English a sidebar
// editor edits; Key is what gets rendered when the person reads another
// language.
type navPage struct {
	Title string
	Path  string
	Key   string
}

var navPages = map[string]navPage{
	"home":       {Title: "Home", Path: "/", Key: "nav.page.home"},
	"entries":    {Title: "Form entries", Path: "/entries", Key: "nav.page.entries"},
	"views":      {Title: "Views", Path: "/views", Key: "nav.page.views"},
	"dashboards": {Title: "Dashboards", Path: "/dashboards", Key: "nav.page.dashboards"},
	"help":       {Title: "Help", Path: "/help", Key: "nav.page.help"},
}

// navReader resolves links for one person, reading each kind of thing once.
type navReader struct {
	a      *App
	ctx    context.Context
	viewer *auth.Context
	// profile is set when the reader stands for a profile rather than a
	// person. Entry access belongs to user groups, and a group's people can
	// hold any profile, so a profile's people may reach the entries page even
	// though the profile itself is in no group.
	profile bool
	// Words is the language this person asked to read. It is empty for an
	// administrator building a sidebar, where the names as typed are what
	// they have to match on.
	words map[string]string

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
		n.views = byID(all, func(v store.SavedView) string { return v.ID })
	case "dashboards":
		all, err := store.Dashboards(n.ctx, n.a.DB)
		if err != nil {
			return err
		}
		n.dashboards = byID(all, func(b store.Dashboard) string { return b.ID })
	case "forms":
		all, err := forms.List(n.ctx, n.a.DB)
		if err != nil {
			return err
		}
		n.forms = byID(all, func(f forms.Form) string { return f.ID })
	case "help":
		all, err := help.All(n.ctx, n.a.DB)
		if err != nil {
			return err
		}
		n.pages = byID(all, func(p help.Page) string { return p.ID })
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
	opens, err := n.resolve(&out)
	if err != nil || !opens {
		return nil, err
	}
	if item.Title != nil {
		out.Title = *item.Title
		// A name someone typed into the sidebar is their own wording, so
		// there is no catalog key to render it from.
		out.TitleKey = ""
	}
	return &out, nil
}

// resolve fills in what a link is called and where it goes, from its type
// and what it names. It is false when the viewer may not open it.
func (n *navReader) resolve(out *navLink) (bool, error) {
	switch out.Type {
	case store.NavPage:
		return n.pageLink(out)
	case store.NavObject:
		return n.objectLink(out)
	case store.NavRecord:
		return n.recordLink(out)
	case store.NavView:
		return n.viewLink(out)
	case store.NavDashboard:
		return n.dashboardLink(out)
	case store.NavForm:
		return n.formLink(out)
	case store.NavHelp:
		return n.helpLink(out)
	case store.NavScreen:
		return n.screenLink(out)
	case store.NavLink:
		out.Href = out.Ref
		return true, nil
	}
	return false, nil
}

func (n *navReader) pageLink(out *navLink) (bool, error) {
	page := navPages[out.Ref]
	out.Title, out.To, out.TitleKey = page.Title, page.Path, page.Key
	if out.Ref != "entries" {
		return true, nil
	}
	// Form entries is for those who may see some form's entries.
	if err := n.load("forms"); err != nil {
		return false, err
	}
	for _, f := range n.forms {
		// A profile is in no group, so its rules never match: ask
		// instead whether any form lets groups in at all.
		if f.EntriesOpenTo(n.viewer) || (n.profile && f.SharesWithGroups()) {
			return true, nil
		}
	}
	return false, nil
}

// readable is an object the viewer may read, by its API name.
func (n *navReader) readable(object string) (schema meta.ObjectSchema, ok bool, err error) {
	if err := n.load("objects"); err != nil {
		return schema, false, err
	}
	schema, ok = n.schemas[object]
	return schema, ok && n.viewer.Object(schema.APIName).Read, nil
}

func (n *navReader) objectLink(out *navLink) (bool, error) {
	s, ok, err := n.readable(out.Ref)
	if err != nil || !ok {
		return false, err
	}
	out.Title, out.To = say(n.words, objectRoot(s.APIName)+".labelPlural", s.LabelPlural), "/o/"+s.APIName
	return true, nil
}

func (n *navReader) recordLink(out *navLink) (bool, error) {
	object, id, _ := strings.Cut(out.Ref, "/")
	s, ok, err := n.readable(object)
	if err != nil || !ok {
		return false, err
	}
	record, err := n.a.newRecordService(n.viewer).Get(n.ctx, s, id)
	if api.IsAbort(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	out.Title, out.To = meta.DisplayString(record.Data[s.NameField]), "/o/"+s.APIName+"/"+record.ID
	if out.Title == "" {
		out.Title = say(n.words, objectRoot(s.APIName)+".label", s.Label)
	}
	return true, nil
}

func (n *navReader) viewLink(out *navLink) (bool, error) {
	if err := n.load("views"); err != nil {
		return false, err
	}
	v, ok := n.views[out.Ref]
	if !ok {
		return false, nil
	}
	out.Title, out.To = v.Name, "/views/"+v.ID
	return n.a.canOpenView(n.ctx, &v, n.viewer)
}

func (n *navReader) dashboardLink(out *navLink) (bool, error) {
	if err := n.load("dashboards"); err != nil {
		return false, err
	}
	b, ok := n.dashboards[out.Ref]
	out.Title, out.To = b.Name, "/dashboards/"+b.ID
	return ok && sharedWith(n.viewer, b.Visibility, b.VisibleToProfiles, b.CreatedBy), nil
}

func (n *navReader) formLink(out *navLink) (bool, error) {
	if err := n.load("forms"); err != nil {
		return false, err
	}
	f, ok := n.forms[out.Ref]
	// A form's page has no sidebar, so it opens in a tab of its own.
	out.Title, out.Href = f.Name, "/f/"+url.PathEscape(f.Slug)
	return ok && f.IsActive, nil
}

func (n *navReader) helpLink(out *navLink) (bool, error) {
	if err := n.load("help"); err != nil {
		return false, err
	}
	p, ok := n.pages[out.Ref]
	out.Title, out.To = p.Title, "/help/"+p.Slug
	return ok && (!p.AdminOnly || n.viewer.HoldsAdmin()), nil
}

func (n *navReader) screenLink(out *navLink) (bool, error) {
	if err := n.load("screens"); err != nil {
		return false, err
	}
	for _, s := range n.screens {
		if s.Plugin+"/"+s.Screen == out.Ref {
			out.Title, out.To = say(n.words, screenKey(pluginRoot(s.Plugin), s.Screen), s.Title), "/p/"+s.Plugin+"/"+s.Screen
			return true, nil
		}
	}
	return false, nil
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
		{Items: []store.NavItem{page("home"), page("entries")}},
		{Title: "Objects", Key: "nav.group.objects", Items: objects},
		{Title: "Plugins", Key: "nav.group.plugins", Items: screens},
		{Title: "Analyze", Key: "nav.group.analyze", Items: []store.NavItem{page("views"), page("dashboards"), page("help")}},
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
			out = append(out, navGroupOut{Title: g.Title, TitleKey: g.Key, Items: links})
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

// arranger is the caller seeing everything a sidebar could link to, since
// they arrange it for other people. Each person's own sidebar still leaves
// out what they can't open.
func arranger(caller *auth.Context) *auth.Context {
	return &auth.Context{UserID: caller.UserID, Name: caller.Name, ProfileID: caller.ProfileID, IsAdmin: true}
}

// profileReader is someone with the profile and no more: how the profile's
// people see the sidebar. It is marked as a profile, not a person, so the
// entries page is judged by whether any form shares its entries with a group
// at all, since a group's people can hold any profile.
func (a *App) profileReader(ctx context.Context, p *store.Profile) *navReader {
	id := p.ID
	reader := a.navReader(ctx, &auth.Context{ProfileID: &id, Permissions: p.Permissions})
	reader.profile = true
	return reader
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

func byID[T any](list []T, id func(T) string) map[string]T {
	out := make(map[string]T, len(list))
	for _, item := range list {
		out[strings.ToUpper(id(item))] = item
	}
	return out
}

func keys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}
