// MissionFlow as an application on one computer: the server on 127.0.0.1,
// shown in the app's own window. Its data, key, backups and updates are
// internal/desktop's; this program is the window around them.
//
// Build it with the desktop and production tags, on the system it's for:
//
//	go build -tags desktop,production -ldflags "-H windowsgui" -o MissionFlow.exe ./cmd/desktop  (Windows)
//	CGO_ENABLED=1 go build -tags desktop,production -o MissionFlow ./cmd/desktop                  (Mac)
//
// desktop/build.sh at the top of the repository makes the installers.
package main

import (
	"context"
	"fmt"
	"html"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	goruntime "runtime"
	_ "time/tzdata" // time zones work on computers without zoneinfo

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/menu"
	"github.com/wailsapp/wails/v2/pkg/menu/keys"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/mac"
	"github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/clutchlabsapp/mission-flow/server/internal/desktop"
	"github.com/clutchlabsapp/mission-flow/server/internal/version"
)

func main() {
	desktop.WaitAfter(os.Args[1:])
	paths, err := desktop.DefaultPaths()
	var log *slog.Logger
	if err == nil {
		log = openLog(paths)
	} else {
		log = slog.New(slog.NewTextHandler(os.Stderr, nil))
	}

	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	shell := &shell{}
	var running *desktop.Running
	if err == nil {
		running, err = desktop.Start(ctx, paths, shell, log)
	}

	app := &options.App{
		Title:     "MissionFlow",
		Width:     1280,
		Height:    840,
		MinWidth:  360,
		MinHeight: 480,
		// The app's own background, so the window isn't white while it loads.
		BackgroundColour: &options.RGBA{R: 247, G: 249, B: 248, A: 255},
		AssetServer:      &assetserver.Options{Handler: first(running, err, log)},
		Menu:             appMenu(shell),
		OnStartup:        func(ctx context.Context) { shell.ctx = ctx },
		OnShutdown: func(context.Context) {
			if running != nil {
				running.Stop()
			}
			stop()
		},
		Mac: &mac.Options{About: &mac.AboutInfo{Title: "MissionFlow", Message: "Version " + version.Number}},
	}
	// Opening MissionFlow again brings its window forward. Linux, which is
	// only for trying the window out, has no session bus to share the lock on.
	if goruntime.GOOS != "linux" {
		app.SingleInstanceLock = &options.SingleInstanceLock{
			UniqueId: "app.missionflow.desktop",
			OnSecondInstanceLaunch: func(options.SecondInstanceData) {
				runtime.WindowUnminimise(shell.ctx)
				runtime.Show(shell.ctx)
			},
		}
	}
	if !show(wails.Run, app, log) {
		os.Exit(1)
	}
}

// first is the window's first page: the app, or why it couldn't start.
func first(running *desktop.Running, err error, log *slog.Logger) http.Handler {
	if err != nil {
		log.Error("could not start", "error", err)
		return problem(err)
	}
	return enter(running.Enter)
}

// show runs the window until it closes, and is whether it worked.
func show(run func(*options.App) error, app *options.App, log *slog.Logger) bool {
	if err := run(app); err != nil {
		log.Error("the window failed", "error", err)
		return false
	}
	return true
}

// openLog writes the app's log to MissionFlow.log in its data folder,
// starting afresh once it passes 5 MB.
func openLog(paths desktop.Paths) *slog.Logger {
	os.MkdirAll(paths.Data, 0o700)
	path := filepath.Join(paths.Data, "MissionFlow.log")
	flags := os.O_CREATE | os.O_WRONLY | os.O_APPEND
	if info, err := os.Stat(path); err == nil && info.Size() > 5<<20 {
		flags |= os.O_TRUNC
	}
	file, err := os.OpenFile(path, flags, 0o600)
	if err != nil {
		return slog.New(slog.NewTextHandler(os.Stderr, nil))
	}
	return slog.New(slog.NewTextHandler(io.MultiWriter(file, os.Stderr), nil))
}

// enter sends the window on to the app. The window starts at its own
// address, and only a page of its own can take it to 127.0.0.1: it doesn't
// follow a redirect there.
func enter(address string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprintf(w, `<!doctype html><meta charset="utf-8"><title>MissionFlow</title><script>location.replace(%q)</script>`, address)
	})
}

// problem is the page shown when the app couldn't start.
func problem(err error) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprintf(w, `<!doctype html><meta charset="utf-8"><title>MissionFlow</title>
<body style="font:16px/1.5 system-ui,sans-serif;max-width:40rem;margin:4rem auto;padding:0 1rem;color:#10231f">
<h1 style="font-size:1.5rem">MissionFlow couldn't start</h1>
<p>%s</p>
<p style="color:#4b5f5a">The log in MissionFlow's data folder has the details.</p></body>`, html.EscapeString(err.Error()))
	})
}

// appMenu gives the Mac its usual menus, which also make copy, paste and
// quitting work by keyboard. Windows has no menu bar.
func appMenu(s *shell) *menu.Menu {
	if goruntime.GOOS != "darwin" {
		return nil
	}
	m := menu.NewMenu()
	m.Append(menu.AppMenu())
	m.Append(menu.EditMenu())
	view := m.AddSubmenu("View")
	view.AddText("Reload", keys.CmdOrCtrl("r"), func(*menu.CallbackData) { runtime.WindowReload(s.ctx) })
	m.Append(menu.WindowMenu())
	return m
}
