package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server-go/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/config"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/meta"
)

// seedObjects adds people (with a salary only some may see, and a formula),
// groups, and a hidden notes object the standard profile cannot read.
func seedObjects(t *testing.T, a *App) {
	t.Helper()
	objects := map[string]string{
		"person": `{"apiName":"person","label":"Person","labelPlural":"People","nameField":"name","displayOrder":2,"fields":[
			{"apiName":"name","label":"Name","type":"text"},
			{"apiName":"salary","label":"Salary","type":"currency"},
			{"apiName":"greeting","label":"Greeting","type":"formula","formula":"\"Hi \" & name"}]}`,
		"group": `{"apiName":"group","label":"Group","labelPlural":"Groups","nameField":"name","displayOrder":1,"fields":[
			{"apiName":"name","label":"Name","type":"text"}]}`,
		"note": `{"apiName":"note","label":"Note","labelPlural":"Notes","nameField":"body","fields":[
			{"apiName":"body","label":"Body","type":"text"}]}`,
	}
	ids := map[string]string{"person": "11111111-1111-1111-1111-111111111111", "group": "22222222-2222-2222-2222-222222222222", "note": "33333333-3333-3333-3333-333333333333"}
	for name, schema := range objects {
		if _, err := a.DB.Write.Exec(`INSERT INTO object_definitions (id, api_name, schema, is_active) VALUES ($1, $2, $3, $4)`,
			ids[name], name, schema, true); err != nil {
			t.Fatal(err)
		}
	}
	layout := `{"sections":[{"label":"Main","fields":[{"fieldApiName":"name"}]},{"label":"Pay","fields":[{"fieldApiName":"salary"}]}],
		"relatedLists":[{"label":"Groups","childObject":"group","viaField":"x","columns":["name"]},{"label":"Notes","childObject":"note","viaField":"x","columns":["body"]}]}`
	if _, err := a.DB.Write.Exec(`INSERT INTO page_layouts (id, object_api_name, name, is_default, definition) VALUES ($1, 'person', 'Main', $2, $3)`,
		"44444444-4444-4444-4444-444444444444", true, layout); err != nil {
		t.Fatal(err)
	}
}

var standardUser = &auth.Context{UserID: adaID, Permissions: meta.PermissionSet{
	Objects: map[string]meta.ObjectPermission{"person": {Read: true, Edit: true}, "group": {Read: true}},
	Fields:  map[string]meta.FieldAccess{"person.salary": meta.FieldHidden, "person.name": meta.FieldRead},
}}

func getAs(t *testing.T, a *App, caller *auth.Context, path string, into any) int {
	t.Helper()
	r := auth.With(httptest.NewRequest("GET", path, nil), caller)
	w := httptest.NewRecorder()
	// Past Authenticate, which would replace the caller set here.
	a.router().ServeHTTP(w, r)
	if into != nil && w.Code == http.StatusOK {
		if err := json.Unmarshal(w.Body.Bytes(), into); err != nil {
			t.Fatal(err)
		}
	}
	return w.Code
}

func TestObjectsAreListedInNavigationOrder(t *testing.T) {
	a := testApp(t, config.Config{})
	seedObjects(t, a)
	var objects []objectSummary
	getAs(t, a, standardUser, "/api/metadata/objects", &objects)
	if len(objects) != 2 || objects[0].APIName != "group" || objects[1].APIName != "person" || !objects[1].Permission.Edit {
		t.Errorf("%+v", objects)
	}
	var all []objectSummary
	getAs(t, a, &auth.Context{IsAdmin: true}, "/api/metadata/objects", &all)
	if len(all) != 3 || all[2].APIName != "note" {
		t.Errorf("unordered objects come last: %+v", all)
	}
}

func TestAnObjectHidesFieldsTheProfileMayNotSee(t *testing.T) {
	a := testApp(t, config.Config{})
	seedObjects(t, a)
	var detail objectDetail
	getAs(t, a, standardUser, "/api/metadata/objects/person", &detail)
	if len(detail.Schema.Fields) != 2 || detail.FieldAccess["name"] != meta.FieldRead ||
		detail.FieldAccess["greeting"] != meta.FieldRead || detail.FieldAccess["salary"] != "" {
		t.Errorf("%+v", detail)
	}
	if code := getAs(t, a, standardUser, "/api/metadata/objects/note", nil); code != 403 {
		t.Error(code)
	}
	if code := getAs(t, a, standardUser, "/api/metadata/objects/nope", nil); code != 404 {
		t.Error(code)
	}
}

func TestLayoutsDropWhatTheProfileMayNotSee(t *testing.T) {
	a := testApp(t, config.Config{})
	seedObjects(t, a)
	var layout meta.LayoutDef
	getAs(t, a, standardUser, "/api/metadata/objects/person/layout", &layout)
	if len(layout.Sections) != 1 || layout.Sections[0].Label != "Main" ||
		len(layout.RelatedLists) != 1 || layout.RelatedLists[0].ChildObject != "group" ||
		len(layout.ListViewColumns) != 3 {
		t.Errorf("%+v", layout)
	}
	var generated meta.LayoutDef
	getAs(t, a, standardUser, "/api/metadata/objects/group/layout", &generated)
	if len(generated.Sections) != 1 || generated.Sections[0].Label != "Details" {
		t.Errorf("%+v", generated)
	}
}
