package records

import (
	"context"
	"strings"
	"testing"
)

func TestRelatedColumnsAreLabelledAndFilledWithinAccess(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	s := f.as(meID, nil)
	columns := []string{"name", "account.name", "account.tier", "account.pin", "account.parent.name", "missing", "nope.name"}
	fields := ColumnFields(columns, f.schemas["contact"], f.schemas, s.Caller)
	var got []string
	for _, field := range fields {
		got = append(got, field.APIName+"="+field.Label)
	}
	want := "name=Name account.name=Account › Name account.pin=Account › PIN account.parent.name=Account › Parent › Name"
	if joined := strings.Join(got, " "); joined != want {
		t.Errorf("columns = %s", joined)
	}

	page, err := s.List(ctx, f.schemas["contact"], ListQuery{SortField: "name"})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.FillColumns(ctx, page.Records, columns, f.schemas["contact"]); err != nil {
		t.Fatal(err)
	}
	ann, bob := page.Records[0].Data, page.Records[1].Data
	if ann["account.name"] != "Acme" || ann["account.pin"] != "1234" || ann["account.tier"] != nil {
		t.Errorf("ann = %v", ann)
	}
	if bob["account.name"] != nil {
		t.Errorf("bob's account is private to someone else: %v", bob)
	}
}

func TestValidateColumn(t *testing.T) {
	f := newFixture(t)
	for path, want := range map[string]string{
		"account.name":   "",
		"account.parent": "'account.parent' ends on a lookup; pick a field on the record it points at instead",
		"name.x":         "x",
	} {
		_, err := ValidateColumn(path, f.schemas["contact"], f.schemas)
		switch {
		case want == "" && err != nil:
			t.Errorf("%s: %v", path, err)
		case want != "" && err == nil:
			t.Errorf("%s was accepted", path)
		case want != "" && want != "x" && err.Error() != want:
			t.Errorf("%s: %v", path, err)
		}
	}
}
