// Package builtin holds the plugins that come with MissionFlow, such as
// PayPal and Square. Each is installed turned off the first time the
// server starts, and updated in place when a newer MissionFlow brings a
// newer copy. An administrator turns one on under Setup › Plugins.
package builtin

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"

	"github.com/clutchlabsapp/mission-flow/server/internal/plugins"
)

//go:embed paypal square
var embedded embed.FS

// files is where the plugins are read from; tests replace it.
var files fs.FS = embedded

// Names are the built-in plugins' folders, in the order they install.
var Names = []string{"paypal", "square"}

// Release reads one built-in plugin.
func Release(name string) (plugins.Release, error) {
	sub, err := fs.Sub(files, name)
	if err != nil {
		return plugins.Release{}, err
	}
	release, err := plugins.ReadRelease(sub, plugins.BuiltinScheme+name)
	if err != nil {
		return release, fmt.Errorf("built-in plugin %s: %w", name, err)
	}
	return release, nil
}

// Install puts each built-in plugin in place: installed off if it isn't
// here yet, or updated if this copy differs from the one installed. A
// plugin with the same id installed from elsewhere is left alone.
func Install(ctx context.Context, installer plugins.Installer, log *slog.Logger) error {
	var errs []error
	for _, name := range Names {
		release, err := Release(name)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		p, err := installer.Find(ctx, release.Manifest.ID)
		switch {
		case err != nil:
			errs = append(errs, err)
		case p == nil:
			plan, err := installer.Plan(ctx, release)
			if err == nil {
				_, err = installer.Install(ctx, plan, nil)
			}
			if err != nil {
				errs = append(errs, fmt.Errorf("installing %s: %w", release.Manifest.Name, err))
			} else {
				log.Info("installed a built-in plugin, turned off", "plugin", release.Manifest.ID, "version", release.Manifest.Version)
			}
		case p.RepositoryURL == release.URL && p.Commit != release.Commit:
			if _, err := installer.Update(ctx, release); err != nil {
				errs = append(errs, fmt.Errorf("updating %s: %w", release.Manifest.Name, err))
			} else {
				log.Info("updated a built-in plugin", "plugin", release.Manifest.ID, "version", release.Manifest.Version)
			}
		}
	}
	return errors.Join(errs...)
}
