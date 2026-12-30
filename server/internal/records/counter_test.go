package records

import (
	"context"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/testdb"
)

func TestAutoNumbersCountUpPerField(t *testing.T) {
	d := testdb.Migrated(t)
	ctx := context.Background()
	schema := meta.ObjectSchema{APIName: "invoice", Fields: []meta.FieldDef{
		{APIName: "number", Type: meta.TypeAutoNumber, DefaultValue: "INV-{0}"},
		{APIName: "plain", Type: meta.TypeAutoNumber},
	}}
	for _, want := range []string{"INV-1", "INV-2"} {
		values := meta.Data{}
		if err := ApplyAutoNumbers(ctx, d.Write, schema, values); err != nil {
			t.Fatal(err)
		}
		if values["number"] != want {
			t.Errorf("number = %v, want %s", values["number"], want)
		}
	}
	if n, err := NextNumber(ctx, d.Write, "invoice", "plain"); err != nil || n != 3 {
		t.Errorf("plain = %d, %v", n, err)
	}
	if n, err := NextNumber(ctx, d.Write, "other", "number"); err != nil || n != 1 {
		t.Errorf("other object = %d, %v", n, err)
	}
}

// An edit keeps the number the record was given, and typing one in changes
// nothing.
func TestAnEditKeepsTheAutoNumber(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	raw := `{"apiName":"invoice","label":"Invoice","labelPlural":"Invoices","nameField":"title","sharingModel":"publicReadWrite","fields":[
		{"apiName":"title","label":"Title","type":"text"},
		{"apiName":"number","label":"Number","type":"autoNumber","defaultValue":"INV-{0}"}]}`
	schema := f.define(t, raw)
	s := f.as(meID, map[string]meta.ObjectPermission{"invoice": {Create: true, Read: true, Edit: true}})
	created, err := s.Create(ctx, schema, meta.Data{"title": "First", "number": "MINE"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if created.Data["number"] != "INV-1" {
		t.Fatalf("created number = %v", created.Data["number"])
	}
	updated, err := s.Update(ctx, schema, created.ID, meta.Data{"title": "Second", "number": "MINE"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Data["number"] != "INV-1" || updated.Data["title"] != "Second" {
		t.Errorf("updated = %v", updated.Data)
	}
}
