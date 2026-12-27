package app

import (
	"net/http"
	"path"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/pluginrun"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// Plugins' public pages: anyone can open one at the address an
// administrator gave it, and one can be the front page that visitors who
// aren't signed in see at /.
func (a *App) sitePageRoutes(router *api.Router) {
	router.Handle("GET /api/admin/plugins/{id}/pages", a.pluginPages)
	router.Handle("PUT /api/admin/plugins/{id}/pages/{page}", a.setPluginPage)
}

// PublicPages answers a visit to a page that is on, and passes anything
// else to next: the app, its files and the API. MissionFlow's own
// addresses always win.
func (a *App) PublicPages(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if (r.Method != http.MethodGet && r.Method != http.MethodHead) || strings.Contains(r.URL.Path, ".") {
			next.ServeHTTP(w, r)
			return
		}
		address := path.Clean("/" + r.URL.Path)
		ctx := r.Context()
		var l *plugins.Loaded
		var page *plugins.Page
		var err error
		front := address == "/"
		if front {
			// Someone signed in gets the app's home, as always.
			if caller, _ := a.sessionCaller(r); caller == nil {
				l, page, err = a.Plugins.FrontPage(ctx)
			}
		} else {
			l, page, err = a.Plugins.PageAt(ctx, strings.TrimSuffix(address, "/"))
		}
		if err != nil {
			a.Log.Error("couldn't look up a public page", "address", address, "error", err)
		}
		if page == nil {
			next.ServeHTTP(w, r)
			return
		}
		a.servePage(w, r, l, page, address, front)
	})
}

func (a *App) servePage(w http.ResponseWriter, r *http.Request, l *plugins.Loaded, page *plugins.Page, address string, front bool) {
	ctx := r.Context()
	headers := w.Header()
	headers.Set("Cache-Control", "no-store")
	headers.Set("X-Frame-Options", "DENY")
	fail := func(status int, message string) {
		headers.Set("Content-Type", "text/plain; charset=utf-8")
		headers.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'; sandbox")
		w.WriteHeader(status)
		w.Write([]byte(message + "\n"))
	}
	if !a.EndpointLimiter.Allow("page " + l.Manifest.ID + " " + page.ID + " address " + a.ClientIP(r)) {
		headers.Set("Retry-After", "60")
		fail(http.StatusTooManyRequests, "Too many visits. Try again in a minute.")
		return
	}
	site := pluginrun.Site{Origin: a.siteOrigin(r), Front: front, Language: pageLanguage(r)}
	if branding, err := store.CurrentBranding(ctx, a.DB); err == nil {
		public := branding.Public()
		site.Name, site.Accent, site.DarkAccent = public.AppName, public.Light.Accent, public.Dark.Accent
		if public.HasLogo {
			site.LogoURL = "/api/branding/logo?v=" + *public.LogoVersion
		}
	}
	if pages, err := a.Plugins.SitePages(ctx, l.Manifest.ID); err == nil {
		for _, p := range pages {
			site.Addresses = append(site.Addresses, p.Address)
		}
	}
	answer, err := a.Plugins.Page(ctx, l, page, pluginrun.NewPageRequest(r, address), site)
	if err != nil {
		status := http.StatusBadGateway
		if failure, ok := err.(api.Abort); ok {
			status = failure.Status
		}
		fail(status, err.Error())
		return
	}
	headers.Set("Content-Type", "text/html; charset=utf-8")
	headers.Set("Content-Security-Policy", answer.Policy)
	w.WriteHeader(answer.Status)
	if r.Method != http.MethodHead {
		w.Write(answer.Body)
	}
}

// pageLanguage is the visitor's language among those MissionFlow comes
// with, for the few words it puts on a page itself.
func pageLanguage(r *http.Request) string {
	for _, part := range strings.Split(r.Header.Get("Accept-Language"), ",") {
		tag, _, _ := strings.Cut(strings.TrimSpace(part), ";")
		base, _, _ := strings.Cut(strings.ToLower(tag), "-")
		switch base {
		case "en", "es", "fr", "zh":
			return base
		}
	}
	return "en"
}

// sitePageView is a page as Setup shows it.
type sitePageView struct {
	plugins.Page
	On bool `json:"on"`
	// At is where it is on, or the plugin's suggestion while it is off.
	At    string `json:"at"`
	Front bool   `json:"front"`
	URL   string `json:"url"`
	// Taken is true when MissionFlow has come to use the address itself.
	Taken bool `json:"taken"`
}

// pluginPages lists an installed plugin's pages, on or off.
func (a *App) pluginPages(r *http.Request) (any, error) {
	p, err := a.installedPluginFor(r, meta.AdminPlugins, meta.AdminOversight)
	if err != nil {
		return nil, err
	}
	on, err := a.Plugins.SitePages(r.Context(), p.PluginID)
	if err != nil {
		return nil, err
	}
	views := []sitePageView{}
	for _, page := range p.Manifest.Pages {
		views = append(views, a.sitePageView(r, page, on))
	}
	return views, nil
}

func (a *App) sitePageView(r *http.Request, page plugins.Page, on []pluginrun.SitePage) sitePageView {
	view := sitePageView{Page: page, At: page.Address}
	for _, s := range on {
		if s.PageID == page.ID {
			view.On, view.At, view.Front = true, s.Address, s.Front
		}
	}
	view.URL = a.siteOrigin(r) + view.At
	view.Taken = plugins.AddressReserved(view.At)
	return view
}

// setPluginPage turns a page on at an address, moves it, makes it the
// front page or not, or turns it off.
func (a *App) setPluginPage(r *http.Request) (any, error) {
	p, err := a.installedPlugin(r)
	if err != nil {
		return nil, err
	}
	var input struct {
		On      bool   `json:"on"`
		Address string `json:"address"`
		Front   bool   `json:"front"`
	}
	if err := api.Decode(r, &input); err != nil {
		return nil, err
	}
	page := p.Manifest.FindPage(r.PathValue("page"))
	if page == nil {
		return nil, api.Fail(http.StatusNotFound, "No such page")
	}
	ctx := r.Context()
	before, err := a.Plugins.SitePages(ctx, p.PluginID)
	if err != nil {
		return nil, err
	}
	was := a.sitePageView(r, *page, before)
	address := strings.TrimSuffix(strings.TrimSpace(input.Address), "/")
	if err := a.Plugins.SetPage(ctx, p.PluginID, page.ID, address, input.On, input.On && input.Front); err != nil {
		return nil, err
	}
	now := sitePageView{Page: *page, On: input.On, At: page.Address, Front: input.On && input.Front}
	if input.On {
		now.At = address
	}
	now.URL, now.Taken = a.siteOrigin(r)+now.At, plugins.AddressReserved(now.At)
	detail := map[string]any{"name": p.Name, "page": page.ID, "address": now.At}
	switch {
	case !now.On && was.On:
		detail["address"] = was.At
		a.Audit(r, store.AuditPluginPageOff, AuditOptions{Target: "plugin", TargetID: p.PluginID, Detail: detail})
	case now.On && (!was.On || now.At != was.At):
		if was.On {
			detail["from"] = was.At
		}
		a.Audit(r, store.AuditPluginPageOn, AuditOptions{Target: "plugin", TargetID: p.PluginID, Detail: detail})
	}
	if now.Front != was.Front {
		detail := map[string]any{"name": p.Name, "page": page.ID, "address": now.At, "front": now.Front}
		a.Audit(r, store.AuditPluginFrontPage, AuditOptions{Target: "plugin", TargetID: p.PluginID, Detail: detail})
	}
	return now, nil
}
