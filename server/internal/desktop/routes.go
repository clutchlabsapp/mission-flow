package desktop

import (
	"context"
	"crypto/subtle"
	"io"
	"mime"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/must"
	"github.com/clutchlabsapp/mission-flow/server/internal/version"
)

const (
	// enterPath is where the window starts: it trades the launch token for
	// the window's cookie.
	enterPath = "/api/desktop/enter"
	// windowCookie holds the launch token in the window.
	windowCookie = "mf_window"
	// MaxSave is the largest file the app saves for the window.
	MaxSave = 512 << 20
)

// routes are the desktop's own routes, under /api/desktop, ahead of the
// app's.
func (r *Running) routes(site http.Handler) http.Handler {
	router := api.NewRouter(r.app.API)
	router.HandleWriter("GET "+enterPath, r.enter)
	router.Handle("GET /api/desktop", r.status)
	router.HandleWriter("POST /api/desktop/first-run", r.firstRun)
	router.HandleHTTP("POST /api/desktop/save", http.HandlerFunc(r.save))
	router.Handle("POST /api/desktop/save-url", func(req *http.Request) (any, error) { return r.saveURL(req, site) })
	router.Handle("POST /api/desktop/open", r.open)
	router.Handle("GET /api/desktop/backups", r.backups)
	router.Handle("POST /api/desktop/backups/folder", r.chooseBackupFolder)
	router.Handle("POST /api/desktop/backups", r.backUpNow)
	router.Handle("POST /api/desktop/restore", r.restore)
	router.Handle("POST /api/desktop/key", r.saveKey)
	router.Handle("GET /api/desktop/update", r.updateStatus)
	router.Handle("POST /api/desktop/update/check", r.checkNow)
	router.Handle("POST /api/desktop/update", r.update)
	desktop := r.app.RefuseForged(r.app.Authenticate(router))
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.URL.Path == "/api/desktop" || strings.HasPrefix(req.URL.Path, "/api/desktop/") {
			w.Header().Set("Cache-Control", "no-store")
			desktop.ServeHTTP(w, req)
			return
		}
		site.ServeHTTP(w, req)
	})
}

var errNotWindow = api.Fail(http.StatusForbidden, "Only MissionFlow's own window can do that")

// window allows a request from the app's window, from anyone.
func (r *Running) window(req *http.Request) error {
	if !r.fromWindow(req) {
		return errNotWindow
	}
	return nil
}

// signedIn allows a signed-in person in the app's window.
func (r *Running) signedIn(req *http.Request) error {
	if err := r.window(req); err != nil {
		return err
	}
	_, err := auth.Require(req)
	return err
}

// operator allows whoever looks after backups and updates, in the app's
// window.
func (r *Running) operator(req *http.Request) error {
	if err := r.window(req); err != nil {
		return err
	}
	_, err := auth.RequireType(req, meta.AdminOperations)
	return err
}

// admin allows an administrator in the app's window. Only they may save the
// encryption key, which opens every encrypted field in a backup.
func (r *Running) admin(req *http.Request) error {
	if err := r.window(req); err != nil {
		return err
	}
	_, err := auth.RequireAdmin(req)
	return err
}

// enter swaps the launch token for the window's cookie and opens the app.
func (r *Running) enter(w http.ResponseWriter, req *http.Request) (any, error) {
	if !r.validToken(req.URL.Query().Get("token")) {
		return nil, errNotWindow
	}
	http.SetCookie(w, &http.Cookie{Name: windowCookie, Value: r.token, Path: "/",
		HttpOnly: true, SameSite: http.SameSiteStrictMode})
	http.Redirect(w, req, "/", http.StatusSeeOther)
	return api.Written{}, nil
}

func (r *Running) validToken(token string) bool {
	return subtle.ConstantTimeCompare([]byte(token), []byte(r.token)) == 1
}

type statusOut struct {
	Desktop bool `json:"desktop"`
	// FirstRun says nobody has an account yet: the window shows the
	// first-run screen.
	FirstRun bool `json:"firstRun"`
	// Window says the request came from the app's window.
	Window       bool   `json:"window"`
	RestoreError string `json:"restoreError,omitempty"`
}

// status tells the web app it runs on the desktop, and whether to set up.
func (r *Running) status(req *http.Request) (any, error) {
	hasUsers, err := r.app.HasUsers(req)
	if err != nil {
		return nil, err
	}
	out := statusOut{Desktop: true, FirstRun: !hasUsers, Window: r.fromWindow(req)}
	if out.Window {
		out.RestoreError = r.RestoreError
	}
	return out, nil
}

// firstRun makes the person who installed the app its administrator.
func (r *Running) firstRun(w http.ResponseWriter, req *http.Request) (any, error) {
	if err := r.window(req); err != nil {
		return nil, err
	}
	var input struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := api.DecodeRequired(req, &input, "name", "email", "password"); err != nil {
		return nil, err
	}
	user, err := r.app.ClaimAsAdmin(w, req, input.Email, input.Name, input.Password)
	if err != nil {
		return nil, err
	}
	return user.Public(), nil
}

type savedOut struct {
	// Saved is where the file went; empty when the person cancelled.
	Saved string `json:"saved"`
}

// save asks where to save a file the web app made, such as a CSV export,
// and saves it there. The window has no downloads of its own.
func (r *Running) save(w http.ResponseWriter, req *http.Request) {
	if err := r.signedIn(req); err != nil {
		r.app.API.WriteError(w, req, err)
		return
	}
	content, err := io.ReadAll(http.MaxBytesReader(w, req.Body, MaxSave))
	if err != nil {
		r.app.API.WriteError(w, req, api.Fail(http.StatusRequestEntityTooLarge, "That file is too large to save"))
		return
	}
	saved, err := r.shell.SaveFile("Save", cleanName(req.URL.Query().Get("name")), content)
	if err != nil {
		r.app.API.WriteError(w, req, err)
		return
	}
	api.WriteJSON(w, http.StatusOK, savedOut{Saved: saved})
}

// saveURL saves what one of the app's own addresses answers, such as an
// attachment, asking the app as the person who clicked.
func (r *Running) saveURL(req *http.Request, site http.Handler) (any, error) {
	if err := r.signedIn(req); err != nil {
		return nil, err
	}
	var input struct {
		Path string `json:"path"`
		Name string `json:"name"`
	}
	if err := api.DecodeRequired(req, &input, "path"); err != nil {
		return nil, err
	}
	target, err := url.Parse(input.Path)
	if err != nil || target.Scheme != "" || target.Host != "" || !strings.HasPrefix(target.Path, "/") ||
		strings.HasPrefix(target.Path, "/api/desktop") {
		return nil, api.Fail(http.StatusBadRequest, "That isn't one of MissionFlow's addresses")
	}
	inner := must.Get(http.NewRequestWithContext(req.Context(), http.MethodGet, target.RequestURI(), nil))
	inner.Host = req.Host
	inner.Header.Set("Cookie", req.Header.Get("Cookie"))
	answer := httptest.NewRecorder()
	site.ServeHTTP(answer, inner)
	if answer.Code != http.StatusOK {
		return nil, api.Fail(http.StatusBadGateway, "That file couldn't be fetched to save")
	}
	name := input.Name
	if name == "" {
		if _, params, err := mime.ParseMediaType(answer.Header().Get("Content-Disposition")); err == nil {
			name = params["filename"]
		}
	}
	if name == "" {
		name = filepath.Base(target.Path)
	}
	saved, err := r.shell.SaveFile("Save", cleanName(name), answer.Body.Bytes())
	return savedOut{Saved: saved}, err
}

// cleanName keeps a suggested file name to a name, without folders.
func cleanName(name string) string {
	name = filepath.Base(strings.ReplaceAll(name, "\\", "/"))
	if name == "." || name == "/" || name == "" {
		return "download"
	}
	return name
}

// open opens a web address in the person's browser.
func (r *Running) open(req *http.Request) (any, error) {
	if err := r.window(req); err != nil {
		return nil, err
	}
	var input struct {
		URL string `json:"url"`
	}
	if err := api.DecodeRequired(req, &input, "url"); err != nil {
		return nil, err
	}
	target, err := url.Parse(input.URL)
	if err != nil || (target.Scheme != "https" && target.Scheme != "http" && target.Scheme != "mailto") {
		return nil, api.Fail(http.StatusBadRequest, "Only web and email links open in the browser")
	}
	r.shell.OpenURL(target.String())
	return api.Status(http.StatusNoContent), nil
}

type backupsOut struct {
	Folder          string     `json:"folder"`
	LastBackup      *time.Time `json:"lastBackup"`
	LastBackupError string     `json:"lastBackupError,omitempty"`
	Backups         []Backup   `json:"backups"`
	Keep            int        `json:"keep"`
	DataFolder      string     `json:"dataFolder"`
	KeyFile         string     `json:"keyFile"`
}

// backups describes this computer's backups.
func (r *Running) backups(req *http.Request) (any, error) {
	if err := r.operator(req); err != nil {
		return nil, err
	}
	s := r.settings.Load()
	out := backupsOut{Folder: s.BackupFolder, LastBackupError: s.LastBackupError, Backups: []Backup{},
		Keep: KeepBackups, DataFolder: r.paths.Data, KeyFile: r.paths.Key}
	if !s.LastBackup.IsZero() {
		out.LastBackup = &s.LastBackup
	}
	if s.BackupFolder != "" {
		if found, err := Backups(s.BackupFolder); err == nil {
			out.Backups = append(out.Backups, found...)
		} else if out.LastBackupError == "" {
			out.LastBackupError = "MissionFlow can't read the backup folder: " + err.Error()
		}
	}
	return out, nil
}

// chooseBackupFolder asks for the folder daily backups go to, and takes the
// first backup there.
func (r *Running) chooseBackupFolder(req *http.Request) (any, error) {
	if err := r.operator(req); err != nil {
		return nil, err
	}
	folder, err := r.shell.ChooseFolder("Choose where MissionFlow saves its daily backups")
	if err != nil {
		return nil, err
	}
	if folder == "" {
		return r.backups(req)
	}
	// The backup comes first, so a folder that doesn't work never replaces
	// one that does.
	if _, err := r.backUp(req.Context(), folder); err != nil {
		return nil, api.Fail(http.StatusUnprocessableEntity, "MissionFlow can't save backups there: "+err.Error())
	}
	if _, err := r.settings.Update(func(s *Settings) { s.BackupFolder = folder }); err != nil {
		return nil, err
	}
	return r.backups(req)
}

// backUpNow takes a backup without waiting for the day's.
func (r *Running) backUpNow(req *http.Request) (any, error) {
	if err := r.operator(req); err != nil {
		return nil, err
	}
	folder := r.settings.Load().BackupFolder
	if folder == "" {
		return nil, api.Fail(http.StatusBadRequest, "Choose a backup folder first")
	}
	if _, err := r.backUp(req.Context(), folder); err != nil {
		return nil, api.Fail(http.StatusUnprocessableEntity, err.Error())
	}
	return r.backups(req)
}

type restoreOut struct {
	// Restarting says MissionFlow is closing to put the backup in place.
	Restarting bool `json:"restarting"`
}

// restore asks for a backup, checks it, and restarts the app to put it in
// place of the database.
func (r *Running) restore(req *http.Request) (any, error) {
	if err := r.operator(req); err != nil {
		return nil, err
	}
	backup, err := r.shell.ChooseFile("Choose the backup to restore")
	if err != nil || backup == "" {
		return restoreOut{}, err
	}
	r.busy.Lock()
	defer r.busy.Unlock()
	if err := ScheduleRestore(req.Context(), r.paths, backup); err != nil {
		return nil, api.Fail(http.StatusUnprocessableEntity, err.Error())
	}
	r.log.Info("restoring at restart", "backup", backup)
	r.restart()
	return restoreOut{Restarting: true}, nil
}

// restart starts the app again once this one has quit, a moment from now so
// the answer reaches the window first.
func (r *Running) restart() {
	go func() {
		time.Sleep(500 * time.Millisecond)
		if err := r.relaunch(); err != nil {
			r.log.Error("could not start MissionFlow again; open it yourself", "error", err)
		}
		r.shell.Quit()
	}()
}

// saveKey saves a copy of the encryption key where the person chooses.
func (r *Running) saveKey(req *http.Request) (any, error) {
	if err := r.admin(req); err != nil {
		return nil, err
	}
	key, _, err := LoadKey(r.paths)
	if err != nil {
		return nil, err
	}
	content := "MissionFlow encryption key\n\n" + key + "\n\n" +
		"Keep this somewhere safe and apart from your backups, such as a password manager.\n" +
		"Without it, encrypted fields in a backup can't be read. To use it on a new computer,\n" +
		"save the key alone (the line above) as " + KeyFileName + " in your home folder.\n"
	saved, err := r.shell.SaveFile("Save your MissionFlow key", "MissionFlow key.txt", []byte(content))
	return savedOut{Saved: saved}, err
}

type updateOut struct {
	Current   string     `json:"current"`
	Latest    *Release   `json:"latest"`
	Available bool       `json:"available"`
	LastCheck *time.Time `json:"lastCheck"`
}

func (r *Running) updateOut() updateOut {
	s := r.settings.Load()
	out := updateOut{Current: version.Number, Latest: s.Latest}
	if s.Latest != nil {
		out.Available = Newer(s.Latest.Version, version.Number) && s.Latest.AssetURL != ""
	}
	if !s.LastUpdateCheck.IsZero() {
		out.LastCheck = &s.LastUpdateCheck
	}
	return out
}

// updateStatus says whether a newer release is out.
func (r *Running) updateStatus(req *http.Request) (any, error) {
	if err := r.operator(req); err != nil {
		return nil, err
	}
	return r.updateOut(), nil
}

// checkNow looks for a newer release now.
func (r *Running) checkNow(req *http.Request) (any, error) {
	if err := r.operator(req); err != nil {
		return nil, err
	}
	if _, err := r.checkForUpdate(req.Context()); err != nil {
		return nil, api.Fail(http.StatusBadGateway, "Couldn't reach GitHub to check for a new version")
	}
	return r.updateOut(), nil
}

// update backs up, downloads the newest release, and installs it, which
// closes the app and opens the new version.
func (r *Running) update(req *http.Request) (any, error) {
	if err := r.operator(req); err != nil {
		return nil, err
	}
	status := r.updateOut()
	if !status.Available {
		return nil, api.Fail(http.StatusConflict, "There's no newer version to install")
	}
	folder := r.settings.Load().BackupFolder
	if folder == "" {
		folder = filepath.Join(r.paths.Data, "backups-before-updates")
	}
	if _, err := r.backUp(req.Context(), folder); err != nil {
		return nil, api.Fail(http.StatusUnprocessableEntity, "MissionFlow didn't update, because the backup before it failed: "+err.Error())
	}
	r.busy.Lock()
	defer r.busy.Unlock()
	ctx, cancel := context.WithTimeout(context.WithoutCancel(req.Context()), 30*time.Minute)
	defer cancel()
	downloaded, err := Download(ctx, r.client, status.Latest, r.paths.Updates)
	if err != nil {
		return nil, api.Fail(http.StatusBadGateway, "The download failed: "+err.Error())
	}
	if err := r.install(r.paths, downloaded); err != nil {
		return nil, api.Fail(http.StatusUnprocessableEntity, "The update couldn't be installed: "+err.Error())
	}
	r.log.Info("installing update", "version", status.Latest.Version)
	go func() {
		time.Sleep(500 * time.Millisecond)
		r.shell.Quit()
	}()
	return restoreOut{Restarting: true}, nil
}
