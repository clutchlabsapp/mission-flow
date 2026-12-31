package seed

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/dbtest"
	"github.com/clutchlabsapp/mission-flow/server/internal/importer"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/migrate"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

type relationshipFixture struct {
	d        *db.DB
	s        Seeder
	service  *records.Service
	schema   meta.ObjectSchema
	ana, ben string
}

func newRelationshipFixture(t *testing.T) relationshipFixture {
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
	var adminID string
	if err := d.Read.QueryRow(`SELECT id FROM users`).Scan(&adminID); err != nil {
		t.Fatal(err)
	}
	f := relationshipFixture{d: d, s: s, service: &records.Service{DB: d, Caller: &auth.Context{UserID: adminID, IsAdmin: true}}}
	person, _ := store.Schema(ctx, d, "person")
	for _, name := range []string{"Ana", "Ben"} {
		r, err := f.service.Create(ctx, *person, meta.Data{"firstName": name, "lastName": "Diaz", "email": strings.ToLower(name) + "@example.org"}, nil)
		if err != nil {
			t.Fatal(err)
		}
		if name == "Ana" {
			f.ana = r.ID
		} else {
			f.ben = r.ID
		}
	}
	schema, _ := store.Schema(ctx, d, "relationship")
	f.schema = *schema
	return f
}

// sides are the live relationships, as "person>related:type", sorted.
func (f relationshipFixture) sides(t *testing.T) []string {
	t.Helper()
	page, err := f.service.List(context.Background(), f.schema, records.ListQuery{PageSize: 100})
	if err != nil {
		t.Fatal(err)
	}
	name := map[string]string{strings.ToUpper(f.ana): "Ana", strings.ToUpper(f.ben): "Ben"}
	var out []string
	for _, r := range page.Records {
		person, _ := r.Data["person"].(string)
		related, _ := r.Data["relatedPerson"].(string)
		kind, _ := r.Data["type"].(string)
		side := name[strings.ToUpper(person)] + ">" + name[strings.ToUpper(related)] + ":" + kind
		if end, _ := r.Data["endDate"].(string); end != "" {
			side += " until " + end
		}
		out = append(out, side)
	}
	slices.Sort(out)
	return out
}

// Saving one side of a relationship saves the other; changing or ending
// either changes both, and deleting either deletes both.
func TestARelationshipIsSavedFromBothSides(t *testing.T) {
	f := newRelationshipFixture(t)
	ctx := context.Background()
	// Ben is Ana's child.
	created, err := f.service.Create(ctx, f.schema, meta.Data{"person": f.ana, "relatedPerson": f.ben, "type": "child"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(f.sides(t), ", "); got != "Ana>Ben:child, Ben>Ana:parent" {
		t.Fatalf("sides = %s", got)
	}
	mirror, _ := created.Data["mirror"].(string)
	other, err := f.service.Get(ctx, f.schema, mirror)
	if err != nil || !strings.EqualFold(other.Data["mirror"].(string), created.ID) {
		t.Fatalf("other side = %+v %v", other.Data, err)
	}
	if other.Data["isActive"] != true {
		t.Errorf("isActive = %v", other.Data["isActive"])
	}

	// Edited from Ben's side: a guardian, and it ended.
	if _, err := f.service.Update(ctx, f.schema, mirror, meta.Data{"type": "guardian", "endDate": "2026-06-30"}, nil); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(f.sides(t), ", "); got != "Ana>Ben:ward until 2026-06-30, Ben>Ana:guardian until 2026-06-30" {
		t.Errorf("after edit = %s", got)
	}
	if again, _ := f.service.Get(ctx, f.schema, created.ID); again.Data["isActive"] != false {
		t.Errorf("isActive after an end date = %v", again.Data["isActive"])
	}

	// The mirror is the app's to set.
	if _, err := f.service.Update(ctx, f.schema, created.ID, meta.Data{"mirror": nil, "notes": "x"}, nil); err != nil {
		t.Fatal(err)
	}
	if again, _ := f.service.Get(ctx, f.schema, created.ID); !strings.EqualFold(again.Data["mirror"].(string), mirror) {
		t.Errorf("mirror was changed by a caller: %v", again.Data["mirror"])
	}

	if err := f.service.Delete(ctx, f.schema, created.ID); err != nil {
		t.Fatal(err)
	}
	if got := f.sides(t); len(got) != 0 {
		t.Errorf("after delete = %v", got)
	}
}

func TestARelationshipIsRefusedToOneselfOrTwice(t *testing.T) {
	f := newRelationshipFixture(t)
	ctx := context.Background()
	failure := func(err error) string {
		var v api.ValidationFailure
		if !asValidation(err, &v) || len(v.Errors) == 0 {
			return ""
		}
		return v.Errors[0].Message
	}
	_, err := f.service.Create(ctx, f.schema, meta.Data{"person": f.ana, "relatedPerson": f.ana, "type": "friend"}, nil)
	if got := failure(err); got != "A person cannot be related to themselves" {
		t.Errorf("to oneself: %v", err)
	}
	if _, err := f.service.Create(ctx, f.schema, meta.Data{"person": f.ana, "relatedPerson": f.ben, "type": "friend"}, nil); err != nil {
		t.Fatal(err)
	}
	for _, side := range [][2]string{{f.ana, f.ben}, {f.ben, f.ana}} {
		_, err := f.service.Create(ctx, f.schema, meta.Data{"person": side[0], "relatedPerson": side[1], "type": "friend"}, nil)
		if got := failure(err); got != "These two people already have this relationship" {
			t.Errorf("twice: %v", err)
		}
	}
	// Another type between the same two is its own pair.
	if _, err := f.service.Create(ctx, f.schema, meta.Data{"person": f.ana, "relatedPerson": f.ben, "type": "emergencyContact"}, nil); err != nil {
		t.Fatal(err)
	}
	want := "Ana>Ben:emergencyContact, Ana>Ben:friend, Ben>Ana:emergencyContactFor, Ben>Ana:friend"
	if got := strings.Join(f.sides(t), ", "); got != want {
		t.Errorf("sides = %s", got)
	}
}

// Deleting a person deletes their relationships, on both sides.
func TestDeletingAPersonDeletesTheirRelationships(t *testing.T) {
	f := newRelationshipFixture(t)
	ctx := context.Background()
	if _, err := f.service.Create(ctx, f.schema, meta.Data{"person": f.ben, "relatedPerson": f.ana, "type": "sibling"}, nil); err != nil {
		t.Fatal(err)
	}
	person, _ := store.Schema(ctx, f.d, "person")
	if err := f.service.Delete(ctx, *person, f.ana); err != nil {
		t.Fatal(err)
	}
	if got := f.sides(t); len(got) != 0 {
		t.Errorf("after deleting Ana = %v", got)
	}
}

// Both halves of an imported pair are matched up, not mirrored twice.
func TestBothHalvesOfAPairAreMatched(t *testing.T) {
	f := newRelationshipFixture(t)
	ctx := context.Background()
	// The first half as an import from before pairing left it: no mirror.
	encoded, _ := json.Marshal(meta.Data{"name": "REL-90", "person": strings.ToUpper(f.ben), "relatedPerson": strings.ToUpper(f.ana), "type": "parent"})
	id := db.NewID()
	if _, err := f.d.Write.Exec(`INSERT INTO records (id, object_api_name, data, created_at, updated_at) VALUES ($1, 'relationship', $2, $3, $3)`,
		f.d.ID(id), string(encoded), f.d.Time(timeNow())); err != nil {
		t.Fatal(err)
	}
	second, err := f.service.Create(ctx, f.schema, meta.Data{"person": f.ana, "relatedPerson": f.ben, "type": "child"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(f.sides(t), ", "); got != "Ana>Ben:child, Ben>Ana:parent" {
		t.Fatalf("sides = %s", got)
	}
	if mirror, _ := second.Data["mirror"].(string); !strings.EqualFold(mirror, id) {
		t.Errorf("mirror = %v, want the imported half %s", second.Data["mirror"], id)
	}
}

// A file holding both halves of a pair makes one pair: the second line
// fills in the other side the first one's save made, and its blank cells
// leave what the first line gave. A dry run says the same.
func TestAnImportedPairIsOnePair(t *testing.T) {
	f := newRelationshipFixture(t)
	ctx := context.Background()
	rows := [][]string{
		{"Person", "Related", "Type", "Start", "Notes"},
		{f.ana, f.ben, "child", "2020-01-01", ""},
		{f.ben, f.ana, "parent", "", "Lives with Ana"},
	}
	mapping := importer.Mapping{HasHeader: true, Columns: map[int]string{0: "person", 1: "relatedPerson", 2: "type", 3: "startDate", 4: "notes"}}
	im := importer.Importer{Service: f.service, Schema: f.schema}
	for _, dry := range []bool{true, false} {
		result, err := im.Run(ctx, rows, mapping, dry)
		if err != nil {
			t.Fatal(err)
		}
		if result.Created != 1 || result.Updated != 1 || result.Failed != 0 {
			t.Fatalf("dry run %v: %+v", dry, result)
		}
	}
	if got := strings.Join(f.sides(t), ", "); got != "Ana>Ben:child, Ben>Ana:parent" {
		t.Fatalf("sides = %s", got)
	}
	page, _ := f.service.List(ctx, f.schema, records.ListQuery{PageSize: 10})
	for _, r := range page.Records {
		if r.Data["notes"] != "Lives with Ana" || r.Data["startDate"] != "2020-01-01" {
			t.Errorf("%v: notes %v, start %v", r.Data["type"], r.Data["notes"], r.Data["startDate"])
		}
	}
}

// An install from before relationships gets the object, its list on
// Person's page and the starter profiles' access, once.
func TestUpgradeAddsRelationships(t *testing.T) {
	f := newRelationshipFixture(t)
	ctx := context.Background()
	for _, q := range []string{
		`DELETE FROM records WHERE object_api_name = 'relationship'`,
		`DELETE FROM object_definitions WHERE api_name = 'relationship'`,
		`DELETE FROM page_layouts WHERE object_api_name = 'relationship'`,
		`DELETE FROM settings WHERE name = 'starter.relationships'`,
	} {
		if _, err := f.d.Write.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	layout, _ := store.DefaultLayout(ctx, f.d, "person")
	layout.RelatedLists = slices.DeleteFunc(layout.RelatedLists, func(r meta.RelatedList) bool { return r.ChildObject == "relationship" })
	store.SaveLayout(ctx, f.d, "person", "person Layout", *layout)
	profiles, _ := store.Profiles(ctx, f.d)
	for _, p := range profiles {
		if p.Builtin == "" {
			delete(p.Permissions.Objects, "relationship")
			store.SaveProfile(ctx, f.d, &p)
		}
	}

	if err := f.s.Upgrade(ctx); err != nil {
		t.Fatal(err)
	}
	if schema, _ := store.Schema(ctx, f.d, "relationship"); schema == nil {
		t.Fatal("no relationship object")
	}
	layout, _ = store.DefaultLayout(ctx, f.d, "person")
	if !slices.ContainsFunc(layout.RelatedLists, func(r meta.RelatedList) bool { return r.ChildObject == "relationship" }) {
		t.Errorf("person related lists = %+v", layout.RelatedLists)
	}
	profiles, _ = store.Profiles(ctx, f.d)
	for _, p := range profiles {
		if p.Name == StandardProfile && !p.Permissions.Objects["relationship"].Create {
			t.Errorf("standard user permissions = %+v", p.Permissions.Objects["relationship"])
		}
	}
}

func asValidation(err error, target *api.ValidationFailure) bool { return errors.As(err, target) }

func timeNow() time.Time { return time.Now() }
