// Package seed is the starter data a fresh install ships with: a small,
// generic mission-org schema that admins extend rather than replace, its
// page layouts, two profiles, and the first administrator.
package seed

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"log/slog"

	"golang.org/x/crypto/bcrypt"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/cipher"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/must"
	"github.com/clutchlabsapp/mission-flow/server/internal/objects"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

var (
	//go:embed objects.json
	objectsJSON []byte
	//go:embed layouts.json
	layoutsJSON []byte
)

// Objects is the starter schema, each object after the ones it refers to.
func Objects() []meta.ObjectSchema {
	var list []meta.ObjectSchema
	must.Do(json.Unmarshal(objectsJSON, &list))
	return list
}

// Layouts is the starter page layout of each starter object.
func Layouts() map[string]meta.LayoutDef {
	var layouts map[string]meta.LayoutDef
	must.Do(json.Unmarshal(layoutsJSON, &layouts))
	return layouts
}

// StandardProfile is the profile the first administrator is given.
const StandardProfile = "Standard User"

// Profiles are the starter profiles: one that works with every starter
// object, one that only reads them.
func Profiles() []store.Profile {
	standard := meta.PermissionSet{Objects: map[string]meta.ObjectPermission{}}
	readOnly := meta.PermissionSet{Objects: map[string]meta.ObjectPermission{}}
	for _, schema := range Objects() {
		standard.Objects[schema.APIName] = meta.ObjectPermission{Create: true, Read: true, Edit: true, Delete: true}
		readOnly.Objects[schema.APIName] = meta.ObjectPermission{Read: true, ViewAll: true}
	}
	describe := func(s string) *string { return &s }
	return []store.Profile{
		{Name: StandardProfile, Description: describe("Create and edit records"), Permissions: standard},
		{Name: "Read Only", Description: describe("View records without editing"), Permissions: readOnly},
	}
}

// Admin is who the first administrator is. With no password, one is made
// up and written to the log once.
type Admin struct {
	Email    string
	Password string
}

// DefaultAdminEmail is used when ADMIN_EMAIL is not set.
const DefaultAdminEmail = "admin@missionflow.local"

// AdminFromEnvironment reads ADMIN_EMAIL and ADMIN_PASSWORD.
func AdminFromEnvironment(getenv func(string) string) Admin {
	admin := Admin{Email: getenv("ADMIN_EMAIL"), Password: getenv("ADMIN_PASSWORD")}
	if admin.Email == "" {
		admin.Email = DefaultAdminEmail
	}
	return admin
}

// Seeder adds the starter data.
type Seeder struct {
	DB     *db.DB
	Cipher *cipher.Cipher
	Log    *slog.Logger
}

// Run adds whatever is missing, so it is safe to run again. With
// onlyIfEmpty it does nothing once any user exists: the first admin may have
// been renamed or removed on purpose, and recreating it would undo that.
// It reports whether it ran.
func (s Seeder) Run(ctx context.Context, admin Admin, onlyIfEmpty bool) (bool, error) {
	if onlyIfEmpty {
		users, err := store.Users(ctx, s.DB)
		if err != nil {
			return false, err
		}
		if len(users) > 0 {
			s.Log.Info("database already has users; not loading the starter data")
			return false, nil
		}
	}
	// Checked before anything changes, so a bad password leaves no half-seed.
	generated := admin.Password == ""
	if generated {
		admin.Password = auth.NewPassword()
	} else if err := auth.CheckPassword(admin.Password); err != nil {
		return false, fmt.Errorf("ADMIN_PASSWORD can't be used: %v", err)
	}
	if err := s.schema(ctx); err != nil {
		return false, err
	}
	// The first administrator is on the built-in Admin profile, which a
	// migration made.
	adminID, err := store.AdminProfileID(ctx, s.DB)
	if err != nil {
		return false, err
	}
	return true, s.admin(ctx, admin, &adminID, generated)
}

// schema loads the starter objects, their layouts, and the starter
// profiles, skipping any that are already there.
func (s Seeder) schema(ctx context.Context) error {
	saved, err := store.Layouts(ctx, s.DB)
	if err != nil {
		return err
	}
	hasLayout := map[string]bool{}
	for _, layout := range saved {
		hasLayout[layout.ObjectAPIName] = true
	}
	layouts := Layouts()
	objectAdmin := objects.Admin{DB: s.DB, Cipher: s.Cipher, Log: s.Log}
	for _, schema := range Objects() {
		existing, err := store.Schema(ctx, s.DB, schema.APIName)
		if err != nil {
			return err
		}
		if existing != nil {
			continue
		}
		// The layout goes first: creating the object makes its default
		// view, which takes its columns from the layout.
		if layout, ok := layouts[schema.APIName]; ok && !hasLayout[schema.APIName] {
			if err := store.SaveLayout(ctx, s.DB, schema.APIName, schema.APIName+" Layout", layout); err != nil {
				return err
			}
		}
		if err := objectAdmin.Create(ctx, schema); err != nil {
			return err
		}
		s.Log.Info("seeded object", "object", schema.APIName)
	}
	return s.profiles(ctx)
}

// Unclaimed readies a database nobody has signed up to yet, for the desktop
// app: the starter schema and profiles, but no administrator, since the
// person who installed the app makes their own on its first-run screen. The
// built-in Admin profile doesn't require two-step sign-in on one computer;
// an administrator can turn that on in Setup. A database with users is left
// alone.
func (s Seeder) Unclaimed(ctx context.Context) error {
	users, err := store.Users(ctx, s.DB)
	if err != nil || len(users) > 0 {
		return err
	}
	if err := s.schema(ctx); err != nil {
		return err
	}
	_, err = s.DB.Write.ExecContext(ctx, "UPDATE profiles SET require_mfa = FALSE WHERE builtin = 'admin'")
	return err
}

// profiles adds the starter profiles missing by name.
func (s Seeder) profiles(ctx context.Context) error {
	existing, err := store.Profiles(ctx, s.DB)
	if err != nil {
		return err
	}
	byName := map[string]string{}
	for _, p := range existing {
		byName[p.Name] = p.ID
	}
	for _, p := range Profiles() {
		if _, ok := byName[p.Name]; ok {
			continue
		}
		if err := store.SaveProfile(ctx, s.DB, &p); err != nil {
			return err
		}
		byName[p.Name] = p.ID
		s.Log.Info("seeded profile", "profile", p.Name)
	}
	return nil
}

func (s Seeder) admin(ctx context.Context, admin Admin, profileID *string, generated bool) error {
	existing, err := store.UserByEmail(ctx, s.DB, admin.Email)
	if err != nil || existing != nil {
		if existing != nil {
			s.Log.Info("administrator already exists", "email", admin.Email)
		}
		return err
	}
	hash := must.Get(bcrypt.GenerateFromPassword([]byte(admin.Password), bcrypt.DefaultCost))
	user := &store.User{Email: admin.Email, PasswordHash: string(hash), Name: "Administrator",
		IsAdmin: true, IsActive: true, ProfileID: profileID}
	if generated {
		user.PasswordExpiresAt = store.TemporaryPasswordEnds()
	}
	if err := store.CreateUser(ctx, s.DB, user); err != nil {
		return err
	}
	s.Log.Info("seeded administrator", "email", user.Email)
	if generated {
		s.Log.Warn("ADMIN_PASSWORD was not set, so the administrator was given this password. "+
			"It is shown only now, and works for 48 hours: sign in and change it", "email", user.Email, "password", admin.Password)
	}
	return nil
}

// RetireBannedPasswords gives every active administrator whose password is
// banned a new one, signs them out, and logs the new password once. It runs
// on each start, so a database made before the ban is fixed too; other
// people with a banned password can't sign in until an administrator sets
// them a new one.
func (s Seeder) RetireBannedPasswords(ctx context.Context) error {
	users, err := store.Users(ctx, s.DB)
	if err != nil {
		return err
	}
	for i := range users {
		u := &users[i]
		if !u.IsAdmin || !u.IsActive || !hasBannedPassword(u.PasswordHash) {
			continue
		}
		password := auth.NewPassword()
		u.PasswordHash = string(must.Get(bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)))
		// Together, so a password is never replaced without being shown.
		err := s.DB.InTx(ctx, func(d *db.DB) error {
			if err := store.SetTemporaryPassword(ctx, d, u.ID, u.PasswordHash); err != nil {
				return err
			}
			return store.DeleteUserSessions(ctx, d, u.ID)
		})
		if err != nil {
			return err
		}
		s.Log.Warn("an administrator had a password that is no longer allowed, so it was replaced. "+
			"It is shown only now, and works for 48 hours: sign in and change it", "email", u.Email, "password", password)
	}
	return nil
}

func hasBannedPassword(hash string) bool {
	for _, banned := range auth.BannedPasswords {
		if bcrypt.CompareHashAndPassword([]byte(hash), []byte(banned)) == nil {
			return true
		}
	}
	return false
}
