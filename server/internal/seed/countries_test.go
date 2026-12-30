package seed

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/dbtest"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/migrate"
	"github.com/clutchlabsapp/mission-flow/server/internal/must"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// An install from before the country list, with countries typed in.
func installWithTypedCountries(t *testing.T) (Seeder, *records.Service, []string) {
	t.Helper()
	d := dbtest.Empty(t)
	ctx := context.Background()
	if _, err := migrate.Run(ctx, d, migrate.All()); err != nil {
		t.Fatal(err)
	}
	s := seeder(d)
	if _, err := s.Run(ctx, Admin{Email: "boss@example.org", Password: "a long password"}, true); err != nil {
		t.Fatal(err)
	}
	schema, _ := store.Schema(ctx, d, "group")
	for i, f := range schema.Fields {
		switch f.APIName {
		case "country":
			schema.Fields[i] = meta.FieldDef{APIName: "country", Label: "Nation", Type: meta.TypeText, MaxLength: new(60)}
		case "state":
			schema.Fields[i].ValueList, schema.Fields[i].HelpText = nil, nil
		}
	}
	// Straight to the table: the app itself never turns a picklist back into text.
	if _, err := d.Write.Exec(`UPDATE object_definitions SET schema = $1 WHERE api_name = 'group'`, string(must.Get(json.Marshal(schema)))); err != nil {
		t.Fatal(err)
	}
	var adminID string
	if err := d.Read.QueryRow(`SELECT id FROM users`).Scan(&adminID); err != nil {
		t.Fatal(err)
	}
	service := &records.Service{DB: d, Caller: &auth.Context{UserID: adminID, IsAdmin: true}}
	var ids []string
	for _, country := range []string{"USA", " canada ", "Narnia", "DE", ""} {
		r, err := service.Create(ctx, *schema, meta.Data{"name": "G " + country, "type": "family", "country": country}, nil)
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, r.ID)
	}
	return s, service, ids
}

func TestUpgradeMovesTypedCountriesOntoTheList(t *testing.T) {
	s, service, ids := installWithTypedCountries(t)
	ctx := context.Background()
	if err := s.Upgrade(ctx); err != nil {
		t.Fatal(err)
	}
	schema, _ := store.Schema(ctx, s.DB, "group")
	country, _ := schema.Field("country")
	if country.Type != meta.TypePicklist || country.ValueList == nil || *country.ValueList != meta.ValueListCountries || len(country.PicklistValues) != 249 {
		t.Fatalf("country = %+v", country)
	}
	if country.Label != "Nation" {
		t.Errorf("the admin's label was lost: %q", country.Label)
	}
	state, _ := schema.Field("state")
	if state.ValueList == nil || *state.ValueList != meta.ValueListSubdivisions {
		t.Errorf("state = %+v", state)
	}
	want := []any{"US", "CA", "Narnia", "DE", nil}
	for i, id := range ids {
		r, err := service.Get(ctx, *schema, id)
		if err != nil {
			t.Fatal(err)
		}
		if got := r.Data["country"]; got != want[i] {
			t.Errorf("record %d country = %#v, want %#v", i, got, want[i])
		}
	}
}

func TestUpgradeLeavesACountryTheAdminChanged(t *testing.T) {
	s, _, _ := installWithTypedCountries(t)
	ctx := context.Background()
	schema, _ := store.Schema(ctx, s.DB, "group")
	for i := range schema.Fields {
		if schema.Fields[i].APIName == "country" {
			schema.Fields[i].Type = meta.TypeTextarea
		}
	}
	s.DB.Write.Exec(`UPDATE object_definitions SET schema = $1 WHERE api_name = 'group'`, string(must.Get(json.Marshal(schema))))
	if err := s.Upgrade(ctx); err != nil {
		t.Fatal(err)
	}
	after, _ := store.Schema(ctx, s.DB, "group")
	if country, _ := after.Field("country"); country.Type != meta.TypeTextarea {
		t.Errorf("country = %+v", country)
	}
	if state, _ := after.Field("state"); state.ValueList != nil {
		t.Errorf("state offers a list with no country list: %+v", state)
	}
}
