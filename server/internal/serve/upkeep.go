package serve

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/app"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/events"
	"github.com/clutchlabsapp/mission-flow/server/internal/jobs"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/pluginrun"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// IDs of MissionFlow's own scheduled jobs.
const (
	emailJob        = "email.send"
	rollupQueueJob  = "rollups.queue"
	rollupNightJob  = "rollups.nightly"
	upkeepJob       = "upkeep"
	pluginEventsJob = pluginrun.EventsJob
	actionsJob      = pluginrun.ActionsJob
	pluginUpdateJob = "plugins.updates"
)

// scheduler runs MissionFlow's background work and plugins' schedules.
func scheduler(prepared *Prepared, handler *app.App) *jobs.Scheduler {
	d, log := prepared.DB, handler.Log
	rollups := records.RollupWorker{DB: d, Log: log, Service: handler.SystemRecordService}
	retention := prepared.Config.EventRetentionDays
	system := []jobs.Job{
		{ID: emailJob, Name: "Send email", Source: jobs.System, Default: jobs.Every(30 * time.Second), RunAtStart: true,
			Description: "Sends what is waiting in the outbox. Queuing an email also starts it straight away.",
			Run:         handler.Email.Send},
		{ID: rollupQueueJob, Name: "Recount roll-ups", Source: jobs.System, Default: jobs.Every(15 * time.Second), RunAtStart: true,
			Description: "Works through roll-ups waiting to be recounted, such as a new roll-up field or one an admin asked to recalculate.",
			Run:         rollups.Tick},
		{ID: rollupNightJob, Name: "Nightly roll-up recount", Source: jobs.System, Default: jobs.DailyAt("00:05"),
			Description: "Queues roll-ups whose filters compare with today, such as This year, so they are right each new day.",
			Run:         rollups.Nightly},
		{ID: upkeepJob, Name: "Clean up", Source: jobs.System, Default: jobs.Every(time.Hour),
			Description: "Deletes changes older than the event retention and sign-ins that have expired.",
			Run:         func(ctx context.Context) error { return upkeep(ctx, d, retention, log) }},
		{ID: pluginEventsJob, Name: "Send changes to plugins", Source: jobs.System, Default: jobs.Every(5 * time.Second), RunAtStart: true,
			Description: "Hands plugins the record changes they listen for.",
			Run:         handler.Plugins.Events},
		{ID: actionsJob, Name: "Check payments", Source: jobs.System, Default: jobs.Every(time.Minute),
			Description: "Asks payment services about payments still waiting, in case a webhook never came, and expires those left too long.",
			Run:         handler.Plugins.CheckActions},
		{ID: app.MoveFilesJob, Name: "Move files", Source: jobs.System, Default: jobs.Every(time.Minute), RunAtStart: true,
			Description: "Takes files, a few at a time, to the file store chosen under Setup › Overview, and saves them again when encryption is turned on or off.",
			Run:         func(ctx context.Context) error { return handler.Files.Move(ctx, log) }},
		{ID: pluginUpdateJob, Name: "Check for plugin updates", Source: jobs.System, Default: jobs.Every(24 * time.Hour),
			Description: "Downloads the list of plugins to browse, and looks for newer releases of the plugins installed. It never installs one.",
			Run:         handler.DailyPluginCheck},
	}
	return &jobs.Scheduler{DB: d, Log: log, Zone: meta.Zone, Sources: []jobs.Source{
		func(context.Context) ([]jobs.Job, error) { return system, nil },
		handler.Plugins.Jobs,
	}}
}

// upkeep prunes old events, expired sessions, finished password resets and
// webhook calls long since handled.
func upkeep(ctx context.Context, d *db.DB, retentionDays int, log *slog.Logger) error {
	n, pruneErr := events.Prune(ctx, d, retentionDays)
	if n > 0 {
		log.Info("pruned events", "count", n, "olderThanDays", retentionDays)
	}
	return errors.Join(pruneErr, store.DeleteExpiredSessions(ctx, d),
		store.DeleteOldPasswordResets(ctx, d, time.Now().Add(-24*time.Hour)), pluginrun.DeleteOldCalls(ctx, d))
}
