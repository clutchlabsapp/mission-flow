package store

import (
	"context"
	"reflect"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/testdb"
)

func TestGroupsHoldPeopleAndGroups(t *testing.T) {
	ctx := context.Background()
	d := testdb.Migrated(t)
	seedUser(t, d)
	staff := Group{Name: "Staff", Users: []string{"53c3efec-7174-4420-a824-936401fd9826"}}
	if err := SaveGroup(ctx, d, &staff); err != nil || staff.ID == "" || staff.Users[0] != userID {
		t.Fatal(staff, err)
	}
	everyone := Group{Name: "Everyone", Groups: []string{staff.ID}}
	if err := SaveGroup(ctx, d, &everyone); err != nil {
		t.Fatal(err)
	}
	if err := SaveGroup(ctx, d, &Group{Name: "everyone"}); err != ErrGroupNameTaken {
		t.Errorf("same name: %v", err)
	}
	if err := SaveGroup(ctx, d, &Group{Name: "Ghosts", Users: []string{profileID}}); err != ErrGroupUnknownMember {
		t.Errorf("unknown person: %v", err)
	}
	// Staff inside Everyone inside Staff is a loop.
	staff.Groups = []string{everyone.ID}
	if err := SaveGroup(ctx, d, &staff); err != ErrGroupLoop {
		t.Errorf("loop: %v", err)
	}
	staff.Groups = []string{staff.ID}
	if err := SaveGroup(ctx, d, &staff); err != ErrGroupLoop {
		t.Errorf("inside itself: %v", err)
	}
	mine, err := UserGroups(ctx, d, userID)
	want := []string{staff.ID, everyone.ID}
	if want[0] > want[1] {
		want[0], want[1] = want[1], want[0]
	}
	if err != nil || !reflect.DeepEqual(mine, want) {
		t.Errorf("groups = %v, %v", mine, err)
	}
	if err := DeleteGroup(ctx, d, staff.ID); err != nil {
		t.Fatal(err)
	}
	left, _ := GroupByID(ctx, d, everyone.ID)
	if left == nil || len(left.Groups) != 0 {
		t.Errorf("deleted group still inside: %+v", left)
	}
	if mine, _ := UserGroups(ctx, d, userID); len(mine) != 0 {
		t.Errorf("after delete: %v", mine)
	}
}
