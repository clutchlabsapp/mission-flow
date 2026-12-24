// MissionFlow's server: the JSON API and the built web app, in one process.
//
// The first argument names a command: serve, migrate, seed, reindex, rekey,
// reset-mfa, reset-password, health, generate-key or version. No argument means serve.
package main

import (
	"fmt"
	"os"
	_ "time/tzdata" // time zones work on servers without zoneinfo

	"github.com/clutchlabsapp/mission-flow/server/internal/commands"
	"github.com/clutchlabsapp/mission-flow/server/internal/health"
	"github.com/clutchlabsapp/mission-flow/server/internal/keys"
	"github.com/clutchlabsapp/mission-flow/server/internal/serve"
	"github.com/clutchlabsapp/mission-flow/server/internal/version"
)

func main() {
	command, args := "serve", []string(nil)
	if len(os.Args) > 1 {
		command, args = os.Args[1], os.Args[2:]
	}
	os.Exit(run(command, args))
}

// run carries out one command and returns the process exit code.
func run(command string, args []string) int {
	switch command {
	case health.CommandName:
		// Before anything else: it runs every few seconds in the container,
		// and booting the app to answer it would open the database each time.
		return health.Run(health.ParseOptions(args, os.Getenv), os.Stderr)
	case "serve":
		return serve.Run(args)
	case "migrate", "seed", "reindex", "rekey", "reset-mfa", "reset-password":
		return commands.Run(command, args)
	case "generate-key":
		// Nothing but the key on stdout, so KEY=$(App generate-key) works.
		fmt.Println(keys.Generate())
		return 0
	case "version", "--version":
		fmt.Println(version.String())
		return 0
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n", command)
		return 1
	}
}
