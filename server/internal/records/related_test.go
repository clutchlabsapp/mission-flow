package records

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/cipher"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/testdb"
)

var testCipher = &cipher.Cipher{Current: cipher.Derive("a test key that is long enough to use")}

var relatedSchemas = map[string]meta.ObjectSchema{
	"contact": {APIName: "contact", NameField: "name", SharingModel: meta.SharingPublicRead, Fields: []meta.FieldDef{
		{APIName: "name", Type: meta.TypeText},
		{APIName: "account", Type: meta.TypeReference, ReferenceTo: ptr("account")},
	}},
	"account": {APIName: "account", NameField: "name", SharingModel: meta.SharingPrivate, Fields: []meta.FieldDef{
		{APIName: "name", Type: meta.TypeText},
		{APIName: "secret", Type: meta.TypeText, Encrypted: true},
		{APIName: "hidden", Type: meta.TypeText},
		{APIName: "parent", Type: meta.TypeReference, ReferenceTo: ptr("account")},
	}},
}

func insertRecord(t *testing.T, d *db.DB, object string, owner *string, data meta.Data, deleted bool) string {
	t.Helper()
	sealed, err := testCipher.SealRecord(data, relatedSchemas[object])
	if err != nil {
		t.Fatal(err)
	}
	encoded, _ := json.Marshal(sealed)
	id := db.NewID()
	var deletedAt any
	if deleted {
		deletedAt = d.Time(time.Now())
	}
	var ownerArg any
	if owner != nil {
		ownerArg = *owner
	}
	exec(t, d, `INSERT INTO users (id, email, password_hash, name, is_admin, is_active) VALUES ($1, $2, 'x', 'U', FALSE, TRUE) ON CONFLICT DO NOTHING`,
		"00000000-0000-0000-0000-00000000000A", "u@example.org")
	exec(t, d, `INSERT INTO records (id, object_api_name, data, owner_id, deleted_at) VALUES ($1, $2, $3, $4, $5)`,
		id, object, string(encoded), ownerArg, deletedAt)
	return id
}

func TestResolverFollowsLookupsWithinTheCallersAccess(t *testing.T) {
	d := testdb.Migrated(t)
	me := "00000000-0000-0000-0000-00000000000A"
	parent := insertRecord(t, d, "account", &me, meta.Data{"name": "Parent Co"}, false)
	mine := insertRecord(t, d, "account", &me, meta.Data{"name": "Mine", "secret": "s3", "hidden": "h", "parent": parent}, false)
	theirs := insertRecord(t, d, "account", nil, meta.Data{"name": "Theirs"}, false)
	gone := insertRecord(t, d, "account", &me, meta.Data{"name": "Gone"}, true)

	paths := []string{"account.name", "account.secret", "account.hidden", "account.parent.name"}
	contacts := []Stored{
		{ID: "C1", Data: meta.Data{"account": mine}},
		{ID: "C2", Data: meta.Data{"account": theirs}},
		{ID: "C3", Data: meta.Data{"account": gone}},
		{ID: "C4", Data: meta.Data{}},
	}
	user := &auth.Context{UserID: me, Permissions: meta.PermissionSet{
		Objects: map[string]meta.ObjectPermission{"contact": {Read: true}, "account": {Read: true}},
		Fields:  map[string]meta.FieldAccess{"account.hidden": meta.FieldHidden},
	}}
	r := Resolver{DB: d.Read, Flavor: d.Flavor, Cipher: testCipher, Caller: user, Schemas: relatedSchemas}
	got, err := r.Resolve(context.Background(), paths, relatedSchemas["contact"], contacts)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]map[string]any{
		"C1": {"account.name": "Mine", "account.secret": "s3", "account.parent.name": "Parent Co"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("resolved = %#v", got)
	}

	admin := &auth.Context{UserID: "someone", IsAdmin: true}
	r.Caller = admin
	got, err = r.Resolve(context.Background(), []string{"account.name"}, relatedSchemas["contact"], contacts[1:2])
	if err != nil || got["C2"]["account.name"] != "Theirs" {
		t.Errorf("admin sees = %#v, %v", got, err)
	}
	user.Permissions.Objects["account"] = meta.ObjectPermission{}
	r.Caller = user
	got, _ = r.Resolve(context.Background(), []string{"account.name"}, relatedSchemas["contact"], contacts[:1])
	if len(got) != 0 {
		t.Errorf("without read access = %#v", got)
	}
}
