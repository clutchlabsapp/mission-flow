// Package serve is the serve command: open the database, bring its tables up
// to date, and answer HTTP until told to stop.
package serve

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/clutchlabsapp/mission-flow/server-go/internal/app"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/config"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/db"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/health"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/migrate"
)

// Options are the serve command's arguments, named as Vapor named them so
// existing scripts and the Dockerfile keep working.
type Options struct {
	// Env is development unless --env says otherwise; production hides
	// error detail and marks the session cookie Secure.
	Env      string
	Hostname string
	Port     int
}

// ParseOptions reads --env/-e, --hostname/-H and --port/-p.
func ParseOptions(args []string, getenv func(string) string) (Options, error) {
	options := Options{Env: "development", Hostname: "127.0.0.1", Port: health.ConfiguredPort(getenv)}
	for i := 0; i < len(args); i++ {
		if i+1 >= len(args) {
			return options, fmt.Errorf("%s needs a value", args[i])
		}
		value := args[i+1]
		switch args[i] {
		case "--env", "-e":
			options.Env = value
		case "--hostname", "-H":
			options.Hostname = value
		case "--port", "-p":
			port, err := strconv.Atoi(value)
			if err != nil {
				return options, fmt.Errorf("--port %q is not a number", value)
			}
			options.Port = port
		default:
			return options, fmt.Errorf("unknown option %s", args[i])
		}
		i++
	}
	return options, nil
}

// IsProduction is true for --env production, or prod as Vapor allowed.
func (o Options) IsProduction() bool { return o.Env == "production" || o.Env == "prod" }

// Run serves until SIGINT or SIGTERM, returning the process exit code.
func Run(args []string) int {
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	if err := run(args, log); err != nil {
		var startup db.StartupError
		if errors.As(err, &startup) {
			log.Error(startup.Error())
		} else {
			log.Error("could not start", "error", err)
		}
		return 1
	}
	return 0
}

func run(args []string, log *slog.Logger) error {
	options, err := ParseOptions(args, os.Getenv)
	if err != nil {
		return err
	}
	cfg := config.FromEnvironment(os.Getenv)
	cfg.Production = options.IsProduction()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	database, err := db.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer database.Close()
	log.Info("database open", "engine", database.Flavor)

	applied, err := migrate.Run(ctx, database, migrate.All(ensureDefaultViewsNotPorted))
	if err != nil {
		return err
	}
	for _, name := range applied {
		log.Info("migrated", "migration", name)
	}

	server := &http.Server{
		Addr:              net.JoinHostPort(options.Hostname, strconv.Itoa(options.Port)),
		Handler:           app.New(cfg, database, log).Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}
	failed := make(chan error, 1)
	go func() {
		log.Info("serving", "address", "http://"+server.Addr, "env", options.Env)
		failed <- server.ListenAndServe()
	}()
	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	log.Info("shutting down")
	shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return server.Shutdown(shutdown)
}

// ensureDefaultViewsNotPorted stands in until the default view service is
// ported. Only a database from before views existed, with objects in it,
// needs it, and that is refused rather than migrated half-way.
func ensureDefaultViewsNotPorted(ctx context.Context, tx *migrate.Tx) error {
	var objects int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM object_definitions`).Scan(&objects); err != nil {
		return err
	}
	if objects > 0 {
		return db.StartupError("This database predates views. Open it once with the Swift server to upgrade it.")
	}
	return nil
}
