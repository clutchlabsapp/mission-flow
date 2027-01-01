// Package app ties the server together: its settings, database and routes,
// and the request handlers that need all three.
package app

import (
	"context"
	"github.com/clutchlabsapp/mission-flow/server/internal/filestore"
	"io/fs"
	"log/slog"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/cipher"
	"github.com/clutchlabsapp/mission-flow/server/internal/config"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/email"
	"github.com/clutchlabsapp/mission-flow/server/internal/forms"
	"github.com/clutchlabsapp/mission-flow/server/internal/help"
	"github.com/clutchlabsapp/mission-flow/server/internal/jobs"
	"github.com/clutchlabsapp/mission-flow/server/internal/oidc"
	"github.com/clutchlabsapp/mission-flow/server/internal/pluginrun"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins"
	"github.com/clutchlabsapp/mission-flow/server/internal/ratelimit"
)

// App is what every handler shares.
type App struct {
	Config config.Config
	DB     *db.DB
	Cipher *cipher.Cipher
	Log    *slog.Logger
	API    *api.Server
	// FormGuard, when set, must pass every form submission.
	FormGuard forms.Guard
	// FormLimiter caps form submissions per client address.
	FormLimiter *ratelimit.Limiter
	// LookupLimiter caps the searches public forms make for lookup choices.
	LookupLimiter *ratelimit.Limiter
	// SignInAddressLimiter caps sign-in attempts per client address, and
	// SignInEmailLimiter per email, so neither guessing many passwords for
	// one account nor spreading guesses over many addresses goes unchecked.
	SignInAddressLimiter *ratelimit.Limiter
	SignInEmailLimiter   *ratelimit.Limiter
	// MFALimiter caps two-step sign-in codes, and passwords typed again to
	// change it, per user: a 6-digit code is guessable without a cap.
	MFALimiter *ratelimit.Limiter
	// ResetAddressLimiter caps password resets asked for and tried per
	// client address, and ResetEmailLimiter those asked for, and
	// ResetCodeLimiter codes tried, per email.
	ResetAddressLimiter *ratelimit.Limiter
	ResetEmailLimiter   *ratelimit.Limiter
	ResetCodeLimiter    *ratelimit.Limiter
	// SignInTripLimiter caps trips to outside sign-in providers per client
	// address: two a sign-in, for a whole office at once.
	SignInTripLimiter *ratelimit.Limiter
	// OIDC checks who people are with outside sign-in providers.
	OIDC *oidc.Client
	// Later runs work after a request is answered, so how long the answer
	// took says nothing about the work.
	Later func(work func())
	// SearchLimiter caps app-wide searches per user.
	SearchLimiter *ratelimit.Limiter
	// EndpointLimiter caps calls to plugins' endpoints, per token or, on a
	// public one, per client address.
	EndpointLimiter *ratelimit.Limiter
	// Email sends what is queued in the outbox, and SignIns holds Office 365
	// and Gmail sign-ins; both nil until the server starts sending.
	Email   *email.Worker
	SignIns *email.SignIns
	// HelpDocs is the documentation the help pages started from, which
	// reset and the newer-version check compare against.
	HelpDocs fs.FS
	// Site is the built web app, whose words the app's own emails use. Nil
	// when the API runs alone: they are then in English.
	Site fs.FS
	// PluginSource is where plugin releases are read from.
	PluginSource plugins.Source
	// FetchCatalog downloads the list of plugins on offer.
	FetchCatalog func(ctx context.Context, url string) ([]byte, error)
	// Plugins runs installed plugins' logic.
	Plugins *pluginrun.Runner
	// Jobs runs background work on schedules admins can change; nil until
	// the server starts it.
	Jobs *jobs.Scheduler
	// Files keeps files' bytes in the database or the store an
	// administrator chose.
	Files *filestore.Files
}

// Form submissions allowed per address per window.
const (
	FormSubmissionLimit  = 20
	FormSubmissionWindow = 10 * time.Minute
	// A person typing into a lookup searches once a pause; this allows many
	// forms' worth without letting a script page through the records.
	LookupSearchLimit = 300
	// An office behind one address may have several people signing in at
	// once; one account sees far fewer attempts unless it is being guessed.
	SignInAddressLimit = 30
	SignInEmailLimit   = 10
	SignInTripLimit    = 200
	SignInWindow       = 10 * time.Minute
	// Each code tried checks three, so ten tries a window is 30 in a
	// million: years of guessing on average.
	MFALimit = 10
	// Search-as-you-type sends a search per pause in typing; this allows a
	// busy minute of that, not a script reading every record.
	SearchLimit   = 60
	SearchWindow  = time.Minute
	SearchTimeout = 5 * time.Second
	// Each call to a plugin's endpoint runs its code, so a caller gets
	// about one a second.
	EndpointLimit  = 60
	EndpointWindow = time.Minute
)

// New is an app over an open database.
func New(cfg config.Config, database *db.DB, fields *cipher.Cipher, log *slog.Logger) *App {
	a := &App{
		Config:               cfg,
		DB:                   database,
		Cipher:               fields,
		Log:                  log,
		API:                  &api.Server{Release: cfg.Production, Log: log},
		FormLimiter:          &ratelimit.Limiter{Limit: FormSubmissionLimit, Window: FormSubmissionWindow},
		LookupLimiter:        &ratelimit.Limiter{Limit: LookupSearchLimit, Window: FormSubmissionWindow},
		SignInAddressLimiter: &ratelimit.Limiter{Limit: SignInAddressLimit, Window: SignInWindow},
		SignInEmailLimiter:   &ratelimit.Limiter{Limit: SignInEmailLimit, Window: SignInWindow},
		MFALimiter:           &ratelimit.Limiter{Limit: MFALimit, Window: SignInWindow},
		ResetAddressLimiter:  &ratelimit.Limiter{Limit: SignInAddressLimit, Window: SignInWindow},
		ResetEmailLimiter:    &ratelimit.Limiter{Limit: SignInEmailLimit, Window: SignInWindow},
		ResetCodeLimiter:     &ratelimit.Limiter{Limit: SignInEmailLimit, Window: SignInWindow},
		SignInTripLimiter:    &ratelimit.Limiter{Limit: SignInTripLimit, Window: SignInWindow},
		Later:                func(work func()) { go work() },
		SearchLimiter:        &ratelimit.Limiter{Limit: SearchLimit, Window: SearchWindow},
		EndpointLimiter:      &ratelimit.Limiter{Limit: EndpointLimit, Window: EndpointWindow},
		HelpDocs:             help.Docs(),
		PluginSource:         plugins.Git{},
		FetchCatalog:         plugins.FetchCatalog,
	}
	a.Files = &filestore.Files{DB: database, Cipher: fields, Alert: a.fileStoreAlert}
	a.Plugins = &pluginrun.Runner{DB: database, Cipher: fields, Log: log,
		Lag: time.Duration(cfg.EventLagSeconds * float64(time.Second)), QueueEmail: a.queueEmail, OnAction: a.onAction,
		Files: a.Files}
	a.Files.Remotes = a.Plugins.Remote
	a.OIDC = &oidc.Client{HTTP: a.Plugins.HTTPClient}
	return a
}
