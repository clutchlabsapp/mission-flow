package store

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/testdb"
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
	for _, bad := range []string{`[{"type":"chart","ref":"x"}]`, `[{"ref":"x"}]`, `[{"type":"view"}]`, `[{"type":"dashboard","ref":"nope"}]`} {
		if json.Unmarshal([]byte(bad), &items) == nil {
			t.Errorf("%s was accepted", bad)
		}
	}
}

func TestHomePageRegionsFitTheLayout(t *testing.T) {
	a, b, c := HomeItem{Type: HomeView, Ref: "A"}, HomeItem{Type: HomeView, Ref: "B"}, HomeItem{Type: HomeView, Ref: "C"}
	p := Page{Layout: "20-80", Regions: [][]HomeItem{{a}, {b}, {c}}}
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

func TestPagesFollowProfiles(t *testing.T) {
	d := testdb.Migrated(t)
	ctx := context.Background()
	staff, volunteers := &Profile{Name: "Staff"}, &Profile{Name: "Volunteers"}
	for _, p := range []*Profile{staff, volunteers} {
		if err := SaveProfile(ctx, d, p); err != nil {
			t.Fatal(err)
		}
	}
	if p, err := PageFor(ctx, d, PageHome, &staff.ID); p != nil || err != nil {
		t.Fatalf("no pages yet = %+v, %v", p, err)
	}
	everyone := &Page{Name: "Everyone", Layout: "100", IsDefault: true}
	mine := &Page{Name: "Staff", Layout: "50-50", Profiles: []string{staff.ID, staff.ID},
		Regions: [][]HomeItem{{{Type: HomeNewRecord, Ref: "task"}}}}
	for _, p := range []*Page{everyone, mine} {
		if err := SavePage(ctx, d, p); err != nil {
			t.Fatal(err)
		}
	}
	if p, _ := PageFor(ctx, d, PageHome, &staff.ID); p == nil || p.ID != mine.ID || len(p.Regions) != 2 || p.Regions[0][0].Ref != "task" {
		t.Fatalf("staff see = %+v", p)
	}
	if p, _ := PageFor(ctx, d, PageHome, &volunteers.ID); p == nil || p.ID != everyone.ID {
		t.Fatalf("volunteers see = %+v", p)
	}
	if p, _ := PageFor(ctx, d, PageHome, nil); p == nil || p.ID != everyone.ID {
		t.Fatalf("no profile sees = %+v", p)
	}

	// Giving the staff profile to the default page takes it from the other.
	everyone.Profiles = []string{staff.ID}
	if err := SavePage(ctx, d, everyone); err != nil {
		t.Fatal(err)
	}
	all, err := Pages(ctx, d, PageHome)
	if err != nil || len(all) != 2 || all[0].ID != everyone.ID || len(all[0].Profiles) != 1 || len(all[1].Profiles) != 0 {
		t.Fatalf("all = %+v, %v", all, err)
	}

	// A new default replaces the old one.
	mine.IsDefault = true
	if err := SavePage(ctx, d, mine); err != nil {
		t.Fatal(err)
	}
	if p, _ := PageFor(ctx, d, PageHome, &volunteers.ID); p == nil || p.ID != mine.ID {
		t.Fatalf("new default = %+v", p)
	}
	if p, _ := PageByID(ctx, d, PageHome, everyone.ID); p == nil || p.IsDefault {
		t.Fatalf("old default = %+v", p)
	}

	// Deleting a page sends its profiles to the default.
	if err := DeletePage(ctx, d, PageHome, everyone.ID); err != nil {
		t.Fatal(err)
	}
	if p, _ := PageFor(ctx, d, PageHome, &staff.ID); p == nil || p.ID != mine.ID {
		t.Fatalf("after delete = %+v", p)
	}
}

// A sidebar is shared like a home page, separately: a profile's sidebar and
// home page are its own two choices.
func TestSidebarsAreSharedByProfiles(t *testing.T) {
	d := testdb.Migrated(t)
	ctx := context.Background()
	staff, volunteers, readers := &Profile{Name: "Staff"}, &Profile{Name: "Volunteers"}, &Profile{Name: "Readers"}
	for _, p := range []*Profile{staff, volunteers, readers} {
		if err := SaveProfile(ctx, d, p); err != nil {
			t.Fatal(err)
		}
	}
	home := &Page{Kind: PageHome, Name: "Home", Layout: "100", Profiles: []string{staff.ID}}
	work := &Page{Kind: PageSidebar, Name: "Work", Profiles: []string{staff.ID, volunteers.ID},
		Groups: []NavGroup{{Title: " Work ", Items: []NavItem{{Type: NavObject, Ref: "task"}}}, {Title: "Empty"}}}
	for _, p := range []*Page{home, work} {
		if err := SavePage(ctx, d, p); err != nil {
			t.Fatal(err)
		}
	}
	for _, profile := range []*Profile{staff, volunteers} {
		p, err := PageFor(ctx, d, PageSidebar, &profile.ID)
		if err != nil || p == nil || p.ID != work.ID || p.Groups[0].Title != "Work" || p.Groups[1].Items == nil || p.Layout != "" {
			t.Fatalf("%s sidebar = %+v, %v", profile.Name, p, err)
		}
	}
	if p, _ := PageFor(ctx, d, PageSidebar, &readers.ID); p != nil {
		t.Errorf("readers have no sidebar and no default: %+v", p)
	}
	if p, _ := PageFor(ctx, d, PageHome, &staff.ID); p == nil || p.ID != home.ID {
		t.Errorf("staff home = %+v", p)
	}
	// Pages of one kind are not pages of the other.
	if p, _ := PageByID(ctx, d, PageHome, work.ID); p != nil {
		t.Errorf("sidebar read as a home page: %+v", p)
	}
	if all, _ := Pages(ctx, d, PageSidebar); len(all) != 1 || len(all[0].Profiles) != 2 {
		t.Errorf("sidebars = %+v", all)
	}
	// Deleting the sidebar leaves the staff's home page alone.
	if err := DeletePage(ctx, d, PageSidebar, work.ID); err != nil {
		t.Fatal(err)
	}
	if p, _ := PageFor(ctx, d, PageSidebar, &staff.ID); p != nil {
		t.Errorf("deleted sidebar = %+v", p)
	}
	if p, _ := PageFor(ctx, d, PageHome, &staff.ID); p == nil || p.ID != home.ID {
		t.Errorf("staff home after = %+v", p)
	}
}

// The database itself keeps one default of each kind, keeps a profile's
// pages to their kinds and keeps a page's kind.
func TestDatabaseKeepsPagesStraight(t *testing.T) {
	d := testdb.Migrated(t)
	ctx := context.Background()
	staff := &Profile{Name: "Staff"}
	if err := SaveProfile(ctx, d, staff); err != nil {
		t.Fatal(err)
	}
	home := &Page{Kind: PageHome, Name: "Home", Layout: "100", IsDefault: true}
	other := &Page{Kind: PageHome, Name: "Other", Layout: "100", IsDefault: true}
	side := &Page{Kind: PageSidebar, Name: "Side", IsDefault: true}
	for _, p := range []*Page{home, other, side} {
		if err := SavePage(ctx, d, p); err != nil {
			t.Fatal(err)
		}
	}
	var defaults int
	d.Read.QueryRow(`SELECT COUNT(*) FROM pages WHERE kind = 'home' AND is_default = $1`, true).Scan(&defaults)
	if defaults != 1 {
		t.Errorf("home defaults = %d", defaults)
	}
	if _, err := d.Write.Exec(`UPDATE pages SET is_default = $1 WHERE id = $2`, true, d.ID(home.ID)); err == nil {
		t.Error("a second default home page was kept")
	}
	if _, err := d.Write.Exec(`UPDATE profiles SET home_page_id = $1 WHERE id = $2`, d.ID(side.ID), d.ID(staff.ID)); err == nil {
		t.Error("a sidebar was kept as a home page")
	}
	if _, err := d.Write.Exec(`UPDATE profiles SET sidebar_id = $1 WHERE id = $2`, d.ID(home.ID), d.ID(staff.ID)); err == nil {
		t.Error("a home page was kept as a sidebar")
	}
	if _, err := d.Write.Exec(`UPDATE profiles SET home_page_id = $1, sidebar_id = $2 WHERE id = $3`,
		d.ID(home.ID), d.ID(side.ID), d.ID(staff.ID)); err != nil {
		t.Errorf("right kinds refused: %v", err)
	}
	if _, err := d.Write.Exec(`UPDATE pages SET kind = 'sidebar' WHERE id = $1`, d.ID(home.ID)); err == nil {
		t.Error("a page changed kind")
	}
	// Deleting a page still clears it from profiles.
	if err := DeletePage(ctx, d, PageHome, home.ID); err != nil {
		t.Fatal(err)
	}
}

// New default pages saved at the same moment still leave one default.
func TestDefaultsSavedTogether(t *testing.T) {
	d := testdb.Migrated(t)
	ctx := context.Background()
	errs := make(chan error, 8)
	for i := 0; i < 8; i++ {
		go func() {
			errs <- SavePage(ctx, d, &Page{Kind: PageHome, Name: "Home", Layout: "100", IsDefault: true})
		}()
	}
	for i := 0; i < 8; i++ {
		if err := <-errs; err != nil {
			t.Error(err)
		}
	}
	var defaults int
	d.Read.QueryRow(`SELECT COUNT(*) FROM pages WHERE is_default = $1`, true).Scan(&defaults)
	if defaults != 1 {
		t.Errorf("defaults = %d", defaults)
	}
}
