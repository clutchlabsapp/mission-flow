package pluginrun

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/objects"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins"
)

// deleteLogic deletes whatever a screen's button, or an endpoint, names.
const deleteLogic = `import { records, schema } from "mission-flow"

function attempt(work: () => any) {
  try { work(); return "ok" } catch (e: any) { return "refused: " + String(e.message || e) }
}

export const screens = { team: {
  render: (state: any) => [{ type: "text", text: JSON.stringify(state) }],
  remove: (state: any, event: any) => ({ result: attempt(() => records.delete(event.value[0], event.value[1])), may: records.deletable() }),
  describe: (state: any, event: any) => ({ label: schema.get(event.value).label,
    links: schema.linksTo(event.value).map((l: any) => l.object + "." + l.field).join(",") }),
} }

export const endpoints = {
  read: (request: any) => ({ body: { result: attempt(() => records.delete("person", request.query.id)) } }),
}
`

// linked is an object with a lookup to person that has this delete rule.
func linked(name, rule string) string {
	return `{"apiName": "` + name + `", "label": "` + name + `", "labelPlural": "` + name + `", "nameField": "name",
		"fields": [{"apiName": "name", "label": "Name", "type": "text"},
			{"apiName": "person", "label": "Person", "type": "reference", "referenceTo": "person", "deleteConstraint": "` + rule + `"}]}`
}

type deleteFixture struct {
	*screenFixture
	installer plugins.Installer
	objects   objects.Admin
}

func setupDelete(t *testing.T) *deleteFixture {
	t.Helper()
	f := &deleteFixture{screenFixture: &screenFixture{fixture: setupWith(t, plugins.Manifest{Format: 1, ID: "grants", Name: "Grants", Version: "1.0.0",
		Permissions: []string{"records.delete", "records.write:secret"},
		Setup:       plugins.Setup{Objects: []string{"objects/grant.json"}},
		Logic:       &plugins.Logic{Entry: "logic/index.ts"},
		Screens:     []plugins.Screen{{ID: "team", Title: "Team", Audience: plugins.AudienceEveryone}},
		Endpoints:   []plugins.Endpoint{{ID: "read", Title: "Read"}}}, deleteLogic)}}
	f.admin = &auth.Context{UserID: adminID, Name: "Admin", IsAdmin: true}
	f.objects = objects.Admin{DB: f.d, Cipher: testCipher, Log: f.runner.Log}
	f.installer = plugins.Installer{DB: f.d, Objects: f.objects}
	return f
}

// make adds an object of the organization's own.
func (f *deleteFixture) make(t *testing.T, raw string) meta.ObjectSchema {
	t.Helper()
	var schema meta.ObjectSchema
	if err := json.Unmarshal([]byte(raw), &schema); err != nil {
		t.Fatal(err)
	}
	if err := f.objects.Create(context.Background(), schema); err != nil {
		t.Fatal(err)
	}
	return schema
}

func (f *deleteFixture) add(t *testing.T, schema meta.ObjectSchema, data meta.Data) string {
	t.Helper()
	record, err := f.fixture.admin.Create(context.Background(), schema, data, nil)
	if err != nil {
		t.Fatal(err)
	}
	return record.ID
}

func (f *deleteFixture) here(schema meta.ObjectSchema, id string) bool {
	_, err := f.fixture.admin.Get(context.Background(), schema, id)
	return err == nil
}

func (f *deleteFixture) allow(t *testing.T, names ...string) {
	t.Helper()
	if _, err := f.installer.SetDeletable(context.Background(), "grants", names); err != nil {
		t.Fatal(err)
	}
	f.runner.Reset()
}

// remove has the plugin's own code, with no person behind it, delete.
func (f *deleteFixture) remove(t *testing.T, object, id string) error {
	t.Helper()
	active, err := f.runner.Active(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal([]string{object, id})
	_, err = f.runner.hosts(active[0], Caller(active[0]), readWrite, nil)["records.delete"](context.Background(), raw)
	return err
}

func TestAPluginDeletesOnlyInItsOwnAndSelectedObjects(t *testing.T) {
	ctx := context.Background()
	f := setupDelete(t)
	secret, err := f.objects.Find(ctx, "secret")
	if err != nil {
		t.Fatal(err)
	}
	grant, person := f.add(t, f.grant, meta.Data{"name": "Mine"}), f.add(t, f.person, meta.Data{"firstName": "Ada"})
	hidden := f.add(t, secret.Schema, meta.Data{"name": "Hush"})

	if err := f.remove(t, "grants__grant", grant); err != nil || f.here(f.grant, grant) {
		t.Errorf("its own record: %v", err)
	}
	if err := f.remove(t, "person", person); err == nil {
		t.Error("it deleted a person before anyone selected People")
	}
	f.allow(t, "person")
	if err := f.remove(t, "secret", hidden); err == nil || !f.here(secret.Schema, hidden) {
		t.Error("records.write let it delete")
	}
	if err := f.remove(t, "person", person); err != nil || f.here(f.person, person) {
		t.Fatalf("a selected object: %v", err)
	}
	// It is in the recycle bin, in the plugin's name.
	bin, err := f.fixture.admin.RecycleBin(ctx, "", 1, 10)
	if err != nil {
		t.Fatal(err)
	}
	if raw, _ := json.Marshal(bin); !strings.Contains(string(raw), person) || !strings.Contains(string(raw), `"Grants (plugin)"`) {
		t.Errorf("recycle bin = %s", raw)
	}
	if _, err := f.fixture.admin.Restore(ctx, person); err != nil || !f.here(f.person, person) {
		t.Errorf("restoring it: %v", err)
	}
	f.allow(t)
	if err := f.remove(t, "person", person); err == nil {
		t.Error("it still deletes after People was deselected")
	}
}

func TestObjectsMadeLaterCanBeSelected(t *testing.T) {
	ctx := context.Background()
	f := setupDelete(t)
	const pet = `{"apiName": "pet", "label": "Pet", "labelPlural": "Pets", "nameField": "name",
		"fields": [{"apiName": "name", "label": "Name", "type": "text"}]}`
	schema := f.make(t, pet)
	f.allow(t, "pet")
	id := f.add(t, schema, meta.Data{"name": "Rex"})
	if err := f.remove(t, "pet", id); err != nil {
		t.Fatal(err)
	}
	// The same name used again for something new is not what was selected.
	if _, err := f.objects.Erase(ctx, "pet"); err != nil {
		t.Fatal(err)
	}
	f.make(t, pet)
	f.runner.Reset()
	if err := f.remove(t, "pet", f.add(t, schema, meta.Data{"name": "Tom"})); err == nil {
		t.Error("a new object under an old name was already selected")
	}
	for _, name := range []string{"nothing", "grants__grant"} {
		if _, err := f.installer.SetDeletable(ctx, "grants", []string{name}); err == nil {
			t.Errorf("%s could be selected", name)
		}
	}
}

func TestDeleteRulesHoldForPlugins(t *testing.T) {
	f := setupDelete(t)
	gifts, notes := f.make(t, linked("gift", "restrict")), f.make(t, linked("note", "cascade"))
	f.allow(t, "person")
	person := f.add(t, f.person, meta.Data{"firstName": "Ada"})
	note := f.add(t, notes, meta.Data{"name": "Called", "person": person})
	gift := f.add(t, gifts, meta.Data{"name": "$5", "person": person})
	if err := f.remove(t, "person", person); err == nil {
		t.Error("a person with gifts was deleted")
	}
	if !f.here(f.person, person) || !f.here(notes, note) || !f.here(gifts, gift) {
		t.Error("a refused delete changed something")
	}
}

func TestAScreenDeletesOnlyWhatItsViewerMay(t *testing.T) {
	f := setupDelete(t)
	f.allow(t, "person")
	person := f.add(t, f.person, meta.Data{"firstName": "Ada"})
	all := meta.FullAccess
	viewer := func(may meta.ObjectPermission) *auth.Context {
		return &auth.Context{UserID: adminID, Name: "Staff", Permissions: meta.PermissionSet{Objects: map[string]meta.ObjectPermission{"person": may}}}
	}
	keeps := all
	keeps.Delete = false
	got := f.act(t, viewer(keeps), "team", "remove", []string{"person", person})
	if !refused(got["result"]) || len(got["may"].([]any)) != 0 || !f.here(f.person, person) {
		t.Errorf("someone who can't delete people: %v", got)
	}
	// Nor through an endpoint that only reads, even for an administrator.
	active, err := f.runner.Active(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	response, err := f.runner.Endpoint(context.Background(), active[0], active[0].Manifest.FindEndpoint("read"), f.admin,
		EndpointRequest{Method: "GET", Query: map[string]string{"id": person}})
	if err != nil || !strings.Contains(string(response.Body), "refused") || !f.here(f.person, person) {
		t.Errorf("an endpoint that reads: %s %v", response.Body, err)
	}
	got = f.act(t, viewer(all), "team", "remove", []string{"person", person})
	if got["result"] != "ok" || len(got["may"].([]any)) != 1 || f.here(f.person, person) {
		t.Errorf("someone who can: %v", got)
	}
}
