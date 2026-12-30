package records

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
)

func children() meta.FieldDef {
	var field meta.FieldDef
	json.Unmarshal([]byte(`{"apiName":"children","label":"Children","type":"repeat","maxRows":3,"fields":[
		{"apiName":"name","label":"Name","type":"text","required":true},
		{"apiName":"age","label":"Age","type":"number","minValue":0},
		{"apiName":"allergic","label":"Allergic","type":"checkbox"},
		{"apiName":"likes","label":"Likes","type":"multipicklist","picklistValues":[
			{"value":"art","label":"Art","active":true},{"value":"sport","label":"Sport","active":true}]}]}`), &field)
	return field
}

func rows(text string) any {
	var v any
	json.Unmarshal([]byte(text), &v)
	return v
}

func TestRepeatRowsAreCheckedLikeFields(t *testing.T) {
	field := children()
	got, problem := Coerce(rows(`[{"name":" Ann ","age":"7","allergic":"yes","likes":"art;sport","extra":1},
		{"name":"","age":null,"allergic":false},{},{"name":"Bo"}]`), field)
	encoded, _ := json.Marshal(got)
	if problem != nil || string(encoded) != `[{"age":7,"allergic":true,"likes":["art","sport"],"name":" Ann "},{"name":"Bo"}]` {
		t.Errorf("got %s %v", encoded, problem)
	}
	for in, want := range map[string]string{
		`{"name":"Ann"}`: "must be a list of rows",
		`["Ann"]`:        "Children row 1 must be a set of values",
		`[{"name":"Ann"},{"name":"Bo","age":-1}]`: "Children row 2: Age must be at least 0",
		`[{"age":3}]`:                    "Children row 1: Name is required",
		`[{"name":"x","likes":"chess"}]`: "chess is not a valid value for Likes",
		`[{"name":"a"},{"name":"b"},{"name":"c"},{"name":"d"}]`: "at most 3 rows",
	} {
		if _, problem := Coerce(rows(in), field); problem == nil || !strings.Contains(problem.Message, want) || *problem.Field != "children" {
			t.Errorf("%s: %v", in, problem)
		}
	}
	if got, problem := Coerce(rows(`[{"allergic":false},{"name":"  "}]`), field); got != nil || problem != nil {
		t.Errorf("blank rows: %v %v", got, problem)
	}
}

func TestRepeatSectionsAreSavedButNeverCompared(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	var family meta.ObjectSchema
	json.Unmarshal([]byte(`{"apiName":"family","label":"Family","labelPlural":"Families","nameField":"name","sharingModel":"publicReadWrite",
		"fields":[{"apiName":"name","label":"Name","type":"text"}]}`), &family)
	family.Fields = append(family.Fields, children())
	raw, _ := json.Marshal(family)
	exec(t, f.d, `INSERT INTO object_definitions (id, api_name, schema, is_active) VALUES ($1, $2, $3, $4)`,
		db.NewID(), "family", string(raw), true)
	s := f.as(meID, map[string]meta.ObjectPermission{"family": {Create: true, Read: true, Edit: true}})

	created, err := s.Create(ctx, family, meta.Data{"name": "Smith", "children": rows(`[{"name":"Ann","age":7}]`)}, nil)
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.Get(ctx, family, created.ID)
	if err != nil || len(got.Data["children"].([]any)) != 1 || got.Data["children"].([]any)[0].(map[string]any)["age"] != 7.0 {
		t.Fatalf("got %+v %v", got.Data, err)
	}
	if _, err := s.Create(ctx, family, meta.Data{"name": "Jones", "children": rows(`[{"age":1}]`)}, nil); err == nil || !strings.Contains(err.Error(), "Name is required") {
		t.Errorf("a row without a name: %v", err)
	}
	if _, err := s.List(ctx, family, ListQuery{Filters: []meta.ViewFilter{{Field: "children", Op: meta.OpEq, Value: "x"}}}); api.StatusOf(err) != 400 ||
		!strings.Contains(err.Error(), "repeating section") {
		t.Errorf("filter: %v", err)
	}
	if page, err := s.List(ctx, family, ListQuery{SortField: "children"}); err != nil || page.Total != 1 {
		t.Errorf("sorting on it is ignored: %+v %v", page, err)
	}
}
