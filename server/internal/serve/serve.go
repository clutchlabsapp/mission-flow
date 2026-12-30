// Package serve is the serve command: open the database, bring its tables up
// to date, and answer HTTP until told to stop.
package serve

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"slices"
	"strconv"
	"syscall"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/app"
	"github.com/clutchlabsapp/mission-flow/server/internal/cipher"
	"github.com/clutchlabsapp/mission-flow/server/internal/config"
	"github.com/clutchlabsapp/mission-flow/server/internal/connections"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/email"
	"github.com/clutchlabsapp/mission-flow/server/internal/forms"
	"github.com/clutchlabsapp/mission-flow/server/internal/health"
	"github.com/clutchlabsapp/mission-flow/server/internal/help"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/mfa"
	"github.com/clutchlabsapp/mission-flow/server/internal/migrate"
	"github.com/clutchlabsapp/mission-flow/server/internal/objects"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins/builtin"
	"github.com/clutchlabsapp/mission-flow/server/internal/seed"
	"github.com/clutchlabsapp/mission-flow/server/internal/startup"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
	"github.com/clutchlabsapp/mission-flow/server/internal/version"
	"github.com/clutchlabsapp/mission-flow/server/internal/webapp"
)

// Options are the serve command's arguments.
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

// IsProduction is true for --env production, or prod for short.
func (o Options) IsProduction() bool { return o.Env == "production" || o.Env == "prod" }

// Run serves until SIGINT or SIGTERM, returning the process exit code.
func Run(args []string) int {
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	if err := run(args, log); err != nil {
		var reason startup.Error
		if errors.As(err, &reason) {
			log.Error(reason.Error())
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
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	prepared, err := Prepare(ctx, log)
	if err != nil {
		return err
	}
	defer prepared.DB.Close()
	prepared.Config.Production = options.IsProduction()
	admin := seed.AdminFromEnvironment(os.Getenv)
	handler, site, err := Boot(ctx, prepared, &admin, log)
	if err != nil {
		return err
	}
	server := &http.Server{
		Addr:              net.JoinHostPort(options.Hostname, strconv.Itoa(options.Port)),
		Handler:           site,
		ReadHeaderTimeout: 10 * time.Second,
	}
	Background(ctx, prepared, handler)
	failed := make(chan error, 1)
	go func() {
		log.Info("serving", "address", "http://"+server.Addr, "env", options.Env, "version", version.String())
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

// emailWorker is the outbox's sender: the providers' SMTP servers, or only
// the log when EMAIL_DELIVERY=log.
// Boot brings a prepared database up to date and builds the app around it:
// the starter data on a new database, upgrades, the shipped help pages, and
// the handler for the API and the web app. With admin nil, as on the
// desktop, a new database gets the starter schema but no administrator: the
// person who installed the app makes their own on the first-run screen.
func Boot(ctx context.Context, prepared *Prepared, admin *seed.Admin, log *slog.Logger) (*app.App, http.Handler, error) {
	cfg, database, fields := prepared.Config, prepared.DB, prepared.Cipher
	seeder := seed.Seeder{DB: database, Cipher: fields, Log: log}
	if admin != nil {
		seeded, err := seeder.Run(ctx, *admin, true)
		if err != nil {
			return nil, nil, err
		}
		if seeded {
			log.Warn("new database: loaded the starter schema and created the administrator", "email", admin.Email)
		}
	} else if err := seeder.Unclaimed(ctx); err != nil {
		return nil, nil, err
	}
	if err := seeder.RetireBannedPasswords(ctx); err != nil {
		return nil, nil, err
	}
	if err := seeder.Upgrade(ctx); err != nil {
		return nil, nil, err
	}
	if err := (connections.Store{DB: database, Cipher: fields}).SealWebhooks(ctx); err != nil {
		return nil, nil, err
	}
	syncHelp(ctx, database, help.Docs(), log)
	// PayPal and Square come installed, turned off. One that fails to
	// install doesn't stop the server.
	installer := plugins.Installer{DB: database, Objects: objects.Admin{DB: database, Cipher: fields, Log: log}}
	if err := builtin.Install(ctx, installer, log); err != nil {
		log.Warn("a built-in plugin couldn't be installed", "error", err)
	}
	if err := store.LoadTimeZone(ctx, database); err != nil {
		return nil, nil, err
	}

	handler := app.New(cfg, database, fields, log)
	handler.Email, handler.SignIns = emailWorker(cfg, database, fields, log)
	handler.Email.OnSent = handler.LogEmailInteraction
	handler.Email.Fill = handler.FillEmail
	handler.Jobs = scheduler(prepared, handler)
	handler.Email.OnQueued = func() { handler.Jobs.Soon(emailJob) }
	handler.Site = webSite(cfg.WebRoot, log)
	served := handler.Handler()
	if handler.Site != nil {
		served = webapp.Handler(handler.Site, served)
	}
	served = handler.PublicPages(served)
	return handler, handler.SecurityHeaders(served), nil
}

// Background starts the work that runs beside the requests until ctx ends:
// the scheduled jobs (sending email, recounting roll-ups, clearing old
// events and sessions, running plugins).
func Background(ctx context.Context, prepared *Prepared, handler *app.App) {
	handler.Email.Recover(ctx)
	go handler.Jobs.Run(ctx)
}

func emailWorker(cfg config.Config, database *db.DB, fields *cipher.Cipher, log *slog.Logger) (*email.Worker, *email.SignIns) {
	accounts := email.Store{DB: database, Cipher: fields}
	signIns := &email.SignIns{Store: accounts}
	var sender email.Sender = email.SMTPSender{SignIns: signIns}
	if cfg.EmailLogOnly {
		log.Warn("EMAIL_DELIVERY=log: email is logged and marked sent, never delivered")
		sender = email.LogSender{Log: log}
	}
	return email.NewWorker(accounts, sender, log), signIns
}

// Prepared is an open database with its tables up to date and the
// encryption key checked against it: what every command needs first.
type Prepared struct {
	Config  config.Config
	DB      *db.DB
	Cipher  *cipher.Cipher
	Schemas []meta.ObjectSchema
}

// Prepare opens the configured database, applies new migrations, and
// refuses a key that is not the one encrypted fields were written with.
// The caller closes the database.
func Prepare(ctx context.Context, log *slog.Logger) (*Prepared, error) {
	return PrepareFrom(ctx, log, os.Getenv)
}

// PrepareFrom is Prepare with the settings read through getenv, so the
// desktop app can hand over its own instead of the process environment.
func PrepareFrom(ctx context.Context, log *slog.Logger, getenv func(string) string) (*Prepared, error) {
	cfg := config.FromEnvironment(getenv)
	// A key that is set but unusable stops the server whatever it would do.
	fields, err := cipher.FromEnvironment(getenv)
	if err != nil {
		return nil, err
	}
	database, err := db.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, err
	}
	log.Info("database open", "engine", database.Flavor)
	schemas, err := ready(ctx, database, fields, log)
	if err != nil {
		database.Close()
		return nil, err
	}
	return &Prepared{Config: cfg, DB: database, Cipher: fields, Schemas: schemas}, nil
}

// ready applies new migrations and checks the key, and returns the objects.
func ready(ctx context.Context, database *db.DB, fields *cipher.Cipher, log *slog.Logger) ([]meta.ObjectSchema, error) {
	applied, err := migrate.Run(ctx, database, migrate.All())
	if err != nil {
		return nil, err
	}
	for _, name := range applied {
		log.Info("migrated", "migration", name)
	}
	schemas, err := store.Schemas(ctx, database)
	if err != nil {
		return nil, err
	}
	// Forms' encrypted fields need the key as objects' do, and so do email
	// accounts' passwords, two-step sign-in's secrets, and plugins' keys.
	sealed := slices.Clone(schemas)
	for _, store := range SealedStores {
		more, err := store.KeySchemas(ctx, database)
		if err != nil {
			return nil, err
		}
		sealed = append(sealed, more...)
	}
	return schemas, fields.Verify(ctx, database, sealed)
}

// SealedStores are the places, other than objects' records, that keep values
// sealed with the encryption key: forms' encrypted answers, email accounts'
// passwords, two-step sign-in secrets and plugins' keys. Starting checks the
// key opens them, and the rekey command seals them again.
var SealedStores = []struct {
	KeySchemas func(context.Context, *db.DB) ([]meta.ObjectSchema, error)
	Rekey      func(context.Context, *db.Tx, *db.DB, *cipher.Cipher) (int, error)
}{
	{forms.KeySchemas, forms.Rekey},
	{email.KeySchemas, email.Rekey},
	{mfa.KeySchemas, mfa.Rekey},
	{connections.KeySchemas, connections.Rekey},
}

// webSite is the web app to serve in front of the API: from WEB_ROOT when it
// is set, else the build embedded in the binary. Without either it is nil and
// the API runs alone, which is what the Vite dev server expects.
func webSite(webRoot string, log *slog.Logger) fs.FS {
	if webRoot != "" {
		site, err := webapp.Folder(webRoot)
		if err != nil {
			log.Warn("WEB_ROOT cannot be served; serving the API only", "error", err)
			return nil
		}
		log.Info("serving the web app", "from", webRoot)
		return site
	}
	if site := webapp.Built(); site != nil {
		log.Info("serving the built-in web app")
		return site
	}
	log.Info("no web app built in and WEB_ROOT is unset; serving the API only")
	return nil
}

// syncHelp brings in the help pages this build shipped with. Help is not
// worth refusing to start over, so a failure is only logged.
func syncHelp(ctx context.Context, database *db.DB, docs fs.FS, log *slog.Logger) {
	shipped, err := help.Read(docs)
	if err == nil && len(shipped) == 0 {
		log.Warn("this build has no docs to start the help pages from; run make build-docs before building")
		return
	}
	var done help.Synced
	if err == nil {
		done, err = help.Sync(ctx, database, shipped)
	}
	if err != nil {
		log.Error("could not update the help pages", "error", err)
		return
	}
	if done != (help.Synced{}) {
		log.Info("help pages updated from the docs", "added", done.Added, "followed", done.Followed)
	}
}
