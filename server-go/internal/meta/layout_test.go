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
