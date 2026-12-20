package app

import (
	"net/http"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/config"
	"github.com/clutchlabsapp/mission-flow/server/internal/forms"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
)

// A form asks for a minimum, then offers only people paid at least that.
const helperForm = `{"name":"Helpers","slug":"helpers","definition":{"title":"Pick a helper","sections":[{"fields":[
	{"apiName":"minimum","label":"Minimum","type":"number"},
	{"apiName":"helper","label":"Helper","type":"reference","referenceTo":"person","required":true,
	 "lookup":{"filters":[{"field":"salary","op":"gte","answer":"$Form.minimum"}],"show":["name","salary"]}}]}]}}`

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
		{`"answer":"$Form.minimum"`, `"answer":"$User.id"`, "reads '$User.id'"},
		{`"answer":"$Form.minimum"`, `"answer":"$Form.helper"`, "cannot read its own answer"},
		{`"answer":"$Form.minimum"`, `"answer":"$Form.nope"`, "which the form does not ask"},
		{`"field":"salary"`, `"field":"group.name"`, "compares 'group.name', which is not a field on Person"},
		{`"op":"gte"`, `"op":"contains"`, `'Salary' cannot be compared with \"contains\"`},
		{`"answer":"$Form.minimum"`, `"value":"lots"`, "Salary must be a number"},
		{`"answer":"$Form.minimum"`, `"value":""`, "needs a value or an answer"},
		{`"filters":[`, `"logic":"1 AND 2","filters":[`, "mentions rule 2, but there are only 1"},
		{`"filters":[`, `"logic":"(1","filters":[`, "does not read"},
		{`}],"show"`, `},{"field":"name","op":"notNull"}],"logic":"1","show"`, "leaves out rule 2"},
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
	callAs(t, a, admin, "GET", "/api/entry-forms/"+made.ID+"/entries", "", &page)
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

// Each shift row offers only people paid at least that row's floor.
const shiftForm = `{"name":"Shifts","slug":"shifts","definition":{"title":"Shifts","sections":[{"fields":[
	{"apiName":"shifts","label":"Shifts","type":"repeat","fields":[
		{"apiName":"floor","label":"Floor","type":"number"},
		{"apiName":"helper","label":"Helper","type":"reference","referenceTo":"person",
		 "lookup":{"filters":[{"field":"salary","op":"gte","answer":"$Row.floor"}]}}]}]}]}}`

func TestLookupsInRowsReadTheirRow(t *testing.T) {
	a := testApp(t, config.Config{})
	seedObjects(t, a)
	seedAda(t, a, "x")
	admin := &auth.Context{UserID: adaID, Name: "Ada", IsAdmin: true}
	ids := map[string]string{}
	for name, salary := range map[string]string{"Ann": "10", "Bo": "50"} {
		var made records.Record
		callAs(t, a, admin, "POST", "/api/records/person", `{"data":{"name":"`+name+`","salary":`+salary+`}}`, &made)
		ids[name] = made.ID
	}

	for _, c := range []struct{ old, new, want string }{
		{`$Row.floor`, `$Row.nope`, "reads '$Row.nope', which 'Shifts' rows do not ask"},
		{`$Row.floor`, `$Row.helper`, "cannot read its own answer"},
		{`"referenceTo":"person",`, ``, "'Helper' in 'Shifts' needs an object to look up"},
	} {
		body := strings.Replace(shiftForm, c.old, c.new, 1)
		if w := callAs(t, a, admin, "POST", "/api/admin/forms", body, nil); w.Code != 400 || !strings.Contains(w.Body.String(), c.want) {
			t.Errorf("%s: %d %s", c.new, w.Code, w.Body)
		}
	}
	// Only a lookup in rows has a row.
	top := strings.Replace(helperForm, `"$Form.minimum"`, `"$Row.minimum"`, 1)
	if w := callAs(t, a, admin, "POST", "/api/admin/forms", top, nil); w.Code != 400 || !strings.Contains(w.Body.String(), "only a lookup in repeating rows has a row") {
		t.Errorf("row outside rows: %d %s", w.Code, w.Body)
	}
	var made formSummary
	if w := callAs(t, a, admin, "POST", "/api/admin/forms", shiftForm, &made); w.Code != 200 {
		t.Fatalf("create: %d %s", w.Code, w.Body)
	}

	rows := `{"shifts":[{"floor":5},{"floor":40}]}`
	for row, want := range map[string]string{"0": "Ann, Bo", "1": "Bo"} {
		var reply lookupReply
		if w := callAs(t, a, nil, "POST", "/api/forms/shifts/lookup/shifts.helper", `{"values":`+rows+`,"row":`+row+`}`, &reply); w.Code != 200 {
			t.Fatalf("lookup: %d %s", w.Code, w.Body)
		}
		var labels []string
		for _, c := range reply.Choices {
			labels = append(labels, c.Label)
		}
		if strings.Join(labels, ", ") != want {
			t.Errorf("row %s: %+v", row, reply)
		}
	}

	w := callAs(t, a, nil, "POST", "/api/forms/shifts/submit", `{"values":{"shifts":[{"floor":5,"helper":"`+ids["Ann"]+`"},{"floor":40,"helper":"`+ids["Ann"]+`"}]}}`, nil)
	if w.Code != 422 || !strings.Contains(w.Body.String(), "That choice for Helper in Shifts row 2 is not available") || strings.Contains(w.Body.String(), "row 1") {
		t.Errorf("filtered out: %d %s", w.Code, w.Body)
	}
	if w := callAs(t, a, nil, "POST", "/api/forms/shifts/submit", `{"values":{"shifts":[{"floor":5,"helper":"`+ids["Ann"]+`"},{"floor":40,"helper":"`+ids["Bo"]+`"}]}}`, nil); w.Code != 200 {
		t.Fatalf("submit: %d %s", w.Code, w.Body)
	}
	var page entryPage
	callAs(t, a, admin, "GET", "/api/entry-forms/"+made.ID+"/entries", "", &page)
	if page.Labels[ids["Ann"]] != "Ann" || page.Labels[ids["Bo"]] != "Bo" {
		t.Errorf("labels %v", page.Labels)
	}
}

func TestLookupFiltersCombineByTheirLogic(t *testing.T) {
	a := testApp(t, config.Config{})
	seedObjects(t, a)
	seedAda(t, a, "x")
	admin := &auth.Context{UserID: adaID, Name: "Ada", IsAdmin: true}
	for name, salary := range map[string]string{"Ann": "10", "Bo": "50", "Cy": "100"} {
		callAs(t, a, admin, "POST", "/api/records/person", `{"data":{"name":"`+name+`","salary":`+salary+`}}`, nil)
	}
	for logic, want := range map[string]string{"": "", "1 OR 2": "Ann, Cy", "NOT 1 AND NOT 2": "Bo"} {
		form := `{"definition":{"title":"T","sections":[{"fields":[{"apiName":"p","label":"P","type":"reference","referenceTo":"person",
			"lookup":{"logic":"` + logic + `","filters":[{"field":"salary","op":"gte","value":100},{"field":"name","op":"startsWith","value":"an"}]}}]}]},
			"question":"p","values":{}}`
		var reply lookupReply
		if w := callAs(t, a, admin, "POST", "/api/admin/forms/lookup", form, &reply); w.Code != 200 {
			t.Fatalf("%q: %d %s", logic, w.Code, w.Body)
		}
		var labels []string
		for _, c := range reply.Choices {
			labels = append(labels, c.Label)
		}
		if strings.Join(labels, ", ") != want {
			t.Errorf("%q: got %v, want %s", logic, labels, want)
		}
	}
}

func TestAPrefilledFormNamesItsChoicesAndKeepsItsHiddenAnswers(t *testing.T) {
	a := testApp(t, config.Config{})
	seedObjects(t, a)
	seedAda(t, a, "x")
	admin := &auth.Context{UserID: adaID, Name: "Ada", IsAdmin: true}
	ids := map[string]string{}
	for name, salary := range map[string]string{"Ann": "10", "Bo": "50"} {
		var made records.Record
		callAs(t, a, admin, "POST", "/api/records/person", `{"data":{"name":"`+name+`","salary":`+salary+`}}`, &made)
		ids[name] = made.ID
	}
	// The minimum is hidden, so only a link can set it.
	hidden := strings.Replace(helperForm, `"type":"number"}`, `"type":"number","hidden":true}`, 1)
	var made formSummary
	if w := callAs(t, a, admin, "POST", "/api/admin/forms", hidden, &made); w.Code != 200 {
		t.Fatalf("create: %d %s", w.Code, w.Body)
	}

	// A prefilled choice is named when the lookup offers it, given the
	// prefilled minimum, and not otherwise.
	var reply lookupReply
	callAs(t, a, nil, "POST", "/api/forms/helpers/lookup/helper", `{"prefill":{"minimum":50},"id":"`+ids["Bo"]+`"}`, &reply)
	if len(reply.Choices) != 1 || reply.Choices[0].Label != "Bo · 50" {
		t.Errorf("named: %+v", reply)
	}
	callAs(t, a, nil, "POST", "/api/forms/helpers/lookup/helper", `{"prefill":{"minimum":50},"id":"`+ids["Ann"]+`"}`, &reply)
	if len(reply.Choices) != 0 {
		t.Errorf("a choice the filter leaves out: %+v", reply)
	}

	// The hidden minimum comes from the link; one sent with the answers is
	// not taken, so Ann stays out of reach.
	body := `{"values":{"minimum":0,"helper":"` + ids["Ann"] + `"},"prefill":{"minimum":50}}`
	if w := callAs(t, a, nil, "POST", "/api/forms/helpers/submit", body, nil); w.Code != 422 {
		t.Errorf("a sent hidden answer was taken: %d %s", w.Code, w.Body)
	}
	body = `{"values":{},"prefill":{"minimum":50,"helper":"` + ids["Bo"] + `"}}`
	if w := callAs(t, a, nil, "POST", "/api/forms/helpers/submit", body, nil); w.Code != 200 {
		t.Fatalf("submit: %d %s", w.Code, w.Body)
	}
	entries, _, _ := forms.Entries(t.Context(), a.DB, made.ID, forms.EntryQuery{PageSize: 5})
	if len(entries) != 1 || entries[0].Data["minimum"] != 50.0 || entries[0].Data["helper"] != ids["Bo"] {
		t.Errorf("saved %+v", entries)
	}
}

func TestFormulasReadWhatALookupLetsThem(t *testing.T) {
	a := testApp(t, config.Config{})
	seedObjects(t, a)
	seedAda(t, a, "x")
	admin := &auth.Context{UserID: adaID, Name: "Ada", IsAdmin: true}
	ids := map[string]string{}
	for name, salary := range map[string]string{"Ann": "10", "Bo": "50"} {
		var made records.Record
		callAs(t, a, admin, "POST", "/api/records/person", `{"data":{"name":"`+name+`","salary":`+salary+`}}`, &made)
		ids[name] = made.ID
	}
	form := `{"name":"Pay","slug":"pay","definition":{"title":"Pay","sections":[{"fields":[
		{"apiName":"boss","label":"Boss","type":"reference","referenceTo":"person","lookup":{"expose":["salary"]}},
		{"apiName":"crew","label":"Crew","type":"repeat","fields":[
			{"apiName":"who","label":"Who","type":"reference","referenceTo":"person","lookup":{"expose":["salary"]}},
			{"apiName":"gap","label":"Gap","type":"formula","formulaReturnType":"number","formula":"boss.salary - who.salary"}]},
		{"apiName":"gaps","label":"Gaps","type":"formula","formulaReturnType":"number","formula":"SUM(crew.gap)"}]}]}}`
	var made formSummary
	if w := callAs(t, a, admin, "POST", "/api/admin/forms", form, &made); w.Code != 200 {
		t.Fatalf("create: %d %s", w.Code, w.Body)
	}

	// Each choice carries what formulas may read of it, and nothing else.
	var reply struct {
		Choices []struct {
			ID     string         `json:"id"`
			Fields map[string]any `json:"fields"`
		} `json:"choices"`
	}
	callAs(t, a, nil, "POST", "/api/forms/pay/lookup/crew.who", `{"id":"`+ids["Ann"]+`"}`, &reply)
	if len(reply.Choices) != 1 || len(reply.Choices[0].Fields) != 1 || reply.Choices[0].Fields["salary"] != 10.0 {
		t.Errorf("choice: %+v", reply)
	}

	// The server reads the records itself, whatever the page worked out.
	body := `{"values":{"boss":"` + ids["Bo"] + `","crew":[{"who":"` + ids["Ann"] + `","gap":999}],"gaps":999}}`
	if w := callAs(t, a, nil, "POST", "/api/forms/pay/submit", body, nil); w.Code != 200 {
		t.Fatalf("submit: %d %s", w.Code, w.Body)
	}
	entries, _, _ := forms.Entries(t.Context(), a.DB, made.ID, forms.EntryQuery{PageSize: 5})
	if len(entries) != 1 || entries[0].Data["gaps"] != 40.0 {
		t.Errorf("saved %+v", entries)
	}
}

// A private object's records belong to the people who may see them. A
// visitor who is not signed in is offered none; someone signed in, those
// they own or an access rule shares with them, read as the form reads.
func TestLookupsOfferPrivateRecordsToWhoMaySeeThem(t *testing.T) {
	a := testApp(t, config.Config{})
	seedObjects(t, a)
	seedAda(t, a, "x")
	admin := &auth.Context{UserID: adaID, Name: "Ada", IsAdmin: true}
	var bo records.Record
	callAs(t, a, admin, "POST", "/api/records/person", `{"data":{"name":"Bo","salary":50}}`, &bo)
	if w := callAs(t, a, admin, "POST", "/api/admin/forms", helperForm, nil); w.Code != 200 {
		t.Fatalf("create: %d %s", w.Code, w.Body)
	}

	const helpers = "5D7E9A10-2B3C-4D5E-8F90-A1B2C3D4E5F6"
	private := `{"apiName":"person","label":"Person","labelPlural":"People","nameField":"name","sharingModel":"private","fields":[
		{"apiName":"name","label":"Name","type":"text"},
		{"apiName":"salary","label":"Salary","type":"currency"}],
		"accessRules":[{"apiName":"helpers","label":"Helpers","groups":["` + helpers + `"],"access":"read"}]}`
	if _, err := a.DB.Write.Exec(`UPDATE object_definitions SET schema = $1 WHERE api_name = 'person'`, private); err != nil {
		t.Fatal(err)
	}
	// Staff may read people but not see salaries; the form still filters on
	// them, since it reads as the system.
	staff := *standardUser
	staff.UserID = "0B1C2D3E-4F50-4617-8293-A4B5C6D7E8F9"
	member := staff
	member.Groups = []string{helpers}

	for _, c := range []struct {
		who    *auth.Context
		name   string
		offers bool
	}{{nil, "a visitor", false}, {&staff, "staff outside the group", false}, {&member, "a group member", true}} {
		var reply lookupReply
		callAs(t, a, c.who, "POST", "/api/forms/helpers/lookup/helper", `{"values":{"minimum":0},"search":"bo"}`, &reply)
		if got := len(reply.Choices) == 1; got != c.offers {
			t.Errorf("%s offered %+v", c.name, reply)
		}
		reply = lookupReply{}
		callAs(t, a, c.who, "POST", "/api/forms/helpers/lookup/helper", `{"id":"`+bo.ID+`"}`, &reply)
		if got := len(reply.Choices) == 1; got != c.offers {
			t.Errorf("%s named %+v", c.name, reply)
		}
		w := callAs(t, a, c.who, "POST", "/api/forms/helpers/submit", `{"values":{"minimum":0,"helper":"`+bo.ID+`"}}`, nil)
		if c.offers && w.Code != 200 {
			t.Errorf("%s could not submit: %d %s", c.name, w.Code, w.Body)
		}
		if !c.offers && (w.Code != 422 || !strings.Contains(w.Body.String(), "That choice for Helper is not available")) {
			t.Errorf("%s submitted a record they may not see: %d %s", c.name, w.Code, w.Body)
		}
	}

	again := strings.Replace(helperForm, `"slug":"helpers"`, `"slug":"helpers-two"`, 1)
	if w := callAs(t, a, admin, "POST", "/api/admin/forms", again, nil); w.Code != 200 {
		t.Errorf("saving a lookup of a private object: %d %s", w.Code, w.Body)
	}
}
