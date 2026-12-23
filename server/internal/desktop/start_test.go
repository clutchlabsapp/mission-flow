package desktop

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fakeShell is the window, for tests: it saves to a folder, and answers
// dialogs with whatever the test sets.
type fakeShell struct {
	saved  map[string][]byte
	folder string
	file   string
	opened []string
	quit   chan struct{}
}

func (s *fakeShell) SaveFile(_, name string, content []byte) (string, error) {
	s.saved[name] = content
	return "/saved/" + name, nil
}
func (s *fakeShell) ChooseFolder(string) (string, error) { return s.folder, nil }
func (s *fakeShell) ChooseFile(string) (string, error)   { return s.file, nil }
func (s *fakeShell) OpenURL(url string)                  { s.opened = append(s.opened, url) }
func (s *fakeShell) Quit()                               { close(s.quit) }

// client is a browser with its own cookies.
func client(t *testing.T) *http.Client {
	jar, _ := cookiejar.New(nil)
	return &http.Client{Jar: jar, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}

func call(t *testing.T, c *http.Client, method, url, body string) (int, map[string]any) {
	t.Helper()
	req, _ := http.NewRequest(method, url, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out map[string]any
	json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out
}

func TestTheAppOnOneComputer(t *testing.T) {
	p := testPaths(t)
	shell := &fakeShell{saved: map[string][]byte{}, quit: make(chan struct{})}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	r, err := Start(ctx, p, shell, quiet)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Stop()
	relaunched := 0
	r.relaunch = func() error { relaunched++; return nil }
	if !r.KeyCreated || !strings.HasPrefix(r.Enter, "http://127.0.0.1:") {
		t.Fatalf("started: key %v, enter %s", r.KeyCreated, r.Enter)
	}

	// Another program on this computer, without the launch token.
	stranger := client(t)
	if code, body := call(t, stranger, "GET", r.origin+"/api/desktop", ""); code != 200 || body["firstRun"] != true || body["window"] != false {
		t.Errorf("status for a stranger: %d %v", code, body)
	}
	if code, _ := call(t, stranger, "POST", r.origin+"/api/desktop/first-run",
		`{"name":"Eve","email":"eve@example.org","password":"a long password indeed"}`); code != http.StatusForbidden {
		t.Errorf("a stranger claimed the app: %d", code)
	}
	if code, _ := call(t, stranger, "GET", r.origin+enterPath+"?token=wrong", ""); code != http.StatusForbidden {
		t.Errorf("a wrong token entered: %d", code)
	}
	// A name pointed at 127.0.0.1 by some web page gets nothing.
	req, _ := http.NewRequest("GET", r.origin+"/api/desktop", nil)
	req.Host = "evil.example:47110"
	if resp, err := stranger.Do(req); err != nil || resp.StatusCode != http.StatusMisdirectedRequest {
		t.Errorf("another host: %v %v", resp, err)
	}

	// The window enters with the token and sets up the administrator.
	window := client(t)
	if code, _ := call(t, window, "GET", r.Enter, ""); code != http.StatusSeeOther {
		t.Fatalf("enter: %d", code)
	}
	if code, body := call(t, window, "POST", r.origin+"/api/desktop/first-run",
		`{"name":"Pat Lee","email":"pat@example.org","password":"short"}`); code != 400 {
		t.Errorf("weak password: %d %v", code, body)
	}
	if code, body := call(t, window, "POST", r.origin+"/api/desktop/first-run",
		`{"name":"Pat Lee","email":"pat@example.org","password":"a long password indeed"}`); code != 200 || body["email"] != "pat@example.org" {
		t.Fatalf("first run: %d %v", code, body)
	}
	if code, body := call(t, window, "GET", r.origin+"/api/auth/me", ""); code != 200 {
		t.Errorf("signed in after first run: %d %v", code, body)
	}
	if code, _ := call(t, window, "POST", r.origin+"/api/desktop/first-run",
		`{"name":"Again","email":"again@example.org","password":"a long password indeed"}`); code != http.StatusConflict {
		t.Errorf("second first run: %d", code)
	}
	if code, body := call(t, window, "GET", r.origin+"/api/desktop", ""); body["firstRun"] != false || body["window"] != true {
		t.Errorf("status after: %d %v", code, body)
	}

	// Forms are for people signed in.
	if code, _ := call(t, stranger, "GET", r.origin+"/api/forms/sign-up", ""); code != http.StatusUnauthorized {
		t.Errorf("a form for a stranger: %d", code)
	}
	if code, _ := call(t, window, "GET", r.origin+"/api/forms/sign-up", ""); code != http.StatusNotFound {
		t.Errorf("a missing form when signed in: %d", code)
	}

	// The window saves files and opens links through the shell.
	resp, err := window.Post(r.origin+"/api/desktop/save?name=../people.csv", "text/csv", strings.NewReader("a,b\n"))
	if err != nil || resp.StatusCode != 200 || string(shell.saved["people.csv"]) != "a,b\n" {
		t.Errorf("save: %v %v %q", resp.StatusCode, err, shell.saved["people.csv"])
	}
	if code, _ := call(t, window, "POST", r.origin+"/api/desktop/save-url", `{"path":"/health"}`); code != 200 || len(shell.saved["health"]) == 0 {
		t.Errorf("save-url: %d %q", code, shell.saved["health"])
	}
	if code, _ := call(t, window, "POST", r.origin+"/api/desktop/save-url", `{"path":"https://example.org/x"}`); code != 400 {
		t.Errorf("save-url elsewhere: %d", code)
	}
	if code, _ := call(t, window, "POST", r.origin+"/api/desktop/open", `{"url":"https://example.org/"}`); code != 204 || len(shell.opened) != 1 {
		t.Errorf("open: %d %v", code, shell.opened)
	}
	if code, _ := call(t, window, "POST", r.origin+"/api/desktop/open", `{"url":"file:///etc/passwd"}`); code != 400 {
		t.Errorf("open a file: %d", code)
	}

	// The key, saved where the person chooses.
	key, _ := os.ReadFile(p.Key)
	if code, _ := call(t, window, "POST", r.origin+"/api/desktop/key", ""); code != 200 ||
		!strings.Contains(string(shell.saved["MissionFlow key.txt"]), strings.TrimSpace(string(key))) {
		t.Errorf("save key: %d", code)
	}

	// Operations looks after backups and updates, but only an administrator
	// saves the key.
	setup := func(types string) {
		t.Helper()
		db := r.prepared.DB
		var admin string
		db.Read.QueryRow(`SELECT id FROM profiles WHERE builtin = 'admin'`).Scan(&admin)
		var err error
		if types == "" {
			_, err = db.Write.Exec(`UPDATE users SET is_admin = TRUE, profile_id = $1 WHERE email = 'pat@example.org'`, admin)
		} else {
			if _, err = db.Write.Exec(`UPDATE profiles SET permissions = $1 WHERE name = 'Standard User'`,
				`{"objects":{},"fields":{},"adminTypes":["`+types+`"]}`); err != nil {
				t.Fatal(err)
			}
			_, err = db.Write.Exec(`UPDATE users SET is_admin = FALSE, profile_id = (SELECT id FROM profiles WHERE name = 'Standard User')
				WHERE email = 'pat@example.org'`)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	setup("operations")
	if code, _ := call(t, window, "GET", r.origin+"/api/desktop/backups", ""); code != 200 {
		t.Errorf("backups for Operations: %d", code)
	}
	if code, _ := call(t, window, "POST", r.origin+"/api/desktop/key", ""); code != http.StatusForbidden {
		t.Errorf("the key for Operations: %d", code)
	}
	setup("look")
	if code, _ := call(t, window, "GET", r.origin+"/api/desktop/backups", ""); code != http.StatusForbidden {
		t.Errorf("backups for another type: %d", code)
	}
	setup("")

	// Backups: choosing a folder takes the first, and keeps the newest 30.
	shell.folder = filepath.Join(t.TempDir(), "backups")
	if code, body := call(t, window, "POST", r.origin+"/api/desktop/backups/folder", ""); code != 200 || len(body["backups"].([]any)) != 1 {
		t.Fatalf("choose folder: %d %v", code, body)
	}
	for i := range 32 {
		if _, err := BackUp(ctx, r.prepared.DB, shell.folder, time.Now().Add(time.Duration(i)*time.Hour)); err != nil {
			t.Fatal(err)
		}
	}
	backups, _ := Backups(shell.folder)
	if len(backups) != KeepBackups {
		t.Errorf("%d backups kept", len(backups))
	}
	if err := CheckBackup(ctx, backups[0].Path); err != nil {
		t.Errorf("a fresh backup fails its check: %v", err)
	}
	notBackup := filepath.Join(t.TempDir(), "notes.sqlite")
	os.WriteFile(notBackup, []byte("not a database"), 0o600)
	shell.file = notBackup
	if code, _ := call(t, window, "POST", r.origin+"/api/desktop/restore", ""); code != 422 || relaunched != 0 {
		t.Errorf("restoring a non-backup: %d, relaunched %d", code, relaunched)
	}
	shell.file = backups[0].Path
	if code, body := call(t, window, "POST", r.origin+"/api/desktop/restore", ""); code != 200 || body["restarting"] != true {
		t.Errorf("restore: %d %v", code, body)
	}
	select {
	case <-shell.quit:
	case <-time.After(5 * time.Second):
		t.Fatal("the app didn't quit to restore")
	}
	if relaunched != 1 || !exists(p.Restore) {
		t.Errorf("relaunched %d, restore pending %v", relaunched, exists(p.Restore))
	}

	// Other people: an ordinary sign-in can't reach the admin routes.
	if code, _ := call(t, stranger, "GET", r.origin+"/api/desktop/backups", ""); code != http.StatusForbidden {
		t.Errorf("backups for a stranger: %d", code)
	}
}

func TestOpeningTheAppNeedsASignIn(t *testing.T) {
	p := testPaths(t)
	ctx := context.Background()
	start := func() *Running {
		t.Helper()
		r, err := Start(ctx, p, &fakeShell{saved: map[string][]byte{}, quit: make(chan struct{})}, quiet)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	sessions := func(r *Running) (n int) {
		t.Helper()
		if err := r.prepared.DB.Read.QueryRow("SELECT count(*) FROM user_sessions").Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	me := func(c *http.Client, r *Running) int {
		t.Helper()
		call(t, c, "GET", r.Enter, "")
		code, _ := call(t, c, "GET", r.origin+"/api/auth/me", "")
		return code
	}

	r := start()
	// The window keeps its cookies from one run to the next.
	window := client(t)
	call(t, window, "GET", r.Enter, "")
	call(t, window, "POST", r.origin+"/api/desktop/first-run", `{"name":"Pat","email":"pat@example.org","password":"a long password indeed"}`)
	if code := me(window, r); code != 200 {
		t.Fatalf("signed in: %d", code)
	}
	r.Stop()

	r = start()
	if code := me(window, r); code != http.StatusUnauthorized {
		t.Errorf("still signed in after closing and opening: %d", code)
	}
	if code, _ := call(t, window, "POST", r.origin+"/api/auth/login", `{"email":"pat@example.org","password":"a long password indeed"}`); code != 200 {
		t.Fatalf("signing in again: %d", code)
	}
	if code := me(window, r); code != 200 || sessions(r) != 1 {
		t.Fatalf("signed in again: %d, %d sessions", code, sessions(r))
	}

	// A crash: the app ends without signing anyone out.
	r.server.Close()
	r.prepared.DB.Close()
	r = start()
	defer r.Stop()
	if code := me(window, r); code != http.StatusUnauthorized || sessions(r) != 0 {
		t.Errorf("still signed in after a crash: %d, %d sessions", code, sessions(r))
	}
}

func TestRestoreHappensAtTheNextStartAndUndoesABadOne(t *testing.T) {
	p := testPaths(t)
	ctx := context.Background()
	first, err := Start(ctx, p, &fakeShell{saved: map[string][]byte{}, quit: make(chan struct{})}, quiet)
	if err != nil {
		t.Fatal(err)
	}
	window := client(t)
	call(t, window, "GET", first.Enter, "")
	call(t, window, "POST", first.origin+"/api/desktop/first-run", `{"name":"Pat","email":"pat@example.org","password":"a long password indeed"}`)
	folder := t.TempDir()
	backup, err := BackUp(ctx, first.prepared.DB, folder, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	// A second person, made after the backup: restoring takes them away.
	first.prepared.DB.Write.Exec("UPDATE users SET name = 'Changed after the backup'")
	if err := ScheduleRestore(ctx, p, backup.Path); err != nil {
		t.Fatal(err)
	}
	first.Stop()

	second, err := Start(ctx, p, &fakeShell{saved: map[string][]byte{}, quit: make(chan struct{})}, quiet)
	if err != nil {
		t.Fatal(err)
	}
	var name string
	second.prepared.DB.Read.QueryRow("SELECT name FROM users WHERE email = 'pat@example.org'").Scan(&name)
	if name != "Pat" || exists(p.Restore) || second.RestoreError != "" {
		t.Errorf("after restore: %q, pending %v, error %q", name, exists(p.Restore), second.RestoreError)
	}
	second.prepared.DB.Write.Exec("UPDATE users SET name = 'Kept'")

	// A backup made with another key won't open; the data stays.
	other := testPaths(t)
	third, err := Start(ctx, other, &fakeShell{saved: map[string][]byte{}, quit: make(chan struct{})}, quiet)
	if err != nil {
		t.Fatal(err)
	}
	w := client(t)
	call(t, w, "GET", third.Enter, "")
	call(t, w, "POST", third.origin+"/api/desktop/first-run", `{"name":"Sam","email":"sam@example.org","password":"a long password indeed"}`)
	// An encrypted field makes the next start seal a check value with
	// this other computer's key.
	third.prepared.DB.Write.Exec(`UPDATE object_definitions SET schema = json_set(schema, '$.fields[0].encrypted', json('true')) WHERE api_name = 'person'`)
	third.Stop()
	third, err = Start(ctx, other, &fakeShell{saved: map[string][]byte{}, quit: make(chan struct{})}, quiet)
	if err != nil {
		t.Fatal(err)
	}
	foreign, err := BackUp(ctx, third.prepared.DB, t.TempDir(), time.Now())
	third.Stop()
	if err != nil {
		t.Fatal(err)
	}
	if err := ScheduleRestore(ctx, p, foreign.Path); err != nil {
		t.Fatal(err)
	}
	second.Stop()
	fourth, err := Start(ctx, p, &fakeShell{saved: map[string][]byte{}, quit: make(chan struct{})}, quiet)
	if err != nil {
		t.Fatal(err)
	}
	defer fourth.Stop()
	fourth.prepared.DB.Read.QueryRow("SELECT name FROM users WHERE email = 'pat@example.org'").Scan(&name)
	if name != "Kept" || fourth.RestoreError == "" {
		t.Errorf("after a bad restore: %q, error %q", name, fourth.RestoreError)
	}
}
