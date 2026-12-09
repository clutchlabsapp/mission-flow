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
