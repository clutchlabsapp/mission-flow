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
	"github.com/clutchlabsapp/mission-flow/server/internal/must"
	"github.com/clutchlabsapp/mission-flow/server/internal/pluginrun"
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
		page := navPages[item.Ref]
		out.Title, out.To, out.TitleKey = page.Title, page.Path, page.Key
		// Form entries is for those who may see some form's entries.
		if item.Ref == "entries" {
			if err := n.load("forms"); err != nil {
				return nil, err
			}
			some := false
			for _, f := range n.forms {
				// A profile is in no group, so its rules never match: ask
				// instead whether any form lets groups in at all.
				some = some || f.EntriesOpenTo(n.viewer) || (n.profile && f.SharesWithGroups())
			}
			if !some {
				return nil, nil
			}
		}
	case store.NavObject:
		if err := n.load("objects"); err != nil {
			return nil, err
		}
		s, ok := n.schemas[item.Ref]
		if !ok || !n.viewer.Object(s.APIName).Read {
			return nil, nil
		}
		out.Title, out.To = say(n.words, objectRoot(s.APIName)+".labelPlural", s.LabelPlural), "/o/"+s.APIName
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
			out.Title = say(n.words, objectRoot(s.APIName)+".label", s.Label)
		}
	case store.NavView:
		if err := n.load("views"); err != nil {
			return nil, err
		}
		v, ok := n.views[item.Ref]
		if !ok {
			return nil, nil
		}
		if open, err := n.a.canOpenView(n.ctx, &v, n.viewer); err != nil || !open {
			return nil, err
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
		if !ok || (p.AdminOnly && !n.viewer.HoldsAdmin()) {
			return nil, nil
		}
		out.Title, out.To = p.Title, "/help/"+p.Slug
	case store.NavScreen:
		if err := n.load("screens"); err != nil {
			return nil, err
		}
		for _, s := range n.screens {
			if s.Plugin+"/"+s.Screen == item.Ref {
				out.Title, out.To = say(n.words, screenKey(pluginRoot(s.Plugin), s.Screen), s.Title), "/p/"+s.Plugin+"/"+s.Screen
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
		// A name someone typed into the sidebar is their own wording, so
		// there is no catalog key to render it from.
		out.TitleKey = ""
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
