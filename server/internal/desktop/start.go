package desktop

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/app"
	"github.com/clutchlabsapp/mission-flow/server/internal/serve"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
	"github.com/clutchlabsapp/mission-flow/server/internal/version"
)

// PreferredPort is the 127.0.0.1 port the app tries first. It is kept once
// used, since the window's saved preferences belong to its address.
const PreferredPort = 47110

// Shell is what the app's window does for the server: the system's own
// dialogs, opening links in the browser, and quitting. cmd/desktop provides
// it.
type Shell interface {
	// SaveFile asks where to save content, offering name; "" if cancelled.
	SaveFile(title, name string, content []byte) (string, error)
	// ChooseFolder asks for a folder; "" if cancelled.
	ChooseFolder(title string) (string, error)
	// ChooseFile asks for a file; "" if cancelled.
	ChooseFile(title string) (string, error)
	// OpenURL opens an address in the person's browser.
	OpenURL(url string)
	// Quit closes the window and ends the app.
	Quit()
}

// Running is the app's server, started.
type Running struct {
	// Enter is the address the window opens first. It carries the launch
	// token, which the desktop's own routes require, so another program on
	// this computer, or a web page, can't use them.
	Enter string

	paths    Paths
	settings *settingsFile
	app      *app.App
	prepared *serve.Prepared
	shell    Shell
	log      *slog.Logger
	token    string
	origin   string
	server   *http.Server
	client   *http.Client
	// KeyCreated is set when this start made the key: a new install.
	KeyCreated bool
	// RestoreError is why a restore just tried couldn't be used.
	RestoreError string
	// busy is held while a backup, restore or update runs.
	busy sync.Mutex
	// relaunch starts the app again, and install runs a downloaded update;
	// tests replace both.
	relaunch func() error
	install  func(Paths, string) error
}

// relaunchSelf starts this program again once it has quit.
func relaunchSelf() error {
	executable, err := appExecutable()
	if err == nil {
		err = Relaunch(executable)
	}
	return err
}

// Start opens the database in the person's data folder and serves the app
// on 127.0.0.1, ready for the window. It applies a restore scheduled last
// time, and puts the old database back if the backup won't open.
func Start(ctx context.Context, p Paths, shell Shell, log *slog.Logger) (*Running, error) {
	if err := os.MkdirAll(p.Data, 0o700); err != nil {
		return nil, err
	}
	key, created, err := LoadKey(p)
	if err != nil {
		return nil, err
	}
	r := &Running{paths: p, settings: &settingsFile{path: p.Settings}, shell: shell, log: log,
		KeyCreated: created, client: &http.Client{Timeout: 10 * time.Minute}, relaunch: relaunchSelf, install: install}

	aside, err := applyRestore(p, time.Now())
	if err != nil {
		log.Error("the backup couldn't be put in place", "error", err)
		r.RestoreError = "That backup couldn't be put in place, so MissionFlow kept the data you had: " + err.Error()
	}
	getenv := environment(p, key)
	prepared, err := serve.PrepareFrom(ctx, log, getenv)
	if err != nil && aside != "" {
		log.Error("the restored backup won't open; putting the database back", "error", err)
		r.RestoreError = "That backup couldn't be opened, so MissionFlow kept the data you had: " + err.Error()
		if undo := undoRestore(p, aside); undo != nil {
			return nil, errors.Join(err, undo)
		}
		prepared, err = serve.PrepareFrom(ctx, log, getenv)
	}
	if err != nil {
		return nil, err
	}
	prepared.Config.Desktop = true
	r.prepared = prepared
	// Whoever opens the app signs in, however it closed last time and
	// whatever a restored backup held.
	if err := store.DeleteAllSessions(ctx, prepared.DB); err != nil {
		prepared.DB.Close()
		return nil, err
	}
	handler, site, err := serve.Boot(ctx, prepared, nil, log)
	if err != nil {
		prepared.DB.Close()
		return nil, err
	}
	r.app = handler

	listener, err := r.listen()
	if err != nil {
		prepared.DB.Close()
		return nil, err
	}
	r.origin = "http://" + listener.Addr().String()
	token := make([]byte, 32)
	rand.Read(token)
	r.token = hex.EncodeToString(token)
	r.Enter = r.origin + enterPath + "?token=" + r.token
	r.server = &http.Server{Handler: r.guard(r.routes(site)), ReadHeaderTimeout: 10 * time.Second}
	serve.Background(ctx, prepared, handler)
	go r.server.Serve(listener)
	go r.every(ctx, time.Minute, time.Hour, r.backUpIfDue)
	go r.every(ctx, 2*time.Minute, 6*time.Hour, r.checkIfDue)
	log.Info("serving", "address", r.origin, "data", p.Data, "version", version.String())
	return r, nil
}

// environment is the settings the server reads, for the desktop: its own
// SQLite file and key, and nothing from the process's environment.
func environment(p Paths, key string) func(string) string {
	values := map[string]string{
		"DATABASE_URL":   "sqlite://" + p.Database,
		"ENCRYPTION_KEY": key,
		// Only this computer reaches the app, over 127.0.0.1.
		"SESSION_COOKIE_SECURE": "false",
		// Nobody outside can reach a form, so forms are for people signed in.
		"FORMS_NEED_SIGN_IN": "true",
	}
	return func(name string) string { return values[name] }
}

// bind takes a port; tests replace it.
var bind = net.Listen

// listen takes the port used last time, or the preferred one, or any free
// one, and remembers it.
func (r *Running) listen() (net.Listener, error) {
	saved := r.settings.Load().Port
	var ports []int
	if saved != 0 {
		ports = append(ports, saved)
	}
	for _, port := range append(ports, PreferredPort, 0) {
		listener, err := bind("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)))
		if err != nil {
			continue
		}
		chosen := listener.Addr().(*net.TCPAddr).Port
		if chosen != saved {
			r.remember(func(s *Settings) { s.Port = chosen })
		}
		return listener, nil
	}
	return nil, errors.New("could not find a free port on 127.0.0.1")
}

// remember saves settings the app can do without; a failure is logged.
func (r *Running) remember(change func(*Settings)) {
	if _, err := r.settings.Update(change); err != nil {
		r.log.Warn("could not save this computer's settings", "error", err)
	}
}

// Stop ends the server, signs everyone out and closes the database.
func (r *Running) Stop() {
	shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	r.server.Shutdown(shutdown)
	// The next start does this too, so a failure here isn't the last word.
	if err := store.DeleteAllSessions(shutdown, r.prepared.DB); err != nil {
		r.log.Warn("could not sign everyone out", "error", err)
	}
	r.prepared.DB.Close()
}

// guard refuses requests whose Host isn't this server's own address, so a
// web page that points a name of its own at 127.0.0.1 can't read the app.
func (r *Running) guard(next http.Handler) http.Handler {
	host := r.origin[len("http://"):]
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.Host != host {
			http.Error(w, "MissionFlow only answers at "+r.origin, http.StatusMisdirectedRequest)
			return
		}
		next.ServeHTTP(w, req)
	})
}

// fromWindow says whether a request carries the launch token's cookie, which
// only the app's own window has.
func (r *Running) fromWindow(req *http.Request) bool {
	cookie, err := req.Cookie(windowCookie)
	return err == nil && subtle.ConstantTimeCompare([]byte(cookie.Value), []byte(r.token)) == 1
}

// every runs job after first, then each interval, until ctx ends.
func (r *Running) every(ctx context.Context, first, interval time.Duration, job func(context.Context)) {
	timer := time.NewTimer(first)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			job(ctx)
			timer.Reset(interval)
		}
	}
}

// backUpIfDue takes the daily backup, once a folder is chosen.
func (r *Running) backUpIfDue(ctx context.Context) {
	s := r.settings.Load()
	if s.BackupFolder == "" || time.Since(s.LastBackup) < BackupEvery {
		return
	}
	r.backUp(ctx, s.BackupFolder)
}

// backUp takes a backup now and records how it went.
func (r *Running) backUp(ctx context.Context, folder string) (Backup, error) {
	r.busy.Lock()
	defer r.busy.Unlock()
	backup, err := BackUp(ctx, r.prepared.DB, folder, time.Now())
	r.remember(func(s *Settings) {
		if err != nil {
			s.LastBackupError = err.Error()
			return
		}
		s.LastBackup, s.LastBackupError = backup.Taken, ""
	})
	if err != nil {
		r.log.Error("backup failed", "folder", folder, "error", err)
	} else {
		r.log.Info("backed up", "file", backup.Path)
	}
	return backup, err
}

// checkIfDue looks for a new release once a day.
func (r *Running) checkIfDue(ctx context.Context) {
	if time.Since(r.settings.Load().LastUpdateCheck) < CheckEvery {
		return
	}
	r.checkForUpdate(ctx)
}

// checkForUpdate asks GitHub for the newest release and remembers it.
func (r *Running) checkForUpdate(ctx context.Context) (*Release, error) {
	release, err := LatestRelease(ctx, r.client, ReleasesURL)
	if err != nil {
		r.log.Warn("could not check for a new version", "error", err)
		return nil, err
	}
	r.remember(func(s *Settings) { s.LastUpdateCheck, s.Latest = time.Now(), release })
	return release, nil
}
