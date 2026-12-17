package pluginrun

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/email"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins"
	"github.com/clutchlabsapp/mission-flow/server/internal/ratelimit"
)

// screenLogic's screens each do one thing a handler asks, and show what
// they kept and any error.
const screenLogic = `import { records, store, email, http } from "mission-flow"

function attempt(work: () => any) {
  try { return { ok: work() } } catch (e: any) { return { error: String(e.message || e) } }
}

const handlers = {
  render: (state: any) => [
    { type: "text", text: JSON.stringify(state) },
    { type: "text", text: "own=" + JSON.stringify(store.get("note")) + " shared=" + JSON.stringify(store.getShared("note")) },
  ],
  keep: (state: any, event: any) => attempt(() => store.set("note", event.value)),
  fill: () => attempt(() => { for (let i = 0; i < 101; i++) store.set("k" + i, i) }),
  mail: (state: any, event: any) => attempt(() => email.send({ to: "x@example.org", subject: "Hi", body: "Hello",
    object: event.value ? "grants__grant" : "", recordId: event.value || "" }).id),
  grant: (state: any, event: any) => attempt(() => records.create("grants__grant", { name: event.value }).id),
  fetch: () => attempt(() => http.fetch("https://api.example.com/").status),
}

export const screens = { team: handlers, admin: handlers, web: handlers }

export const schedules = {
  nightly() { store.set("note", "shared value") },
}
`

type screenFixture struct {
	*fixture
	staff  *auth.Context
	other  *auth.Context
	admin  *auth.Context
	sent   []*email.Message
	staffP string
}

func setupScreens(t *testing.T) *screenFixture {
	t.Helper()
	manifest := plugins.Manifest{Format: 1, ID: "grants", Name: "Grants", Version: "1.0.0",
		Permissions: []string{"email.send", "http:api.example.com"},
		Setup:       plugins.Setup{Objects: []string{"objects/grant.json"}},
		Logic: &plugins.Logic{Entry: "logic/index.ts",
			Schedules: []plugins.Schedule{{Name: "nightly", Every: plugins.EveryDay}}},
		Screens: []plugins.Screen{{ID: "team", Title: "Team", Audience: plugins.AudienceEveryone},
			{ID: "admin", Title: "Admin"},
			{ID: "web", Title: "Web", Audience: plugins.AudienceEveryone, Fetch: true}}}
	f := &screenFixture{fixture: setupWith(t, manifest, screenLogic)}
	ctx := context.Background()
	staffP, otherP := "1B4E28BA-2FA1-11D2-883F-0016D3CCA427", "6FA459EA-EE8A-3CA4-894E-DB77E160355E"
	for _, id := range []string{staffP, otherP} {
		if _, err := f.d.Write.Exec(`INSERT INTO profiles (id, name, permissions) VALUES ($1, $2, '{}')`, f.d.ID(id), id[:4]); err != nil {
			t.Fatal(err)
		}
	}
	grants := meta.PermissionSet{Objects: map[string]meta.ObjectPermission{
		"grants__grant": {Create: true, Read: true, Edit: true, ViewAll: true}}}
	f.staff = &auth.Context{UserID: adminID, Name: "Staff", ProfileID: &staffP, Permissions: grants}
	f.other = &auth.Context{UserID: "9F8FAD5B-D9CB-469F-A165-70867728950E", Name: "Other", ProfileID: &otherP, Permissions: grants}
	f.admin = &auth.Context{UserID: adminID, Name: "Admin", IsAdmin: true}
	f.staffP = staffP
	account := email.Account{Name: "Staff", FromAddress: "staff@example.org", Provider: email.SendGrid, Secret: "SG.key",
		IsActive: true, AllowedProfiles: []string{staffP}}
	if err := (email.Store{DB: f.d, Cipher: testCipher}).Save(ctx, &account); err != nil {
		t.Fatal(err)
	}
	f.runner.QueueEmail = func(ctx context.Context, m *email.Message) error {
		m.ID = "queued"
		f.sent = append(f.sent, m)
		return nil
	}
	return f
}

// act runs a screen's handler and returns what it gave back.
func (f *screenFixture) act(t *testing.T, viewer *auth.Context, screen, handler string, value any) map[string]any {
	t.Helper()
	view, err := f.runner.Screen(context.Background(), viewer, "grants", screen, ScreenRequest{})
	if err != nil {
		t.Fatal(err)
	}
	view, err = f.runner.Screen(context.Background(), viewer, "grants", screen, ScreenRequest{State: view.State, Token: view.Token,
		Event: &ScreenEvent{Handler: handler, Value: value}})
	if err != nil {
		t.Fatal(err)
	}
	var result map[string]any
	if err := json.Unmarshal([]byte(view.State), &result); err != nil {
		t.Fatal(err)
	}
	return result
}

func (f *screenFixture) kept(t *testing.T, viewer *auth.Context) string {
	t.Helper()
	view, err := f.runner.Screen(context.Background(), viewer, "grants", "team", ScreenRequest{})
	if err != nil {
		t.Fatal(err)
	}
	return view.View[1].Text
}

func TestScreensOpenOnlyForTheirAudience(t *testing.T) {
	f := setupScreens(t)
	ctx := context.Background()
	titles := func(viewer *auth.Context) string {
		links, err := f.runner.ScreenLinks(ctx, viewer)
		if err != nil {
			t.Fatal(err)
		}
		var names []string
		for _, l := range links {
			names = append(names, l.Screen)
		}
		return strings.Join(names, ",")
	}
	if got := titles(f.admin); got != "team,admin,web" {
		t.Errorf("an admin sees %s", got)
	}
	if got := titles(f.staff); got != "team,web" {
		t.Errorf("staff see %s", got)
	}
	if _, err := f.runner.Screen(ctx, f.staff, "grants", "admin", ScreenRequest{}); err == nil || !strings.Contains(err.Error(), "No such screen") {
		t.Errorf("staff opened an admin screen: %v", err)
	}
	// Narrowed to the staff profile, the other profile loses the screen.
	if err := f.runner.SetScreenProfiles(ctx, "grants", "team", []string{f.staffP}); err != nil {
		t.Fatal(err)
	}
	if got := titles(f.other); got != "web" {
		t.Errorf("another profile sees %s", got)
	}
	if _, err := f.runner.Screen(ctx, f.other, "grants", "team", ScreenRequest{}); err == nil {
		t.Error("another profile opened a narrowed screen")
	}
	if got := titles(f.staff); got != "team,web" {
		t.Errorf("staff see %s after narrowing", got)
	}
	if err := f.runner.SetScreenProfiles(ctx, "grants", "admin", []string{f.staffP}); err == nil {
		t.Error("an admin-only screen was opened to a profile")
	}
	if err := f.runner.SetScreenProfiles(ctx, "grants", "team", nil); err != nil || titles(f.other) != "web,team" && titles(f.other) != "team,web" {
		t.Errorf("reopened: %v, %s", err, titles(f.other))
	}
}

func TestScreensKeepValuesForEachViewer(t *testing.T) {
	f := setupScreens(t)
	ctx := context.Background()
	if r := f.act(t, f.staff, "team", "keep", "mine"); r["error"] != nil {
		t.Fatal(r["error"])
	}
	if got := f.kept(t, f.staff); got != `own="mine" shared=undefined` {
		t.Errorf("staff = %s", got)
	}
	if got := f.kept(t, f.other); got != `own=undefined shared=undefined` {
		t.Errorf("another person sees %s", got)
	}
	// The plugin's background code keeps the shared values; screens read them.
	l, err := f.runner.Active(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.runner.runSchedule(ctx, l[0], l[0].Manifest.Logic.Schedules[0], time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := f.runner.runSchedule(ctx, l[0], l[0].Manifest.Logic.Schedules[0], time.Now().Add(25*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if got := f.kept(t, f.other); got != `own=undefined shared="shared value"` {
		t.Errorf("after the schedule = %s", got)
	}
	if r := f.act(t, f.staff, "team", "fill", nil); r["error"] == nil || !strings.Contains(r["error"].(string), "for each person") {
		t.Errorf("filling = %v", r)
	}
}

func TestScreenEmailIsTheViewers(t *testing.T) {
	f := setupScreens(t)
	if r := f.act(t, f.other, "team", "mail", nil); r["error"] == nil || !strings.Contains(r["error"].(string), "no email account") {
		t.Errorf("a person without an account = %v", r)
	}
	if r := f.act(t, f.staff, "team", "mail", nil); r["ok"] != "queued" {
		t.Fatalf("a person with an account = %v", r)
	}
	if len(f.sent) != 1 || *f.sent[0].CreatedBy != f.staff.UserID {
		t.Errorf("sent = %+v", f.sent)
	}
	// A message listed on a record needs a record the viewer may read.
	if r := f.act(t, f.staff, "team", "mail", "0E984725-C51C-4BF4-9960-E1C80E27ABA0"); r["error"] == nil {
		t.Errorf("a message on a missing record = %v", r)
	}
}

func TestScreenWebRequestsNeedTheScreenToAsk(t *testing.T) {
	f := setupScreens(t)
	if r := f.act(t, f.staff, "team", "fetch", nil); r["error"] == nil || !strings.Contains(r["error"].(string), "http.fetch") {
		t.Errorf("a screen that did not ask = %v", r)
	}
	f.runner.fetchLimit = &ratelimit.Limiter{Limit: 0, Window: time.Minute}
	if r := f.act(t, f.staff, "web", "fetch", nil); r["error"] == nil || !strings.Contains(r["error"].(string), "web requests") {
		t.Errorf("past the limit = %v", r)
	}
}

func TestScreenChangesAreMarkedWithThePlugin(t *testing.T) {
	f := setupScreens(t)
	ctx := context.Background()
	r := f.act(t, f.staff, "team", "grant", "Through the screen")
	id, ok := r["ok"].(string)
	if !ok {
		t.Fatalf("create = %v", r)
	}
	history, err := f.fixture.admin.History(ctx, f.grant, id, 1, 10)
	if err != nil || len(history.Entries) == 0 {
		t.Fatalf("history = %+v, %v", history, err)
	}
	e := history.Entries[0]
	if e.ActorID == nil || !strings.EqualFold(*e.ActorID, f.staff.UserID) || e.ViaPlugin == nil || *e.ViaPlugin != "grants" {
		t.Errorf("entry = %+v", e)
	}
	var via *string
	if err := f.d.Read.QueryRow(`SELECT via_plugin FROM events WHERE object_api_name = 'grants__grant'`).Scan(&via); err != nil || via == nil || *via != "grants" {
		t.Errorf("event via = %v, %v", via, err)
	}
}

func TestTheScreenKeyIsNotStoredWithAnEncryptionKey(t *testing.T) {
	f := setupScreens(t)
	ctx := context.Background()
	if err := f.runner.setState(ctx, screenOwner, screenKey, json.RawMessage(`"00"`), "", 0); err != nil {
		t.Fatal(err)
	}
	key, err := f.runner.signingKey(ctx)
	if err != nil || len(key) != 32 {
		t.Fatalf("key = %x, %v", key, err)
	}
	if kept, err := f.runner.state(ctx, screenOwner, screenKey); err != nil || kept != nil {
		t.Errorf("a key is still stored: %s, %v", kept, err)
	}
}
