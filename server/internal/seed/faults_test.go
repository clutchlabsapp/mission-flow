package seed

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"slices"
	"testing"

	"golang.org/x/crypto/bcrypt"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/dbtest"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/migrate"
	"github.com/clutchlabsapp/mission-flow/server/internal/must"
	"github.com/clutchlabsapp/mission-flow/server/internal/objects"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

func seeder(d *db.DB) Seeder {
	return Seeder{DB: d, Log: slog.New(slog.NewTextHandler(io.Discard, nil))}
}

// Loading the starter data can be interrupted anywhere, and running it again
// adds the rest.
func TestInterruptedSeedingIsFinishedByTheNextRun(t *testing.T) {
	ctx := context.Background()
	d := dbtest.Empty(t)
	if _, err := migrate.Run(ctx, d, migrate.All()); err != nil {
		t.Fatal(err)
	}
	for name, load := range map[string]func(d *db.DB) error{
		"seeding": func(d *db.DB) error {
			_, err := seeder(d).Run(ctx, Admin{Email: "boss@example.org", Password: "a long password"}, true)
			return err
		},
		"seeding without an administrator": func(d *db.DB) error { return seeder(d).Unclaimed(ctx) },
	} {
		dbtest.Take(t, d).SweepNew(t, dbtest.SweepOptions{
			Name:       name,
			MaySwallow: []string{"CREATE INDEX", "sqlite_master"},
			Finish: func(d *db.DB) string {
				if err := load(d); err != nil {
					return err.Error()
				}
				schemas, err := store.Schemas(ctx, d)
				if err != nil || len(schemas) != len(Objects()) {
					return "starter objects are missing"
				}
				layouts, err := store.Layouts(ctx, d)
				if err != nil || len(layouts) != len(Layouts()) {
					return "starter layouts are missing"
				}
				profiles, err := store.Profiles(ctx, d)
				if err != nil || len(profiles) != len(Profiles())+1 {
					return "starter profiles are missing"
				}
				return ""
			},
		}, func(d *db.DB) dbtest.Outcome { return dbtest.Outcome{Failed: load(d) != nil} })
	}
}

// Work each start does on an existing install either happens or doesn't: a
// starter field is never added without its place on the layout, nor a
// password replaced without anyone being told the new one.
func TestStartupUpdatesAreAllOrNothing(t *testing.T) {
	ctx := context.Background()
	d := dbtest.Empty(t)
	if _, err := migrate.Run(ctx, d, migrate.All()); err != nil {
		t.Fatal(err)
	}
	if _, err := seeder(d).Run(ctx, Admin{Email: "boss@example.org", Password: "a long password"}, true); err != nil {
		t.Fatal(err)
	}
	schema, _ := store.Schema(ctx, d, "person")
	schema.Fields = slices.DeleteFunc(schema.Fields, func(f meta.FieldDef) bool { return f.APIName == "pronouns" })
	if _, err := (objects.Admin{DB: d, Log: seeder(d).Log}).Update(ctx, *schema); err != nil {
		t.Fatal(err)
	}
	// And from before the country list, with a country typed in.
	group, _ := store.Schema(ctx, d, "group")
	for i := range group.Fields {
		if group.Fields[i].APIName == "country" {
			group.Fields[i] = meta.FieldDef{APIName: "country", Label: "Country", Type: meta.TypeText}
		}
	}
	if _, err := d.Write.Exec(`UPDATE object_definitions SET schema = $1 WHERE api_name = 'group'`, string(must.Get(json.Marshal(group)))); err != nil {
		t.Fatal(err)
	}
	var owner string
	if err := d.Read.QueryRow(`SELECT id FROM users`).Scan(&owner); err != nil {
		t.Fatal(err)
	}
	if _, err := (&records.Service{DB: d, Caller: &auth.Context{UserID: owner, IsAdmin: true}}).Create(ctx, *group, meta.Data{"name": "Chens", "type": "family", "country": "USA"}, nil); err != nil {
		t.Fatal(err)
	}
	banned, _ := bcrypt.GenerateFromPassword([]byte(auth.BannedPasswords[0]), bcrypt.MinCost)
	if _, err := d.Write.Exec(`UPDATE users SET password_hash = $1`, string(banned)); err != nil {
		t.Fatal(err)
	}
	for name, work := range map[string]func(Seeder) error{
		"adding starter fields":      func(s Seeder) error { return s.Upgrade(ctx) },
		"replacing banned passwords": func(s Seeder) error { return s.RetireBannedPasswords(ctx) },
	} {
		dbtest.Take(t, d).Sweep(t, dbtest.SweepOptions{Name: name, MaySwallow: []string{"CREATE INDEX", "sqlite_master"}},
			func(d *db.DB) dbtest.Outcome { return dbtest.Outcome{Failed: work(seeder(d)) != nil} })
	}
}
