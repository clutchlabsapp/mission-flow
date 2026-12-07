package app

import (
	"net/http"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/config"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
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
		`{"objectApiName":"person","columns":["nope"]}`:                                  "Unknown column 'nope'",
		`{"objectApiName":"person","columns":[],"filters":[{"field":"nope","op":"eq"}]}`: "Unknown filter field 'nope'",
		`{"objectApiName":"person","columns":[],"summarizeBy":["greeting"]}`:             "'Greeting' is calculated, so it cannot be used to summarize by",
		`{"objectApiName":"person","columns":[],"summarizeBy":["salary"]}`:               "You cannot see 'Salary'",
		`{"objectApiName":"note","columns":[]}`:                                          "You do not have access to Notes",
		`{"objectApiName":"ghost","columns":[]}`:                                         "Unknown object 'ghost'",
	} {
		w := callAs(t, a, writer, "POST", "/api/views", `{"name":"V","definition":`+definition+`}`, nil)
		if !strings.Contains(w.Body.String(), want) {
			t.Errorf("%s: %d %s", definition, w.Code, w.Body)
		}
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
