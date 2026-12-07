package events

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/cipher"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/dbtest"
	"github.com/clutchlabsapp/mission-flow/server/internal/forms"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/migrate"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

const (
	meID    = "0F8FAD5B-D9CB-469F-A165-70867728950E"
	otherID = "7C9E6679-7425-40DE-944B-E07FC1F90AE7"
)

var testCipher = &cipher.Cipher{Current: cipher.Derive("a test key that is long enough to use")}

func setup(t *testing.T) (*db.DB, map[string]meta.ObjectSchema) {
	t.Helper()
	d := dbtest.Empty(t)
	ctx := context.Background()
	if _, err := migrate.Run(ctx, d, migrate.All()); err != nil {
		t.Fatal(err)
	}
	exec := func(query string, args ...any) {
		if _, err := d.Write.ExecContext(ctx, query, args...); err != nil {
			t.Fatal(err)
		}
	}
	for api, raw := range map[string]string{
		"secret": `{"apiName":"secret","label":"Secret","labelPlural":"Secrets","nameField":"name","sharingModel":"private","fields":[
			{"apiName":"name","label":"Name","type":"text"},{"apiName":"pin","label":"PIN","type":"text","encrypted":true},
			{"apiName":"shout","label":"Shout","type":"formula","formula":"UPPER(name)"}]}`,
		"open": `{"apiName":"open","label":"Open","labelPlural":"Opens","nameField":"name","fields":[{"apiName":"name","label":"Name","type":"text"}]}`,
	} {
		exec(`INSERT INTO object_definitions (id, api_name, schema, is_active) VALUES ($1, $2, $3, $4)`, db.NewID(), api, raw, true)
	}
	for _, id := range []string{meID, otherID} {
		exec(`INSERT INTO users (id, email, password_hash, name, is_admin, is_active) VALUES ($1, $2, 'x', 'U', $3, $4)`, id, id+"@x", false, true)
	}
	list, err := store.Schemas(ctx, d)
	if err != nil {
		t.Fatal(err)
	}
	schemas := map[string]meta.ObjectSchema{}
	for _, s := range list {
		schemas[s.APIName] = s
	}
	return d, schemas
}

func person(id string) *auth.Context {
	full := meta.ObjectPermission{Create: true, Read: true, Edit: true, Delete: true}
	return &auth.Context{UserID: id, Permissions: meta.PermissionSet{
		Objects: map[string]meta.ObjectPermission{"secret": full, "open": full},
		Fields:  map[string]meta.FieldAccess{"secret.pin": meta.FieldHidden},
	}}
}

func TestTheFeedShowsWhatTheCallerCouldReadDirectly(t *testing.T) {
	d, schemas := setup(t)
	ctx := context.Background()
	writer := person(meID)
	writer.Permissions.Fields = nil
	mine := &records.Service{DB: d, Cipher: testCipher, Caller: writer}
	theirs := &records.Service{DB: d, Cipher: testCipher, Caller: person(otherID)}
	created, err := mine.Create(ctx, schemas["secret"], meta.Data{"name": "mine", "pin": "1"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := theirs.Create(ctx, schemas["secret"], meta.Data{"name": "theirs"}, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := mine.Update(ctx, schemas["secret"], created.ID, meta.Data{"name": "renamed"}, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := theirs.Create(ctx, schemas["open"], meta.Data{"name": "public"}, nil); err != nil {
		t.Fatal(err)
	}

	feed := Feed{DB: d, Cipher: testCipher, Caller: person(meID)}
	page, err := feed.Read(ctx, Query{})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Events) != 3 || page.Cursor != 4 || page.HasMore {
		t.Fatalf("page = %+v", page)
	}
	first, update := page.Events[0], page.Events[1]
	if first.Type != "created" || first.Data["shout"] != "MINE" || first.ActorKind != "user" || *first.ActorID != meID {
		t.Errorf("created = %+v", first)
	}
	if _, shown := first.Data["pin"]; shown {
		t.Error("a hidden field was in the feed")
	}
	if update.Type != "updated" || update.Prior["name"] != "mine" || len(update.Prior) != 1 {
		t.Errorf("update = %+v", update)
	}

	admin := Feed{DB: d, Cipher: testCipher, Caller: &auth.Context{UserID: meID, IsAdmin: true}}
	page, _ = admin.Read(ctx, Query{Limit: 2})
	if len(page.Events) != 2 || !page.HasMore || page.Cursor != 2 || page.Events[0].Data["pin"] != "1" {
		t.Errorf("first page = %+v", page)
	}
	page, _ = admin.Read(ctx, Query{After: page.Cursor, Objects: []string{"open"}})
	if len(page.Events) != 1 || page.Events[0].Object != "open" || page.Cursor != 4 {
		t.Errorf("filtered = %+v", page)
	}
	page, _ = admin.Read(ctx, Query{Types: []string{"updated"}})
	if len(page.Events) != 1 {
		t.Errorf("by type = %+v", page)
	}

	lagging := Feed{DB: d, Cipher: testCipher, Caller: admin.Caller, Lag: time.Hour}
	if page, _ := lagging.Read(ctx, Query{}); len(page.Events) != 0 {
		t.Error("events inside the lag window were read")
	}
	if cursor, _ := lagging.Cursor(ctx); cursor != 0 {
		t.Errorf("lagging cursor = %d", cursor)
	}
	if cursor, _ := admin.Cursor(ctx); cursor != 4 {
		t.Errorf("cursor = %d", cursor)
	}
}

func TestPruneDropsEventsPastRetention(t *testing.T) {
	d, _ := setup(t)
	ctx := context.Background()
	for _, age := range []time.Duration{0, 8 * 24 * time.Hour} {
		if _, err := d.Write.ExecContext(ctx, `INSERT INTO events (occurred_at, object_api_name, type, record_id, actor_kind, data)
			VALUES ($1, 'open', 'created', $2, 'user', '{}')`, d.Time(time.Now().Add(-age)), db.NewID()); err != nil {
			t.Fatal(err)
		}
	}
	if n, err := Prune(ctx, d, 7); err != nil || n != 1 {
		t.Errorf("pruned %d, %v", n, err)
	}
}

func TestFormEntriesReachOnlyAdministrators(t *testing.T) {
	d, _ := setup(t)
	ctx := context.Background()
	var definition forms.Definition
	json.Unmarshal([]byte(`{"title":"T","sections":[{"fields":[{"apiName":"name","label":"Name","type":"text"}]}]}`), &definition)
	form := forms.Form{Name: "T", Slug: "tee", IsActive: true, Definition: definition}
	if err := forms.Save(ctx, d, &form); err != nil {
		t.Fatal(err)
	}
	entry, err := forms.Submit(ctx, d, form, meta.Data{"name": "Ann"})
	if err != nil {
		t.Fatal(err)
	}
	if err := forms.SetStatus(ctx, d, form, &entry, "Done", auth.Actor{Kind: auth.ActorSystem}); err != nil {
		t.Fatal(err)
	}

	page, err := Feed{DB: d, Cipher: testCipher, Caller: person(meID)}.Read(ctx, Query{})
	if err != nil || len(page.Events) != 0 || page.Cursor != 2 {
		t.Fatalf("a user saw entries: %+v %v", page, err)
	}
	admin := Feed{DB: d, Cipher: testCipher, Caller: &auth.Context{UserID: meID, IsAdmin: true}}
	page, err = admin.Read(ctx, Query{Objects: []string{forms.EventObject}})
	if err != nil || len(page.Events) != 2 {
		t.Fatalf("%+v %v", page, err)
	}
	created, moved := page.Events[0], page.Events[1]
	answers, _ := created.Data["answers"].(map[string]any)
	if created.Type != "created" || created.ActorKind != "guest" || created.RecordID != entry.ID ||
		created.Data["form"] != "tee" || answers["name"] != "Ann" {
		t.Errorf("created = %+v", created)
	}
	if moved.Type != "updated" || moved.Data["status"] != "Done" || moved.Prior["status"] != "New" {
		t.Errorf("moved = %+v", moved)
	}
}
