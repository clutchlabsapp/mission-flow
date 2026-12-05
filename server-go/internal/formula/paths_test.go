package formula

import (
	"reflect"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server-go/internal/meta"
)

func ptr[T any](v T) *T { return &v }

var group = meta.ObjectSchema{APIName: "group", Label: "Group", Fields: []meta.FieldDef{
	{APIName: "name", Label: "Name", Type: meta.TypeText},
	{APIName: "city", Label: "City", Type: meta.TypeText},
	{APIName: "shoutName", Label: "Shout Name", Type: meta.TypeFormula, Formula: ptr("UPPER(name)")},
}}

var person = meta.ObjectSchema{APIName: "person", Label: "Person", Fields: []meta.FieldDef{
	{APIName: "firstName", Label: "First Name", Type: meta.TypeText},
	{APIName: "lastName", Label: "Last Name", Type: meta.TypeText},
	{APIName: "fullName", Label: "Full Name", Type: meta.TypeFormula, Formula: ptr(`TRIM(firstName & " " & lastName)`)},
	{APIName: "primaryGroup", Label: "Primary Group", Type: meta.TypeReference, ReferenceTo: ptr("group")},
	{APIName: "groupCity", Label: "Group City", Type: meta.TypeFormula, Formula: ptr(`primaryGroup.city & "!"`)},
}}

var graph = map[string]meta.ObjectSchema{"group": group, "person": person}

func TestRelationshipPathsSkipVariables(t *testing.T) {
	expr, _ := Parse(`IF(ISBLANK(primaryGroup.name), city, primaryGroup.name & " — " & $User.name)`)
	if got := RelationshipPaths(expr); !reflect.DeepEqual(got, []string{"primaryGroup.name"}) {
		t.Error(got)
	}
	if got := SchemaRelationshipPaths(person); !reflect.DeepEqual(got, []string{"primaryGroup.city"}) {
		t.Error(got)
	}
}

func TestPathsResolveOrSayWhyNot(t *testing.T) {
	if field, err := Resolve("primaryGroup.name", person, graph); err != nil || field.APIName != "name" {
		t.Error(field, err)
	}
	deep := strings.Repeat("primaryGroup.", MaxHops+1) + "name"
	for path, reason := range map[string]string{
		"primaryGroup.nope":      "'nope' is not a field on Group",
		"nope.name":              "'nope' is not a field on Person",
		"firstName.name":         "'firstName' on Person is not a lookup",
		"primaryGroup.shoutName": "'primaryGroup.shoutName' reads Group's formula field 'Shout Name'",
		deep:                     "follows 4 lookups; at most 3 are allowed",
	} {
		if _, err := Resolve(path, person, graph); err == nil || !strings.Contains(err.Error(), reason) {
			t.Errorf("%s: %v", path, err)
		}
	}
}

func TestCheckingWholeFormulas(t *testing.T) {
	variables := map[string]any{"$User.name": "sample"}
	check := func(source string, allowRelationships bool, excluding string) error {
		_, err := Check(source, person, graph, allowRelationships, excluding, variables)
		return err
	}
	if err := check(`primaryGroup.name & " (" & primaryGroup.city & ")"`, true, ""); err != nil {
		t.Error("formulas may read through a lookup:", err)
	}
	if err := check("UPPER(fullName)", true, "other"); err == nil || !strings.Contains(err.Error(), "is a formula field") {
		t.Error("formulas may not read formulas:", err)
	}
	if err := check("UPPER(fullName)", true, "fullName"); err == nil {
		t.Error("a formula may not read itself")
	}
	if err := check("ISBLANK(primaryGroup.name)", false, ""); err == nil || !strings.Contains(err.Error(), "reads a related record") {
		t.Error("validation rules may not read through a lookup:", err)
	}
	if err := check("ISBLANK(firstName) AND $User.name == 'x'", false, ""); err != nil {
		t.Error(err)
	}
}

func TestFormulaFieldsAreWorkedOut(t *testing.T) {
	values := map[string]any{"firstName": " Ada", "lastName": "Lovelace "}
	got := Computed(person, values, User{Name: "Ada"}, map[string]any{"primaryGroup.city": "Paris"})
	if got["fullName"] != "Ada Lovelace" || got["groupCity"] != "Paris!" {
		t.Error(got)
	}
	hidden := Computed(person, values, User{}, nil)
	if hidden["groupCity"] != "!" {
		t.Error("a related value the user cannot see reads as blank:", hidden["groupCity"])
	}
	if _, changed := values["fullName"]; changed {
		t.Error("the input was changed")
	}
}
