// The user tests' own program (user-testing/ at the top of the repository).
// It is never shipped. It does three things the tests need and the app
// rightly won't do for them:
//
//	usertesting desktop <folder>         the desktop app without its window
//	usertesting install-plugin <folder>  installs a plugin from a folder, turned off
//	usertesting serve <port>             the server, with its way out to the web changed (serve.go)
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	_ "time/tzdata" // as the desktop app has it

	"github.com/clutchlabsapp/mission-flow/server/internal/desktop"
	"github.com/clutchlabsapp/mission-flow/server/internal/objects"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins"
	"github.com/clutchlabsapp/mission-flow/server/internal/serve"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: usertesting desktop|install-plugin <folder>, or serve <port>")
		os.Exit(2)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	var err error
	switch os.Args[1] {
	case "desktop":
		err = runDesktop(ctx, os.Args[2], log)
	case "install-plugin":
		err = installPlugin(ctx, os.Args[2], log)
	case "serve":
		err = runServer(ctx, os.Args[2], log)
	default:
		err = fmt.Errorf("unknown command %s", os.Args[1])
	}
	if err != nil {
		log.Error(err.Error())
		os.Exit(1)
	}
}

// runDesktop starts the desktop app with its data under folder, prints the
// address its window would open, and serves until told to stop.
func runDesktop(ctx context.Context, folder string, log *slog.Logger) error {
	w := &window{saved: filepath.Join(folder, "saved"), backups: filepath.Join(folder, "backups"), quit: make(chan struct{}, 1)}
	home := filepath.Join(folder, "home")
	for _, dir := range []string{w.saved, w.backups, home} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return err
		}
	}
	running, err := desktop.Start(ctx, desktop.PathsIn(filepath.Join(folder, "data"), home), w, log)
	if err != nil {
		return err
	}
	defer running.Stop()
	fmt.Println(running.Enter)
	select {
	case <-ctx.Done():
	case <-w.quit:
	}
	return nil
}

// window stands in for the app's window: a person who accepts every
// suggested file name, and picks one folder for backups.
type window struct {
	saved, backups string
	quit           chan struct{}
}

func (w *window) SaveFile(_, name string, content []byte) (string, error) {
	path := filepath.Join(w.saved, filepath.Base(name))
	return path, os.WriteFile(path, content, 0o600)
}
func (w *window) ChooseFolder(string) (string, error) { return w.backups, nil }
func (w *window) ChooseFile(string) (string, error)   { return "", nil }
func (w *window) OpenURL(string)                      {}
func (w *window) Quit()                               { w.quit <- struct{}{} }

// installPlugin installs the plugin in folder into the database the
// environment names, with the checks an install from a repository gets.
func installPlugin(ctx context.Context, folder string, log *slog.Logger) error {
	prepared, err := serve.Prepare(ctx, log)
	if err != nil {
		return err
	}
	defer prepared.DB.Close()
	release, err := plugins.ReadRelease(os.DirFS(folder), "https://example.org/"+filepath.Base(folder))
	if err != nil {
		return err
	}
	installer := plugins.Installer{DB: prepared.DB, Objects: objects.Admin{DB: prepared.DB, Cipher: prepared.Cipher, Log: log}}
	plan, err := installer.Plan(ctx, release)
	if err != nil {
		return err
	}
	_, err = installer.Install(ctx, plan, nil)
	return err
}
