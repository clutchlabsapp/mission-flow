// Package app ties the server together: its settings, database and routes,
// and the request handlers that need all three.
package app

import (
	"log/slog"

	"github.com/clutchlabsapp/mission-flow/server-go/internal/api"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/config"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/db"
)

// App is what every handler shares.
type App struct {
	Config config.Config
	DB     *db.DB
	Log    *slog.Logger
	API    *api.Server
}

// New is an app over an open database.
func New(cfg config.Config, database *db.DB, log *slog.Logger) *App {
	return &App{
		Config: cfg,
		DB:     database,
		Log:    log,
		API:    &api.Server{Release: cfg.Production, Log: log},
	}
}
