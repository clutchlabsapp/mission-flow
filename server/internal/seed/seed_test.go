package seed

import (
	"context"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/dbtest"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/migrate"
	"github.com/clutchlabsapp/mission-flow/server/internal/objects"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
	"golang.org/x/crypto/bcrypt"
)

func TestStarterDataIsValid(t *testing.T) {
	schemas := Objects()
	byName := map[string]meta.ObjectSchema{}
	for i, schema := range schemas {
		if err := objects.Validate(schema, nil, schemas[:i]); err != nil {
			t.Errorf("%s: %v", schema.APIName, err)
		}
		byName[schema.APIName] = schema
	}
	layouts := Layouts()
	for _, schema := range schemas {
		layout, ok := layouts[schema.APIName]
		if !ok {
			t.Errorf("%s has no layout", schema.APIName)
			continue
		}
		if err := objects.ValidateLayout(layout, schema, byName); err != nil {
			t.Errorf("%s layout: %v", schema.APIName, err)
		}
	}
	if len(layouts) != len(schemas) {
		t.Errorf("%d layouts for %d objects", len(layouts), len(schemas))
	}
}

func TestSeedRunsOnceAndAddsWhatIsMissing(t *testing.T) {
	d := dbtest.Empty(t)
	ctx := context.Background()
	if _, err := migrate.Run(ctx, d, migrate.All()); err != nil {
		t.Fatal(err)
	}
	s := Seeder{DB: d, Log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	admin := Admin{Email: "Boss@Example.org", Password: "a long password"}
	if ran, err := s.Run(ctx, admin, true); err != nil || !ran {
		t.Fatalf("first run: %v %v", ran, err)
	}
	if ran, err := s.Run(ctx, Admin{Email: "other@example.org", Password: "x"}, true); err != nil || ran {
		t.Fatalf("second run: %v %v", ran, err)
	}
	schemas, _ := store.Schemas(ctx, d)
	layouts, _ := store.Layouts(ctx, d)
	profiles, _ := store.Profiles(ctx, d)
	users, _ := store.Users(ctx, d)
	if len(schemas) != 8 || len(layouts) != 8 || len(profiles) != 2 || len(users) != 1 {
		t.Fatalf("%d objects, %d layouts, %d profiles, %d users", len(schemas), len(layouts), len(profiles), len(users))
	}
	boss := users[0]
	if boss.Email != "boss@example.org" || !boss.IsAdmin || !boss.IsActive || boss.ProfileName == nil || *boss.ProfileName != StandardProfile ||
		bcrypt.CompareHashAndPassword([]byte(boss.PasswordHash), []byte("a long password")) != nil {
		t.Errorf("admin = %+v", boss)
	}
	views, err := store.Views(ctx, d, "person")
	if err != nil || len(views) != 1 || strings.Join(views[0].Definition.Columns, ",") != "fullName,email,phone,primaryGroup,personType" {
		t.Errorf("default view = %+v, %v", views, err)
	}

	// A removed starter object comes back on an explicit seed; nothing doubles.
	d.Write.Exec(`DELETE FROM object_definitions WHERE api_name = 'task'`)
	if ran, err := s.Run(ctx, admin, false); err != nil || !ran {
		t.Fatalf("explicit run: %v %v", ran, err)
	}
	schemas, _ = store.Schemas(ctx, d)
	users, _ = store.Users(ctx, d)
	if len(schemas) != 8 || len(users) != 1 {
		t.Errorf("%d objects, %d users", len(schemas), len(users))
	}
}

func TestTheOldDefaultPasswordIsNeverUsed(t *testing.T) {
	d := dbtest.Empty(t)
	ctx := context.Background()
	if _, err := migrate.Run(ctx, d, migrate.All()); err != nil {
		t.Fatal(err)
	}
	var logged strings.Builder
	s := Seeder{DB: d, Log: slog.New(slog.NewTextHandler(&logged, nil))}
	if _, err := s.Run(ctx, Admin{Email: "boss@example.org", Password: "ChangeMe123"}, true); err == nil {
		t.Fatal("ADMIN_PASSWORD changeme123 was accepted")
	}
	// With no password, one is made up and logged once.
	if ran, err := s.Run(ctx, Admin{Email: "boss@example.org"}, true); err != nil || !ran {
		t.Fatalf("seeding with no password: %v %v", ran, err)
	}
	users, _ := store.Users(ctx, d)
	if len(users) != 1 || bcrypt.CompareHashAndPassword([]byte(users[0].PasswordHash), []byte("changeme123")) == nil ||
		!strings.Contains(logged.String(), "password=") {
		t.Fatalf("users = %+v, log = %s", users, logged.String())
	}

	// An administrator left with it from before is given a new one and
	// signed out.
	old, _ := bcrypt.GenerateFromPassword([]byte("changeme123"), bcrypt.MinCost)
	boss := users[0]
	boss.PasswordHash = string(old)
	if err := store.UpdateUser(ctx, d, &boss); err != nil {
		t.Fatal(err)
	}
	if err := store.CreateSession(ctx, d, "token", boss.ID, time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := s.RetireBannedPasswords(ctx); err != nil {
		t.Fatal(err)
	}
	users, _ = store.Users(ctx, d)
	if bcrypt.CompareHashAndPassword([]byte(users[0].PasswordHash), []byte("changeme123")) == nil {
		t.Error("the banned password was kept")
	}
	if session, _ := store.SessionByToken(ctx, d, "token"); session != nil {
		t.Error("the administrator stayed signed in")
	}
}
