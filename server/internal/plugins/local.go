package plugins

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io/fs"
	"net/http"
	"path"
	"sort"
	"strings"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/must"
)

// BuiltinScheme starts the address of a plugin that comes with
// MissionFlow, such as builtin:paypal.
const BuiltinScheme = "builtin:"

// ReadRelease reads a plugin from a folder, the way Fetch reads one from a
// repository, with the same checks. Its commit is a fingerprint of its
// files, so a changed copy reads as a new release.
func ReadRelease(fsys fs.FS, url string) (Release, error) {
	release := Release{URL: url}
	data, err := fs.ReadFile(fsys, ManifestFile)
	if err != nil {
		return release, api.BadRequest("The plugin has no %s", ManifestFile)
	}
	if release.Manifest, err = ParseManifest(data); err != nil {
		return release, err
	}
	release.Tag = "v" + release.Manifest.Version
	if len(release.Manifest.Setup.Objects) > maxFiles {
		return release, api.BadRequest("The plugin lists more than %d files", maxFiles)
	}
	sum := sha256.New()
	sum.Write(data)
	release.Files = map[string][]byte{}
	for _, file := range release.Manifest.Setup.Objects {
		if release.Files[file], err = fs.ReadFile(fsys, file); err != nil {
			return release, api.BadRequest("The plugin has no %s", file)
		}
		sum.Write([]byte(file))
		sum.Write(release.Files[file])
	}
	if logic := release.Manifest.Logic; logic != nil {
		sources := map[string][]byte{}
		total := 0
		err := fs.WalkDir(fsys, path.Dir(logic.Entry), func(name string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !isCode(name) || strings.Contains(name, "node_modules/") {
				return err
			}
			if len(sources) == maxFiles {
				return api.BadRequest("%s holds more than %d code files", path.Dir(logic.Entry), maxFiles)
			}
			if sources[name], err = fs.ReadFile(fsys, name); err != nil {
				return err
			}
			if total += len(sources[name]); total > maxCodeSize {
				return api.BadRequest("The code is larger than %d MB", maxCodeSize>>20)
			}
			return nil
		})
		if err != nil {
			return release, err
		}
		if release.Code.Logic, err = Bundle(sources, logic.Entry); err != nil {
			return release, err
		}
		names := make([]string, 0, len(sources))
		release.Code.Sources = map[string]string{}
		for name, data := range sources {
			release.Code.Sources[name] = string(data)
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			sum.Write([]byte(name))
			sum.Write(sources[name])
		}
	}
	release.Commit = hex.EncodeToString(sum.Sum(nil))
	return release, nil
}

// Update replaces an installed plugin's manifest and code with a new
// release from the same place, keeping whether it is on. It only updates
// plugins that add no objects, so nothing about records changes.
func (i Installer) Update(ctx context.Context, release Release) (p Installed, err error) {
	err = i.together(ctx, func(i Installer) error {
		p, err = i.update(ctx, release)
		return err
	})
	return p, err
}

func (i Installer) update(ctx context.Context, release Release) (Installed, error) {
	p, err := i.Find(ctx, release.Manifest.ID)
	if err != nil {
		return Installed{}, err
	}
	if p == nil || !p.IsActive || p.RepositoryURL != release.URL {
		return Installed{}, api.Fail(http.StatusConflict, "Only an installed plugin can be updated, from where it came from")
	}
	if len(p.Objects) > 0 || len(release.Manifest.Setup.Objects) > 0 {
		return *p, api.Fail(http.StatusConflict, p.Name+" adds objects, so it can't be updated in place")
	}
	manifest := must.Get(json.Marshal(release.Manifest))
	now := time.Now()
	if _, err := i.DB.Write.ExecContext(ctx, `UPDATE plugins SET name = $2, version = $3, tag = $4, commit_hash = $5,
		manifest = $6, updated_at = $7 WHERE plugin_id = $1`, p.PluginID, release.Manifest.Name, release.Manifest.Version,
		release.Tag, release.Commit, string(manifest), i.DB.Time(now)); err != nil {
		return *p, err
	}
	if err := i.saveCode(ctx, release.Manifest, release.Code, true); err != nil {
		return *p, err
	}
	p.Name, p.Version, p.Tag, p.Commit, p.Manifest, p.UpdatedAt =
		release.Manifest.Name, release.Manifest.Version, release.Tag, release.Commit, release.Manifest, &now
	return *p, nil
}
