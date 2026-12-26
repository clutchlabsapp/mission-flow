package pluginrun

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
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

func TestPluginCodeCallsTheSchemaFunctions(t *testing.T) {
	f := setupDelete(t)
	f.make(t, linked("note", "cascade"))
	f.allow(t, "person", "note")
	got := f.act(t, f.admin, "team", "describe", "person")
	if got["label"] != "Person" || got["links"] != "note.person" {
		t.Errorf("from the kit: %v", got)
	}
}
