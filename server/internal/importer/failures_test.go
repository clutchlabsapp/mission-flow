package importer

import (
	"context"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/dbtest"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
)

// However an import is interrupted, every row is either saved and counted,
// or reported; a dry run saves nothing.
func TestAnInterruptedImportSaysWhichRowsFailed(t *testing.T) {
	s, schemas := setup(t)
	ctx := context.Background()
	acme, err := s.Create(ctx, schemas["company"], meta.Data{"name": "Acme"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Create(ctx, schemas["person"], meta.Data{"name": "Ada", "email": "ada@x.org"}, nil); err != nil {
		t.Fatal(err)
	}
	email := "email"
	mapping := Mapping{MatchField: &email, Columns: map[int]string{0: "name", 1: "email", 2: "company"}}
	rows := [][]string{{"Ada L", "ada@x.org", "Acme"}, {"Bo", "bo@x.org", "Acme"}, {"Cy", "cy@x.org", acme.ID}}
	for _, dry := range []bool{true, false} {
		name := "importing"
		if dry {
			name = "a dry run"
		}
		dbtest.Take(t, s.DB).Sweep(t, dbtest.SweepOptions{Name: name}, func(d *db.DB) dbtest.Outcome {
			on := &records.Service{DB: d, Caller: s.Caller}
			result, err := Importer{Service: on, Schema: schemas["person"]}.Run(ctx, rows, mapping, dry)
			out := dbtest.Outcome{Failed: err != nil || result.Failed > 0, Partly: !dry && result.Failed < len(rows)}
			if err == nil && result.Created+result.Updated+result.Failed != len(rows) {
				out.Problem = "a row was neither saved nor reported"
			}
			return out
		})
	}
}

func TestLookupsThatCannotBeFoundByNameAreRefused(t *testing.T) {
	s, schemas := setup(t)
	ctx := context.Background()
	person, company := schemas["person"], "company"
	try := func(what, want string) {
		t.Helper()
		on := &records.Service{DB: s.DB, Caller: s.Caller}
		result, err := Importer{Service: on, Schema: person}.Run(ctx, [][]string{{"Ada", "Acme"}},
			Mapping{Columns: map[int]string{0: "name", 1: company}}, true)
		if err != nil || len(result.Problems) != 1 || !strings.Contains(result.Problems[0].Message, want) {
			t.Errorf("%s: %+v %v", what, result, err)
		}
	}
	if _, err := s.DB.Write.Exec(`UPDATE object_definitions SET schema = $1 WHERE api_name = 'company'`,
		`{"apiName":"company","label":"Company","labelPlural":"Companies","nameField":"name","fields":[{"apiName":"name","label":"Name","type":"text","encrypted":true}]}`); err != nil {
		t.Fatal(err)
	}
	try("an encrypted name", "only be given by id")
	if _, err := s.DB.Write.Exec(`UPDATE object_definitions SET is_active = $1 WHERE api_name = 'company'`, false); err != nil {
		t.Fatal(err)
	}
	try("a deleted object", "not available")

	im := Importer{Service: s, Schema: person}
	if _, err := im.find(ctx, s.DB.Read, person, "nope", "x"); err == nil {
		t.Error("looked in a field that isn't there")
	}
}
