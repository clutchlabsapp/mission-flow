package store

import (
	"context"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/testdb"
)

func TestSchemasAndLayouts(t *testing.T) {
	ctx := context.Background()
	d := testdb.Migrated(t)
	person := `{"apiName":"person","label":"Person","labelPlural":"People","nameField":"name","fields":[{"apiName":"name","label":"Name","type":"text"}]}`
	old := `{"apiName":"old","label":"Old","labelPlural":"Olds","nameField":"name","fields":[]}`
	exec(t, d, `INSERT INTO object_definitions (id, api_name, schema, is_active) VALUES ($1, 'person', $2, $3), ($4, 'old', $5, $6)`,
		"11111111-1111-1111-1111-111111111111", person, true, "22222222-2222-2222-2222-222222222222", old, false)

	schema, err := Schema(ctx, d, "person")
	if err != nil || schema == nil || schema.LabelPlural != "People" || len(schema.Fields) != 1 {
		t.Fatal(schema, err)
	}
	if inactive, _ := Schema(ctx, d, "old"); inactive != nil {
		t.Error("an inactive object was found")
	}
	if all, _ := Schemas(ctx, d); len(all) != 1 {
		t.Errorf("%d schemas", len(all))
	}

	if layout, err := DefaultLayout(ctx, d, "person"); layout != nil || err != nil {
		t.Error("no layout yet", layout, err)
	}
	exec(t, d, `INSERT INTO page_layouts (id, object_api_name, name, is_default, definition) VALUES
		('33333333-3333-3333-3333-333333333333', 'person', 'Other', $1, '{"sections":[]}'),
		('44444444-4444-4444-4444-444444444444', 'person', 'Main', $2, '{"sections":[],"listViewColumns":["name"]}')`, false, true)
	layout, err := DefaultLayout(ctx, d, "person")
	if err != nil || layout == nil || len(layout.ListViewColumns) != 1 {
		t.Error("the default layout comes first", layout, err)
	}

	if err := SaveLayout(ctx, d, "person", "Person Layout", meta.LayoutDef{Sections: []meta.LayoutSection{}, ListViewColumns: []string{"a", "b"}}); err != nil {
		t.Fatal(err)
	}
	if layout, _ := DefaultLayout(ctx, d, "person"); len(layout.ListViewColumns) != 2 {
		t.Error("the default layout was not replaced", layout)
	}
	if err := SaveLayout(ctx, d, "old", "Old Layout", meta.LayoutDef{Sections: []meta.LayoutSection{}}); err != nil {
		t.Fatal(err)
	}
	list, err := Layouts(ctx, d)
	if err != nil || len(list) != 3 || list[0].ObjectAPIName != "old" || !list[0].IsDefault {
		t.Errorf("layouts = %+v, %v", list, err)
	}
}
