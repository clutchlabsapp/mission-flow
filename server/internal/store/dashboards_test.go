package store

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/testdb"
)

func TestTilesFillTheirDefaults(t *testing.T) {
	var tiles []Tile
	if err := json.Unmarshal([]byte(`[{"viewId":"ab2ee8e3-d9c2-4d00-97bf-82920e71292b","width":9},{"viewId":"x","kind":"pie","measure":"sum:amount"}]`), &tiles); err != nil {
		t.Fatal(err)
	}
	first := tiles[0]
	if first.ID == "" || first.Kind != TileMetric || first.Measure != "count" || first.Width != 4 || first.ViewID != "AB2EE8E3-D9C2-4D00-97BF-82920E71292B" {
		t.Errorf("tile = %+v", first)
	}
	if !tiles[1].Kind.Charts() || TileMetric.Charts() {
		t.Error("charts are the kinds that draw groups")
	}
	for _, bad := range []string{`[{"kind":"pie"}]`, `[{"viewId":"x","kind":"radar"}]`} {
		if json.Unmarshal([]byte(bad), &tiles) == nil {
			t.Errorf("%s was accepted", bad)
		}
	}
}

func TestDashboardsAreSavedReadAndDeleted(t *testing.T) {
	d := testdb.Migrated(t)
	ctx := context.Background()
	maker := "53C3EFEC-7174-4420-A824-936401FD9826"
	b := &Dashboard{Name: "Sales", Tiles: []Tile{{ID: "T", ViewID: "V", Kind: TileBar, Measure: "count", Width: 2}},
		Visibility: ViewShared, CreatedBy: &maker}
	if err := SaveDashboard(ctx, d, b); err != nil {
		t.Fatal(err)
	}
	b.Name = "Sales 2"
	if err := SaveDashboard(ctx, d, b); err != nil {
		t.Fatal(err)
	}
	all, err := Dashboards(ctx, d)
	if err != nil || len(all) != 1 || all[0].Name != "Sales 2" || all[0].Tiles[0].Kind != TileBar || *all[0].CreatedBy != maker {
		t.Fatalf("all = %+v, %v", all, err)
	}
	if found, _ := DashboardByID(ctx, d, b.ID); found == nil || len(found.VisibleToProfiles) != 0 {
		t.Errorf("found = %+v", found)
	}
	DeleteDashboard(ctx, d, b.ID)
	if found, _ := DashboardByID(ctx, d, b.ID); found != nil {
		t.Error("not deleted")
	}
}
