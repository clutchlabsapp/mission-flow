package objects

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/cipher"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/dbtest"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// Shaping objects is all or nothing: whatever call to the database fails,
// the change is refused and nothing of it is kept.
func TestShapingObjectsIsAllOrNothing(t *testing.T) {
	d := migrated(t)
	ctx := context.Background()
	key := &cipher.Cipher{Current: cipher.Derive("a key that is long enough to be used")}
	admin := func(d *db.DB) Admin { return Admin{DB: d, Cipher: key, Log: quiet} }
	group := store.Group{Name: "Team", Users: []string{adminID}}
	if err := store.SaveGroup(ctx, d, &group); err != nil {
		t.Fatal(err)
	}
	person := meta.ObjectSchema{APIName: "person", Label: "Person", LabelPlural: "People", NameField: "name",
		SharingModel: meta.SharingPrivate, Fields: []meta.FieldDef{{APIName: "name", Label: "Name", Type: meta.TypeText, Unique: true},
			{APIName: "note", Label: "Note", Type: meta.TypeText}}}
	gift := meta.ObjectSchema{APIName: "gift", Label: "Gift", LabelPlural: "Gifts", NameField: "name",
		SharingModel: meta.SharingPublicRead, Fields: []meta.FieldDef{{APIName: "name", Label: "Name", Type: meta.TypeText, Indexed: true},
			{APIName: "amount", Label: "Amount", Type: meta.TypeCurrency},
			{APIName: "secret", Label: "Secret", Type: meta.TypeText},
			{APIName: "person", Label: "Person", Type: meta.TypeReference, ReferenceTo: ptr("person")}}}
	pledge := gift
	pledge.APIName, pledge.Label, pledge.LabelPlural = "pledge", "Pledge", "Pledges"
	old := meta.ObjectSchema{APIName: "old", Label: "Old", LabelPlural: "Olds", NameField: "name",
		SharingModel: meta.SharingPublicRead, Fields: []meta.FieldDef{{APIName: "name", Label: "Name", Type: meta.TypeText, Unique: true}}}
	for _, schema := range []meta.ObjectSchema{person, gift, old} {
		if err := admin(d).Create(ctx, schema); err != nil {
			t.Fatal(err)
		}
	}
	if err := store.SaveLayout(ctx, d, "person", "Person Layout", meta.LayoutDef{Sections: []meta.LayoutSection{{Label: "All", Columns: 2,
		Fields: []meta.LayoutFieldRef{{FieldAPIName: "name"}}}}}); err != nil {
		t.Fatal(err)
	}
	s := &records.Service{DB: d, Cipher: key, Caller: &auth.Context{UserID: adminID, IsAdmin: true}}
	made, err := s.Create(ctx, gift, meta.Data{"name": "A", "secret": "s"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Update(ctx, gift, made.ID, meta.Data{"secret": "t"}, nil); err != nil {
		t.Fatal(err)
	}
	views, err := store.Views(ctx, d, "gift")
	if err != nil {
		t.Fatal(err)
	}
	board := store.Dashboard{Name: "Board", Visibility: store.ViewShared, Tiles: []store.Tile{{ID: "T", ViewID: views[0].ID, Kind: store.TileMetric, Width: 1}}}
	if err := store.SaveDashboard(ctx, d, &board); err != nil {
		t.Fatal(err)
	}
	if err := admin(d).Deactivate(ctx, "old"); err != nil {
		t.Fatal(err)
	}

	shared := person
	shared.Fields = append(append([]meta.FieldDef{}, person.Fields...), meta.FieldDef{APIName: "given", Label: "Given", Type: meta.TypeRollup,
		Rollup: &meta.RollupDef{Object: "gift", Via: "person", Function: meta.AggSum, Field: ptr("amount")}})
	shared.AccessRules = []meta.AccessRule{{APIName: "team", Label: "Team", Groups: []string{group.ID}, Access: meta.AccessRead, Active: true}}
	sealed := gift
	sealed.Fields = append([]meta.FieldDef{}, gift.Fields...)
	sealed.Fields[2].Encrypted = true
	donor := shared
	donor.APIName = "donor"
	donor.Fields = append(append([]meta.FieldDef{}, person.Fields...), meta.FieldDef{APIName: "sponsor", Label: "Sponsor", Type: meta.TypeReference, ReferenceTo: ptr("donor")},
		meta.FieldDef{APIName: "code", Label: "Code", Type: meta.TypeText, Encrypted: true},
		meta.FieldDef{APIName: "sponsors", Label: "Sponsors", Type: meta.TypeRollup, Rollup: &meta.RollupDef{Object: "donor", Via: "sponsor", Function: meta.AggCount}})

	thanked := gift
	thanked.Fields = append(append([]meta.FieldDef{}, gift.Fields...), meta.FieldDef{APIName: "thanks", Label: "Thanks", Type: meta.TypeReference, ReferenceTo: ptr("person")})

	sweep := func(d *db.DB, all map[string]func(a Admin) error) {
		t.Helper()
		snapshot := dbtest.Take(t, d)
		for name, work := range all {
			snapshot.SweepNew(t, dbtest.SweepOptions{Name: name, MaySwallow: []string{"CREATE INDEX", "DROP INDEX", "sqlite_master"}},
				func(d *db.DB) dbtest.Outcome { return dbtest.Outcome{Failed: work(admin(d)) != nil} })
		}
	}
	erase := func(name string) func(a Admin) error {
		return func(a Admin) error { _, err := a.Erase(ctx, name); return err }
	}
	update := func(schema meta.ObjectSchema) func(a Admin) error {
		return func(a Admin) error { _, err := a.Update(ctx, schema); return err }
	}
	sweep(d, map[string]func(a Admin) error{
		"listing objects":            func(a Admin) error { _, err := a.List(ctx); return err },
		"creating":                   func(a Admin) error { return a.Create(ctx, pledge) },
		"creating with a roll-up":    func(a Admin) error { return a.Create(ctx, donor) },
		"adding a roll-up and rule":  update(shared),
		"adding a lookup":            update(thanked),
		"encrypting":                 update(sealed),
		"deactivating":               func(a Admin) error { return a.Deactivate(ctx, "gift") },
		"erasing":                    erase("gift"),
		"restoring":                  func(a Admin) error { _, err := a.Restore(ctx, old); return err },
		"rebuilding indexes":         func(a Admin) error { _, err := a.Reindex(ctx, "gift"); return err },
		"rebuilding indexes, unused": func(a Admin) error { _, err := a.Reindex(ctx, "old"); return err },
	})
	if _, err := admin(d).Update(ctx, sealed); err != nil {
		t.Fatal(err)
	}
	sweep(d, map[string]func(a Admin) error{"decrypting": update(gift)})

	// An object that can't be saved again stays out of use.
	bad := old
	bad.Fields = nil
	if _, err := admin(d).Restore(ctx, bad); err == nil {
		t.Error("restored an object with no fields")
	}
	if found, err := admin(d).Find(ctx, "old"); err != nil || found.IsActive {
		t.Errorf("active: %v, %v", found.IsActive, err)
	}
	if _, err := admin(d).Reindex(ctx, "nothing"); err == nil {
		t.Error("indexed an object that isn't there")
	}
}

// Encrypting stops at the first value it can't do, wherever that is, so
// the caller's transaction undoes the rest.
func TestEncryptingStopsAtTheFirstFailure(t *testing.T) {
	d := migrated(t)
	ctx := context.Background()
	schema := meta.ObjectSchema{APIName: "gift", Label: "Gift", LabelPlural: "Gifts", NameField: "name",
		SharingModel: meta.SharingPublicRead, Fields: []meta.FieldDef{{APIName: "name", Label: "Name", Type: meta.TypeText, TrackHistory: ptr(true)}}}
	if err := (Admin{DB: d, Cipher: &cipher.Cipher{}, Log: quiet}).Create(ctx, schema); err != nil {
		t.Fatal(err)
	}
	s := &records.Service{DB: d, Cipher: &cipher.Cipher{}, Caller: &auth.Context{UserID: adminID, IsAdmin: true}}
	made, err := s.Create(ctx, schema, meta.Data{"name": "A"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Update(ctx, schema, made.ID, meta.Data{"name": "B"}, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Write.Exec(`INSERT INTO events (occurred_at, object_api_name, type, record_id, actor_kind, data, prior) VALUES ($1, 'torn', 'updated', $2, 'user', '{}', '7')`,
		d.Time(time.Now()), d.ID(made.ID)); err != nil {
		t.Fatal(err)
	}
	torn := schema
	torn.APIName = "torn"
	if _, err := (Encryption{DB: d.Write, Flavor: d.Flavor, Cipher: &cipher.Cipher{}}).Decrypt(ctx, torn, []string{"name"}); err == nil {
		t.Error("passed over a line of the change feed it can't read")
	}
	before := stored(t, d)
	stop := errors.New("stop")
	places := 0
	for at := 1; ; at++ {
		calls := 0
		err := d.InTx(ctx, func(d *db.DB) error {
			_, err := Encryption{DB: d.Write, Flavor: d.Flavor}.rewrite(ctx, schema, []string{"name"}, func(value any, _ string) (any, error) {
				if calls++; calls == at {
					return nil, stop
				}
				return "changed", nil
			})
			return err
		})
		if err == nil {
			break
		}
		places++
		if !errors.Is(err, stop) || stored(t, d) != before {
			t.Fatalf("at value %d: %v", at, err)
		}
	}
	// The record, two events with one earlier value, and its history.
	if places < 6 {
		t.Errorf("only %d values were reached", places)
	}
}

func TestRulesNeedNamesThatWork(t *testing.T) {
	schema := account()
	schema.ValidationRules = []meta.ValidationRule{{APIName: "not a name", Label: "R", Condition: "TRUE", ErrorMessage: "no"}}
	if err := Validate(schema, nil, nil); err == nil {
		t.Error("took a validation rule with spaces in its name")
	}
	shared := sharedAccount()
	shared.AccessRules[0].APIName = "not a name"
	if err := Validate(shared, nil, nil); err == nil {
		t.Error("took an access rule with spaces in its name")
	}
	if err := Validate(sharedAccount(meta.ViewFilter{Field: "name", Op: "near", Value: "x"}), nil, nil); err == nil {
		t.Error("took a filter that compares in no known way")
	}
}

func TestAnObjectThatMakesNoSenseIsNotMade(t *testing.T) {
	d := migrated(t)
	admin := Admin{DB: d, Cipher: &cipher.Cipher{}, Log: quiet}
	if err := admin.Create(context.Background(), meta.ObjectSchema{APIName: "thing", Label: "Thing", LabelPlural: "Things", NameField: "nope"}); err == nil {
		t.Error("made an object named by a field it doesn't have")
	}
}
