package app

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/config"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/email"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/seed"
)

// Every email that goes out is logged as an Interaction on the person it
// went to.
func TestSentEmailsAreLoggedOnThePerson(t *testing.T) {
	ctx := context.Background()
	a := testApp(t, config.Config{})
	if _, err := (seed.Seeder{DB: a.DB, Cipher: a.Cipher, Log: a.Log}).Run(ctx,
		seed.Admin{Email: "admin@example.org", Password: "a long enough password"}, false); err != nil {
		t.Fatal(err)
	}
	service := a.newRecordService(&auth.Context{IsAdmin: true})
	schemas, err := service.Schemas(ctx)
	if err != nil {
		t.Fatal(err)
	}
	create := func(object string, data meta.Data) string {
		t.Helper()
		record, err := service.Create(ctx, schemas[object], data, nil)
		if err != nil {
			t.Fatal(err)
		}
		return record.ID
	}
	var admin string
	a.DB.Read.QueryRow(`SELECT id FROM users`).Scan(&admin)
	service.Caller.UserID = admin
	grace := create("person", meta.Data{"firstName": "Grace", "lastName": "Hopper", "email": "Grace@Example.org"})
	group := create("group", meta.Data{"name": "Hopper Family", "type": "family"})

	sent := time.Date(2026, 3, 4, 15, 0, 0, 0, time.Local)
	text := func(s string) *string { return &s }
	for _, m := range []email.Message{
		// From Grace's record, by a person.
		{ID: "1", ToAddress: "grace@example.org", Subject: "Hello", Body: "Hi Grace",
			ObjectAPIName: text("person"), RecordID: &grace, CreatedBy: &admin, SentAt: &sent},
		// A form's confirmation: found by her address, in any case.
		{ID: "2", ToAddress: "GRACE@example.org", Subject: "We received your entry", Body: "Thanks", SentAt: &sent,
			FormID: text("00000000-0000-0000-0000-000000000001")},
		// From a group, to someone who is not a person here.
		{ID: "3", ToAddress: "office@example.org", Subject: "Your family", Body: "News",
			ObjectAPIName: text("group"), RecordID: &group, CreatedBy: &admin, SentAt: &sent},
		// A test to an unknown address: nobody to log it on.
		{ID: "4", ToAddress: "nobody@example.org", Subject: "Test", Body: "Test", CreatedBy: &admin, SentAt: &sent},
	} {
		if err := a.logEmailInteraction(ctx, m); err != nil {
			t.Fatalf("message %s: %v", m.ID, err)
		}
	}

	rows, err := a.DB.Read.Query(`SELECT id FROM records WHERE object_api_name = 'interaction' ORDER BY created_at`)
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for rows.Next() {
		var id db.NullID
		rows.Scan(&id)
		ids = append(ids, id.ID)
	}
	rows.Close()
	var logged []meta.Data
	for _, id := range ids {
		record, err := service.Get(ctx, schemas["interaction"], id)
		if err != nil {
			t.Fatal(err)
		}
		if record.OwnerID == nil || !strings.EqualFold(*record.OwnerID, admin) {
			t.Errorf("owned by %v", record.OwnerID)
		}
		logged = append(logged, record.Data)
	}
	if len(logged) != 3 {
		t.Fatalf("logged %d interactions: %+v", len(logged), logged)
	}
	first := logged[0]
	if first["person"] != grace || first["type"] != "email" || first["subject"] != "Hello" ||
		first["interactionDate"] != "2026-03-04" || first["summary"] != "To grace@example.org\n\nHi Grace" {
		t.Errorf("from her record: %+v", first)
	}
	if logged[1]["person"] != grace || logged[1]["subject"] != "We received your entry" {
		t.Errorf("the confirmation: %+v", logged[1])
	}
	if logged[2]["group"] != group || logged[2]["person"] != nil {
		t.Errorf("from the group: %+v", logged[2])
	}
}
