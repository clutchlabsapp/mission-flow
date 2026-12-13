package store

import (
	"context"
	"encoding/json"
	"testing"
)

func TestHomeItemsAreChecked(t *testing.T) {
	var items []HomeItem
	good := `[{"type":"view","ref":"ab2ee8e3-d9c2-4d00-97bf-82920e71292b","rows":90,"title":"  "},
		{"type":"newRecord","ref":"person","rows":5}]`
	if err := json.Unmarshal([]byte(good), &items); err != nil {
		t.Fatal(err)
	}
	if items[0].Ref != "AB2EE8E3-D9C2-4D00-97BF-82920E71292B" || items[0].Rows != 50 || items[0].Title != nil {
		t.Errorf("view = %+v", items[0])
	}
	if items[1].Ref != "person" || items[1].Rows != 0 {
		t.Errorf("new record = %+v", items[1])
	}
	for _, bad := range []string{`[{"type":"chart","ref":"x"}]`, `[{"type":"view"}]`, `[{"type":"dashboard","ref":"nope"}]`} {
		if json.Unmarshal([]byte(bad), &items) == nil {
			t.Errorf("%s was accepted", bad)
		}
	}
}

func TestHomePageRegionsFitTheLayout(t *testing.T) {
	a, b, c := HomeItem{Type: HomeView, Ref: "A"}, HomeItem{Type: HomeView, Ref: "B"}, HomeItem{Type: HomeView, Ref: "C"}
	p := HomePage{Layout: "20-80", Regions: [][]HomeItem{{a}, {b}, {c}}}
	p.FitRegions()
	if len(p.Regions) != 2 || len(p.Regions[1]) != 2 || p.Regions[1][1].Ref != "C" {
		t.Errorf("narrowed = %+v", p.Regions)
	}
	p.Layout = "20-60-20"
	p.FitRegions()
	if len(p.Regions) != 3 || p.Regions[2] == nil || len(p.Regions[2]) != 0 {
		t.Errorf("widened = %+v", p.Regions)
	}
	if HomeColumns("33-33-33") != 3 || HomeColumns("10-90") != 0 {
		t.Error("layouts")
	}
}

func TestHomePagesFollowProfiles(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	staff, volunteers := &Profile{Name: "Staff"}, &Profile{Name: "Volunteers"}
	for _, p := range []*Profile{staff, volunteers} {
		if err := SaveProfile(ctx, d, p); err != nil {
			t.Fatal(err)
		}
	}
	if p, err := HomePageFor(ctx, d, &staff.ID); p != nil || err != nil {
		t.Fatalf("no pages yet = %+v, %v", p, err)
	}
	everyone := &HomePage{Name: "Everyone", Layout: "100", IsDefault: true}
	mine := &HomePage{Name: "Staff", Layout: "50-50", Profiles: []string{staff.ID, staff.ID},
		Regions: [][]HomeItem{{{Type: HomeNewRecord, Ref: "task"}}}}
	for _, p := range []*HomePage{everyone, mine} {
		if err := SaveHomePage(ctx, d, p); err != nil {
			t.Fatal(err)
		}
	}
	if p, _ := HomePageFor(ctx, d, &staff.ID); p == nil || p.ID != mine.ID || len(p.Regions) != 2 || p.Regions[0][0].Ref != "task" {
		t.Fatalf("staff see = %+v", p)
	}
	if p, _ := HomePageFor(ctx, d, &volunteers.ID); p == nil || p.ID != everyone.ID {
		t.Fatalf("volunteers see = %+v", p)
	}
	if p, _ := HomePageFor(ctx, d, nil); p == nil || p.ID != everyone.ID {
		t.Fatalf("no profile sees = %+v", p)
	}

	// Giving the staff profile to the default page takes it from the other.
	everyone.Profiles = []string{staff.ID}
	if err := SaveHomePage(ctx, d, everyone); err != nil {
		t.Fatal(err)
	}
	all, err := HomePages(ctx, d)
	if err != nil || len(all) != 2 || all[0].ID != everyone.ID || len(all[0].Profiles) != 1 || len(all[1].Profiles) != 0 {
		t.Fatalf("all = %+v, %v", all, err)
	}

	// A new default replaces the old one.
	mine.IsDefault = true
	if err := SaveHomePage(ctx, d, mine); err != nil {
		t.Fatal(err)
	}
	if p, _ := HomePageFor(ctx, d, &volunteers.ID); p == nil || p.ID != mine.ID {
		t.Fatalf("new default = %+v", p)
	}
	if p, _ := HomePageByID(ctx, d, everyone.ID); p == nil || p.IsDefault {
		t.Fatalf("old default = %+v", p)
	}

	// Deleting a page sends its profiles to the default.
	if err := DeleteHomePage(ctx, d, everyone.ID); err != nil {
		t.Fatal(err)
	}
	if p, _ := HomePageFor(ctx, d, &staff.ID); p == nil || p.ID != mine.ID {
		t.Fatalf("after delete = %+v", p)
	}
}
