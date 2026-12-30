package store

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/testdb"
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
		`[{"ref":"home"}]`,
		`[{"type":"link","ref":"https://example.org","title":"` + strings.Repeat("x", 201) + `"}]`,
		`[{"type":"link","ref":"https://example.org/` + strings.Repeat("x", 2000) + `","title":"x"}]`,
	} {
		if json.Unmarshal([]byte(bad), &items) == nil {
			t.Errorf("%s was accepted", bad)
		}
	}
}

func TestPinsAreKept(t *testing.T) {
	d := testdb.Migrated(t)
	ctx := context.Background()
	ada := User{Email: "ada@example.org", Name: "Ada", PasswordHash: "h", IsActive: true}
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
