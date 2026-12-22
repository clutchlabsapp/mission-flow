package desktop

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/version"
)

var errShell = errors.New("the dialog failed")

// brokenShell is a window whose dialogs fail.
type brokenShell struct{ *fakeShell }

func (brokenShell) SaveFile(string, string, []byte) (string, error) { return "", errShell }
func (brokenShell) ChooseFolder(string) (string, error)             { return "", errShell }
func (brokenShell) ChooseFile(string) (string, error)               { return "", errShell }

func newShell() *fakeShell {
	return &fakeShell{saved: map[string][]byte{}, quit: make(chan struct{})}
}

// started is the app running, with the window signed in as its administrator.
func started(t *testing.T) (*Running, Paths, *fakeShell, *http.Client) {
	t.Helper()
	p, shell := testPaths(t), newShell()
	ctx, cancel := context.WithCancel(context.Background())
	r, err := Start(ctx, p, shell, quiet)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cancel(); r.Stop() })
	r.relaunch = func() error { return nil }
	window := client(t)
	call(t, window, "GET", r.Enter, "")
	if code, body := call(t, window, "POST", r.origin+"/api/desktop/first-run",
		`{"name":"Pat","email":"pat@example.org","password":"a long password indeed"}`); code != 200 {
		t.Fatalf("first run: %d %v", code, body)
	}
	return r, p, shell, window
}

// blocked puts a folder where a file belongs, so writing it fails for any
// user, an administrator included.
func blocked(t *testing.T, path string) {
	t.Helper()
	os.RemoveAll(path)
	if err := os.MkdirAll(filepath.Join(path, "in the way"), 0o700); err != nil {
		t.Fatal(err)
	}
}

func TestDesktopRoutesRefuseEveryoneElse(t *testing.T) {
	r, _, _, window := started(t)
	if code, body := call(t, window, "POST", r.origin+"/api/admin/users",
		`{"email":"sam@example.org","name":"Sam","password":"another long password"}`); code != 200 {
		t.Fatalf("making a person: %d %v", code, body)
	}
	ordinary := client(t)
	call(t, ordinary, "GET", r.Enter, "")
	if code, body := call(t, ordinary, "POST", r.origin+"/api/auth/login", `{"email":"sam@example.org","password":"another long password"}`); code != 200 {
		t.Fatalf("signing in: %d %v", code, body)
	}
	signedOut := client(t)
	call(t, signedOut, "GET", r.Enter, "")
	stranger := client(t)
	for route, need := range map[string]string{
		"POST /first-run": "window", "POST /open": "window",
		"POST /save": "signed in", "POST /save-url": "signed in",
		"GET /backups": "admin", "POST /backups/folder": "admin", "POST /backups": "admin", "POST /restore": "admin",
		"POST /key": "admin", "GET /update": "admin", "POST /update/check": "admin", "POST /update": "admin",
	} {
		method, path, _ := strings.Cut(route, " ")
		url := r.origin + "/api/desktop" + path
		if code, _ := call(t, stranger, method, url, ""); code != http.StatusForbidden {
			t.Errorf("%s for a stranger: %d", route, code)
		}
		if need == "window" {
			if code, _ := call(t, window, method, url, "{"); code != http.StatusBadRequest {
				t.Errorf("%s with a broken body: %d", route, code)
			}
			continue
		}
		if code, _ := call(t, signedOut, method, url, ""); code != http.StatusUnauthorized {
			t.Errorf("%s signed out: %d", route, code)
		}
		if need == "admin" {
			if code, _ := call(t, ordinary, method, url, ""); code != http.StatusForbidden {
				t.Errorf("%s for someone who isn't an administrator: %d", route, code)
			}
		}
	}
	if code, _ := call(t, window, "POST", r.origin+"/api/desktop/save-url", "{"); code != http.StatusBadRequest {
		t.Errorf("save-url with a broken body: %d", code)
	}
}

func TestWhatTheWindowCannotSaveIsAnError(t *testing.T) {
	r, p, shell, window := started(t)
	post := func(path, body string) int {
		code, _ := call(t, window, "POST", r.origin+"/api/desktop"+path, body)
		return code
	}
	// Nothing chosen changes nothing; an update that isn't there isn't run.
	for path, want := range map[string]int{"/backups/folder": 200, "/restore": 200, "/backups": 400, "/update": 409} {
		if code := post(path, ""); code != want {
			t.Errorf("%s: %d", path, code)
		}
	}
	if code := post("/save-url", `{"path":"/api/nothing"}`); code != http.StatusBadGateway {
		t.Errorf("saving a missing file: %d", code)
	}
	if _, err := window.Post(r.origin+"/api/desktop/save?name=x", "text/csv",
		io.MultiReader(strings.NewReader("half"), failingReader{})); err == nil {
		t.Error("half an upload was sent")
	}
	if shell.saved["x"] != nil {
		t.Error("half a file was saved")
	}

	// A folder that can't hold backups never replaces one that can.
	good := t.TempDir()
	shell.folder = good
	if code := post("/backups/folder", ""); code != 200 {
		t.Fatalf("a good folder: %d", code)
	}
	file := filepath.Join(t.TempDir(), "a file")
	os.WriteFile(file, nil, 0o600)
	shell.folder = file
	if code := post("/backups/folder", ""); code != http.StatusUnprocessableEntity || r.settings.Load().BackupFolder != good {
		t.Errorf("a bad folder: %d, now %s", code, r.settings.Load().BackupFolder)
	}
	// The folder going away is shown, and so is the backup failing.
	r.settings.Update(func(s *Settings) { s.BackupFolder, s.LastBackupError = file, "" })
	if code, body := call(t, window, "GET", r.origin+"/api/desktop/backups", ""); code != 200 || body["lastBackupError"] == nil {
		t.Errorf("a missing folder: %d %v", code, body)
	}
	if code := post("/backups", ""); code != http.StatusUnprocessableEntity || r.settings.Load().LastBackupError == "" {
		t.Errorf("a failed backup: %d", code)
	}

	r.shell = brokenShell{shell}
	for path, body := range map[string]string{"/save?name=x": "a,b", "/save-url": `{"path":"/health"}`, "/backups/folder": "", "/restore": "", "/key": ""} {
		if code := post(path, body); code != http.StatusInternalServerError {
			t.Errorf("%s with a broken dialog: %d", path, code)
		}
	}
	r.shell = shell

	os.Remove(p.Key)
	if code := post("/key", ""); code < 500 {
		t.Errorf("saving a key that's gone: %d", code)
	}
	blocked(t, p.Settings)
	shell.folder = good
	if code := post("/backups/folder", ""); code != http.StatusInternalServerError {
		t.Errorf("settings that can't be saved: %d", code)
	}
	r.prepared.DB.Close()
	if code, _ := call(t, client(t), "GET", r.origin+"/api/desktop", ""); code != http.StatusInternalServerError {
		t.Errorf("status without a database: %d", code)
	}
}

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) { return 0, errors.New("the connection dropped") }

// github answers for GitHub's address, whatever is asked.
type github struct{ answer http.Handler }

func (g github) RoundTrip(req *http.Request) (*http.Response, error) {
	if g.answer == nil {
		return nil, errors.New("offline")
	}
	w := httptest.NewRecorder()
	g.answer.ServeHTTP(w, req)
	return w.Result(), nil
}

func TestAnUpdateThatFailsLeavesTheAppRunning(t *testing.T) {
	r, p, shell, window := started(t)
	post := func(path string) (int, string) {
		code, body := call(t, window, "POST", r.origin+"/api/desktop"+path, "")
		reason, _ := body["reason"].(string)
		return code, reason
	}
	r.client = &http.Client{Transport: github{}}
	if code, _ := post("/update/check"); code != http.StatusBadGateway {
		t.Errorf("checking while offline: %d", code)
	}
	r.checkIfDue(context.Background())

	version.Number = "0.1.0"
	latest := fakeGitHub(t, "9.0.0", []byte("installer"), true)
	release := &Release{Version: "9.0.0", Asset: AssetName("9.0.0", "windows"), AssetURL: latest.URL + "/asset", Checksums: latest.URL + "/sums"}
	r.settings.Update(func(s *Settings) { s.Latest = release })
	if code, reason := post("/update"); code != http.StatusBadGateway || !strings.Contains(reason, "download failed") {
		t.Errorf("downloading while offline: %d %s", code, reason)
	}
	r.client = latest.Client()
	r.install = func(Paths, string) error { return errors.New("no room") }
	if code, reason := post("/update"); code != http.StatusUnprocessableEntity || !strings.Contains(reason, "no room") {
		t.Errorf("installing with no room: %d %s", code, reason)
	}
	r.settings.Update(func(s *Settings) { s.BackupFolder = p.Settings })
	if code, reason := post("/update"); code != http.StatusUnprocessableEntity || !strings.Contains(reason, "backup") {
		t.Errorf("updating without a backup: %d %s", code, reason)
	}
	select {
	case <-shell.quit:
		t.Fatal("it closed without updating")
	default:
	}
	r.settings.Update(func(s *Settings) { s.BackupFolder = "" })
	r.install = func(Paths, string) error { return nil }
	r.relaunch = func() error { return errors.New("not found") }
	if code, _ := post("/update"); code != 200 {
		t.Errorf("updating: %d", code)
	}
	<-shell.quit

	shell.quit = make(chan struct{})
	r.restart() // it can't start itself again, but still closes
	<-shell.quit
}

func TestReleasesThatCannotBeReadAreErrors(t *testing.T) {
	ctx := context.Background()
	status := func(code int, body string) *http.Client {
		return &http.Client{Transport: github{http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(code)
			io.WriteString(w, body)
		})}}
	}
	if release, err := LatestRelease(ctx, status(404, ""), "https://x.example/"); release != nil || err != nil {
		t.Errorf("no releases yet: %v %v", release, err)
	}
	for name, c := range map[string]*http.Client{"an error": status(500, ""), "not JSON": status(200, "<html>"), "offline": {Transport: github{}}} {
		if _, err := LatestRelease(ctx, c, "https://x.example/"); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
	if _, err := LatestRelease(ctx, http.DefaultClient, "://"); err == nil {
		t.Error("a bad address was accepted")
	}

	server := fakeGitHub(t, "9.0.0", []byte("installer"), true)
	good := Release{Version: "9.0.0", Asset: AssetName("9.0.0", "windows"), AssetURL: server.URL + "/asset", Checksums: server.URL + "/sums"}
	file := filepath.Join(t.TempDir(), "a file")
	os.WriteFile(file, nil, 0o600)
	taken := t.TempDir()
	blocked(t, filepath.Join(taken, good.Asset))
	partial := t.TempDir()
	blocked(t, filepath.Join(partial, good.Asset+".partial"))
	cut := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", "100")
		w.Write([]byte("half"))
	}))
	defer cut.Close()
	for name, c := range map[string]struct {
		change func(*Release)
		folder string
	}{
		"no download":              {func(r *Release) { r.AssetURL = "" }, ""},
		"checksums missing":        {func(r *Release) { r.Checksums = server.URL + "/none" }, ""},
		"checksums unreachable":    {func(r *Release) { r.Checksums = "http://127.0.0.1:1/" }, ""},
		"checksums at no address":  {func(r *Release) { r.Checksums = "://" }, ""},
		"checksum not listed":      {func(r *Release) { r.Asset = "other" }, ""},
		"download missing":         {func(r *Release) { r.AssetURL = server.URL + "/none" }, ""},
		"download unreachable":     {func(r *Release) { r.AssetURL = "http://127.0.0.1:1/" }, ""},
		"download at no address":   {func(r *Release) { r.AssetURL = "://" }, ""},
		"download cut off":         {func(r *Release) { r.AssetURL = cut.URL }, ""},
		"a folder that's a file":   {func(*Release) {}, file},
		"nowhere to write":         {func(*Release) {}, partial},
		"its place already in use": {func(*Release) {}, taken},
	} {
		release, folder := good, c.folder
		if folder == "" {
			folder = t.TempDir()
		}
		c.change(&release)
		if _, err := Download(ctx, server.Client(), &release, folder); err == nil {
			t.Errorf("%s: no error", name)
		}
		if folder != partial && exists(filepath.Join(folder, release.Asset+".partial")) {
			t.Errorf("%s: left half a download", name)
		}
	}
	if Newer("1.x.0", "0.1.0") {
		t.Error("1.x.0 read as a version")
	}
}

func TestABackupOfAClosedDatabaseFails(t *testing.T) {
	r, _, _, _ := started(t)
	r.prepared.DB.Close()
	folder := t.TempDir()
	if _, err := BackUp(context.Background(), r.prepared.DB, folder, time.Now()); err == nil {
		t.Error("backed up nothing")
	}
	if left, _ := os.ReadDir(folder); len(left) > 0 {
		t.Errorf("left %v", left)
	}
}

func TestBackupsThatFailLeaveNothingHalfDone(t *testing.T) {
	r, p, _, _ := started(t)
	ctx, now := context.Background(), time.Now()
	folder := t.TempDir()
	name := backupPrefix + now.Format("2006-01-02-150405") + backupSuffix
	blocked(t, filepath.Join(folder, name))
	if _, err := BackUp(ctx, r.prepared.DB, folder, now); err == nil || exists(filepath.Join(folder, name+".partial")) {
		t.Errorf("a name already in use: %v", err)
	}
	if _, err := Backups(filepath.Join(folder, "missing")); err == nil {
		t.Error("read a missing folder")
	}
	os.WriteFile(filepath.Join(folder, backupPrefix+"yesterday"+backupSuffix), nil, 0o600)
	os.WriteFile(filepath.Join(folder, backupPrefix+"2026-01-01-000000.zip"), nil, 0o600)
	os.Symlink("nowhere", filepath.Join(folder, "other"))
	if found, err := Backups(folder); err != nil || len(found) != 0 {
		t.Errorf("read %v as backups, %v", found, err)
	}

	good, err := BackUp(ctx, r.prepared.DB, t.TempDir(), now)
	if err != nil {
		t.Fatal(err)
	}
	if err := ScheduleRestore(ctx, p, filepath.Join(folder, "missing")); err == nil {
		t.Error("a missing backup was accepted")
	}
	empty := testPaths(t)
	third, err := Start(ctx, empty, newShell(), quiet)
	if err != nil {
		t.Fatal(err)
	}
	unused, err := BackUp(ctx, third.prepared.DB, t.TempDir(), now)
	third.Stop()
	if err != nil {
		t.Fatal(err)
	}
	if err := CheckBackup(ctx, unused.Path); err == nil {
		t.Error("a database with no accounts was accepted")
	}
	// A disk that fills up partway.
	if os.Symlink("/dev/full", p.Restore+".partial") == nil && exists("/dev/full") {
		if err := ScheduleRestore(ctx, p, good.Path); err == nil || exists(p.Restore) {
			t.Errorf("a full disk: %v", err)
		}
	}
	if err := CheckBackup(ctx, filepath.Join(folder, "missing")); err == nil {
		t.Error("a missing backup passed its check")
	}
	if err := writeAtomically(filepath.Join(good.Path, "x"), nil); err == nil {
		t.Error("wrote inside a file")
	}
	for _, path := range []string{p.Restore, p.Restore + ".partial"} {
		blocked(t, path)
		if err := ScheduleRestore(ctx, p, good.Path); err == nil {
			t.Errorf("scheduled a restore with %s in the way", filepath.Base(path))
		}
		os.RemoveAll(path)
	}
}

// Whatever stops a backup being put in place, the data that was there is
// still there, and the restore isn't tried again after more work is done.
func TestARestoreThatCannotBeAppliedKeepsTheData(t *testing.T) {
	now := time.Now()
	for name, breakIt := range map[string]func(t *testing.T, p Paths, aside string){
		"no folder to set it aside in": func(t *testing.T, p Paths, aside string) { os.WriteFile(aside, nil, 0o600) },
		"the database can't be moved":  func(t *testing.T, p Paths, aside string) { blocked(t, filepath.Join(aside, filepath.Base(p.Database))) },
		"its log can't be moved": func(t *testing.T, p Paths, aside string) {
			blocked(t, filepath.Join(aside, filepath.Base(p.Database)+"-wal"))
		},
	} {
		p := testPaths(t)
		os.MkdirAll(p.Data, 0o700)
		os.WriteFile(p.Database, []byte("data"), 0o600)
		os.WriteFile(p.Database+"-wal", []byte("log"), 0o600)
		os.WriteFile(p.Restore, []byte("backup"), 0o600)
		breakIt(t, p, filepath.Join(p.Data, "before-restore-"+now.Format("2006-01-02-150405")))
		aside, err := applyRestore(p, now)
		data, _ := os.ReadFile(p.Database)
		wal, _ := os.ReadFile(p.Database + "-wal")
		if err == nil || aside != "" || string(data) != "data" || string(wal) != "log" || exists(p.Restore) {
			t.Errorf("%s: %q %v, data %q, log %q, pending %v", name, aside, err, data, wal, exists(p.Restore))
		}
	}
	p := testPaths(t)
	os.MkdirAll(p.Data, 0o700)
	aside := t.TempDir()
	os.WriteFile(filepath.Join(aside, filepath.Base(p.Database)), []byte("data"), 0o600)
	blocked(t, p.Database)
	if err := undoRestore(p, aside); err == nil || !exists(filepath.Join(aside, filepath.Base(p.Database))) {
		t.Errorf("undoing: %v", err)
	}
}

func TestStartingSaysWhatIsWrong(t *testing.T) {
	ctx := context.Background()
	set := func(t *testing.T, sql string) Paths {
		r, p, _, _ := started(t)
		if _, err := r.prepared.DB.Write.Exec(sql); err != nil {
			t.Fatal(err)
		}
		r.Stop()
		return p
	}
	for name, prepare := range map[string]func(t *testing.T) Paths{
		"the data folder is a file": func(t *testing.T) Paths {
			p := testPaths(t)
			os.WriteFile(p.Data, nil, 0o600)
			return p
		},
		"the key can't be read":  func(t *testing.T) Paths { p := testPaths(t); blocked(t, p.Key); return p },
		"the key can't be saved": func(t *testing.T) Paths { p := testPaths(t); blocked(t, p.Key+".partial"); return p },
		"the key file is empty": func(t *testing.T) Paths {
			p := set(t, "SELECT 1")
			os.WriteFile(p.Key, nil, 0o600)
			return p
		},
		"objects are missing":  func(t *testing.T) Paths { return set(t, "DROP TABLE object_definitions") },
		"settings are missing": func(t *testing.T) Paths { return set(t, "DROP TABLE settings") },
	} {
		t.Run(name, func(t *testing.T) {
			if r, err := Start(ctx, prepare(t), newShell(), quiet); err == nil {
				r.Stop()
				t.Error("it started")
			}
		})
	}
	t.Run("no port is free", func(t *testing.T) {
		bind = func(string, string) (net.Listener, error) { return nil, errors.New("in use") }
		defer func() { bind = net.Listen }()
		if _, err := Start(ctx, testPaths(t), newShell(), quiet); err == nil {
			t.Error("it started")
		}
	})
	t.Run("a backup can't be put in place", func(t *testing.T) {
		p := set(t, "UPDATE users SET name = 'Kept'")
		os.WriteFile(p.Restore, []byte("backup"), 0o600)
		// The next few seconds' names for the folder the data is set aside in.
		for i := range 30 {
			os.WriteFile(filepath.Join(p.Data, "before-restore-"+time.Now().Add(time.Duration(i)*time.Second).Format("2006-01-02-150405")), nil, 0o600)
		}
		r, err := Start(ctx, p, newShell(), quiet)
		if err != nil {
			t.Fatal(err)
		}
		defer r.Stop()
		var name string
		r.prepared.DB.Read.QueryRow("SELECT name FROM users").Scan(&name)
		if name != "Kept" || r.RestoreError == "" {
			t.Errorf("name %q, error %q", name, r.RestoreError)
		}
	})
}

func TestAnEmptyKeyFileOnANewInstallIsReplaced(t *testing.T) {
	p := testPaths(t)
	os.WriteFile(p.Key, []byte("\n"), 0o600)
	if key, created, err := LoadKey(p); err != nil || !created || len(key) < 32 {
		t.Errorf("%q %v %v", key, created, err)
	}
}

func TestStartingAgain(t *testing.T) {
	if err := Relaunch(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Error("started a program that isn't there")
	}
	// The test program doesn't know the flag, so it stops at once.
	if err := relaunchSelf(); err != nil {
		t.Error(err)
	}
	if err := install(Paths{}, ""); err == nil {
		t.Error("installed on a system without installers")
	}
	WaitAfter([]string{AfterFlag, "not a number", AfterFlag})
}

func TestDefaultPathsNeedAHome(t *testing.T) {
	if _, err := DefaultPaths(); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", "")
	if _, err := DefaultPaths(); err == nil {
		t.Error("no home, but a path for the key")
	}
	t.Setenv("XDG_CONFIG_HOME", "")
	if _, err := DefaultPaths(); err == nil {
		t.Error("no home, but a path for the data")
	}
}
