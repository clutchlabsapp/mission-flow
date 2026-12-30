package store

import (
	"context"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/testdb"
)

func TestViewsAreSavedReadAndDeleted(t *testing.T) {
	d := testdb.Migrated(t)
	ctx := context.Background()
	profile := "ab2ee8e3-d9c2-4d00-97bf-82920e71292b"
	maker := "53C3EFEC-7174-4420-A824-936401FD9826"
	first := &SavedView{Name: "Zeta", Definition: meta.NewViewDef("deal", []string{"name"}), Visibility: ViewProfiles,
		VisibleToProfiles: []string{profile}, IsDefault: true, CreatedBy: &maker}
	if err := SaveView(ctx, d, first); err != nil {
		t.Fatal(err)
	}
	second := &SavedView{Name: "Alpha", Definition: meta.NewViewDef("deal", []string{"amount"}), Visibility: ViewShared, IsDefault: true}
	if err := SaveView(ctx, d, second); err != nil {
		t.Fatal(err)
	}
	other := &SavedView{Name: "Other", Definition: meta.NewViewDef("person", nil), Visibility: ViewPrivate}
	if err := SaveView(ctx, d, other); err != nil {
		t.Fatal(err)
	}

	deals, err := Views(ctx, d, "deal")
	if err != nil || len(deals) != 2 || deals[0].Name != "Alpha" {
		t.Fatalf("deals = %+v, %v", deals, err)
	}
	if !deals[0].IsDefault || deals[1].IsDefault {
		t.Error("a new default should replace the old")
	}
	zeta := deals[1]
	if zeta.VisibleToProfiles[0] != strings.ToUpper(profile) || *zeta.CreatedBy != maker || zeta.Definition.Columns[0] != "name" || zeta.CreatedAt == nil {
		t.Errorf("zeta = %+v", zeta)
	}
	all, _ := Views(ctx, d, "")
	if len(all) != 3 {
		t.Errorf("all = %d", len(all))
	}

	zeta.Name = "Zeta 2"
	zeta.Definition.Columns = []string{"name", "amount"}
	if err := SaveView(ctx, d, &zeta); err != nil {
		t.Fatal(err)
	}
	found, err := ViewByID(ctx, d, strings.ToLower(zeta.ID))
	if err != nil || found == nil || found.Name != "Zeta 2" || len(found.Definition.Columns) != 2 {
		t.Errorf("found = %+v, %v", found, err)
	}
	if err := DeleteView(ctx, d, zeta.ID); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{zeta.ID, "nope"} {
		if found, err := ViewByID(ctx, d, id); found != nil || err != nil {
			t.Errorf("%s = %+v, %v", id, found, err)
		}
	}
}

func TestEveryObjectGetsOneDefaultView(t *testing.T) {
	d := testdb.Migrated(t)
	ctx := context.Background()
	schema := meta.ObjectSchema{APIName: "deal", LabelPlural: "Deals"}
	for _, name := range []string{"a", "b", "c", "d", "e", "f"} {
		schema.Fields = append(schema.Fields, meta.FieldDef{APIName: name})
	}
	for range 2 {
		if err := EnsureDefaultView(ctx, d, schema); err != nil {
			t.Fatal(err)
		}
	}
	views, _ := Views(ctx, d, "deal")
	if len(views) != 1 || views[0].Name != "All Deals" || !views[0].IsDefault || views[0].Visibility != ViewShared ||
		len(views[0].Definition.Columns) != 5 || views[0].Definition.RowLimit != 50 {
		t.Errorf("views = %+v", views)
	}
}
