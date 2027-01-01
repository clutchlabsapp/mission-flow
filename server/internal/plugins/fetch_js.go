//go:build js

package plugins

import (
	"context"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
)

// The browser demo leaves git out to keep the download small, so it cannot
// fetch plugins.

func Releases(context.Context, string, string) ([]string, error) {
	return nil, api.BadRequest("Plugins can't be installed in the browser demo")
}

func Fetch(context.Context, string, string, string) (Release, error) {
	return Release{}, api.BadRequest("Plugins can't be installed in the browser demo")
}
