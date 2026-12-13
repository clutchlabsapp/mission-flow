package store

import (
	"context"
	"encoding/json"
	"testing"
)

func TestNavItemsAreChecked(t *testing.T) {
	var items []NavItem
	good := `[{"type":"page","ref":"home"},{"type":"view","ref":"ab2ee8e3-d9c2-4d00-97bf-82920e71292b","title":"  "},
		{"type":"link","ref":"https://example.org/handbook","title":" Handbook "},
		{"type":"record","ref":"person/ab2ee8e3-d9c2-4d00-97bf-82920e71292b"},
		{"type":"screen","ref":"grants/byFunder"}]`
	if err := json.Unmarshal([]byte(good), &items); err != nil {
		t.Fatal(err)
	}
	if items[1].Ref != "AB2EE8E3-D9C2-4D00-97BF-82920E71292B" || items[1].Title != nil {
		t.Errorf("view = %+v", items[1])
	}
	if *items[2].Title != "Handbook" || items[3].Ref != "person/AB2EE8E3-D9C2-4D00-97BF-82920E71292B" {
		t.Errorf("link and record = %+v %+v", items[2], items[3])
	}
	for _, bad := range []string{
		`[{"type":"page","ref":"admin"}]`,
		`[{"type":"link","ref":"javascript:alert(1)","title":"x"}]`,
		`[{"type":"link","ref":"https://example.org"}]`,
		`[{"type":"record","ref":"person"}]`,
		`[{"type":"screen","ref":"grants"}]`,
		`[{"type":"dashboard","ref":"nope"}]`,
		`[{"type":"object"}]`,
	} {
		if json.Unmarshal([]byte(bad), &items) == nil {
			t.Errorf("%s was accepted", bad)
		}
	}
}

func TestProfileNavAndPinsAreKept(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	staff := Profile{Name: "Staff"}
	if err := SaveProfile(ctx, d, &staff); err != nil {
		t.Fatal(err)
	}
	if nav, err := ProfileNav(ctx, d, staff.ID); nav != nil || err != nil {
		t.Fatalf("standard = %v, %v", nav, err)
	}
	groups := []NavGroup{{Title: " Work ", Items: []NavItem{{Type: NavObject, Ref: "task"}}}, {Title: "Empty"}}
	for range 2 { // the second save updates the row the first made
		if err := SaveProfileNav(ctx, d, staff.ID, groups); err != nil {
			t.Fatal(err)
		}
	}
	nav, err := ProfileNav(ctx, d, staff.ID)
	if err != nil || len(nav) != 2 || nav[0].Title != "Work" || nav[0].Items[0].Ref != "task" || nav[1].Items == nil {
		t.Fatalf("saved = %+v, %v", nav, err)
	}
	if err := ResetProfileNav(ctx, d, staff.ID); err != nil {
		t.Fatal(err)
	}
	if nav, _ := ProfileNav(ctx, d, staff.ID); nav != nil {
		t.Errorf("reset = %+v", nav)
	}

	ada := User{Email: "ada@example.org", Name: "Ada", PasswordHash: "h", IsActive: true, ProfileID: &staff.ID}
	if err := CreateUser(ctx, d, &ada); err != nil {
		t.Fatal(err)
	}
	if pins, err := UserPins(ctx, d, ada.ID); err != nil || len(pins) != 0 || pins == nil {
		t.Fatalf("no pins = %v, %v", pins, err)
	}
	want := []NavItem{{Type: NavPage, Ref: "dashboards"}, {Type: NavObject, Ref: "person"}}
	if err := SaveUserPins(ctx, d, ada.ID, want); err != nil {
		t.Fatal(err)
	}
	if err := SaveUserPins(ctx, d, ada.ID, want[1:]); err != nil {
		t.Fatal(err)
	}
	if pins, err := UserPins(ctx, d, ada.ID); err != nil || len(pins) != 1 || pins[0].Ref != "person" {
		t.Errorf("pins = %+v, %v", pins, err)
	}
}
