package app

import (
	"net/http"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins"
)

// catalogEntry is a plugin on offer, and how it stands here.
type catalogEntry struct {
	plugins.CatalogEntry
	// Supported is false when it needs a newer MissionFlow.
	Supported bool `json:"supported"`
	// NoDesktop is this being the desktop app and the plugin needing a
	// server.
	NoDesktop bool `json:"noDesktop,omitempty"`
	// Installed is the release installed from the same repository, and
	// Update whether the catalog's is newer.
	Installed string `json:"installed,omitempty"`
	Update    bool   `json:"update"`
	// Taken is the plugin from somewhere else that already uses this one's
	// id, which names everything a plugin adds, so this can't be installed.
	Taken string `json:"taken,omitempty"`
}

type pluginCatalog struct {
	// Off is true when this server doesn't use a catalog.
	Off       bool           `json:"off"`
	Plugins   []catalogEntry `json:"plugins"`
	CheckedAt *time.Time     `json:"checkedAt"`
	// Problem is why the catalog couldn't be downloaded just now.
	Problem string `json:"problem,omitempty"`
}

// pluginCatalog lists the plugins the catalog offers. ?refresh=true
// downloads it again now.
func (a *App) pluginCatalog(r *http.Request) (any, error) {
	if _, err := auth.RequireType(r, meta.AdminPlugins); err != nil {
		return nil, err
	}
	out := pluginCatalog{Plugins: []catalogEntry{}}
	if a.Config.PluginCatalogURL == "" {
		out.Off = true
		return out, nil
	}
	entries, checkedAt, problem, err := a.Plugins.Catalog(r.Context(), a.Config.PluginCatalogURL,
		r.URL.Query().Get("refresh") == "true", a.FetchCatalog)
	if err != nil {
		return nil, err
	}
	if problem != nil {
		a.Log.Warn("plugin catalog not downloaded", "error", problem)
		out.Problem = problem.Error()
	}
	if !checkedAt.IsZero() {
		out.CheckedAt = &checkedAt
	}
	installed, err := a.pluginInstaller().List(r.Context())
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		entry := catalogEntry{CatalogEntry: e, Supported: e.Supported(), NoDesktop: a.Config.Desktop && e.Server}
		for _, p := range installed {
			switch {
			case p.PluginID != e.ID:
			case p.RepositoryURL != e.Repo:
				entry.Taken = p.Name
			case p.IsActive:
				entry.Installed, entry.Update = p.Tag, plugins.Newer(e.Version, p.Tag)
			}
		}
		out.Plugins = append(out.Plugins, entry)
	}
	return out, nil
}
