//go:build js

package plugins

import "github.com/clutchlabsapp/mission-flow/server/internal/api"

// Bundle refuses in the browser demo, which leaves esbuild out to keep the
// download small.
func Bundle(map[string][]byte, string) (string, error) {
	return "", api.BadRequest("Plugins can't be built in the browser demo")
}
