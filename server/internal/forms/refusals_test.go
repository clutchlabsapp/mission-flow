package forms

import (
	"context"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/dbtest"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/migrate"
)

func TestMoreFormsThatCannotWorkAreRefused(t *testing.T) {
	for want, change := range map[string]func(f *Form){
		"needs a name": func(f *Form) { f.Name = " " },
		"at most 200 questions": func(f *Form) {
			for len(f.Definition.Sections[0].Fields) <= MaxQuestions {
				f.Definition.Sections[0].Fields = append(f.Definition.Sections[0].Fields, f.Definition.Sections[0].Fields[0])
			}
		},
		"at most 20 statuses": func(f *Form) { f.Definition.Statuses = make([]string, MaxStatuses+1) },
		"email's message": func(f *Form) {
			f.Definition.ConfirmationEmail = &ConfirmationEmail{AccountID: "a", ToQuestion: "email", Subject: "Hi", Body: " "}
		},
		"'Age' in 'Children' must take": func(f *Form) { f.Definition.Sections[0].Fields[3].Fields[1].Width = 5 },
	} {
		form := sample(t)
		change(&form)
		if got := reason(Validate(form)); !strings.Contains(got, want) {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}

func TestRowsAreChecked(t *testing.T) {
	form := sample(t)
	most := 1
	form.Definition.Sections[0].Fields[3].MaxRows = &most
	form.Definition.Sections[0].Fields[3].Fields[1].Type = meta.TypeNumber
	base := func(kids any) map[string]any {
		return map[string]any{"name": "Ann", "email": "a@x.org", "hasKids": true, "agree": true, "kids": kids}
	}
	row := func(age any) map[string]any { return map[string]any{"name": "Kid", "age": age} }
	for want, kids := range map[string]any{
		"must be a list of rows":  "Kid",
		"must be a set of values": []any{"Kid", row(4.0)},
		"row 1: Age":              []any{row("four")},
		"at most 1 rows":          []any{row(4.0), row(5.0)},
	} {
		_, err := Answers(form.Definition, base(kids), nil, nil)
		if got := reason(err); !strings.Contains(got, want) {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}

func TestLookupsAreChecked(t *testing.T) {
	definition := func(lookup string) Form {
		return pricedForm(t, `{"title":"O","sections":[{"fields":[{"apiName":"who","label":"Who","type":"reference","referenceTo":"person","lookup":`+lookup+`}]}]}`)
	}
	schemas := map[string]meta.ObjectSchema{"person": {APIName: "person", Label: "Person", NameField: "name", Fields: []meta.FieldDef{
		{APIName: "name", Label: "Name", Type: meta.TypeText},
		{APIName: "ssn", Label: "SSN", Type: meta.TypeText, Encrypted: true},
		{APIName: "visits", Label: "Visits", Type: meta.TypeRepeat},
		{APIName: "shout", Label: "Shout", Type: meta.TypeFormula, Formula: ptr("UPPER(name)")}}}}
	for want, lookup := range map[string]string{
		"which is sealed, so it is never shown": `{"show":["ssn"]}`,
		"which is repeating rows":               `{"expose":["visits"]}`,
		"which is calculated":                   `{"filters":[{"field":"shout","op":"eq","value":"A"}]}`,
	} {
		if got := reason(CheckLookups(definition(lookup).Definition, schemas)); !strings.Contains(got, want) {
			t.Errorf("got %q, want %q", got, want)
		}
	}
	next := definition(`{}`)
	next.Definition.Sections[0].Fields[0].ReferenceTo = ptr("company")
	if got := reason(CheckChange(definition(`{}`).Definition, next.Definition, 1)); !strings.Contains(got, "cannot look up another object") {
		t.Errorf("got %q", got)
	}
}

func TestAReportGroupsByAFewSingleValues(t *testing.T) {
	definition, entries := orders(t)
	definition.Sections[0].Fields = append(definition.Sections[0].Fields,
		Question{FieldDef: meta.FieldDef{APIName: "tags", Label: "Tags", Type: meta.TypeMultipicklist}})
	for want, by := range map[string][]string{
		"holds several values": {"tags"},
		"by at most":           make([]string, meta.MaximumGroupings+1),
	} {
		view := perRow("customer")
		view.Form.Rows, view.SummarizeBy = "", by
		if _, _, err := Report(definition, entries, view, "", nil, 1); !strings.Contains(reason(err), want) {
			t.Errorf("got %v, want %q", err, want)
		}
	}
}

func TestAFormWithTooManyEntriesIsNotReportedInPart(t *testing.T) {
	ctx := context.Background()
	d := dbtest.Empty(t)
	if d.Flavor != db.SQLite {
		t.Skip("needs SQLite")
	}
	if _, err := migrate.Run(ctx, d, migrate.All()); err != nil {
		t.Fatal(err)
	}
	form := sample(t)
	if err := Save(ctx, d, &form); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Write.Exec(`WITH RECURSIVE n(i) AS (SELECT 0 UNION ALL SELECT i + 1 FROM n WHERE i < $1)
		INSERT INTO form_entries (id, form_id, data, status, submitted_at) SELECT printf('%036d', i), $2, '{}', 'New', 1.0 FROM n`,
		MaxReportEntries, d.ID(form.ID)); err != nil {
		t.Fatal(err)
	}
	if _, err := AllEntries(ctx, d, form.ID); !strings.Contains(reason(err), "50001 entries") {
		t.Errorf("got %v", err)
	}
}
