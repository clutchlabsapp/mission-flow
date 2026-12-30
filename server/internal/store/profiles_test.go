package store

import (
	"context"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/testdb"
)

func TestUsersAndProfiles(t *testing.T) {
	ctx := context.Background()
	d := testdb.Migrated(t)
	sales := Profile{Name: "Sales", Permissions: meta.PermissionSet{
		Objects: map[string]meta.ObjectPermission{"deal": {Read: true}}, Fields: map[string]meta.FieldAccess{}}}
	if err := SaveProfile(ctx, d, &sales); err != nil || sales.ID == "" {
		t.Fatal(sales, err)
	}
	twin := Profile{Name: "Sales", Permissions: sales.Permissions}
	if err := SaveProfile(ctx, d, &twin); err != ErrProfileNameTaken {
		t.Errorf("same name: %v", err)
	}
	ada := User{Email: " Ada@Example.org ", Name: "Ada", PasswordHash: "h", IsActive: true, ProfileID: &sales.ID}
	if err := CreateUser(ctx, d, &ada); err != nil || ada.Email != "ada@example.org" {
		t.Fatal(ada, err)
	}
	again := User{Email: "ADA@example.org", Name: "Ada 2", PasswordHash: "h"}
	if err := CreateUser(ctx, d, &again); err != ErrEmailTaken {
		t.Errorf("same email: %v", err)
	}
	// IsAdmin follows the profile, whatever the caller sets.
	ada.Name, ada.IsAdmin = "Ada L", true
	if err := UpdateUser(ctx, d, &ada); err != nil {
		t.Fatal(err)
	}
	users, err := Users(ctx, d)
	if err != nil || len(users) != 1 || users[0].Name != "Ada L" || users[0].IsAdmin || *users[0].ProfileName != "Sales" {
		t.Errorf("users = %+v, %v", users, err)
	}
	adminID, err := AdminProfileID(ctx, d)
	if err != nil {
		t.Fatal(err)
	}
	ada.ProfileID = &adminID
	if err := UpdateUser(ctx, d, &ada); err != nil {
		t.Fatal(err)
	}
	if u, _ := UserByID(ctx, d, ada.ID); !u.IsAdmin || !u.MFARequired || *u.ProfileName != "Admin" {
		t.Errorf("on the Admin profile = %+v", u)
	}
	ada.ProfileID = &sales.ID
	if err := UpdateUser(ctx, d, &ada); err != nil {
		t.Fatal(err)
	}
	if u, _ := UserByID(ctx, d, ada.ID); u.IsAdmin {
		t.Error("still an administrator off the Admin profile")
	}
	found, err := ProfileByID(ctx, d, sales.ID)
	if err != nil || found.UserCount != 1 || !found.Permissions.Objects["deal"].Read {
		t.Errorf("profile = %+v, %v", found, err)
	}
	if p, err := ProfileByID(ctx, d, "nope"); p != nil || err != nil {
		t.Errorf("bad id = %v, %v", p, err)
	}
	if u, err := UserByID(ctx, d, "nope"); u != nil || err != nil {
		t.Errorf("bad user id = %v, %v", u, err)
	}
	sales.Name = "Sales Team"
	if err := SaveProfile(ctx, d, &sales); err != nil {
		t.Fatal(err)
	}
	ada.ProfileID = nil
	if err := UpdateUser(ctx, d, &ada); err != nil {
		t.Fatal(err)
	}
	if err := DeleteProfile(ctx, d, sales.ID); err != nil {
		t.Fatal(err)
	}
	if err := DeleteProfile(ctx, d, adminID); err != nil {
		t.Fatal(err)
	}
	if list, _ := Profiles(ctx, d); len(list) != 1 || !list[0].IsAdmin() {
		t.Errorf("only the built-in Admin profile is left: %+v", list)
	}
}
