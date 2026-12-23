// The desktop app's command line, installed beside it, for someone locked out:
//
//	missionflow-command reset-password --email someone@example.org
//
// It is a program of its own because the Windows app, made without a
// terminal, can't print the new password to one.
package main

import (
	"fmt"
	"os"

	"github.com/clutchlabsapp/mission-flow/server/internal/commands"
	"github.com/clutchlabsapp/mission-flow/server/internal/desktop"
	"github.com/clutchlabsapp/mission-flow/server/internal/version"
)

const usage = "Usage: missionflow-command reset-password --email someone@example.org"

func main() {
	os.Exit(run(os.Args[1:], desktop.DefaultPaths))
}

func run(args []string, find func() (desktop.Paths, error)) int {
	switch {
	case len(args) > 0 && args[0] == "reset-password":
	case len(args) == 1 && args[0] == "version":
		fmt.Println(version.String())
		return 0
	default:
		fmt.Fprintln(os.Stderr, usage)
		return 1
	}
	paths, err := find()
	if err == nil {
		var settings func(string) string
		if settings, err = desktop.CommandSettings(paths); err == nil {
			return commands.RunWith(args[0], args[1:], settings)
		}
	}
	fmt.Fprintln(os.Stderr, err)
	return 1
}
