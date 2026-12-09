package plugins

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/cipher"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/dbtest"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/migrate"
	"github.com/clutchlabsapp/mission-flow/server/internal/objects"
)

func installer(t *testing.T) (Installer, *db.DB) {
	t.Helper()
	d := dbtest.Empty(t)
	if _, err := migrate.Run(context.Background(), d, migrate.All()); err != nil {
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

	// An object of the organization's own that looks up a plugin object
	// stops the plugin's removal.
	report := meta.ObjectSchema{APIName: "report", Label: "Report", LabelPlural: "Reports", NameField: "name",
		SharingModel: meta.SharingPublicRead, Fields: []meta.FieldDef{{APIName: "name", Label: "Name", Type: meta.TypeText},
			{APIName: "grant", Label: "Grant", Type: meta.TypeReference, ReferenceTo: ptr("grants__grant")}}}
	if err := i.Objects.Create(ctx, report); err != nil {
		t.Fatal(err)
	}
	if _, err := i.Remove(ctx, "grants"); statusOf(err) != http.StatusConflict || !strings.Contains(err.Error(), "Report") {
		t.Errorf("removing while looked up: %v", err)
	}
	if err := i.Objects.Deactivate(ctx, "report"); err != nil {
		t.Fatal(err)
	}
	if _, err := i.Remove(ctx, "grants"); err != nil {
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
