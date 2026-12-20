package pluginrun

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/cipher"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/dbtest"
	"github.com/clutchlabsapp/mission-flow/server/internal/jobs"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/migrate"
	"github.com/clutchlabsapp/mission-flow/server/internal/objects"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
)

const adminID = "0F8FAD5B-D9CB-469F-A165-70867728950E"

var testCipher = &cipher.Cipher{Current: cipher.Derive(strings.Repeat("k", 40))}

const personJSON = `{"apiName": "person", "label": "Person", "labelPlural": "People", "nameField": "firstName",
	"fields": [{"apiName": "firstName", "label": "First name", "type": "text"}]}`

const secretJSON = `{"apiName": "secret", "label": "Secret", "labelPlural": "Secrets", "nameField": "name",
	"fields": [{"apiName": "name", "label": "Name", "type": "text"}]}`

const grantJSON = `{"apiName": "grants__grant", "label": "Grant", "labelPlural": "Grants", "nameField": "name",
	"fields": [{"apiName": "name", "label": "Name", "type": "text"},
		{"apiName": "amount", "label": "Amount", "type": "number"},
		{"apiName": "status", "label": "Status", "type": "text"}]}`

const logic = `import { records, store, ValidationError } from "mission-flow"

export function beforeSave(record: any, context: any) {
  const name: string = record.data.name
  if (record.data.amount > 1000) return { errors: [{ field: "amount", message: "Too much" }] }
  if (name === "thrown") throw new ValidationError([{ field: "name", message: "Not that name" }])
  if (name === "boom") throw new Error("kaboom")
  if (name === "peek") return { changes: { status: String(records.find("person", {}).total) } }
  if (name === "sneak") records.create("grants__grant", { name: "x" })
  return { changes: { status: (record.isNew ? "new by " : "changed by ") + context.user.name } }
}

export function onEvent(event: any) {
  console.log("event", event.type, event.object)
  if (event.object === "person" && event.type === "created") {
    records.create("grants__grant", { name: "for " + event.data.firstName, amount: 1 })
  }
  if (event.data.firstName === "Spy") records.find("secret", {})
}

export const schedules = {
  nightly() { store.set("runs", (store.get("runs") || 0) + 1) },
}
`

type fixture struct {
	d      *db.DB
	runner *Runner
	admin  *records.Service
	grant  meta.ObjectSchema
	person meta.ObjectSchema
}

func setup(t *testing.T) *fixture {
	t.Helper()
	manifest := plugins.Manifest{Format: 1, ID: "grants", Name: "Grants", Version: "1.0.0",
		Permissions: []string{"records.read:person"},
		Setup:       plugins.Setup{Objects: []string{"objects/grant.json"}},
		Logic: &plugins.Logic{Entry: "logic/index.ts", BeforeSave: []string{"grants__grant"},
			Events: []string{"person", "grants__grant"}, Schedules: []plugins.Schedule{{Name: "nightly", Every: plugins.EveryDay}}}}
	return setupWith(t, manifest, logic)
}

// setupWith installs a plugin with the manifest and code, beside a person
// and a secret object of MissionFlow's own.
func setupWith(t *testing.T, manifest plugins.Manifest, logic string) *fixture {
	t.Helper()
	ctx := context.Background()
	d := dbtest.Empty(t)
	if _, err := migrate.Run(ctx, d, migrate.All()); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Write.Exec(`INSERT INTO users (id, email, password_hash, name, is_admin, is_active) VALUES ($1, 'a@b.c', 'x', 'Admin', $2, $3)`,
		d.ID(adminID), true, true); err != nil {
		t.Fatal(err)
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	admin := objects.Admin{DB: d, Cipher: testCipher, Log: log}
	for _, raw := range []string{personJSON, secretJSON} {
		var schema meta.ObjectSchema
		if err := json.Unmarshal([]byte(raw), &schema); err != nil {
			t.Fatal(err)
		}
		if err := admin.Create(ctx, schema); err != nil {
			t.Fatal(err)
		}
	}
	if err := manifest.Check(); err != nil {
		t.Fatal(err)
	}
	bundle, err := plugins.Bundle(map[string][]byte{"logic/index.ts": []byte(logic)}, "logic/index.ts")
	if err != nil {
		t.Fatal(err)
	}
	installer := plugins.Installer{DB: d, Objects: admin}
	plan, err := installer.Plan(ctx, plugins.Release{URL: "https://example.com/grants", Tag: "v1.0.0",
		Commit: strings.Repeat("a", 40), Manifest: manifest, Files: map[string][]byte{"objects/grant.json": []byte(grantJSON)},
		Code: plugins.Code{Logic: bundle, Sources: map[string]string{"logic/index.ts": logic}}})
	if err != nil {
		t.Fatal(err)
	}
	plan.Enabled = true
	if _, err := installer.Install(ctx, plan, nil); err != nil {
		t.Fatal(err)
	}
	runner := &Runner{DB: d, Cipher: testCipher, Log: log}
	f := &fixture{d: d, runner: runner,
		admin: runner.Service(&auth.Context{UserID: adminID, Name: "Admin", IsAdmin: true})}
	for name, target := range map[string]*meta.ObjectSchema{"grants__grant": &f.grant, "person": &f.person} {
		if name == "grants__grant" && len(manifest.Setup.Objects) == 0 {
			continue // a plugin with code alone
		}
		found, err := admin.Find(ctx, name)
		if err != nil {
			t.Fatal(err)
		}
		*target = found.Schema
	}
	return f
}

func validation(t *testing.T, err error) []api.FieldError {
	t.Helper()
	var failure api.ValidationFailure
	if !errors.As(err, &failure) {
		t.Fatalf("want a validation failure, got %v", err)
	}
	return failure.Errors
}

func TestPluginsThatAreOffDontRun(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	if _, err := f.runner.installer().SetEnabled(ctx, "grants", false); err != nil {
		t.Fatal(err)
	}
	f.runner.Reset()
	if on, err := f.runner.Active(ctx); err != nil || len(on) != 0 {
		t.Fatalf("active while off: %d %v", len(on), err)
	}
	if all, err := f.runner.Installed(ctx); err != nil || len(all) != 1 || all[0].Enabled {
		t.Fatalf("installed: %v", err)
	}
	if _, err := f.runner.loaded(ctx, "grants"); err == nil || !strings.Contains(err.Error(), "turned off") {
		t.Errorf("running while off: %v", err)
	}
	if l, err := f.runner.find(ctx, "grants", true); err != nil || l == nil {
		t.Errorf("checking keys while off: %v", err)
	}
}

func TestBeforeSaveRunsThePluginsCheck(t *testing.T) {
	f := setup(t)
	ctx := context.Background()

	created, err := f.admin.Create(ctx, f.grant, meta.Data{"name": "Arts fund", "amount": 500.0}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if created.Data["status"] != "new by Admin" {
		t.Errorf("status = %v", created.Data["status"])
	}
	updated, err := f.admin.Update(ctx, f.grant, created.ID, meta.Data{"amount": 600.0}, nil)
	if err != nil || updated.Data["status"] != "changed by Admin" {
		t.Errorf("updated = %v, %v", updated.Data, err)
	}

	errs := validation(t, func() error {
		_, err := f.admin.Create(ctx, f.grant, meta.Data{"name": "Big", "amount": 5000.0}, nil)
		return err
	}())
	if len(errs) != 1 || errs[0].Field == nil || *errs[0].Field != "amount" || errs[0].Message != "Too much" {
		t.Errorf("errors = %+v", errs)
	}
	errs = validation(t, func() error { _, err := f.admin.Create(ctx, f.grant, meta.Data{"name": "thrown"}, nil); return err }())
	if *errs[0].Field != "name" || errs[0].Message != "Not that name" {
		t.Errorf("a thrown ValidationError = %+v", errs)
	}
	// A plugin that fails stops the save.
	errs = validation(t, func() error { _, err := f.admin.Create(ctx, f.grant, meta.Data{"name": "boom"}, nil); return err }())
	if !strings.Contains(errs[0].Message, "The Grants plugin could not check this record: kaboom") {
		t.Errorf("a failure = %+v", errs)
	}
	// It may read what its permissions allow, but not write while a save
	// is under way.
	if _, err := f.admin.Create(ctx, f.person, meta.Data{"firstName": "Ada"}, nil); err != nil {
		t.Fatal(err)
	}
	peek, err := f.admin.Create(ctx, f.grant, meta.Data{"name": "peek"}, nil)
	if err != nil || peek.Data["status"] != "1" {
		t.Errorf("peek = %v, %v", peek.Data, err)
	}
	errs = validation(t, func() error { _, err := f.admin.Create(ctx, f.grant, meta.Data{"name": "sneak"}, nil); return err }())
	if !strings.Contains(errs[0].Message, "may not use records.create") {
		t.Errorf("a write during a save = %+v", errs)
	}

	f.runner.FlushLogs()
	lines, err := Logs(ctx, f.d, "grants", 10)
	if err != nil || len(lines) != 2 || lines[0].Hook != "beforeSave" || lines[0].Level != "error" {
		t.Errorf("logs = %+v, %v", lines, err)
	}
}

func TestEventsReachThePluginButNotItsOwn(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	// Installing started the cursor: changes from now on reach the plugin.
	if _, err := f.admin.Create(ctx, f.person, meta.Data{"firstName": "Ada"}, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := f.admin.Create(ctx, f.person, meta.Data{"firstName": "Spy"}, nil); err != nil {
		t.Fatal(err)
	}
	time.Sleep(10 * time.Millisecond)
	if err := f.runner.Events(ctx); err != nil {
		t.Fatal(err)
	}
	time.Sleep(10 * time.Millisecond)
	if err := f.runner.Events(ctx); err != nil { // the grant it made does not come back to it
		t.Fatal(err)
	}

	grants, err := f.admin.List(ctx, f.grant, records.ListQuery{Search: "for Ada"})
	if err != nil || grants.Total != 1 {
		t.Fatalf("grants = %+v, %v", grants, err)
	}
	if grants.Records[0].Data["status"] != "new by Grants" {
		t.Errorf("its own write was checked as the plugin: %v", grants.Records[0].Data)
	}
	f.runner.FlushLogs()
	lines, _ := Logs(ctx, f.d, "grants", 20)
	var events, denied int
	for _, line := range lines {
		if strings.HasPrefix(line.Message, "event created person") {
			events++
		}
		if strings.Contains(line.Message, "may not use secret") {
			denied++
		}
	}
	if events != 2 || denied != 1 { // Ada and Spy; not the grants it made
		t.Errorf("logged %d events and %d refusals: %+v", events, denied, lines)
	}
}

func TestPluginSchedulesAreScheduledJobs(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	list, err := f.runner.Jobs(ctx)
	if err != nil || len(list) != 1 {
		t.Fatalf("jobs = %+v, %v", list, err)
	}
	job := list[0]
	if !strings.HasPrefix(job.ID, "plugin.grants.") || job.Default != jobs.DailyAt("02:00") || job.RunAtStart {
		t.Fatalf("job = %+v", job)
	}
	for range 2 {
		if err := job.Run(ctx); err != nil {
			t.Fatal(err)
		}
	}
	if value, _ := f.runner.state(ctx, "grants", "kv.runs"); string(value) != "2" {
		t.Fatalf("runs = %q", value)
	}
}

func TestCallerHasOnlyWhatTheManifestGives(t *testing.T) {
	l := &plugins.Loaded{UserID: adminID, Objects: []string{"grants__grant"},
		Manifest: plugins.Manifest{ID: "grants", Permissions: []string{"records.read:person", "records.write:task", "email.send"}}}
	c := Caller(l)
	if c.IsAdmin || !c.Object("grants__grant").Delete || c.Object("person").Edit || !c.Object("person").Read ||
		!c.Object("task").Edit || c.Object("task").Delete || c.Object("secret").Read {
		t.Fatalf("permissions = %+v", c.Permissions)
	}
}
