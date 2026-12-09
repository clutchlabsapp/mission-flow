package app

import (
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
	router.Handle("POST /api/admin/plugins/releases", a.pluginReleases)
	router.Handle("POST /api/admin/plugins/preview", a.previewPlugin)
	router.Handle("POST /api/admin/plugins/install", a.installPlugin)
	router.Handle("DELETE /api/admin/plugins/{id}", a.removePlugin)
	router.Handle("GET /api/admin/plugins/{id}/sources", a.pluginSources)
	router.Handle("GET /api/admin/plugins/{id}/logs", a.pluginLogs)
	router.Handle("GET /api/plugin-screens", a.pluginScreens)
	router.Handle("POST /api/plugin-screens/{plugin}/{screen}", a.drawPluginScreen)
}

// pluginScreens are the installed plugins' screens, for the navigation.
func (a *App) pluginScreens(r *http.Request) (any, error) {
	if _, err := auth.Require(r); err != nil {
		return nil, err
	}
	return a.Plugins.ScreenLinks(r.Context())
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

// pluginLogs are what an installed plugin's code logged, and its failures,
// newest first.
func (a *App) pluginLogs(r *http.Request) (any, error) {
	if _, err := auth.RequireAdmin(r); err != nil {
		return nil, err
	}
	return pluginrun.Logs(r.Context(), a.DB, r.PathValue("id"), 200)
}

// pluginSources are an installed plugin's code files as written.
func (a *App) pluginSources(r *http.Request) (any, error) {
	if _, err := auth.RequireAdmin(r); err != nil {
		return nil, err
	}
	return a.pluginInstaller().Sources(r.Context(), r.PathValue("id"))
}

func (a *App) pluginInstaller() plugins.Installer {
	return plugins.Installer{DB: a.DB, Objects: objects.Admin{DB: a.DB, Cipher: a.Cipher, Log: a.Log}}
}

// pluginRequest names a repository and, past the first step, a release.
// The token reads a private repository; it is used once and not kept.
type pluginRequest struct {
	Repository string `json:"repository"`
	Tag        string `json:"tag"`
	Token      string `json:"token"`
	// Commit is the one the administrator was shown, when installing.
	Commit string `json:"commit"`
}

func (a *App) adminPlugins(r *http.Request) (any, error) {
	if _, err := auth.RequireAdmin(r); err != nil {
		return nil, err
	}
	return a.pluginInstaller().List(r.Context())
}

// readPluginRequest checks the caller and the repository address.
func readPluginRequest(r *http.Request, required ...string) (*auth.Context, pluginRequest, error) {
	var req pluginRequest
	caller, err := auth.RequireAdmin(r)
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
	// Sources are the plugin's code files as written, to read before
	// installing.
	Sources map[string]string `json:"sources,omitempty"`
}

// pluginPlan fetches a release and checks it against this organization.
func (a *App) pluginPlan(r *http.Request, req pluginRequest) (plugins.Plan, error) {
	release, err := a.PluginSource.Fetch(r.Context(), req.Repository, req.Tag, req.Token)
	if err != nil {
		return plugins.Plan{}, err
	}
	return a.pluginInstaller().Plan(r.Context(), release)
}

func (a *App) previewPlugin(r *http.Request) (any, error) {
	_, req, err := readPluginRequest(r, "tag")
	if err != nil {
		return nil, err
	}
	plan, err := a.pluginPlan(r, req)
	if err != nil {
		return nil, err
	}
	release := plan.Release
	return pluginPreview{Repository: release.URL, Tag: release.Tag, Commit: release.Commit, Manifest: release.Manifest,
		Objects: plan.Objects, Reinstall: plan.Reinstall, Sources: release.Code.Sources}, nil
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
	installed, err := a.pluginInstaller().Install(r.Context(), plan, &caller.UserID)
	a.Plugins.Reset()
	if err != nil {
		return nil, err
	}
	a.Audit(r, store.AuditPluginInstalled, AuditOptions{Target: "plugin", TargetID: installed.PluginID,
		Detail: map[string]any{"name": installed.Name, "repository": installed.RepositoryURL, "tag": installed.Tag,
			"permissions": installed.Manifest.Permissions,
			"commit":      installed.Commit, "objects": installed.Objects}})
	return installed, nil
}

func (a *App) removePlugin(r *http.Request) (any, error) {
	if _, err := auth.RequireAdmin(r); err != nil {
		return nil, err
	}
	// ?erase=true deletes the plugin's objects and their records for good;
	// otherwise they are hidden, to come back if it is installed again.
	erase := r.URL.Query().Get("erase") == "true"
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
