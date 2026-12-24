package desktop

import (
	"github.com/clutchlabsapp/mission-flow/server/internal/startup"
)

// CommandSettings are the settings for a command run on the app's own data,
// beside the app or while it is closed. It never makes a key or a database:
// with none, there is no one to run a command for.
func CommandSettings(p Paths) (func(string) string, error) {
	if !exists(p.Database) {
		return nil, startup.Error("MissionFlow has no data here yet. Run this as the person who installed it: looked in " + p.Data)
	}
	key, _, err := LoadKey(p)
	if err != nil {
		return nil, err
	}
	return environment(p, key), nil
}
