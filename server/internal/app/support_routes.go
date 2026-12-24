package app

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"runtime"
	"strings"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/config"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
	"github.com/clutchlabsapp/mission-flow/server/internal/version"
)

// Support details: this copy of MissionFlow in a block of text, to paste
// when asking for help. It may end up in public, so it holds no names,
// addresses, keys or error messages, which can quote any of them. It is in
// English whatever the app's language, for whoever helps.
func (a *App) supportRoutes(router *api.Router) {
	router.Handle("GET /api/admin/support-details", a.supportDetails)
}

var startedAt = time.Now()

// supportText is a block being written, as headings and "Name: value" lines.
type supportText struct{ strings.Builder }

func (s *supportText) heading(text string) { fmt.Fprintf(s, "\n## %s\n", text) }

func (s *supportText) line(name, format string, args ...any) {
	fmt.Fprintf(s, "%s: %s\n", name, fmt.Sprintf(format, args...))
}

func onOff(on bool) string {
	if on {
		return "on"
	}
	return "off"
}

func (a *App) supportDetails(r *http.Request) (any, error) {
	if _, err := auth.RequireType(r, meta.AdminOperations); err != nil {
		return nil, err
	}
	s := &supportText{}
	s.WriteString("# MissionFlow support details\n")
	s.line("Taken", "%s", time.Now().UTC().Format("2006-01-02 15:04 UTC"))
	for _, write := range []func(context.Context, *supportText) error{
		a.supportApp, a.supportDatabase, a.supportSettings, a.supportPlugins, a.supportEmail, a.supportJobs,
	} {
		if err := write(r.Context(), s); err != nil {
			return nil, err
		}
	}
	return map[string]string{"text": s.String()}, nil
}

func (a *App) supportApp(_ context.Context, s *supportText) error {
	s.heading("App")
	s.line("Version", "%s", version.String())
	s.line("Runs as", "%s", a.runsAs())
	s.line("System", "%s/%s, %d CPUs, %s", runtime.GOOS, runtime.GOARCH, runtime.NumCPU(), runtime.Version())
	s.line("Running for", "%s", time.Since(startedAt).Round(time.Minute))
	return nil
}

func (a *App) runsAs() string {
	if a.Config.Desktop {
		return "desktop app"
	}
	// Docker and Podman each leave a file of their own.
	for _, mark := range []string{"/.dockerenv", "/run/.containerenv"} {
		if _, err := os.Stat(mark); err == nil {
			return "server, in a container"
		}
	}
	return "server"
}

func (a *App) supportDatabase(ctx context.Context, s *supportText) error {
	s.heading("Database")
	name, query := "SQLite", "SELECT sqlite_version()"
	if a.DB.Flavor == db.Postgres {
		name, query = "Postgres", "SHOW server_version"
	}
	var number, migration string
	if err := a.DB.Read.QueryRowContext(ctx, query).Scan(&number); err != nil {
		return err
	}
	if err := a.DB.Read.QueryRowContext(ctx, "SELECT COALESCE(MAX(name), 'none') FROM schema_migrations").Scan(&migration); err != nil {
		return err
	}
	storage, err := store.MeasureStorage(ctx, a.DB)
	if err != nil {
		return err
	}
	counts, err := store.CountAll(ctx, a.DB)
	if err != nil {
		return err
	}
	schemas, err := store.Schemas(ctx, a.DB)
	if err != nil {
		return err
	}
	s.line("Engine", "%s %s", name, number)
	s.line("Last migration", "%s", migration)
	s.line("Size", "%.1f MB", float64(storage.Bytes)/(1<<20))
	s.line("Holds", "%d users (%d active), %d objects, %d records, %d files", counts.Users, counts.ActiveUsers, len(schemas), counts.Records, counts.Files)
	return nil
}

func (a *App) supportSettings(ctx context.Context, s *supportText) error {
	zone, err := store.TimeZone(ctx, a.DB)
	if err != nil {
		return err
	}
	limit, err := store.FileLimit(ctx, a.DB)
	if err != nil {
		return err
	}
	languages, err := store.CurrentLanguages(ctx, a.DB)
	if err != nil {
		return err
	}
	var codes []string
	for _, one := range languages.Offered {
		if one.Enabled {
			codes = append(codes, one.Code)
		}
	}
	key, delivery, catalog := "not set", "on", "MissionFlow's"
	if a.Cipher != nil {
		key = "set"
	}
	if a.Config.EmailLogOnly {
		delivery = "off, only logged"
	}
	switch a.Config.PluginCatalogURL {
	case "":
		catalog = "off"
	case config.DefaultCatalogURL:
	default:
		catalog = "another one"
	}
	s.heading("Settings")
	s.line("Time zone", "%s", zone)
	s.line("Languages", "%s", strings.Join(codes, ", "))
	s.line("Largest file", "%d MB", limit>>20)
	s.line("Encryption key", "%s", key)
	s.line("Production mode", "%s", onOff(a.Config.Production))
	s.line("Trusted proxy", "%s", onOff(a.Config.TrustedProxies > 0))
	s.line("Email sending", "%s", delivery)
	s.line("Plugin catalog", "%s", catalog)
	return nil
}

func (a *App) supportPlugins(ctx context.Context, s *supportText) error {
	installed, err := a.pluginInstaller().List(ctx)
	if err != nil {
		return err
	}
	s.heading("Plugins")
	for _, p := range installed {
		if !p.IsActive {
			continue
		}
		from := ""
		if p.BuiltIn {
			from = ", built in"
		}
		s.line(p.PluginID, "%s (%.7s), %s%s", p.Tag, p.Commit, onOff(p.Enabled), from)
	}
	return nil
}

// supportEmail counts by provider and status: no address or subject.
func (a *App) supportEmail(ctx context.Context, s *supportText) error {
	s.heading("Email")
	type count struct {
		name string
		n    int
	}
	for _, part := range []struct{ title, query string }{
		{"Accounts", "SELECT provider, COUNT(*) FROM email_accounts WHERE is_active GROUP BY provider ORDER BY provider"},
		{"Messages", "SELECT status, COUNT(*) FROM email_messages GROUP BY status ORDER BY status"},
	} {
		counts, err := db.List(ctx, a.DB.Read, func(scan db.Scan) (c count, err error) {
			err = scan(&c.name, &c.n)
			return c, err
		}, part.query)
		if err != nil {
			return err
		}
		var words []string
		for _, c := range counts {
			words = append(words, fmt.Sprintf("%d %s", c.n, c.name))
		}
		if len(words) == 0 {
			words = []string{"none"}
		}
		s.line(part.title, "%s", strings.Join(words, ", "))
	}
	return nil
}

// supportJobs names the jobs that need a look; why one failed stays in
// Scheduled jobs.
func (a *App) supportJobs(ctx context.Context, s *supportText) error {
	s.heading("Scheduled jobs")
	if a.Jobs == nil {
		s.line("Status", "not running on this server")
		return nil
	}
	list, err := a.Jobs.List(ctx)
	if err != nil {
		return err
	}
	var failed, paused []string
	for _, job := range list {
		if job.LastStatus == "failed" {
			failed = append(failed, job.ID)
		}
		if job.Paused {
			paused = append(paused, job.ID)
		}
	}
	s.line("Jobs", "%d", len(list))
	for _, part := range []struct {
		name string
		ids  []string
	}{{"Failed last time", failed}, {"Paused", paused}} {
		if len(part.ids) == 0 {
			part.ids = []string{"none"}
		}
		s.line(part.name, "%s", strings.Join(part.ids, ", "))
	}
	return nil
}
