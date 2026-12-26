// Package health is the container's health check, run by the binary itself.
//
// A curl in the image would do the same job, but it brings a TLS stack the
// app never calls, and it hard-codes the port where it drifts from the one
// the server was told to listen on. Here the check reads the same setting
// the server does.
//
// Deliberately shallow: it asks whether this process is answering HTTP, not
// whether the database is up. A check that fails on a database blip turns
// the blip into a restart loop.
package health

import (
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// CommandName is the first argument that runs the check.
const CommandName = "health"

// ConfiguredPort is PORT, or 8080. The server and the check both read it, so
// they cannot disagree about where the server is.
func ConfiguredPort(getenv func(string) string) int {
	if port, err := strconv.Atoi(getenv("PORT")); err == nil {
		return port
	}
	return 8080
}

// RedirectPort is where the server answers plain HTTP when HTTPS_DOMAIN is
// set. The check asks there: over HTTPS it would need the domain's
// certificate, which may not have arrived yet.
const RedirectPort = 80

// Options says where to look: `health --port 9000`, for a check pointed
// somewhere unusual.
type Options struct {
	Host    string
	Port    int
	Timeout time.Duration
}

// ParseOptions reads --host/-H and --port/-p, falling back to 127.0.0.1 and
// the port the server answers plain HTTP on.
func ParseOptions(args []string, getenv func(string) string) Options {
	options := Options{Host: "127.0.0.1", Port: ConfiguredPort(getenv), Timeout: 3 * time.Second}
	if strings.TrimSpace(getenv("HTTPS_DOMAIN")) != "" {
		options.Port = RedirectPort
	}
	for i := 0; i < len(args); i++ {
		if i+1 >= len(args) {
			break
		}
		switch args[i] {
		case "--port", "-p":
			if port, err := strconv.Atoi(args[i+1]); err == nil {
				options.Port = port
			}
		case "--host", "-H":
			options.Host = args[i+1]
		}
	}
	return options
}

// Run returns a process exit code: 0 when the server answered 200, 1
// otherwise — which is exactly what HEALTHCHECK reads.
func Run(options Options, stderr io.Writer) int {
	address := fmt.Sprintf("%s:%d", options.Host, options.Port)
	// Nothing may hang here: a check that never returns looks to Docker like
	// a check that is still running.
	// Straight to the server: a proxy set in the environment is for the
	// app's outbound calls, never for asking itself whether it is up.
	client := http.Client{Timeout: options.Timeout, Transport: &http.Transport{Proxy: nil}}
	request, err := http.NewRequest(http.MethodGet, "http://"+address+"/health", nil)
	if err != nil {
		fmt.Fprintf(stderr, "health: %s unreachable (%v)\n", address, err)
		return 1
	}
	// One request per process, so there is no connection worth keeping.
	request.Close = true
	response, err := client.Do(request)
	if err != nil {
		fmt.Fprintf(stderr, "health: %s unreachable (%v)\n", address, err)
		return 1
	}
	defer response.Body.Close()
	// The body says {"status":"ok"}, but the status line is what decides.
	if response.StatusCode != http.StatusOK {
		fmt.Fprintf(stderr, "health: %s answered %d\n", address, response.StatusCode)
		return 1
	}
	return 0
}
