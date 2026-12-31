package store

import (
	"context"
	"slices"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/testdb"
)

// Pronoun choices are those of the Person picklist that uses the list of
// pronouns: the ones an admin added count, inactive ones don't, and new
// users start on its default. A picklist that only shares the name doesn't.
func TestPronounsComeFromThePersonObject(t *testing.T) {
	d := testdb.Migrated(t)
	ctx := context.Background()
	choices, initial, err := Pronouns(ctx, d)
	if err != nil || !slices.Equal(choices, DefaultPronouns) || initial != "they/them" {
		t.Fatalf("no person object = %v %q %v", choices, initial, err)
	}
	exec(t, d, `INSERT INTO object_definitions (id, api_name, schema, is_active) VALUES ($1, 'person', $2, $3)`,
		d.ID(db.NewID()), `{"apiName":"person","label":"Person","labelPlural":"People","nameField":"pronouns","fields":[{"apiName":"pronouns","label":"Pronouns","type":"picklist",
		"picklistValues":[{"value":"no","label":"no","active":true}]},{"apiName":"theirPronouns","label":"Pronouns","type":"picklist","valueList":"pronouns",
		"defaultValue":"she/her","picklistValues":[{"value":"she/her","label":"she/her","active":true},
		{"value":"he/him","label":"he/him","active":false},{"value":"xe/xem","label":"xe/xem","active":true}]}]}`, true)
	choices, initial, err = Pronouns(ctx, d)
	if err != nil || !slices.Equal(choices, []string{"she/her", "xe/xem"}) || initial != "she/her" {
		t.Fatalf("person object = %v %q %v", choices, initial, err)
	}
	u := &User{Email: "new@example.org", Name: "New", PasswordHash: "x", IsActive: true}
	if err := CreateUser(ctx, d, u); err != nil {
		t.Fatal(err)
	}
	if got, _ := UserByID(ctx, d, u.ID); got.Pronouns != "she/her" {
		t.Errorf("new user pronouns = %q", got.Pronouns)
	}
}
