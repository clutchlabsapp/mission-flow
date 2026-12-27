package pluginrun

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins/jsvm"
)

// ask calls one of the schema functions as the plugin's own code, or as
// caller when one is given.
func (f *deleteFixture) ask(t *testing.T, caller *auth.Context, name, object string) (json.RawMessage, error) {
	t.Helper()
	active, err := f.runner.Active(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if caller == nil {
		caller = Caller(active[0])
	}
	raw, _ := json.Marshal([]string{object})
	got, err := f.runner.hosts(active[0], caller, readOnly, nil)[name](context.Background(), raw)
	if err != nil {
		return nil, err
	}
	out, _ := json.Marshal(got)
	return out, nil
}

func TestLinksToListsEveryLookupWithWhatThePluginMayDo(t *testing.T) {
	f := setupDelete(t)
	f.make(t, linked("gift", "restrict"))
	f.make(t, linked("note", "cascade"))
	if _, err := f.ask(t, nil, "schema.linksTo", "person"); err == nil {
		t.Error("it listed links to an object it can't read")
	}
	f.allow(t, "person", "note")
	raw, err := f.ask(t, nil, "schema.linksTo", "person")
	if err != nil {
		t.Fatal(err)
	}
	var links []linkInfo
	if err := json.Unmarshal(raw, &links); err != nil {
		t.Fatal(err)
	}
	want := map[string]linkInfo{
		"gift": {Object: "gift", ObjectLabel: "gift", Field: "person", FieldLabel: "Person", DeleteConstraint: meta.DeleteRestrict},
		"note": {Object: "note", ObjectLabel: "note", Field: "person", FieldLabel: "Person", DeleteConstraint: meta.DeleteCascade, Read: true, Edit: true},
	}
	if len(links) != len(want) {
		t.Fatalf("links = %s", raw)
	}
	for _, link := range links {
		if link != want[link.Object] {
			t.Errorf("%s = %+v, want %+v", link.Object, link, want[link.Object])
		}
	}
	// A field hidden from the caller can't be read or moved.
	hidden := &auth.Context{UserID: adminID, Name: "Staff", Permissions: meta.PermissionSet{
		Objects: map[string]meta.ObjectPermission{"person": meta.FullAccess, "note": meta.FullAccess},
		Fields:  map[string]meta.FieldAccess{"note.person": meta.FieldHidden}}}
	raw, err = f.ask(t, hidden, "schema.linksTo", "person")
	if err != nil {
		t.Fatal(err)
	}
	links = nil
	if err := json.Unmarshal(raw, &links); err != nil {
		t.Fatal(err)
	}
	for _, link := range links {
		if link.Object == "note" && (link.Read || link.Edit) {
			t.Errorf("a hidden lookup: %+v", link)
		}
	}
}

func TestSchemaGetGivesLabelsAndWhatCanBeChanged(t *testing.T) {
	f := setupDelete(t)
	raw, err := f.ask(t, nil, "schema.get", "grants__grant")
	if err != nil {
		t.Fatal(err)
	}
	var info objectInfo
	if err := json.Unmarshal(raw, &info); err != nil {
		t.Fatal(err)
	}
	if info.Label != "Grant" || info.LabelPlural != "Grants" || len(info.Fields) != 3 ||
		!reflect.DeepEqual(info.Fields[1], fieldInfo{APIName: "amount", Label: "Amount", Type: meta.TypeNumber, Editable: true}) {
		t.Errorf("its own object = %s", raw)
	}
	if _, err := f.ask(t, nil, "schema.get", "person"); err == nil {
		t.Error("it described an object it can't read")
	}
	// Someone who may only read sees no field as editable, and no hidden one.
	reader := &auth.Context{UserID: adminID, Name: "Staff", Permissions: meta.PermissionSet{
		Objects: map[string]meta.ObjectPermission{"grants__grant": {Read: true}},
		Fields:  map[string]meta.FieldAccess{"grants__grant.amount": meta.FieldHidden}}}
	raw, err = f.ask(t, reader, "schema.get", "grants__grant")
	if err != nil {
		t.Fatal(err)
	}
	info = objectInfo{}
	if err := json.Unmarshal(raw, &info); err != nil {
		t.Fatal(err)
	}
	if len(info.Fields) != 2 {
		t.Errorf("a hidden field showed: %s", raw)
	}
	for _, field := range info.Fields {
		if field.Editable {
			t.Errorf("%s is editable for someone who may only read", field.APIName)
		}
	}
}

func TestSchemaGetSaysWhichFieldsAreUniqueOrEncrypted(t *testing.T) {
	f := setupDelete(t)
	f.make(t, `{"apiName": "client", "label": "Client", "labelPlural": "Clients", "nameField": "name", "fields": [
		{"apiName": "name", "label": "Name", "type": "text"},
		{"apiName": "email", "label": "Email", "type": "email", "unique": true},
		{"apiName": "ssn", "label": "SSN", "type": "text", "encrypted": true}]}`)
	f.allow(t, "client")
	raw, err := f.ask(t, nil, "schema.get", "client")
	if err != nil {
		t.Fatal(err)
	}
	// Read as plugin code sees it: both are always there, true or false.
	var info struct{ Fields []map[string]any }
	if err := json.Unmarshal(raw, &info); err != nil {
		t.Fatal(err)
	}
	want := map[string][2]any{"name": {false, false}, "email": {true, false}, "ssn": {false, true}}
	if len(info.Fields) != len(want) {
		t.Fatalf("fields = %s", raw)
	}
	for _, field := range info.Fields {
		name := field["apiName"].(string)
		if got := [2]any{field["unique"], field["encrypted"]}; got != want[name] {
			t.Errorf("%s unique, encrypted = %v, want %v", name, got, want[name])
		}
	}
}

func TestPluginCodeCallsTheSchemaFunctions(t *testing.T) {
	f := setupDelete(t)
	f.make(t, linked("note", "cascade"))
	f.allow(t, "person", "note")
	got := f.act(t, f.admin, "team", "describe", "person")
	if got["label"] != "Person" || got["links"] != "note.person" {
		t.Errorf("from the kit: %v", got)
	}
}

// give sets what the plugin may do in others' objects, as an administrator.
func (f *deleteFixture) give(t *testing.T, access ...plugins.ObjectAccess) []plugins.ObjectAccess {
	t.Helper()
	list, err := f.installer.SetAccess(context.Background(), "grants", access)
	if err != nil {
		t.Fatal(err)
	}
	f.runner.Reset()
	return list
}

// may is what schema.access says the plugin may do in object, or nil.
func (f *deleteFixture) may(t *testing.T, object string) *accessInfo {
	t.Helper()
	raw, err := f.ask(t, nil, "schema.access", "")
	if err != nil {
		t.Fatal(err)
	}
	var all []accessInfo
	if err := json.Unmarshal(raw, &all); err != nil {
		t.Fatal(err)
	}
	for _, a := range all {
		if a.Object == object {
			return &a
		}
	}
	return nil
}

func TestAnAdministratorGivesAccessTheManifestNeverAskedFor(t *testing.T) {
	ctx := context.Background()
	f := setupDelete(t)
	pets := f.make(t, `{"apiName": "pet", "label": "Pet", "labelPlural": "Pets", "nameField": "name",
		"fields": [{"apiName": "name", "label": "Name", "type": "text"}]}`)
	rex := f.add(t, pets, meta.Data{"name": "Rex"})
	hosts := func() map[string]jsvm.Host {
		active, err := f.runner.Active(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return f.runner.hosts(active[0], Caller(active[0]), readWrite, nil)
	}
	call := func(name string, a ...any) error {
		raw, _ := json.Marshal(a)
		_, err := hosts()[name](ctx, raw)
		return err
	}

	if f.may(t, "pet") != nil || call("records.get", "pet", rex) == nil {
		t.Fatal("it could read pets before anyone said so")
	}
	if got := f.may(t, "grants__grant"); got == nil || !got.Create || !got.Delete {
		t.Errorf("its own object = %+v", got)
	}

	f.give(t, plugins.ObjectAccess{APIName: "pet", Read: true})
	if got := f.may(t, "pet"); got == nil || got.Create || got.Edit || got.Delete {
		t.Errorf("read only = %+v", got)
	}
	if err := call("records.get", "pet", rex); err != nil {
		t.Errorf("reading: %v", err)
	}
	if call("records.update", "pet", rex, map[string]any{"name": "Max"}) == nil {
		t.Error("it changed a pet it may only read")
	}

	f.give(t, plugins.ObjectAccess{APIName: "pet", Write: true})
	if got := f.may(t, "pet"); got == nil || !got.Create || !got.Edit || got.Delete {
		t.Errorf("write = %+v", got)
	}
	if err := call("records.update", "pet", rex, map[string]any{"name": "Max"}); err != nil {
		t.Errorf("changing: %v", err)
	}
	if call("records.delete", "pet", rex) == nil {
		t.Error("it deleted with write alone")
	}

	list := f.give(t, plugins.ObjectAccess{APIName: "pet", Delete: true})
	for _, o := range list {
		if o.APIName == "pet" && !(o.Read && o.Write && o.Delete) {
			t.Errorf("delete doesn't include read and write: %+v", o)
		}
		if o.APIName == "secret" && !(o.Asked.Read && o.Asked.Write) {
			t.Errorf("the manifest's own ask on secret = %+v", o.Asked)
		}
	}
	if err := call("records.delete", "pet", rex); err != nil {
		t.Errorf("deleting: %v", err)
	}

	// Leaving it out takes everything away, and so does removing the plugin.
	f.give(t, plugins.ObjectAccess{APIName: "person", Read: true})
	if f.may(t, "pet") != nil || f.may(t, "person") == nil {
		t.Error("leaving pet out kept its access")
	}
	if _, _, err := f.installer.Remove(ctx, "grants", false); err != nil {
		t.Fatal(err)
	}
	if left, err := f.installer.Access(ctx, plugins.Manifest{ID: "grants"}); err != nil {
		t.Fatal(err)
	} else {
		for _, o := range left {
			if o.Read || o.Write || o.Delete {
				t.Errorf("after removing the plugin, %s = %+v", o.APIName, o)
			}
		}
	}
	if _, err := f.installer.SetAccess(ctx, "nothing", nil); err == nil {
		t.Error("access was given to a plugin that isn't installed")
	}
	if _, err := f.installer.SetAccess(ctx, "grants", []plugins.ObjectAccess{{APIName: "nowhere", Read: true}}); err == nil {
		t.Error("access was given to an object that doesn't exist")
	}
}
