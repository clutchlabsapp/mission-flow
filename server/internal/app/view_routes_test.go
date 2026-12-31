package app

import (
	"net/http"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/config"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
)

func TestViewsCanBeSavedRunAndShared(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	seedObjects(t, a)
	admin := &auth.Context{UserID: adaID, Name: "Ada", IsAdmin: true}
	for _, body := range []string{`{"data":{"name":"Ada","salary":10}}`, `{"data":{"name":"Bea","salary":20}}`, `{"data":{"name":"Cy"}}`} {
		callAs(t, a, admin, "POST", "/api/records/person", body, nil)
	}

	var saved viewSummary
	w := callAs(t, a, admin, "POST", "/api/views", `{"name":"By pay","visibility":"shared","isDefault":true,
		"definition":{"objectApiName":"person","columns":["name","salary"],"sorts":[{"field":"name","direction":"desc"}],
		"summarizeBy":[],"aggregates":[{"function":"sum","field":"salary"}]}}`, &saved)
	if w.Code != http.StatusOK || !saved.IsDefault || !saved.CanEdit || saved.UpdatedAt == nil {
		t.Fatalf("create: %d %s", w.Code, w.Body)
	}

	var result viewResult
	callAs(t, a, admin, "GET", "/api/views/"+saved.ID+"/run", "", &result)
	if result.Page.Total != 3 || result.Page.Records[0].Data["name"] != "Cy" || len(result.Columns) != 2 ||
		result.Summary == nil || len(result.Summary.Groups) != 0 || *result.Summary.Total.Values["sum:salary"] != 30 {
		t.Errorf("run = %+v", result)
	}
	var clicked viewResult
	callAs(t, a, admin, "GET", "/api/views/"+saved.ID+"/run?sortField=salary&sortDirection=desc&search=a", "", &clicked)
	if clicked.Page.Total != 2 || clicked.Page.Records[0].Data["name"] != "Bea" {
		t.Errorf("clicked sort and search = %+v", clicked.Page)
	}

	var preview viewResult
	callAs(t, a, admin, "POST", "/api/views/preview", `{"objectApiName":"person","columns":["name"],"summarizeBy":["name"],
		"aggregates":[{"function":"sum","field":"salary"}],"showRows":false}`, &preview)
	if preview.Summary == nil || len(preview.Summary.Groups) != 3 || *preview.Summary.Total.Values["sum:salary"] != 30 {
		t.Errorf("preview = %+v", preview.Summary)
	}

	// Someone else on the standard profile: may read people, not salaries.
	reader := *standardUser
	reader.UserID = "7C9E6679-7425-40DE-944B-E07FC1F90AE7"
	standardUser := &reader
	var visible []viewSummary
	callAs(t, a, standardUser, "GET", "/api/views?object=person", "", &visible)
	if len(visible) != 1 || visible[0].CanEdit {
		t.Errorf("shared views = %+v", visible)
	}
	var limited viewResult
	callAs(t, a, standardUser, "GET", "/api/views/"+saved.ID+"/run", "", &limited)
	if len(limited.Columns) != 1 {
		t.Errorf("hidden column shown: %+v", limited.Columns)
	}
	if _, shown := limited.Page.Records[0].Data["salary"]; shown {
		t.Error("hidden value shown")
	}
	if len(limited.Definition.Aggregates) != 0 || limited.Summary != nil {
		t.Errorf("hidden total shown: %+v", limited.Summary)
	}
	if w := callAs(t, a, standardUser, "PATCH", "/api/views/"+saved.ID, `{"name":"x","definition":{"objectApiName":"person","columns":[]}}`, nil); w.Code != http.StatusForbidden {
		t.Errorf("someone else's view changed: %d", w.Code)
	}

	exported := callAs(t, a, standardUser, "POST", "/api/views/"+saved.ID+"/exported", `{"rows":3}`, nil)
	if exported.Code != http.StatusNoContent || !strings.Contains(auditActions(t, a), "view.exported") {
		t.Errorf("export: %d %s", exported.Code, auditActions(t, a))
	}

	callAs(t, a, admin, "PATCH", "/api/views/"+saved.ID, `{"name":"Mine","visibility":"private","isDefault":false,
		"definition":{"objectApiName":"person","columns":["name"]}}`, nil)
	if w := callAs(t, a, standardUser, "GET", "/api/views/"+saved.ID, "", nil); w.Code != http.StatusNotFound {
		t.Errorf("a private view was opened: %d", w.Code)
	}
	if w := callAs(t, a, admin, "DELETE", "/api/views/"+saved.ID, "", nil); w.Code != http.StatusNoContent {
		t.Errorf("delete: %d", w.Code)
	}
}

func TestViewDefinitionsAreChecked(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	seedObjects(t, a)
	writer := &auth.Context{UserID: adaID, ProfileID: &[]string{profileID}[0], Permissions: meta.PermissionSet{
		Objects: map[string]meta.ObjectPermission{"person": {Read: true}},
		Fields:  map[string]meta.FieldAccess{"person.salary": meta.FieldHidden},
	}}
	for definition, want := range map[string]string{
		`{"objectApiName":"person","columns":["nope"]}`:                                        "Unknown column 'nope'",
		`{"objectApiName":"person","columns":[],"filters":[{"field":"nope","op":"eq"}]}`:       "Unknown filter field 'nope'",
		`{"objectApiName":"person","columns":[],"filters":[{"field":"name","op":"thisWeek"}]}`: "'Name' is not a date, so it cannot be compared with today",
		`{"objectApiName":"person","columns":[],"summarizeBy":["salary"]}`:                     "You cannot see 'Salary'",
		`{"objectApiName":"note","columns":[]}`:                                                "You do not have access to Notes",
		`{"objectApiName":"ghost","columns":[]}`:                                               "Unknown object 'ghost'",
	} {
		w := callAs(t, a, writer, "POST", "/api/views", `{"name":"V","definition":`+definition+`}`, nil)
		if !strings.Contains(w.Body.String(), want) {
			t.Errorf("%s: %d %s", definition, w.Code, w.Body)
		}
	}
	// A formula is worked out, so it can group a view.
	if w := callAs(t, a, writer, "POST", "/api/views", `{"name":"V","definition":{"objectApiName":"person","columns":[],"summarizeBy":["greeting"]}}`, nil); w.Code != http.StatusOK {
		t.Errorf("grouping by a formula: %d %s", w.Code, w.Body)
	}
	w := callAs(t, a, writer, "POST", "/api/views", `{"name":"V","isDefault":true,"visibility":"shared","definition":{"objectApiName":"person","columns":[]}}`, nil)
	if w.Code != http.StatusForbidden {
		t.Errorf("a non-admin set a default: %d", w.Code)
	}
	var mine viewSummary
	callAs(t, a, writer, "POST", "/api/views", `{"name":"V","visibility":"profiles","visibleToProfiles":["`+strings.ToLower(profileID)+`"],"definition":{"objectApiName":"person","columns":[]}}`, &mine)
	other := &auth.Context{UserID: "someone", ProfileID: &[]string{profileID}[0], Permissions: writer.Permissions}
	if w := callAs(t, a, other, "GET", "/api/views/"+mine.ID, "", nil); w.Code != http.StatusOK {
		t.Errorf("a profile's view was hidden from it: %d", w.Code)
	}
}

func TestLookupGroupsAreHeadedByName(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	seedObjects(t, a)
	admin := &auth.Context{UserID: adaID, Name: "Ada", IsAdmin: true}
	pet := `{"apiName":"pet","label":"Pet","labelPlural":"Pets","nameField":"name","fields":[
		{"apiName":"name","label":"Name","type":"text"},
		{"apiName":"keeper","label":"Keeper","type":"reference","referenceTo":"person"}]}`
	if w := callAs(t, a, admin, "POST", "/api/admin/objects", pet, nil); w.Code != http.StatusOK {
		t.Fatalf("create pet: %d %s", w.Code, w.Body)
	}
	ids := map[string]string{}
	for _, name := range []string{"Ann", "Bo"} {
		var made records.Record
		callAs(t, a, admin, "POST", "/api/records/person", `{"data":{"name":"`+name+`"}}`, &made)
		ids[name] = made.ID
	}
	for _, body := range []string{
		`{"data":{"name":"Rex","keeper":"` + ids["Ann"] + `"}}`,
		`{"data":{"name":"Tib","keeper":"` + ids["Ann"] + `"}}`,
		`{"data":{"name":"Pip","keeper":"` + ids["Bo"] + `"}}`,
		`{"data":{"name":"Stray"}}`,
	} {
		if w := callAs(t, a, admin, "POST", "/api/records/pet", body, nil); w.Code != http.StatusOK {
			t.Fatalf("create pet record: %d %s", w.Code, w.Body)
		}
	}
	named := func(what string, labels map[string]string, summary *records.Summary) {
		t.Helper()
		if summary == nil || len(summary.Groups) != 3 {
			t.Fatalf("%s: groups = %+v", what, summary)
		}
		for _, g := range summary.Groups {
			if g.Keys[0] == nil {
				continue
			}
			if want := map[string]string{ids["Ann"]: "Ann", ids["Bo"]: "Bo"}[strings.ToUpper(*g.Keys[0])]; labels[*g.Keys[0]] != want {
				t.Errorf("%s: group %s is headed %q, want %q", what, *g.Keys[0], labels[*g.Keys[0]], want)
			}
		}
	}

	definition := `{"objectApiName":"pet","columns":["name"],"summarizeBy":["keeper"]}`
	var preview viewResult
	callAs(t, a, admin, "POST", "/api/views/preview", definition, &preview)
	named("view", preview.Labels, preview.Summary)

	var saved viewSummary
	callAs(t, a, admin, "POST", "/api/views", `{"name":"By keeper","visibility":"shared","definition":`+definition+`}`, &saved)
	var board dashboardSummary
	callAs(t, a, admin, "POST", "/api/dashboards", `{"name":"Pets","tiles":[{"viewId":"`+saved.ID+`","kind":"pie"}]}`, &board)
	var tiles []tileResult
	callAs(t, a, admin, "GET", "/api/dashboards/"+board.ID+"/run", "", &tiles)
	if len(tiles) != 1 {
		t.Fatalf("tiles = %+v", tiles)
	}
	named("tile", tiles[0].Labels, tiles[0].Summary)
}

func TestAViewGroupedByOwnerNamesTheOwner(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	seedObjects(t, a)
	admin := &auth.Context{UserID: adaID, Name: "Ada", IsAdmin: true}
	callAs(t, a, admin, "POST", "/api/records/person", `{"data":{"name":"Bo"}}`, nil)
	var view viewSummary
	if w := callAs(t, a, admin, "POST", "/api/views", `{"name":"By owner","definition":{"objectApiName":"person","columns":["name"],"summarizeBy":["ownerId"],"aggregates":[{"function":"count"}]}}`, &view); w.Code != http.StatusOK {
		t.Fatalf("create = %d %s", w.Code, w.Body)
	}
	var result viewResult
	if w := callAs(t, a, admin, "GET", "/api/views/"+view.ID+"/run", "", &result); w.Code != http.StatusOK {
		t.Fatalf("run = %d %s", w.Code, w.Body)
	}
	if result.Summary == nil || len(result.Summary.Groups) != 1 || result.Summary.Groups[0].Keys[0] == nil {
		t.Fatalf("summary = %+v", result.Summary)
	}
	if got := result.Labels[*result.Summary.Groups[0].Keys[0]]; got != "Ada" {
		t.Errorf("owner label = %q, labels = %v", got, result.Labels)
	}
}

// A person pins one view on each object's list, and it follows them. Pinning
// another moves the pin; unpinning a view that isn't pinned changes nothing.
func TestAPersonPinsOneViewPerObject(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	seedObjects(t, a)
	admin := &auth.Context{UserID: adaID, Name: "Ada", IsAdmin: true}
	var first, second viewSummary
	callAs(t, a, admin, "POST", "/api/views", `{"name":"First","visibility":"private","definition":{"objectApiName":"person","columns":["name"]}}`, &first)
	callAs(t, a, admin, "POST", "/api/views", `{"name":"Second","visibility":"private","definition":{"objectApiName":"person","columns":["name"]}}`, &second)

	pinnedName := func() string {
		var views []viewSummary
		callAs(t, a, admin, "GET", "/api/views?object=person", "", &views)
		var names []string
		for _, v := range views {
			if v.Pinned {
				names = append(names, v.Name)
			}
		}
		return strings.Join(names, ",")
	}
	if got := pinnedName(); got != "" {
		t.Fatalf("pinned before any pin = %q", got)
	}
	var pinned viewSummary
	if w := callAs(t, a, admin, "PUT", "/api/views/"+first.ID+"/pin", "", &pinned); w.Code != http.StatusOK || !pinned.Pinned {
		t.Fatalf("pin = %d %s", w.Code, w.Body)
	}
	if got := pinnedName(); got != "First" {
		t.Errorf("after pinning First = %q", got)
	}
	callAs(t, a, admin, "PUT", "/api/views/"+second.ID+"/pin", "", nil)
	if got := pinnedName(); got != "Second" {
		t.Errorf("after pinning Second = %q", got)
	}
	callAs(t, a, admin, "DELETE", "/api/views/"+first.ID+"/pin", "", nil)
	if got := pinnedName(); got != "Second" {
		t.Errorf("unpinning a view that isn't pinned moved the pin: %q", got)
	}
	if w := callAs(t, a, admin, "DELETE", "/api/views/"+second.ID+"/pin", "", nil); w.Code != http.StatusOK {
		t.Errorf("unpin = %d %s", w.Code, w.Body)
	}
	if got := pinnedName(); got != "" {
		t.Errorf("after unpinning = %q", got)
	}
}
