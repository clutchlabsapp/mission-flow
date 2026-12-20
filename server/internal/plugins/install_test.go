package plugins

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	mfauth "github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/cipher"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/dbtest"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/migrate"
	"github.com/clutchlabsapp/mission-flow/server/internal/objects"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

func installer(t *testing.T) (Installer, *db.DB) {
	t.Helper()
	d := dbtest.Empty(t)
	if _, err := migrate.Run(context.Background(), d, migrate.All()); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Write.Exec(`INSERT INTO users (id, email, password_hash, name, is_admin, is_active) VALUES ($1, 'a@b.c', 'x', 'Admin', $2, $3)`,
		d.ID(adminID), true, true); err != nil {
		t.Fatal(err)
	}
	admin := objects.Admin{DB: d, Cipher: &cipher.Cipher{}, Log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	return Installer{DB: d, Objects: admin}, d
}

const (
	funderJSON = `{"apiName": "grants__funder", "label": "Funder", "labelPlural": "Funders", "nameField": "name",
		"fields": [{"apiName": "name", "label": "Name", "type": "text"}]}`
	grantJSON = `{"apiName": "grants__grant", "label": "Grant", "labelPlural": "Grants", "nameField": "name",
		"fields": [{"apiName": "name", "label": "Name", "type": "text"},
			{"apiName": "funder", "label": "Funder", "type": "reference", "referenceTo": "grants__funder"}]}`
)

// release is a fetched release of the grants plugin with the object files
// given, in the order given.
func release(repo string, files ...string) Release {
	r := Release{URL: repo, Tag: "v1.0.0", Commit: strings.Repeat("a", 40), Files: map[string][]byte{},
		Manifest: Manifest{Format: 1, ID: "grants", Name: "Grants", Version: "1.0.0"}}
	for n, body := range files {
		name := "objects/" + string(rune('a'+n)) + ".json"
		r.Manifest.Setup.Objects = append(r.Manifest.Setup.Objects, name)
		r.Files[name] = []byte(body)
	}
	return r
}

func statusOf(err error) int {
	if abort, ok := err.(api.Abort); ok {
		return abort.Status
	}
	return 0
}

func TestPluginsInstallAndRemove(t *testing.T) {
	i, _ := installer(t)
	ctx := context.Background()
	const repo = "https://github.com/acme/grants"

	// The grant is listed first but looks up the funder, so it goes second.
	plan, err := i.Plan(ctx, release(repo, grantJSON, funderJSON))
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Objects) != 2 || plan.Objects[0].APIName != "grants__funder" || plan.Reinstall {
		t.Fatalf("plan = %+v", plan)
	}
	installed, err := i.Install(ctx, plan, nil)
	if err != nil {
		t.Fatal(err)
	}
	if found, _ := i.Find(ctx, "grants"); found == nil || !found.IsActive || found.Commit != installed.Commit ||
		strings.Join(found.Objects, " ") != "grants__funder grants__grant" {
		t.Fatalf("recorded as %+v", found)
	}
	if _, err := i.Plan(ctx, release(repo, funderJSON)); statusOf(err) != http.StatusConflict {
		t.Errorf("installing twice: %v", err)
	}

	// It was installed off; it can be turned on and off again.
	if installed.Enabled {
		t.Error("installed on without being asked")
	}
	if on, err := i.SetEnabled(ctx, "grants", true); err != nil || !on.Enabled {
		t.Fatalf("turning on: %+v %v", on, err)
	}
	if found, _ := i.Find(ctx, "grants"); !found.Enabled {
		t.Error("turning on wasn't saved")
	}
	if _, err := i.SetEnabled(ctx, "nothing", true); statusOf(err) != http.StatusNotFound {
		t.Errorf("turning on a plugin that isn't there: %v", err)
	}

	// An object of the organization's own that looks up a plugin object
	// stops the plugin's removal.
	report := meta.ObjectSchema{APIName: "report", Label: "Report", LabelPlural: "Reports", NameField: "name",
		SharingModel: meta.SharingPublicRead, Fields: []meta.FieldDef{{APIName: "name", Label: "Name", Type: meta.TypeText},
			{APIName: "grant", Label: "Grant", Type: meta.TypeReference, ReferenceTo: ptr("grants__grant")}}}
	if err := i.Objects.Create(ctx, report); err != nil {
		t.Fatal(err)
	}
	if _, _, err := i.Remove(ctx, "grants", false); statusOf(err) != http.StatusConflict || !strings.Contains(err.Error(), "Report") {
		t.Errorf("removing while looked up: %v", err)
	}
	if err := i.Objects.Deactivate(ctx, "report"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := i.Remove(ctx, "grants", false); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"grants__funder", "grants__grant"} {
		if found, _ := i.Objects.Find(ctx, name); found.IsActive {
			t.Errorf("%s still active", name)
		}
	}

	// Only the same repository may install it again, and its objects come
	// back rather than clash.
	if _, err := i.Plan(ctx, release("https://github.com/someone/else", funderJSON)); statusOf(err) != http.StatusConflict {
		t.Errorf("another repository: %v", err)
	}
	plan, err = i.Plan(ctx, release(repo, funderJSON, grantJSON))
	if err != nil {
		t.Fatal(err)
	}
	if !plan.Reinstall || !plan.Objects[0].Restored || !plan.Objects[1].Restored {
		t.Fatalf("reinstall plan = %+v", plan)
	}
	if _, err := i.Install(ctx, plan, nil); err != nil {
		t.Fatal(err)
	}
	if found, _ := i.Objects.Find(ctx, "grants__grant"); !found.IsActive {
		t.Error("not restored")
	}
	if list, _ := i.List(ctx); len(list) != 1 || !list[0].IsActive {
		t.Errorf("list = %+v", list)
	}

	// Erasing deletes its objects and records for good, and forgets it; the
	// organization's own object that once looked it up, though hidden, has
	// to let go first.
	grant, _ := i.Objects.Find(ctx, "grants__grant")
	service := &records.Service{DB: i.DB, Cipher: i.Objects.Cipher, Caller: &mfauth.Context{UserID: adminID, IsAdmin: true}}
	if _, err := service.Create(ctx, grant.Schema, meta.Data{"name": "Spring appeal"}, nil); err != nil {
		t.Fatal(err)
	}
	if _, _, err := i.Remove(ctx, "grants", true); statusOf(err) != http.StatusConflict {
		t.Errorf("erasing while a hidden object looks it up: %v", err)
	}
	report.Fields = report.Fields[:1]
	if _, err := i.Objects.Restore(ctx, report); err != nil {
		t.Fatal(err)
	}
	_, erased, err := i.Remove(ctx, "grants", true)
	if err != nil || erased != 1 {
		t.Fatalf("erased %d: %v", erased, err)
	}
	for _, name := range []string{"grants__funder", "grants__grant"} {
		if _, err := i.Objects.Find(ctx, name); statusOf(err) != http.StatusNotFound {
			t.Errorf("%s left: %v", name, err)
		}
	}
	if found, _ := i.Find(ctx, "grants"); found != nil {
		t.Error("the plugin is still recorded")
	}
	// Forgotten, it installs as new, from any repository.
	if plan, err := i.Plan(ctx, release("https://github.com/someone/else", funderJSON)); err != nil || plan.Reinstall {
		t.Errorf("after erasing: %+v %v", plan, err)
	}
}

// A hidden plugin can be erased later.
func TestAHiddenPluginCanBeErased(t *testing.T) {
	i, _ := installer(t)
	ctx := context.Background()
	plan, err := i.Plan(ctx, release("https://github.com/acme/grants", funderJSON))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := i.Install(ctx, plan, nil); err != nil {
		t.Fatal(err)
	}
	if _, _, err := i.Remove(ctx, "grants", false); err != nil {
		t.Fatal(err)
	}
	if _, _, err := i.Remove(ctx, "grants", false); statusOf(err) != http.StatusNotFound {
		t.Errorf("hiding twice: %v", err)
	}
	if _, _, err := i.Remove(ctx, "grants", true); err != nil {
		t.Fatal(err)
	}
	if _, err := i.Objects.Find(ctx, "grants__funder"); statusOf(err) != http.StatusNotFound {
		t.Errorf("left: %v", err)
	}
}

func TestPluginObjectsAreCheckedFirst(t *testing.T) {
	i, _ := installer(t)
	ctx := context.Background()
	const repo = "https://github.com/acme/grants"
	for name, files := range map[string][]string{
		"no prefix":     {`{"apiName": "grant", "label": "G", "labelPlural": "G", "nameField": "name", "fields": [{"apiName": "name", "label": "Name", "type": "text"}]}`},
		"twice":         {funderJSON, funderJSON},
		"bad field":     {`{"apiName": "grants__x", "label": "X", "labelPlural": "X", "nameField": "name", "fields": [{"apiName": "name", "label": "Name", "type": "nonsense"}]}`},
		"unknown":       {grantJSON},
		"not an object": {`[1, 2]`},
	} {
		if _, err := i.Plan(ctx, release(repo, files...)); statusOf(err) != http.StatusBadRequest {
			t.Errorf("%s: %v", name, err)
		}
	}

	// An encrypted field needs a key, which only the install itself finds
	// missing; the funder it added first is taken away again.
	secret := `{"apiName": "grants__secret", "label": "S", "labelPlural": "S", "nameField": "name",
		"fields": [{"apiName": "name", "label": "Name", "type": "text"},
			{"apiName": "ssn", "label": "SSN", "type": "text", "encrypted": true}]}`
	plan, err := i.Plan(ctx, release(repo, funderJSON, secret))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := i.Install(ctx, plan, nil); err == nil {
		t.Fatal("installed an encrypted field with no key")
	}
	if found, _ := i.Objects.Find(ctx, "grants__funder"); found.IsActive {
		t.Error("the funder was left behind")
	}
	if found, _ := i.Find(ctx, "grants"); found != nil {
		t.Error("a failed install was recorded")
	}
}

func ptr(s string) *string { return &s }

const adminID = "0F8FAD5B-D9CB-469F-A165-70867728950E"

func TestLogicIsKeptWithItsOwnUser(t *testing.T) {
	i, d := installer(t)
	ctx := context.Background()
	const repo = "https://github.com/acme/grants"
	r := release(repo, funderJSON)
	r.Manifest.Logic = &Logic{Entry: "logic/index.js"}
	r.Code = Code{Logic: "var __plugin = {}", Sources: map[string]string{"logic/index.js": "export {}"}}
	plan, err := i.Plan(ctx, r)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := i.Install(ctx, plan, nil); err != nil {
		t.Fatal(err)
	}
	loaded, err := i.LoadCode(ctx, "grants")
	if err != nil || loaded == nil || loaded.Logic != "var __plugin = {}" || loaded.UserID == "" {
		t.Fatalf("loaded %+v, %v", loaded, err)
	}
	var active bool
	var hash, kind string
	if err := d.Read.QueryRow(`SELECT is_active, password_hash, kind FROM users WHERE email = $1`, UserEmail("grants")).
		Scan(&active, &hash, &kind); err != nil || active || hash != noPassword || kind != store.UserKindPlugin {
		t.Fatalf("the plugin's user is active=%v hash=%q kind=%q, %v", active, hash, kind, err)
	}
	if sources, err := i.Sources(ctx, "grants"); err != nil || sources["logic/index.js"] != "export {}" {
		t.Fatalf("sources %v, %v", sources, err)
	}

	// Hidden, it does not run; installed again, it keeps the same user.
	if _, _, err := i.Remove(ctx, "grants", false); err != nil {
		t.Fatal(err)
	}
	if loaded, _ := i.LoadCode(ctx, "grants"); loaded != nil {
		t.Fatal("a hidden plugin's code loaded")
	}
	plan, err = i.Plan(ctx, r)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := i.Install(ctx, plan, nil); err != nil {
		t.Fatal(err)
	}
	again, _ := i.LoadCode(ctx, "grants")
	if again == nil || again.UserID != loaded.UserID {
		t.Fatalf("reinstalled as %+v, before %s", again, loaded.UserID)
	}

	// Deleted, its code is forgotten.
	if _, _, err := i.Remove(ctx, "grants", true); err != nil {
		t.Fatal(err)
	}
	var left int
	if err := d.Read.QueryRow(`SELECT COUNT(*) FROM plugins WHERE logic IS NOT NULL`).Scan(&left); err != nil || left != 0 {
		t.Fatalf("%d code rows left, %v", left, err)
	}
}

// A person's account with a plugin's address is never taken over as the
// plugin's user, whatever its flags.
func TestAPersonsAccountIsNotTakenAsAPluginsUser(t *testing.T) {
	i, d := installer(t)
	ctx := context.Background()
	if _, err := d.Write.Exec(`INSERT INTO users (id, email, password_hash, name, is_admin, is_active, kind)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`, d.ID(db.NewID()), UserEmail("grants"), "$2a$hash", "Mallory", true, true,
		store.UserKindPerson); err != nil {
		t.Fatal(err)
	}
	r := release("https://github.com/acme/grants", funderJSON)
	r.Manifest.Logic = &Logic{Entry: "logic/index.js"}
	r.Code = Code{Logic: "var __plugin = {}", Sources: map[string]string{"logic/index.js": "export {}"}}
	plan, err := i.Plan(ctx, r)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := i.Install(ctx, plan, nil); err == nil || !strings.Contains(err.Error(), "A person's account already uses") {
		t.Fatalf("installed over a person: %v", err)
	}
	var kind string
	var admin bool
	if err := d.Read.QueryRow(`SELECT kind, is_admin FROM users WHERE email = $1`, UserEmail("grants")).
		Scan(&kind, &admin); err != nil || kind != store.UserKindPerson || !admin {
		t.Fatalf("the person's account changed: kind=%q admin=%v, %v", kind, admin, err)
	}
}
