package seed

import (
	"context"
	"encoding/json"
	"slices"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/dbtest"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/migrate"
	"github.com/clutchlabsapp/mission-flow/server/internal/must"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// An install from before the list of pronouns has its Pronouns picklist
// marked as the list, keeping the choices an admin added.
func TestUpgradeMarksPronounsAsTheList(t *testing.T) {
	d := dbtest.Empty(t)
	ctx := context.Background()
	if _, err := migrate.Run(ctx, d, migrate.All()); err != nil {
		t.Fatal(err)
	}
	s := seeder(d)
	if _, err := s.Run(ctx, Admin{Email: "boss@example.org", Password: "a long password"}, true); err != nil {
		t.Fatal(err)
	}
	schema, _ := store.Schema(ctx, d, "person")
	for i, f := range schema.Fields {
		if f.APIName == "pronouns" {
			schema.Fields[i].ValueList = nil
			schema.Fields[i].PicklistValues = append(f.PicklistValues, meta.PicklistValue{Value: "xe/xem", Label: "xe/xem", Active: true})
		}
	}
	// Straight to the table, as the field was saved before the list existed.
	if _, err := d.Write.Exec(`UPDATE object_definitions SET schema = $1 WHERE api_name = 'person'`, string(must.Get(json.Marshal(schema)))); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Write.Exec(`DELETE FROM settings WHERE name = 'starter.pronounsList'`); err != nil {
		t.Fatal(err)
	}
	if err := s.Upgrade(ctx); err != nil {
		t.Fatal(err)
	}
	after, _ := store.Schema(ctx, d, "person")
	pronouns, _ := after.Field("pronouns")
	if pronouns.ValueList == nil || *pronouns.ValueList != meta.ValueListPronouns {
		t.Fatalf("pronouns = %+v", pronouns)
	}
	if choices, _, err := store.Pronouns(ctx, d); err != nil || !slices.Contains(choices, "xe/xem") {
		t.Errorf("choices = %v %v", choices, err)
	}
}
