package objects

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/cipher"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

func status(err error) int {
	if abort, ok := err.(api.Abort); ok {
		return abort.Status
	}
	return 0
}

func TestAdminCreatesUpdatesAndDeactivates(t *testing.T) {
	d := migrated(t)
	ctx := context.Background()
	key := &cipher.Cipher{Current: cipher.Derive("an admin test key, long enough to use")}
	admin := Admin{DB: d, Cipher: key, Log: quiet}
	person := meta.ObjectSchema{APIName: "person", Label: "Person", LabelPlural: "People", NameField: "name",
		SharingModel: meta.SharingPublicRead, Fields: []meta.FieldDef{
			{APIName: "name", Label: "Name", Type: meta.TypeText, Unique: true},
			{APIName: "ssn", Label: "SSN", Type: meta.TypeText},
		}}
	if err := admin.Create(ctx, person); err != nil {
		t.Fatal(err)
	}
	if err := admin.Create(ctx, person); status(err) != http.StatusConflict {
		t.Errorf("twice: %v", err)
	}
	views, _ := store.Views(ctx, d, "person")
	if len(views) != 1 || !views[0].IsDefault {
		t.Errorf("default view = %+v", views)
	}
	if found, _ := existingIndexes(ctx, d, "person"); len(found) == 0 {
		t.Error("no index for the unique field")
	}
	s := &records.Service{DB: d, Cipher: key, Caller: &auth.Context{UserID: adminID, IsAdmin: true}}
	if _, err := s.Create(ctx, person, meta.Data{"name": "Ada", "ssn": "123"}, nil); err != nil {
		t.Fatal(err)
	}

	// A view sorting on the field must let go before it is encrypted.
	views[0].Definition.Sorts = []meta.ViewSort{{Field: "ssn", Direction: meta.Asc}}
	if err := store.SaveView(ctx, d, &views[0]); err != nil {
		t.Fatal(err)
	}
	secret := person
	secret.Fields = []meta.FieldDef{person.Fields[0], {APIName: "ssn", Label: "SSN", Type: meta.TypeText, Encrypted: true}}
	if _, err := admin.Update(ctx, secret); status(err) != http.StatusConflict || !strings.Contains(err.Error(), "All People") {
		t.Errorf("view in the way: %v", err)
	}
	views[0].Definition.Sorts = nil
	store.SaveView(ctx, d, &views[0])
	if _, err := (Admin{DB: d, Cipher: &cipher.Cipher{}, Log: quiet}).Update(ctx, secret); status(err) != http.StatusBadRequest {
		t.Errorf("no key: %v", err)
	}
	detail, err := admin.Update(ctx, secret)
	if err != nil || detail["fieldsChanged"].([]string)[0] != "ssn" {
		t.Fatalf("update = %v, %v", detail, err)
	}
	var data string
	d.Read.QueryRow(`SELECT data FROM records`).Scan(&data)
	if strings.Contains(data, "123") {
		t.Errorf("not encrypted: %s", data)
	}
	if err := key.Verify(ctx, d, []meta.ObjectSchema{secret}); err != nil {
		t.Errorf("no key check written: %v", err)
	}

	company := meta.ObjectSchema{APIName: "company", Label: "Company", LabelPlural: "Companies", NameField: "name",
		SharingModel: meta.SharingPrivate,
		Fields: []meta.FieldDef{{APIName: "name", Label: "Name", Type: meta.TypeText},
			{APIName: "ceo", Label: "CEO", Type: meta.TypeReference, ReferenceTo: ptr("person")}}}
	if err := admin.Create(ctx, company); err != nil {
		t.Fatal(err)
	}
	if err := admin.Deactivate(ctx, "person"); status(err) != http.StatusConflict {
		t.Errorf("still referenced: %v", err)
	}
	if err := admin.Deactivate(ctx, "company"); err != nil {
		t.Fatal(err)
	}
	list, _ := admin.List(ctx)
	if len(list) != 2 || list[0].APIName != "company" || list[0].IsActive || list[1].RecordCount != 1 {
		t.Errorf("list = %+v", list)
	}
	if found, _ := existingIndexes(ctx, d, "company"); len(found) != 0 {
		t.Errorf("an inactive object kept %d indexes", len(found))
	}
	if _, err := admin.Find(ctx, "nothing"); status(err) != http.StatusNotFound {
		t.Errorf("unknown: %v", err)
	}

	// Restoring brings an object back with a new definition; one that cannot
	// be saved stays inactive.
	broken := company
	broken.SharingModel = "nobody"
	if _, err := admin.Restore(ctx, broken); status(err) != http.StatusBadRequest {
		t.Errorf("broken restore: %v", err)
	}
	if found, _ := admin.Find(ctx, "company"); found.IsActive {
		t.Error("a failed restore left the object active")
	}
	company.Label = "Organization"
	if _, err := admin.Restore(ctx, company); err != nil {
		t.Fatal(err)
	}
	if found, _ := admin.Find(ctx, "company"); !found.IsActive || found.Schema.Label != "Organization" {
		t.Errorf("restored as %+v", found)
	}
	if _, err := admin.Restore(ctx, company); status(err) != http.StatusConflict {
		t.Errorf("restoring an active object: %v", err)
	}
}

// Erasing an object takes everything with it, and nothing it was not
// asked to.
func TestEraseRemovesAnObjectForGood(t *testing.T) {
	d := migrated(t)
	ctx := context.Background()
	admin := Admin{DB: d, Cipher: &cipher.Cipher{}, Log: quiet}
	grant := meta.ObjectSchema{APIName: "grant", Label: "Grant", LabelPlural: "Grants", NameField: "name",
		SharingModel: meta.SharingPublicRead, Fields: []meta.FieldDef{
			{APIName: "name", Label: "Name", Type: meta.TypeText, Unique: true}}}
	keep := meta.ObjectSchema{APIName: "keep", Label: "Keep", LabelPlural: "Keeps", NameField: "name",
		SharingModel: meta.SharingPublicRead, Fields: []meta.FieldDef{{APIName: "name", Label: "Name", Type: meta.TypeText}}}
	for _, schema := range []meta.ObjectSchema{grant, keep} {
		if err := admin.Create(ctx, schema); err != nil {
			t.Fatal(err)
		}
	}
	s := &records.Service{DB: d, Cipher: admin.Cipher, Caller: &auth.Context{UserID: adminID, IsAdmin: true}}
	for _, name := range []string{"A", "B"} {
		if _, err := s.Create(ctx, grant, meta.Data{"name": name}, nil); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.Create(ctx, keep, meta.Data{"name": "stays"}, nil); err != nil {
		t.Fatal(err)
	}
	grantViews, _ := store.Views(ctx, d, "grant")
	keepViews, _ := store.Views(ctx, d, "keep")
	board := store.Dashboard{Name: "Board", Visibility: store.ViewShared, Tiles: []store.Tile{
		{ID: "T1", ViewID: grantViews[0].ID, Kind: store.TileMetric, Width: 1},
		{ID: "T2", ViewID: keepViews[0].ID, Kind: store.TileMetric, Width: 1}}}
	if err := store.SaveDashboard(ctx, d, &board); err != nil {
		t.Fatal(err)
	}

	// A lookup from another object, even an inactive one, stops it.
	lookup := keep
	lookup.Fields = append(lookup.Fields, meta.FieldDef{APIName: "grant", Label: "Grant", Type: meta.TypeReference, ReferenceTo: ptr("grant")})
	if _, err := admin.Update(ctx, lookup); err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Erase(ctx, "grant"); status(err) != http.StatusConflict {
		t.Errorf("still looked up: %v", err)
	}
	if _, err := admin.Update(ctx, keep); err != nil {
		t.Fatal(err)
	}

	erased, err := admin.Erase(ctx, "grant")
	if err != nil || erased != 2 {
		t.Fatalf("erased %d, %v", erased, err)
	}
	count := func(query string) int {
		var n int
		if err := d.Read.QueryRow(query).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	for _, table := range []string{"records", "events", "field_history", "views", "page_layouts"} {
		if n := count(`SELECT COUNT(*) FROM ` + table + ` WHERE object_api_name = 'grant'`); n != 0 {
			t.Errorf("%d rows left in %s", n, table)
		}
	}
	if count(`SELECT COUNT(*) FROM object_definitions WHERE api_name = 'grant'`) != 0 {
		t.Error("the definition is left")
	}
	if count(`SELECT COUNT(*) FROM records WHERE object_api_name = 'keep'`) != 1 {
		t.Error("another object's records went too")
	}
	if found, _ := existingIndexes(ctx, d, "grant"); len(found) != 0 {
		t.Errorf("indexes left: %v", found)
	}
	saved, _ := store.DashboardByID(ctx, d, board.ID)
	if len(saved.Tiles) != 1 || saved.Tiles[0].ID != "T2" {
		t.Errorf("tiles = %+v", saved.Tiles)
	}
	if _, err := admin.Find(ctx, "grant"); status(err) != http.StatusNotFound {
		t.Errorf("still found: %v", err)
	}
}
