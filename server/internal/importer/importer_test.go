package importer

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/dbtest"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/migrate"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
)

const adminID = "0F8FAD5B-D9CB-469F-A165-70867728950E"

func setup(t *testing.T) (*records.Service, map[string]meta.ObjectSchema) {
	t.Helper()
	d := dbtest.Empty(t)
	ctx := context.Background()
	if _, err := migrate.Run(ctx, d, migrate.All()); err != nil {
		t.Fatal(err)
	}
	d.Write.Exec(`INSERT INTO users (id, email, password_hash, name, is_admin, is_active) VALUES ($1, 'a@b.c', 'x', 'Admin', $2, $3)`,
		d.ID(adminID), true, true)
	schemas := map[string]meta.ObjectSchema{}
	for _, raw := range []string{
		`{"apiName":"company","label":"Company","labelPlural":"Companies","nameField":"name","fields":[
			{"apiName":"name","label":"Name","type":"text"}]}`,
		`{"apiName":"person","label":"Person","labelPlural":"People","nameField":"name","fields":[
			{"apiName":"name","label":"Full Name","type":"text","required":true},
			{"apiName":"email","label":"Email","type":"email"},
			{"apiName":"age","label":"Age","type":"number"},
			{"apiName":"tags","label":"Tags","type":"multipicklist","picklistValues":[
				{"value":"a","label":"A","active":true},{"value":"b","label":"B","active":true}]},
			{"apiName":"company","label":"Company","type":"reference","referenceTo":"company"},
			{"apiName":"code","label":"Code","type":"autoNumber","defaultValue":"P-{0}"}]}`,
	} {
		var schema meta.ObjectSchema
		if err := json.Unmarshal([]byte(raw), &schema); err != nil {
			t.Fatal(err)
		}
		schemas[schema.APIName] = schema
		d.Write.Exec(`INSERT INTO object_definitions (id, api_name, schema, is_active) VALUES ($1, $2, $3, $4)`,
			db.NewID(), schema.APIName, raw, true)
	}
	return &records.Service{DB: d, Caller: &auth.Context{UserID: adminID, IsAdmin: true}}, schemas
}

func TestPreviewSuggestsFields(t *testing.T) {
	_, schemas := setup(t)
	rows := [][]string{{"full_name", "E-Mail", "", "Code"}, {"Ada", "a@x.org", "1", "x", "extra"}}
	p := MakePreview(rows, true, schemas["person"])
	if strings.Join(p.Columns, ",") != "full_name,E-Mail,C,Code,E" || p.TotalRows != 1 ||
		p.Suggested[0] != "name" || p.Suggested[1] != "email" || p.Suggested[3] != "" {
		t.Errorf("preview = %+v", p)
	}
	if ColumnLetter(27) != "AB" || ColumnLetter(0) != "A" {
		t.Error("column letters")
	}
	if flat := MakePreview(rows, false, schemas["person"]); flat.TotalRows != 2 || len(flat.Suggested) != 0 {
		t.Errorf("no header = %+v", flat)
	}
}

func TestRunCreatesUpdatesAndReports(t *testing.T) {
	s, schemas := setup(t)
	ctx := context.Background()
	acme, _ := s.Create(ctx, schemas["company"], meta.Data{"name": "Acme"}, nil)
	s.Create(ctx, schemas["company"], meta.Data{"name": "Twin"}, nil)
	s.Create(ctx, schemas["company"], meta.Data{"name": "Twin"}, nil)
	s.Create(ctx, schemas["person"], meta.Data{"name": "Old", "email": "ada@x.org"}, nil)

	rows, err := ReadFile([]byte("Name,Email,Age,Tags,Company\n" +
		"Ada,ada@x.org,36,a; b,Acme\n" +
		"Bob,bob@x.org,old,,\n" +
		",,,,\n" +
		"Cy,cy@x.org,,,Nobody\n" +
		"Di,di@x.org,,,Twin\n" +
		"Ed,ed@x.org,,," + strings.ToLower(acme.ID) + "\n" +
		"Ed again,ed@x.org,,,\n"))
	if err != nil {
		t.Fatal(err)
	}
	email := "email"
	mapping := Mapping{HasHeader: true, MatchField: &email,
		Columns: map[int]string{0: "name", 1: "email", 2: "age", 3: "tags", 4: "company"}}
	im := Importer{Service: s, Schema: schemas["person"]}

	check, err := im.Run(ctx, rows, mapping, true)
	if err != nil {
		t.Fatal(err)
	}
	var count int
	s.DB.Read.QueryRow(`SELECT COUNT(*) FROM records WHERE object_api_name = 'person'`).Scan(&count)
	if count != 1 {
		t.Errorf("a dry run left %d people", count)
	}
	real, err := im.Run(ctx, rows, mapping, false)
	if err != nil {
		t.Fatal(err)
	}
	check.DryRun = false
	if !jsonEqual(check, real) {
		t.Errorf("dry run %+v\nreal run %+v", check, real)
	}
	if real.Created != 1 || real.Updated != 2 || real.Skipped != 1 || real.Failed != 3 {
		t.Errorf("result = %+v", real)
	}
	lines := []int{}
	for _, p := range real.Problems {
		lines = append(lines, p.Line)
	}
	if len(lines) != 3 || lines[0] != 3 || lines[1] != 5 || lines[2] != 6 ||
		!strings.Contains(real.Problems[1].Message, `no Company named "Nobody"`) ||
		!strings.Contains(real.Problems[2].Message, "more than one") {
		t.Errorf("problems = %+v", real.Problems)
	}
	page, _ := s.List(ctx, schemas["person"], records.ListQuery{Search: "Ada"})
	ada := page.Records[0].Data
	if page.Total != 1 || ada["age"] != 36.0 || ada["company"] != acme.ID || len(ada["tags"].([]any)) != 2 {
		t.Errorf("ada = %+v", ada)
	}
	page, _ = s.List(ctx, schemas["person"], records.ListQuery{Search: "Ed again"})
	if page.Total != 1 || page.Records[0].Data["company"] != nil {
		t.Errorf("ed = %+v", page.Records)
	}
}

func TestRunRefusesBadMappings(t *testing.T) {
	s, schemas := setup(t)
	im := Importer{Service: s, Schema: schemas["person"]}
	rows := [][]string{{"a"}}
	encrypted := "code"
	for name, m := range map[string]Mapping{
		"none":           {Columns: map[int]string{}},
		"formula/auto":   {Columns: map[int]string{0: "code"}},
		"unknown":        {Columns: map[int]string{0: "nope"}},
		"twice":          {Columns: map[int]string{0: "name", 1: "name"}},
		"match unmapped": {Columns: map[int]string{0: "name"}, MatchField: &encrypted},
	} {
		if _, err := im.Run(context.Background(), rows, m, true); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	big := make([][]string, MaxRows+2)
	if _, err := im.Run(context.Background(), big, Mapping{HasHeader: true, Columns: map[int]string{0: "name"}}, true); err == nil {
		t.Error("too many rows accepted")
	}
}

func jsonEqual(a, b any) bool {
	x, _ := json.Marshal(a)
	y, _ := json.Marshal(b)
	return string(x) == string(y)
}

func TestRunUpdatesRecordsByTheirID(t *testing.T) {
	s, schemas := setup(t)
	ctx := context.Background()
	ada, _ := s.Create(ctx, schemas["person"], meta.Data{"name": "Ada", "age": 30.0}, nil)
	gone, _ := s.Create(ctx, schemas["person"], meta.Data{"name": "Gone"}, nil)
	acme, _ := s.Create(ctx, schemas["company"], meta.Data{"name": "Acme"}, nil)
	if err := s.Delete(ctx, schemas["person"], gone.ID); err != nil {
		t.Fatal(err)
	}

	// An export's ID column, in lower case as a spreadsheet may leave it, then
	// a blank ID for a new person, an ID in the recycle bin, another object's
	// ID, and one that is no ID at all.
	rows, err := ReadFile([]byte("ID,Name,Age\n" +
		strings.ToLower(ada.ID) + ",Ada Lovelace,36\n" +
		",Bea,20\n" +
		gone.ID + ",Back,1\n" +
		acme.ID + ",Acme person,2\n" +
		"not-an-id,Nobody,3\n"))
	if err != nil {
		t.Fatal(err)
	}
	preview := MakePreview(rows, true, schemas["person"])
	if preview.Suggested[0] != RecordID || preview.Suggested[1] != "name" {
		t.Fatalf("an ID heading was not suggested as the record ID: %+v", preview.Suggested)
	}
	im := Importer{Service: s, Schema: schemas["person"]}
	mapping := Mapping{HasHeader: true, Columns: preview.Suggested}

	check, err := im.Run(ctx, rows, mapping, true)
	if err != nil {
		t.Fatal(err)
	}
	real, err := im.Run(ctx, rows, mapping, false)
	if err != nil {
		t.Fatal(err)
	}
	check.DryRun = false
	if !jsonEqual(check, real) {
		t.Errorf("dry run %+v\nreal run %+v", check, real)
	}
	if real.Updated != 1 || real.Created != 1 || real.Failed != 3 {
		t.Fatalf("result = %+v", real)
	}
	for i, want := range []string{"No Person has the ID " + gone.ID, "No Person has the ID " + acme.ID, `"not-an-id" isn't a record ID`} {
		if !strings.Contains(real.Problems[i].Message, want) || real.Problems[i].Line != i+4 {
			t.Errorf("problem %d = %+v, want line %d saying %q", i, real.Problems[i], i+4, want)
		}
	}
	got, err := s.Get(ctx, schemas["person"], ada.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Data["name"] != "Ada Lovelace" || got.Data["age"] != 36.0 {
		t.Errorf("Ada after the import = %+v", got.Data)
	}
	page, _ := s.List(ctx, schemas["person"], records.ListQuery{})
	if page.Total != 2 {
		t.Errorf("the import left %d people, want Ada and Bea", page.Total)
	}
}

func TestRecordIDIsNotAMatchField(t *testing.T) {
	s, schemas := setup(t)
	im := Importer{Service: s, Schema: schemas["person"]}
	id := RecordID
	_, err := im.Run(context.Background(), [][]string{{"x", "y"}}, Mapping{Columns: map[int]string{0: RecordID, 1: "name"}, MatchField: &id}, true)
	if err == nil || !strings.Contains(err.Error(), "matches its records by itself") {
		t.Errorf("matching on the ID column = %v", err)
	}
}
