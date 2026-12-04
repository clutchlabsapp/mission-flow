// Mission Flow's server: the JSON API and the built web app, in one process.
//
// The first argument names a command, as it did for the Swift server, so the
// container, the docs and people's habits carry over unchanged. No argument
// means serve.
package main

import (
	"fmt"
	"os"

	"github.com/clutchlabsapp/mission-flow/server-go/internal/keys"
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
	case "generate-key":
		// Nothing but the key on stdout, so KEY=$(App generate-key) works.
		fmt.Println(keys.Generate())
		return 0
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n", command)
		return 1
	}
}
