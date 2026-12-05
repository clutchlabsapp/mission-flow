package records

import (
	"context"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server-go/internal/meta"
)

func TestAutoNumbersCountUpPerField(t *testing.T) {
	d := testDB(t)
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
