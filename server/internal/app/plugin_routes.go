package app

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/objects"
	"github.com/clutchlabsapp/mission-flow/server/internal/pluginrun"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// Installing plugins from git repositories, for administrators. Choosing a
// release shows what it would add; installing fetches it again and refuses
// if it is no longer the commit that was shown.
func (a *App) pluginRoutes(router *api.Router) {
	router.Handle("GET /api/admin/plugins", a.adminPlugins)
	router.Handle("GET /api/admin/plugin-catalog", a.pluginCatalog)
	router.Handle("GET /api/admin/plugin-updates", a.pluginUpdates)
	router.Handle("POST /api/admin/plugins/check-updates", a.checkPluginUpdates)
	router.Handle("POST /api/admin/plugins/releases", a.pluginReleases)
	router.Handle("POST /api/admin/plugins/preview", a.previewPlugin)
	router.Handle("POST /api/admin/plugins/install", a.installPlugin)
	router.Handle("DELETE /api/admin/plugins/{id}", a.removePlugin)
	router.Handle("PUT /api/admin/plugins/{id}/enabled", a.enablePlugin)
	router.Handle("GET /api/admin/plugins/{id}/sources", a.pluginSources)
	router.Handle("GET /api/admin/plugins/{id}/logs", a.pluginLogs)
	router.Handle("GET /api/admin/plugins/{id}/screens", a.pluginScreenAccess)
	router.Handle("PUT /api/admin/plugins/{id}/screens/{screen}", a.setPluginScreenAccess)
	router.Handle("GET /api/admin/plugins/{id}/access", a.pluginAccess)
	router.Handle("PUT /api/admin/plugins/{id}/access", a.setPluginAccess)
	router.Handle("GET /api/plugin-screens", a.pluginScreens)
	router.Handle("POST /api/plugin-screens/{plugin}/{screen}", a.drawPluginScreen)
}

// pluginScreens are the installed plugins' screens, for the navigation.
func (a *App) pluginScreens(r *http.Request) (any, error) {
	caller, err := auth.Require(r)
	if err != nil {
		return nil, err
	}
	words, err := a.wordsFor(r)
	if err != nil {
		return nil, err
	}
	links, err := a.Plugins.ScreenLinks(r.Context(), caller)
	if err != nil {
		return nil, err
	}
	// A screen's title is words the plugin's author wrote, so it is one of
	// the words an administrator can rewrite. The plugin's name is not: it
	// is the thing an administrator installs by name.
	for i := range links {
		links[i].Title = say(words, screenKey(pluginRoot(links[i].Plugin), links[i].Screen), links[i].Title)
	}
	return links, nil
}

// drawPluginScreen draws a plugin's screen for the caller, first with no
// state and then, as its controls change, with the state and the event.
func (a *App) drawPluginScreen(r *http.Request) (any, error) {
	caller, err := auth.Require(r)
	if err != nil {
		return nil, err
	}
	var req pluginrun.ScreenRequest
	if r.ContentLength != 0 {
		if err := api.Decode(r, &req); err != nil {
			return nil, err
		}
	}
	return a.Plugins.Screen(r.Context(), caller, r.PathValue("plugin"), r.PathValue("screen"), req)
}

// screenAccess is who may open one of a plugin's screens. Profiles narrow a
// screen for everyone; none means every signed-in person.
type screenAccess struct {
	plugins.Screen
	Profiles []string `json:"profiles"`
}

// pluginScreenAccess lists an installed plugin's screens and who may open
// each.
func (a *App) pluginScreenAccess(r *http.Request) (any, error) {
	if _, err := auth.RequireType(r, meta.AdminPlugins, meta.AdminOversight); err != nil {
		return nil, err
	}
	// Who may open a screen can be set before the plugin is turned on.
	active, err := a.Plugins.Installed(r.Context())
	if err != nil {
		return nil, err
	}
	list := []screenAccess{}
	for _, l := range active {
		if l.Manifest.ID != r.PathValue("id") {
			continue
		}
		for _, s := range l.Manifest.Screens {
			profiles, err := a.Plugins.ScreenProfiles(r.Context(), l.Manifest.ID, s.ID)
			if err != nil {
				return nil, err
			}
			list = append(list, screenAccess{Screen: s, Profiles: profiles})
		}
	}
	return list, nil
}

// setPluginScreenAccess narrows a screen for everyone to chosen profiles,
// or opens it to every signed-in person again.
func (a *App) setPluginScreenAccess(r *http.Request) (any, error) {
	if _, err := auth.RequireType(r, meta.AdminPlugins); err != nil {
		return nil, err
	}
	var input struct {
		Profiles []string `json:"profiles"`
	}
	if err := api.Decode(r, &input); err != nil {
		return nil, err
	}
	if len(input.Profiles) == 0 {
		input.Profiles = nil
	}
	for _, id := range input.Profiles {
		profile, err := store.ProfileByID(r.Context(), a.DB, id)
		if err != nil {
			return nil, err
		}
		if profile == nil {
			return nil, api.Fail(http.StatusBadRequest, "No such profile")
		}
	}
	pluginID, screenID := r.PathValue("id"), r.PathValue("screen")
	if err := a.Plugins.SetScreenProfiles(r.Context(), pluginID, screenID, input.Profiles); err != nil {
		return nil, err
	}
	a.Audit(r, store.AuditPluginScreenAccess, AuditOptions{Target: "plugin", TargetID: pluginID,
		Detail: map[string]any{"screen": screenID, "profiles": input.Profiles}})
	return screenAccess{Screen: plugins.Screen{ID: screenID}, Profiles: input.Profiles}, nil
}

// pluginAccess lists every object but the plugin's own, with what an
// administrator lets it do there and what its manifest asks for.
func (a *App) pluginAccess(r *http.Request) (any, error) {
	if _, err := auth.RequireType(r, meta.AdminPlugins, meta.AdminOversight); err != nil {
		return nil, err
	}
	pluginID := r.PathValue("id")
	p, err := a.pluginInstaller().Find(r.Context(), pluginID)
	if err != nil {
		return nil, err
	}
	if p == nil || !p.IsActive {
		return nil, api.Fail(http.StatusNotFound, fmt.Sprintf("No plugin '%s' is installed", pluginID))
	}
	return a.pluginInstaller().Access(r.Context(), p.Manifest)
}

// setPluginAccess replaces what a plugin may read, change and delete in
// others' objects. Objects left out lose what they had.
func (a *App) setPluginAccess(r *http.Request) (any, error) {
	if _, err := auth.RequireType(r, meta.AdminPlugins); err != nil {
		return nil, err
	}
	var input struct {
		Objects []plugins.ObjectAccess `json:"objects"`
	}
	if err := api.DecodeRequired(r, &input, "objects"); err != nil {
		return nil, err
	}
	pluginID := r.PathValue("id")
	list, err := a.pluginInstaller().SetAccess(r.Context(), pluginID, input.Objects)
	a.Plugins.Reset()
	if err != nil {
		return nil, err
	}
	given := []map[string]any{}
	for _, o := range list {
		if o.Read {
			given = append(given, map[string]any{"object": o.APIName, "read": o.Read, "write": o.Write, "delete": o.Delete})
		}
	}
	a.Audit(r, store.AuditPluginAccess, AuditOptions{Target: "plugin", TargetID: pluginID,
		Detail: map[string]any{"objects": given}})
	return list, nil
}

// pluginLogs are what an installed plugin's code logged, and its failures,
// newest first.
func (a *App) pluginLogs(r *http.Request) (any, error) {
	if _, err := auth.RequireType(r, meta.AdminPlugins, meta.AdminOversight); err != nil {
		return nil, err
	}
	return pluginrun.Logs(r.Context(), a.DB, r.PathValue("id"), 200)
}

// pluginSources are an installed plugin's code files as written.
func (a *App) pluginSources(r *http.Request) (any, error) {
	if _, err := auth.RequireType(r, meta.AdminPlugins, meta.AdminOversight); err != nil {
		return nil, err
	}
	return a.pluginInstaller().Sources(r.Context(), r.PathValue("id"))
}

func (a *App) pluginInstaller() plugins.Installer {
	return plugins.Installer{DB: a.DB, Objects: objects.Admin{DB: a.DB, Cipher: a.Cipher, Log: a.Log, Files: a.Files}}
}

// pluginRequest names a repository and, past the first step, a release.
// The token reads a private repository; it is used once and not kept.
type pluginRequest struct {
	Repository string `json:"repository"`
	Tag        string `json:"tag"`
	Token      string `json:"token"`
	// Commit is the one the administrator was shown, when installing, or
	// the one the catalog lists, when checking a plugin picked from it.
	Commit string `json:"commit"`
	// DeleteIn are the objects a plugin that asks to delete records may.
	DeleteIn []string `json:"deleteIn"`
}

func (a *App) adminPlugins(r *http.Request) (any, error) {
	if _, err := auth.RequireType(r, meta.AdminPlugins, meta.AdminOversight); err != nil {
		return nil, err
	}
	return a.pluginInstaller().List(r.Context())
}

// readPluginRequest checks the caller and the repository address.
func readPluginRequest(r *http.Request, required ...string) (*auth.Context, pluginRequest, error) {
	var req pluginRequest
	caller, err := auth.RequireType(r, meta.AdminPlugins)
	if err != nil {
		return nil, req, err
	}
	if err := api.DecodeRequired(r, &req, append([]string{"repository"}, required...)...); err != nil {
		return nil, req, err
	}
	req.Repository, err = plugins.RepositoryURL(req.Repository)
	req.Token = strings.TrimSpace(req.Token)
	return caller, req, err
}

type pluginReleaseList struct {
	Repository string   `json:"repository"`
	Releases   []string `json:"releases"`
}

func (a *App) pluginReleases(r *http.Request) (any, error) {
	_, req, err := readPluginRequest(r)
	if err != nil {
		return nil, err
	}
	tags, err := a.PluginSource.Releases(r.Context(), req.Repository, req.Token)
	if err != nil {
		return nil, err
	}
	if len(tags) == 0 {
		return nil, api.Fail(http.StatusNotFound, "The repository has no releases. A release is a tag such as v1.0.0")
	}
	return pluginReleaseList{Repository: req.Repository, Releases: tags}, nil
}

// pluginPreview is what installing a release would do, for the
// administrator to approve.
type pluginPreview struct {
	Repository string                  `json:"repository"`
	Tag        string                  `json:"tag"`
	Commit     string                  `json:"commit"`
	Manifest   plugins.Manifest        `json:"manifest"`
	Objects    []plugins.PlannedObject `json:"objects"`
	Reinstall  bool                    `json:"reinstall"`
	// Update is a newer release than the one installed, From. Changes are
	// what it does to what is here, and Problems what stops it.
	Update   bool              `json:"update"`
	From     string            `json:"from,omitempty"`
	Changes  []plugins.Change  `json:"changes"`
	Problems []plugins.Problem `json:"problems"`
	// Sources are the plugin's code files as written, to read before
	// installing.
	Sources map[string]string `json:"sources,omitempty"`
	// Limits are the network limits the plugin runs under, shown beside
	// its permissions.
	Limits pluginLimits `json:"limits"`
	// Deletable are the objects to choose from when the release newly asks
	// to delete records; null when it does not.
	Deletable []plugins.DeletableObject `json:"deletable"`
	// NoDesktop is what it needs that the desktop app can't do, when this is
	// the desktop app. It can't be installed then.
	NoDesktop []string `json:"noDesktop,omitempty"`
}

// noDesktop is what a plugin needs that isn't possible here: nothing on a
// server.
func (a *App) noDesktop(m plugins.Manifest) []string {
	if !a.Config.Desktop {
		return nil
	}
	return m.NeedsServer()
}

var errNoDesktop = api.Fail(http.StatusConflict, "This plugin isn't supported on desktop. It needs MissionFlow running on a server")

// pluginLimits are fixed for every plugin: it reaches only public
// addresses, and what it may download is capped, a web request at the largest
// file allowed.
type pluginLimits struct {
	PublicAddressesOnly bool `json:"publicAddressesOnly"`
	DownloadMB          int  `json:"downloadMB"`
	WebResponseMB       int  `json:"webResponseMB"`
}

// pluginPlan fetches a release and checks it against this organization.
func (a *App) pluginPlan(r *http.Request, req pluginRequest) (plugins.Plan, error) {
	release, err := a.PluginSource.Fetch(r.Context(), req.Repository, req.Tag, req.Token)
	if err != nil {
		return plugins.Plan{}, err
	}
	installed, err := a.pluginInstaller().Find(r.Context(), release.Manifest.ID)
	if err != nil {
		return plugins.Plan{}, err
	}
	if installed != nil && installed.RepositoryURL == release.URL {
		if err := a.learnShipped(r.Context(), *installed, req.Token); err != nil {
			a.Log.Warn("a plugin's installed release was not read", "plugin", installed.PluginID, "error", err)
		}
	}
	return a.pluginInstaller().Plan(r.Context(), release)
}

// movedRelease is a tag that no longer points to the code that was reviewed.
func movedRelease(tag string) error {
	return api.Fail(http.StatusConflict, "The release "+tag+" is no longer the code the catalog lists, so it "+
		"was not checked. Tell whoever keeps the catalog")
}

func (a *App) previewPlugin(r *http.Request) (any, error) {
	caller, req, err := readPluginRequest(r, "tag")
	if err != nil {
		return nil, err
	}
	plan, err := a.pluginPlan(r, req)
	if err != nil {
		return nil, err
	}
	problems, err := a.hideRecords(r.Context(), caller, plan.Problems)
	if err != nil {
		return nil, err
	}
	release := plan.Release
	if req.Commit != "" && release.Commit != req.Commit {
		return nil, movedRelease(req.Tag)
	}
	var deletable []plugins.DeletableObject
	if plan.AsksToDelete {
		if deletable, err = a.pluginInstaller().Deletable(r.Context(), release.Manifest); err != nil {
			return nil, err
		}
	}
	fileLimit, err := store.FileLimit(r.Context(), a.DB)
	if err != nil {
		return nil, err
	}
	return pluginPreview{Repository: release.URL, Tag: release.Tag, Commit: release.Commit, Manifest: release.Manifest,
		Objects: plan.Objects, Reinstall: plan.Reinstall, Update: plan.Update, From: plan.From,
		Changes: plan.Changes, Problems: problems, Sources: release.Code.Sources,
		Limits: pluginLimits{PublicAddressesOnly: true, DownloadMB: plugins.MaxDownload >> 20,
			WebResponseMB: fileLimit >> 20},
		Deletable: deletable, NoDesktop: a.noDesktop(release.Manifest)}, nil
}

func (a *App) installPlugin(r *http.Request) (any, error) {
	caller, req, err := readPluginRequest(r, "tag", "commit")
	if err != nil {
		return nil, err
	}
	plan, err := a.pluginPlan(r, req)
	if err != nil {
		return nil, err
	}
	if plan.Release.Commit != req.Commit {
		return nil, api.Fail(http.StatusConflict, "The release "+req.Tag+" changed since it was shown to you. "+
			"Check what it adds again before installing")
	}
	if len(a.noDesktop(plan.Release.Manifest)) > 0 {
		return nil, errNoDesktop
	}
	// A plugin an administrator installs from its repository starts on; an
	// update leaves it as it was.
	plan.Enabled = plan.Enabled || !plan.Update
	plan.DeleteIn = req.DeleteIn
	installed, err := a.pluginInstaller().Install(r.Context(), plan, &caller.UserID)
	a.Plugins.Reset()
	if err != nil {
		return nil, err
	}
	action, detail := store.AuditPluginInstalled, map[string]any{"name": installed.Name, "repository": installed.RepositoryURL,
		"tag": installed.Tag, "permissions": installed.Manifest.Permissions, "commit": installed.Commit, "objects": installed.Objects}
	if plan.AsksToDelete {
		detail["deleteIn"] = req.DeleteIn
	}
	if plan.Update {
		action, detail["from"] = store.AuditPluginUpdated, plan.From
	}
	a.Audit(r, action, AuditOptions{Target: "plugin", TargetID: installed.PluginID, Detail: detail})
	return installed, nil
}

// enablePlugin turns an installed plugin on or off.
func (a *App) enablePlugin(r *http.Request) (any, error) {
	if _, err := auth.RequireType(r, meta.AdminPlugins); err != nil {
		return nil, err
	}
	var input struct {
		Enabled bool `json:"enabled"`
	}
	if err := api.Decode(r, &input); err != nil {
		return nil, err
	}
	if !input.Enabled {
		if err := a.storeNeeded(r, r.PathValue("id"), "turned off"); err != nil {
			return nil, err
		}
	}
	p, err := a.pluginInstaller().SetEnabled(r.Context(), r.PathValue("id"), input.Enabled)
	a.Plugins.Reset()
	if err != nil {
		return nil, err
	}
	action := store.AuditPluginTurnedOff
	if input.Enabled {
		action = store.AuditPluginTurnedOn
	}
	a.Audit(r, action, AuditOptions{Target: "plugin", TargetID: p.PluginID, Detail: map[string]any{"name": p.Name}})
	return p, nil
}

func (a *App) removePlugin(r *http.Request) (any, error) {
	if _, err := auth.RequireType(r, meta.AdminPlugins); err != nil {
		return nil, err
	}
	// ?erase=true deletes the plugin's objects and their records for good;
	// otherwise they are hidden, to come back if it is installed again.
	erase := r.URL.Query().Get("erase") == "true"
	if err := a.storeNeeded(r, r.PathValue("id"), "removed"); err != nil {
		return nil, err
	}
	removed, erased, err := a.pluginInstaller().Remove(r.Context(), r.PathValue("id"), erase)
	a.Plugins.Reset()
	if erased > 0 || (err == nil && erase) {
		a.Audit(r, store.AuditPluginErased, AuditOptions{Target: "plugin", TargetID: removed.PluginID,
			Detail: map[string]any{"name": removed.Name, "objects": removed.Objects, "records": erased, "finished": err == nil}})
	}
	if err != nil {
		return nil, err
	}
	if !erase {
		a.Audit(r, store.AuditPluginRemoved, AuditOptions{Target: "plugin", TargetID: removed.PluginID,
			Detail: map[string]any{"name": removed.Name, "objects": removed.Objects}})
	}
	return removedPlugin{Installed: removed, Erased: erase, Records: erased}, nil
}

// removedPlugin is a plugin taken away, and whether its records went with
// it.
type removedPlugin struct {
	plugins.Installed
	Erased  bool `json:"erased"`
	Records int  `json:"records"`
}

// refusePluginName keeps the double underscore for plugins: an object of
// the organization's own named grants__x could be taken for a plugin's.
func refusePluginName(schema meta.ObjectSchema) error {
	if strings.Contains(schema.APIName, "__") {
		return api.Fail(http.StatusBadRequest, "Object API names may not contain two underscores together; "+
			"those names belong to plugins")
	}
	return nil
}
