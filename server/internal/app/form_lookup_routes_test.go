package app

import (
	"net/http"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/config"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
)

// A form asks for a minimum, then offers only people paid at least that.
const helperForm = `{"name":"Helpers","slug":"helpers","definition":{"title":"Pick a helper","sections":[{"fields":[
	{"apiName":"minimum","label":"Minimum","type":"number"},
	{"apiName":"helper","label":"Helper","type":"reference","referenceTo":"person","required":true,
	 "lookup":{"filter":"salary >= $Form.minimum","show":["name","salary"]}}]}]}}`

func TestLookupsOfferOnlyWhatTheirFilterAllows(t *testing.T) {
	a := testApp(t, config.Config{})
	seedObjects(t, a)
	seedAda(t, a, "x")
	admin := &auth.Context{UserID: adaID, Name: "Ada", IsAdmin: true}
	ids := map[string]string{}
	for name, salary := range map[string]string{"Ann": "10", "Bo": "50", "Cy": "100"} {
		var made records.Record
		callAs(t, a, admin, "POST", "/api/records/person", `{"data":{"name":"`+name+`","salary":`+salary+`}}`, &made)
		ids[name] = made.ID
	}

	for _, c := range []struct{ old, new, want string }{
		{`"show":["name","salary"]`, `"show":["nope"]`, "shows 'nope', which is not a field on Person"},
		{`salary >= $Form.minimum`, `salary >= $User.id`, "reads '$User.id'"},
		{`salary >= $Form.minimum`, `salary >= $Form.helper`, "cannot read its own answer"},
		{`salary >= $Form.minimum`, `salary >= group.name`, "through a lookup"},
		{`"referenceTo":"person"`, `"referenceTo":"planet"`, "looks up 'planet', which is not an object"},
	} {
		body := strings.Replace(helperForm, c.old, c.new, 1)
		if w := callAs(t, a, admin, "POST", "/api/admin/forms", body, nil); w.Code != 400 || !strings.Contains(w.Body.String(), c.want) {
			t.Errorf("%s: %d %s", c.new, w.Code, w.Body)
		}
	}
	var made formSummary
	if w := callAs(t, a, admin, "POST", "/api/admin/forms", helperForm, &made); w.Code != 200 {
		t.Fatalf("create: %d %s", w.Code, w.Body)
	}

	var reply lookupReply
	if w := callAs(t, a, nil, "POST", "/api/forms/helpers/lookup/helper", `{"values":{"minimum":50}}`, &reply); w.Code != 200 {
		t.Fatalf("lookup: %d %s", w.Code, w.Body)
	}
	var labels []string
	for _, c := range reply.Choices {
		labels = append(labels, c.Label)
	}
	if strings.Join(labels, ", ") != "Bo · 50, Cy · 100" || reply.More {
		t.Errorf("choices: %+v", reply)
	}
	callAs(t, a, nil, "POST", "/api/forms/helpers/lookup/helper", `{"values":{"minimum":50},"search":"cy"}`, &reply)
	if len(reply.Choices) != 1 || reply.Choices[0].ID != ids["Cy"] {
		t.Errorf("search: %+v", reply)
	}
	if w := callAs(t, a, nil, "POST", "/api/forms/helpers/lookup/minimum", `{}`, nil); w.Code != http.StatusNotFound {
		t.Errorf("not a lookup: %d", w.Code)
	}

	// The server will not take a record the form would not have offered.
	w := callAs(t, a, nil, "POST", "/api/forms/helpers/submit", `{"values":{"minimum":50,"helper":"`+ids["Ann"]+`"}}`, nil)
	if w.Code != 422 || !strings.Contains(w.Body.String(), "That choice for Helper is not available") {
		t.Errorf("filtered out: %d %s", w.Code, w.Body)
	}
	if w := callAs(t, a, nil, "POST", "/api/forms/helpers/submit", `{"values":{"minimum":50,"helper":"`+strings.ToLower(ids["Bo"])+`"}}`, nil); w.Code != 200 {
		t.Fatalf("submit: %d %s", w.Code, w.Body)
	}
	var page entryPage
	callAs(t, a, admin, "GET", "/api/admin/forms/"+made.ID+"/entries", "", &page)
	if page.Entries[0].Data["helper"] != ids["Bo"] || page.Labels[ids["Bo"]] != "Bo" {
		t.Errorf("entry %+v labels %v", page.Entries[0].Data, page.Labels)
	}
}

func TestThePreviewLooksUpForUnsavedForms(t *testing.T) {
	a := testApp(t, config.Config{})
	seedObjects(t, a)
	seedAda(t, a, "x")
	admin := &auth.Context{UserID: adaID, Name: "Ada", IsAdmin: true}
	callAs(t, a, admin, "POST", "/api/records/person", `{"data":{"name":"Ann","salary":10}}`, nil)
	callAs(t, a, admin, "POST", "/api/records/person", `{"data":{"name":"Bo","salary":50}}`, nil)
	definition := helperForm[strings.Index(helperForm, `"definition":`)+len(`"definition":`) : len(helperForm)-1]
	body := `{"definition":` + definition + `,"question":"helper","values":{"minimum":20}}`
	var reply lookupReply
	if w := callAs(t, a, admin, "POST", "/api/admin/forms/lookup", body, &reply); w.Code != 200 || len(reply.Choices) != 1 || reply.Choices[0].Label != "Bo · 50" {
		t.Errorf("%d %s", w.Code, w.Body)
	}
	if w := callAs(t, a, &auth.Context{UserID: adaID}, "POST", "/api/admin/forms/lookup", body, nil); w.Code != http.StatusForbidden {
		t.Errorf("a non-admin previewed: %d", w.Code)
	}
}
