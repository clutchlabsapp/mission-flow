package app

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/config"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
)

func TestAViewReportsOnAFormsEntriesRowByRow(t *testing.T) {
	a := testApp(t, config.Config{})
	seedObjects(t, a)
	seedAda(t, a, "x")
	admin := &auth.Context{UserID: adaID, Name: "Ada", IsAdmin: true}
	ids := map[string]string{}
	for _, name := range []string{"Ann", "Bo"} {
		var made records.Record
		callAs(t, a, admin, "POST", "/api/records/person", `{"data":{"name":"`+name+`","salary":1}}`, &made)
		ids[name] = made.ID
	}
	form := `{"name":"Visits","slug":"visits","definition":{"title":"Visits","sections":[{"fields":[
		{"apiName":"site","label":"Site","type":"text"},
		{"apiName":"visits","label":"Visits","type":"repeat","fields":[
			{"apiName":"who","label":"Who","type":"reference","referenceTo":"person"},
			{"apiName":"hours","label":"Hours","type":"number"}]}]}]}}`
	var made formSummary
	if w := callAs(t, a, admin, "POST", "/api/admin/forms", form, &made); w.Code != 200 {
		t.Fatalf("create form: %d %s", w.Code, w.Body)
	}
	for _, body := range []string{
		`{"site":"North","visits":[{"who":"` + ids["Ann"] + `","hours":2},{"who":"` + ids["Bo"] + `","hours":3}]}`,
		`{"site":"South","visits":[{"who":"` + ids["Ann"] + `","hours":4}]}`,
	} {
		if w := callAs(t, a, nil, "POST", "/api/forms/visits/submit", `{"values":`+body+`}`, nil); w.Code != 200 {
			t.Fatalf("submit: %d %s", w.Code, w.Body)
		}
	}

	view := `{"name":"Hours","definition":{"objectApiName":"","form":{"id":"` + made.ID + `","rows":"visits"},
		"columns":["site","visits.who","visits.hours"],"summarizeBy":["visits.who"],
		"aggregates":[{"function":"sum","field":"visits.hours"}]}}`
	var saved viewSummary
	if w := callAs(t, a, admin, "POST", "/api/views", view, &saved); w.Code != 200 {
		t.Fatalf("create view: %d %s", w.Code, w.Body)
	}
	var result viewResult
	if w := callAs(t, a, admin, "GET", "/api/views/"+saved.ID+"/run", "", &result); w.Code != 200 {
		t.Fatalf("run: %d %s", w.Code, w.Body)
	}
	got := []string{}
	for _, g := range result.Summary.Groups {
		label := g.Records[0].References["visits.who"].Label
		got = append(got, label+"="+meta.FormatNumber(*g.Values["sum:visits.hours"]))
	}
	if strings.Join(got, " ") != "Ann=6 Bo=3" && strings.Join(got, " ") != "Bo=3 Ann=6" {
		t.Errorf("groups: %v", got)
	}
	if result.Labels[ids["Ann"]] != "Ann" {
		t.Errorf("labels: %v", result.Labels)
	}
	if result.Page.Total != 3 || len(result.Columns) != 3 || result.Columns[1].Label != "Visits › Who" || len(result.Fields) == 0 {
		t.Errorf("result: total %d, columns %+v", result.Page.Total, result.Columns)
	}

	// Entries are for administrators, so views of them are too.
	reader := &auth.Context{UserID: "someone", Permissions: meta.PermissionSet{
		Objects: map[string]meta.ObjectPermission{"person": {Read: true}}}}
	if w := callAs(t, a, reader, "POST", "/api/views", view, nil); w.Code != 403 {
		t.Errorf("a non-administrator made one: %d", w.Code)
	}
	shared := strings.Replace(view, `"name":"Hours"`, `"name":"Hours","visibility":"shared"`, 1)
	callAs(t, a, admin, "PATCH", "/api/views/"+saved.ID, shared, nil)
	if w := callAs(t, a, reader, "GET", "/api/views/"+saved.ID+"/run", "", nil); w.Code != 404 {
		t.Errorf("a non-administrator ran one: %d", w.Code)
	}
	var listed []viewSummary
	callAs(t, a, reader, "GET", "/api/views", "", &listed)
	if len(listed) != 0 {
		t.Errorf("listed to a non-administrator: %d", len(listed))
	}

	// The builder asks what a view of the form can use.
	var fields []meta.FieldDef
	callAs(t, a, admin, "GET", "/api/views/form-fields?form="+made.ID+"&rows=visits", "", &fields)
	encoded, _ := json.Marshal(fields)
	if !strings.Contains(string(encoded), `"apiName":"visits.hours"`) {
		t.Errorf("fields: %s", encoded)
	}
	if w := callAs(t, a, admin, "GET", "/api/views/form-fields?form="+made.ID+"&rows=site", "", nil); w.Code != 400 {
		t.Errorf("rows of a plain question: %d", w.Code)
	}
}
