package meta

import (
	"encoding/json"
	"testing"
)

func TestLayoutsTakeSwiftsDefaults(t *testing.T) {
	var layout LayoutDef
	err := json.Unmarshal([]byte(`{"sections":[{"label":"Main","fields":[{"fieldApiName":"name"}]}],
		"relatedLists":[{"label":"People","childObject":"person","viaField":"group","columns":["name"]}]}`), &layout)
	if err != nil {
		t.Fatal(err)
	}
	if layout.Sections[0].Columns != 2 || layout.RelatedLists[0].RowLimit != 10 || layout.ListViewColumns == nil {
		t.Errorf("defaults: %+v", layout)
	}
}

func TestGeneratedLayoutsShowEveryField(t *testing.T) {
	schema := ObjectSchema{Fields: []FieldDef{
		{APIName: "a", Type: TypeText}, {APIName: "b", Type: TypeAutoNumber}, {APIName: "c", Type: TypeFormula},
		{APIName: "d"}, {APIName: "e"}, {APIName: "f"},
	}}
	layout := GeneratedLayout(schema)
	refs := layout.Sections[0].Fields
	if len(refs) != 6 || refs[0].ReadOnly || !refs[1].ReadOnly || !refs[2].ReadOnly || len(layout.ListViewColumns) != 5 {
		t.Errorf("%+v", layout)
	}
}
