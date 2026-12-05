package records

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
)

const (
	meID    = "0F8FAD5B-D9CB-469F-A165-70867728950E"
	otherID = "7C9E6679-7425-40DE-944B-E07FC1F90AE7"
)

// fixture is a small CRM: private accounts, public contacts that look up
// an account, and a formula reading through that lookup.
type fixture struct {
	d                *db.DB
	schemas          map[string]meta.ObjectSchema
	mine, theirs     string
	toMine, toTheirs string
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	d := testDB(t)
	f := &fixture{d: d, schemas: map[string]meta.ObjectSchema{}}
	for _, raw := range []string{
		`{"apiName":"note","label":"Note","labelPlural":"Notes","nameField":"title","sharingModel":"publicReadWrite","fields":[
			{"apiName":"title","label":"Title","type":"text"},
			{"apiName":"account","label":"Account","type":"reference","referenceTo":"account"}]}`,
		`{"apiName":"task","label":"Task","labelPlural":"Tasks","nameField":"title","sharingModel":"publicReadWrite","fields":[
			{"apiName":"title","label":"Title","type":"text"},
			{"apiName":"contact","label":"Contact","type":"reference","referenceTo":"contact","deleteConstraint":"restrict"}]}`,
		`{"apiName":"account","label":"Account","labelPlural":"Accounts","nameField":"name","sharingModel":"private","fields":[
			{"apiName":"name","label":"Name","type":"text","required":true},
			{"apiName":"tier","label":"Tier","type":"text"},
			{"apiName":"pin","label":"PIN","type":"text","encrypted":true},
			{"apiName":"parent","label":"Parent","type":"reference","referenceTo":"account","deleteConstraint":"cascade"}]}`,
		`{"apiName":"contact","label":"Contact","labelPlural":"Contacts","nameField":"name","sharingModel":"publicRead","fields":[
			{"apiName":"name","label":"Name","type":"text","required":true},
			{"apiName":"account","label":"Account","type":"reference","referenceTo":"account","deleteConstraint":"cascade"},
			{"apiName":"accountName","label":"Account name","type":"formula","formula":"account.name","formulaReturnType":"text"}]}`,
	} {
		var schema meta.ObjectSchema
		if err := json.Unmarshal([]byte(raw), &schema); err != nil {
			t.Fatal(err)
		}
		f.schemas[schema.APIName] = schema
		exec(t, d, `INSERT INTO object_definitions (id, api_name, schema, is_active) VALUES ($1, $2, $3, $4)`,
			db.NewID(), schema.APIName, raw, true)
	}
	for id, name := range map[string]string{meID: "Me", otherID: "Other"} {
		exec(t, d, `INSERT INTO users (id, email, password_hash, name, is_admin, is_active) VALUES ($1, $2, 'x', $3, $4, $5)`,
			id, name+"@example.org", name, false, true)
	}
	f.mine = f.insert(t, "account", meID, meta.Data{"name": "Acme", "tier": "gold", "pin": "1234"}, 1)
	f.theirs = f.insert(t, "account", otherID, meta.Data{"name": "Globex", "tier": "silver"}, 2)
	f.toMine = f.insert(t, "contact", otherID, meta.Data{"name": "Ann", "account": f.mine}, 3)
	f.toTheirs = f.insert(t, "contact", meID, meta.Data{"name": "Bob", "account": f.theirs}, 4)
	return f
}

func (f *fixture) insert(t *testing.T, object, owner string, data meta.Data, minute int) string {
	t.Helper()
	sealed, err := testCipher.SealRecord(data, f.schemas[object])
	if err != nil {
		t.Fatal(err)
	}
	encoded, _ := json.Marshal(sealed)
	id := db.NewID()
	at := f.d.Time(time.Date(2026, 1, 1, 0, minute, 0, 0, time.UTC))
	exec(t, f.d, `INSERT INTO records (id, object_api_name, data, owner_id, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $5)`,
		id, object, string(encoded), owner, at)
	return id
}

// as is a service for a standard user who may read and edit both objects
// but not see accounts' tiers.
func (f *fixture) as(userID string, perms map[string]meta.ObjectPermission) *Service {
	if perms == nil {
		full := meta.ObjectPermission{Create: true, Read: true, Edit: true, Delete: true}
		perms = map[string]meta.ObjectPermission{"account": full, "contact": full, "note": full, "task": full}
	}
	caller := &auth.Context{UserID: userID, Name: "Me", Permissions: meta.PermissionSet{
		Objects: perms,
		Fields:  map[string]meta.FieldAccess{"account.tier": meta.FieldHidden},
	}}
	return &Service{DB: f.d, Cipher: testCipher, Caller: caller}
}

func status(err error) int {
	var abort api.Abort
	if errors.As(err, &abort) {
		return abort.Status
	}
	return 0
}

func TestListShowsOnlyWhatTheCallerMaySee(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	s := f.as(meID, nil)
	accounts, err := s.List(ctx, f.schemas["account"], ListQuery{})
	if err != nil {
		t.Fatal(err)
	}
	if accounts.Total != 1 || len(accounts.Records) != 1 || accounts.Records[0].ID != f.mine {
		t.Fatalf("accounts = %+v", accounts)
	}
	acme := accounts.Records[0]
	if _, shown := acme.Data["tier"]; shown || acme.Data["pin"] != "1234" || acme.Data["name"] != "Acme" {
		t.Errorf("data = %v", acme.Data)
	}
	if acme.OwnerName == nil || *acme.OwnerName != "Me" || !acme.CanEdit || !acme.CanDelete {
		t.Errorf("account = %+v", acme)
	}

	contacts, err := s.List(ctx, f.schemas["contact"], ListQuery{SortField: "name"})
	if err != nil {
		t.Fatal(err)
	}
	if contacts.Total != 2 || contacts.Records[0].Data["name"] != "Ann" {
		t.Fatalf("contacts = %+v", contacts)
	}
	ann, bob := contacts.Records[0], contacts.Records[1]
	if ann.Data["accountName"] != "Acme" || ann.References["account"] != (Ref{ID: f.mine, Label: "Acme"}) {
		t.Errorf("ann = %+v", ann)
	}
	// Bob's account is private to someone else: neither its name nor the
	// formula reading it may give it away.
	if bob.Data["accountName"] != nil || bob.References["account"] != (Ref{ID: f.theirs, Label: f.theirs}) {
		t.Errorf("bob = %+v", bob)
	}
	if ann.CanEdit || ann.CanDelete || !bob.CanDelete {
		t.Error("only owners edit and delete on a public read object")
	}
}

func TestListPagesSearchesAndFilters(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	s := f.as(meID, nil)
	page, err := s.List(ctx, f.schemas["contact"], ListQuery{Page: 2, PageSize: 1, SortField: "name", SortDirection: meta.Desc})
	if err != nil || page.Total != 2 || len(page.Records) != 1 || page.Records[0].Data["name"] != "Ann" || page.Page != 2 {
		t.Errorf("page = %+v, %v", page, err)
	}
	page, err = s.List(ctx, f.schemas["contact"], ListQuery{Search: "bo"})
	if err != nil || page.Total != 1 || page.Records[0].Data["name"] != "Bob" {
		t.Errorf("search = %+v, %v", page, err)
	}
	page, err = s.List(ctx, f.schemas["contact"], ListQuery{
		Filters:     []meta.ViewFilter{{Field: "name", Op: meta.OpEq, Value: "Ann"}, {Field: "name", Op: meta.OpEq, Value: "Bob"}},
		FilterLogic: "1 OR 2", PageSize: 9999})
	if err != nil || page.Total != 2 || page.PageSize != MaxPageSize {
		t.Errorf("filters = %+v, %v", page, err)
	}
	if n, err := s.Count(ctx, f.schemas["account"], ListQuery{}); err != nil || n != 1 {
		t.Errorf("count = %d, %v", n, err)
	}
}

func TestGetChecksObjectRecordAndExistence(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	s := f.as(meID, nil)
	if r, err := s.Get(ctx, f.schemas["account"], f.mine); err != nil || r.Data["name"] != "Acme" {
		t.Errorf("own account = %+v, %v", r, err)
	}
	if _, err := s.Get(ctx, f.schemas["account"], f.theirs); status(err) != http.StatusForbidden {
		t.Errorf("their account: %v", err)
	}
	for _, id := range []string{db.NewID(), "nope", f.toMine} {
		if _, err := s.Get(ctx, f.schemas["account"], id); status(err) != http.StatusNotFound {
			t.Errorf("%s: %v", id, err)
		}
	}
	noAccess := f.as(meID, map[string]meta.ObjectPermission{})
	if _, err := noAccess.Get(ctx, f.schemas["account"], f.mine); status(err) != http.StatusForbidden {
		t.Errorf("without read: %v", err)
	}
	admin := &Service{DB: f.d, Cipher: testCipher, Caller: &auth.Context{UserID: otherID, IsAdmin: true}}
	if r, err := admin.Get(ctx, f.schemas["account"], f.mine); err != nil || r.Data["tier"] != "gold" {
		t.Errorf("admin = %+v, %v", r, err)
	}
}

// A guest's record is owned by the user they act for, but nobody created
// it: logs name a guest.
func TestAGuestCreatesRecordsAsAGuest(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	s := f.as(meID, map[string]meta.ObjectPermission{"note": {Create: true}})
	s.Caller.Guest = true
	id, err := s.CreateIn(ctx, f.d.Write, f.schemas["note"], meta.Data{"title": "Hello"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	var owner, createdBy db.NullID
	if err := f.d.Read.QueryRow(`SELECT owner_id, created_by FROM records WHERE id = $1`, f.d.ID(id)).Scan(&owner, &createdBy); err != nil {
		t.Fatal(err)
	}
	if owner.ID != meID || createdBy.Valid {
		t.Errorf("owner %v, created by %v", owner, createdBy)
	}
	var kind string
	var actor db.NullID
	if err := f.d.Read.QueryRow(`SELECT actor_kind, actor_id FROM events WHERE record_id = $1`, f.d.ID(id)).Scan(&kind, &actor); err != nil {
		t.Fatal(err)
	}
	if kind != "guest" || actor.Valid {
		t.Errorf("logged as %s %v", kind, actor)
	}
}
