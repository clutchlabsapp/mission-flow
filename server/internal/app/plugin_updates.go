package app

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/must"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins"
)

// Once a day MissionFlow reads the newest release of each installed plugin
// and keeps it. What the update would do, and what stops it, is worked out
// from that copy whenever someone looks, so it is right for the records and
// fields there are now.

// keptRelease is the newest release found of an installed plugin.
type keptRelease struct {
	CheckedAt time.Time       `json:"checkedAt"`
	Release   plugins.Release `json:"release"`
	// Problem is why it couldn't be read; Release then has at most its tag.
	Problem string `json:"problem,omitempty"`
}

const releaseKey = "plugins.update."

// CheckPluginUpdates downloads the catalog and each installed plugin's
// newest release. One that can't be read doesn't stop the rest.
func (a *App) CheckPluginUpdates(ctx context.Context) error {
	var listed []plugins.CatalogEntry
	if a.Config.PluginCatalogURL != "" {
		entries, _, problem, err := a.Plugins.Catalog(ctx, a.Config.PluginCatalogURL, true, a.FetchCatalog)
		if err != nil {
			return err
		}
		if problem != nil {
			a.Log.Warn("plugin catalog not downloaded", "error", problem)
		}
		listed = entries
	}
	installed, err := a.pluginInstaller().List(ctx)
	if err != nil {
		return err
	}
	var failed []error
	for _, p := range installed {
		if !p.IsActive || p.BuiltIn {
			continue
		}
		if err := a.learnShipped(ctx, p, ""); err != nil {
			a.Log.Warn("a plugin's installed release was not read", "plugin", p.PluginID, "error", err)
		}
		kept := keptRelease{CheckedAt: time.Now().UTC()}
		if kept.Release, err = a.newestRelease(ctx, p, listed); err != nil {
			kept.Problem = err.Error()
			a.Log.Warn("a plugin's newest release was not read", "plugin", p.PluginID, "error", err)
		}
		// Its code is read again when it is installed.
		kept.Release.Code = plugins.Code{}
		if err := a.Plugins.Keep(ctx, releaseKey+p.PluginID, must.Get(json.Marshal(kept))); err != nil {
			failed = append(failed, err)
		}
	}
	return errors.Join(failed...)
}

// DailyPluginCheck is CheckPluginUpdates, unless this server is set not to
// use the catalog: then nothing is asked for on its own.
func (a *App) DailyPluginCheck(ctx context.Context) error {
	if a.Config.PluginCatalogURL == "" {
		return nil
	}
	return a.CheckPluginUpdates(ctx)
}

// newestRelease is the release the catalog lists for a plugin, or, for one
// not in it, its repository's newest. It is blank when that isn't newer
// than the one installed.
func (a *App) newestRelease(ctx context.Context, p plugins.Installed, listed []plugins.CatalogEntry) (plugins.Release, error) {
	tag, commit := "", ""
	n := slices.IndexFunc(listed, func(e plugins.CatalogEntry) bool { return e.ID == p.PluginID && e.Repo == p.RepositoryURL })
	if n >= 0 {
		tag, commit = listed[n].Version, listed[n].Commit
	} else {
		tags, err := a.PluginSource.Releases(ctx, p.RepositoryURL, "")
		if err != nil {
			return plugins.Release{}, err
		}
		tag = plugins.Newest(tags, p.Tag)
	}
	if tag == "" || !plugins.Newer(tag, p.Tag) {
		return plugins.Release{}, nil
	}
	release, err := a.PluginSource.Fetch(ctx, p.RepositoryURL, tag, "")
	if err != nil {
		return plugins.Release{URL: p.RepositoryURL, Tag: tag}, err
	}
	if commit != "" && release.Commit != commit {
		return plugins.Release{URL: p.RepositoryURL, Tag: tag}, movedRelease(tag)
	}
	return release, nil
}

// learnShipped reads what an installed release had, for a plugin installed
// before that was kept.
func (a *App) learnShipped(ctx context.Context, p plugins.Installed, token string) error {
	if !p.NeedsShipped() {
		return nil
	}
	release, err := a.PluginSource.Fetch(ctx, p.RepositoryURL, p.Tag, token)
	if err != nil {
		return err
	}
	return a.pluginInstaller().LearnShipped(ctx, p, release)
}

// pluginUpdate is a newer release of an installed plugin.
type pluginUpdate struct {
	PluginID   string    `json:"pluginId"`
	Repository string    `json:"repository"`
	From       string    `json:"from"`
	CheckedAt  time.Time `json:"checkedAt"`
	// Tag and Commit are the newer release; blank when there is none.
	Tag    string `json:"tag,omitempty"`
	Commit string `json:"commit,omitempty"`
	// Problem is why it couldn't be read or can't be used.
	Problem  string            `json:"problem,omitempty"`
	Changes  []plugins.Change  `json:"changes"`
	Problems []plugins.Problem `json:"problems"`
}

// pluginUpdates lists what the last check found, as it stands now.
func (a *App) pluginUpdates(r *http.Request) (any, error) {
	caller, err := auth.RequireType(r, meta.AdminPlugins, meta.AdminOversight)
	if err != nil {
		return nil, err
	}
	return a.updatesFor(r.Context(), caller)
}

// checkPluginUpdates looks for newer releases now.
func (a *App) checkPluginUpdates(r *http.Request) (any, error) {
	caller, err := auth.RequireType(r, meta.AdminPlugins)
	if err != nil {
		return nil, err
	}
	if err := a.CheckPluginUpdates(r.Context()); err != nil {
		return nil, err
	}
	return a.updatesFor(r.Context(), caller)
}

func (a *App) updatesFor(ctx context.Context, caller *auth.Context) ([]pluginUpdate, error) {
	installed, err := a.pluginInstaller().List(ctx)
	if err != nil {
		return nil, err
	}
	out := []pluginUpdate{}
	for _, p := range installed {
		if !p.IsActive || p.BuiltIn {
			continue
		}
		raw, err := a.Plugins.Kept(ctx, releaseKey+p.PluginID)
		if err != nil {
			return nil, err
		}
		var kept keptRelease
		if raw == nil || json.Unmarshal(raw, &kept) != nil {
			continue
		}
		update := pluginUpdate{PluginID: p.PluginID, Repository: p.RepositoryURL, From: p.Tag, CheckedAt: kept.CheckedAt, Problem: kept.Problem,
			Changes: []plugins.Change{}, Problems: []plugins.Problem{}}
		// It may have been updated, or come from elsewhere, since.
		if release := kept.Release; release.Tag != "" && release.URL == p.RepositoryURL && plugins.Newer(release.Tag, p.Tag) {
			update.Tag, update.Commit = release.Tag, release.Commit
			if kept.Problem == "" {
				plan, err := a.pluginInstaller().Plan(ctx, release)
				if err != nil && !refusal(err) {
					return nil, err
				}
				if err != nil {
					update.Problem = err.Error()
				} else if len(a.noDesktop(release.Manifest)) > 0 {
					update.Problem = errNoDesktop.Error()
				} else {
					update.Changes = plan.Changes
					if update.Problems, err = a.hideRecords(ctx, caller, plan.Problems); err != nil {
						return nil, err
					}
				}
			}
		} else if release.Tag != "" {
			update.Problem = ""
		}
		out = append(out, update)
	}
	return out, nil
}

// hideRecords keeps the names and values of records that don't fit from
// those who can't read every record; they still see how many there are.
func (a *App) hideRecords(ctx context.Context, caller *auth.Context, problems []plugins.Problem) ([]plugins.Problem, error) {
	for n, p := range problems {
		if len(p.Records) == 0 || caller.IsAdmin {
			continue
		}
		perm := caller.Object(p.Object)
		schema, err := a.schema(ctx, p.Object)
		if err != nil && !refusal(err) {
			return nil, err
		}
		if err != nil || !perm.ViewAll && !perm.ModifyAll ||
			caller.FieldAccess(p.Object, p.Field) == meta.FieldHidden || caller.FieldAccess(p.Object, schema.NameField) == meta.FieldHidden {
			problems[n].Records = nil
		}
	}
	return problems, nil
}

// objectPlugin is the plugin an object came with, for the builder to show
// what is locked; null when none did.
func (a *App) objectPlugin(r *http.Request) (any, error) {
	if _, err := auth.RequireType(r, meta.AdminData); err != nil {
		return nil, err
	}
	return a.pluginInstaller().Owner(r.Context(), r.PathValue("object"))
}

// refusal is an answer meant for the caller, rather than a failure here.
func refusal(err error) bool {
	var abort api.Abort
	return errors.As(err, &abort) && abort.Status < http.StatusInternalServerError
}
