package seed

import (
	"context"
	"io"
	"log/slog"
	"slices"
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
	if len(schemas) != 9 || len(layouts) != 9 || len(profiles) != 3 || len(users) != 1 {
		t.Fatalf("%d objects, %d layouts, %d profiles, %d users", len(schemas), len(layouts), len(profiles), len(users))
	}
	boss := users[0]
	if boss.Email != "boss@example.org" || !boss.IsAdmin || !boss.IsActive || boss.ProfileName == nil || *boss.ProfileName != "Admin" ||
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
	if len(schemas) != 9 || len(users) != 1 {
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
	temporary := func(u store.User) bool {
		return u.PasswordExpiresAt != nil && time.Until(*u.PasswordExpiresAt).Round(time.Hour) == store.TemporaryPasswordLife
	}
	if len(users) != 1 || !temporary(users[0]) || bcrypt.CompareHashAndPassword([]byte(users[0].PasswordHash), []byte("changeme123")) == nil ||
		!strings.Contains(logged.String(), "password=") {
		t.Fatalf("users = %+v, log = %s", users, logged.String())
	}

	// An administrator left with it from before is given a new one and
	// signed out.
	old, _ := bcrypt.GenerateFromPassword([]byte("changeme123"), bcrypt.MinCost)
	boss := users[0]
	boss.PasswordHash = string(old)
	if err := store.SetPassword(ctx, d, boss.ID, boss.PasswordHash); err != nil {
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
	if !temporary(users[0]) {
		t.Errorf("the replacement expires at %v", users[0].PasswordExpiresAt)
	}
	if session, _ := store.SessionByToken(ctx, d, "token"); session != nil {
		t.Error("the administrator stayed signed in")
	}
}

// An install seeded before a starter field existed gets it once, on its
// layout too; one an admin then deletes stays deleted.
func TestUpgradeAddsNewStarterFieldsOnce(t *testing.T) {
	d := dbtest.Empty(t)
	ctx := context.Background()
	if _, err := migrate.Run(ctx, d, migrate.All()); err != nil {
		t.Fatal(err)
	}
	s := Seeder{DB: d, Log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	if _, err := s.Run(ctx, Admin{Email: "boss@example.org", Password: "a long password"}, true); err != nil {
		t.Fatal(err)
	}
	// Make it look like an install from before pronouns.
	admin := objects.Admin{DB: d, Log: s.Log}
	without := func() {
		schema, _ := store.Schema(ctx, d, "person")
		schema.Fields = slices.DeleteFunc(schema.Fields, func(f meta.FieldDef) bool {
			return f.APIName == "pronouns" || f.APIName == "namePronunciation"
		})
		if _, err := admin.Update(ctx, *schema); err != nil {
			t.Fatal(err)
		}
	}
	without()
	layout, _ := store.DefaultLayout(ctx, d, "person")
	layout.Sections[0].Fields = slices.DeleteFunc(layout.Sections[0].Fields, func(f meta.LayoutFieldRef) bool {
		return f.FieldAPIName == "pronouns" || f.FieldAPIName == "namePronunciation"
	})
	store.SaveLayout(ctx, d, "person", "person Layout", *layout)

	if err := s.Upgrade(ctx); err != nil {
		t.Fatal(err)
	}
	schema, _ := store.Schema(ctx, d, "person")
	pronouns, ok := schema.Field("pronouns")
	if _, has := schema.Field("namePronunciation"); !ok || !has || pronouns.DefaultValue != "they/them" || len(pronouns.PicklistValues) != 5 {
		t.Fatalf("fields = %+v", schema.Fields)
	}
	layout, _ = store.DefaultLayout(ctx, d, "person")
	var names []string
	for _, f := range layout.Sections[0].Fields {
		names = append(names, f.FieldAPIName)
	}
	if got := strings.Join(names, ","); !strings.Contains(got, "lastName,pronouns,namePronunciation") {
		t.Errorf("layout = %s", got)
	}

	without()
	if err := s.Upgrade(ctx); err != nil {
		t.Fatal(err)
	}
	schema, _ = store.Schema(ctx, d, "person")
	if _, has := schema.Field("pronouns"); has {
		t.Error("a deleted starter field came back")
	}
}

func TestUpgradeAddsPreferredNamesBirthdayDemographicsAndAlternateEmail(t *testing.T) {
	d := dbtest.Empty(t)
	ctx := context.Background()
	if _, err := migrate.Run(ctx, d, migrate.All()); err != nil {
		t.Fatal(err)
	}
	s := Seeder{DB: d, Log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	if _, err := s.Run(ctx, Admin{Email: "boss@example.org", Password: "a long password"}, true); err != nil {
		t.Fatal(err)
	}
	added := []string{"preferredFirstName", "preferredLastName", "birthday", "gender", "raceEthnicity", "alternateEmail"}
	// Make it look like an install from before these fields.
	schema, _ := store.Schema(ctx, d, "person")
	schema.Fields = slices.DeleteFunc(schema.Fields, func(f meta.FieldDef) bool { return slices.Contains(added, f.APIName) })
	schema.ValidationRules = slices.DeleteFunc(schema.ValidationRules, func(r meta.ValidationRule) bool { return r.APIName == "birthdayNotFuture" })
	if _, err := (objects.Admin{DB: d, Log: s.Log}).Update(ctx, *schema); err != nil {
		t.Fatal(err)
	}
	layout, _ := store.DefaultLayout(ctx, d, "person")
	layout.Sections[0].Fields = slices.DeleteFunc(layout.Sections[0].Fields, func(f meta.LayoutFieldRef) bool {
		return slices.Contains(added, f.FieldAPIName)
	})
	store.SaveLayout(ctx, d, "person", "person Layout", *layout)

	if err := s.Upgrade(ctx); err != nil {
		t.Fatal(err)
	}
	schema, _ = store.Schema(ctx, d, "person")
	for _, name := range added {
		if _, has := schema.Field(name); !has {
			t.Errorf("%s was not added", name)
		}
	}
	if !slices.ContainsFunc(schema.ValidationRules, func(r meta.ValidationRule) bool { return r.APIName == "birthdayNotFuture" }) {
		t.Error("the birthday rule was not added with the field")
	}
	if birthday, _ := schema.Field("birthday"); birthday.Type != "date" {
		t.Errorf("birthday type = %q, want date", birthday.Type)
	}
	if gender, _ := schema.Field("gender"); gender.ValueList == nil || *gender.ValueList != meta.ValueListGenders {
		t.Errorf("gender = %+v", gender)
	}
	if race, _ := schema.Field("raceEthnicity"); race.Type != meta.TypeMultipicklist || race.ValueList == nil || *race.ValueList != meta.ValueListRaceEthnicity {
		t.Errorf("race / ethnicity = %+v", race)
	}
	layout, _ = store.DefaultLayout(ctx, d, "person")
	var names []string
	for _, f := range layout.Sections[0].Fields {
		names = append(names, f.FieldAPIName)
	}
	got := strings.Join(names, ",")
	if !strings.Contains(got, "lastName,preferredFirstName,preferredLastName,pronouns") || !strings.Contains(got, "namePronunciation,birthday,gender,raceEthnicity") ||
		!strings.Contains(got, "email,alternateEmail,phone") {
		t.Errorf("layout = %s", got)
	}
}

func TestUnclaimedLoadsTheSchemaWithoutAnAdministrator(t *testing.T) {
	d := dbtest.Empty(t)
	ctx := context.Background()
	if _, err := migrate.Run(ctx, d, migrate.All()); err != nil {
		t.Fatal(err)
	}
	s := Seeder{DB: d, Log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	for range 2 {
		if err := s.Unclaimed(ctx); err != nil {
			t.Fatal(err)
		}
	}
	schemas, _ := store.Schemas(ctx, d)
	profiles, _ := store.Profiles(ctx, d)
	users, _ := store.Users(ctx, d)
	if len(schemas) != 9 || len(profiles) != 3 || len(users) != 0 {
		t.Fatalf("%d objects, %d profiles, %d users", len(schemas), len(profiles), len(users))
	}
	for _, p := range profiles {
		if p.RequireMFA {
			t.Errorf("%s still requires two-step sign-in", p.Name)
		}
	}

	// Once someone has signed up, an administrator's choice stays.
	if _, err := s.Run(ctx, Admin{Email: "me@example.org", Password: "a long password"}, false); err != nil {
		t.Fatal(err)
	}
	d.Write.Exec("UPDATE profiles SET require_mfa = TRUE WHERE builtin = 'admin'")
	if err := s.Unclaimed(ctx); err != nil {
		t.Fatal(err)
	}
	var required bool
	d.Read.QueryRow("SELECT require_mfa FROM profiles WHERE builtin = 'admin'").Scan(&required)
	if !required {
		t.Error("Unclaimed changed a claimed database")
	}
}
