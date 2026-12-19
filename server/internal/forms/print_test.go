package forms

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
)

func TestAnEntryPrintsAsPeopleReadIt(t *testing.T) {
	var f Form
	if err := json.Unmarshal([]byte(`{"name":"Intake","definition":{"title":"Family intake","statuses":["New"],"sections":[
		{"label":"You","fields":[
			{"apiName":"name","label":"Name","type":"text"},
			{"apiName":"rich","label":"Rich?","type":"checkbox"},
			{"apiName":"salary","label":"Salary","type":"currency","hiddenWhen":"NOT(rich)"},
			{"apiName":"size","label":"Size","type":"picklist","picklistValues":[{"value":"s","label":"Small","active":true}]},
			{"apiName":"group","label":"Group","type":"reference","referenceTo":"group"}]},
		{"fields":[{"apiName":"kids","label":"Children","type":"repeat","fields":[
			{"apiName":"name","label":"Name","type":"text"},{"apiName":"born","label":"Born","type":"date"}]}]}]}}`), &f); err != nil {
		t.Fatal(err)
	}
	e := Entry{Status: "New", SubmittedAt: time.Date(2026, 5, 3, 14, 5, 0, 0, time.UTC), Data: meta.Data{
		"name": "Ann", "rich": true, "size": "s", "group": "g1",
		"kids": []any{map[string]any{"name": "Cy", "born": "2019-04-02"}},
	}}
	c := f.Content(e, map[string]string{"g1": "Riverside"})
	if c.Title != "Family intake" || c.Subtitle != "Submitted 3 May 2026, 14:05 UTC · New" {
		t.Errorf("heading: %q %q", c.Title, c.Subtitle)
	}
	got := map[string]string{}
	for _, s := range c.Sections {
		for _, field := range s.Fields {
			got[field.Key] = field.Value
		}
	}
	want := map[string]string{"name": "Ann", "rich": "Yes", "size": "Small", "group": "Riverside", "kids": ""}
	if len(got) != len(want) {
		t.Errorf("fields = %v; the blank salary, which can be hidden, should be left out", got)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s = %q, want %q", k, got[k], v)
		}
	}
	kids, _ := c.Value("kids")
	if kids.Table == nil || len(kids.Table.Rows) != 1 || kids.Table.Rows[0][1] != "2 April 2019" || kids.Table.Columns[1] != "Born" {
		t.Errorf("children: %+v", kids.Table)
	}
}
