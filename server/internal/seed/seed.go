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
	"unicode/utf8"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/cipher"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/objects"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
	"golang.org/x/crypto/bcrypt"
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
	if err := json.Unmarshal(objectsJSON, &list); err != nil {
		panic(err)
	}
	return list
}

// Layouts is the starter page layout of each starter object.
func Layouts() map[string]meta.LayoutDef {
	var layouts map[string]meta.LayoutDef
	if err := json.Unmarshal(layoutsJSON, &layouts); err != nil {
		panic(err)
	}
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

// Admin is who the first administrator is.
type Admin struct {
	Email    string
	Password string
}

// DefaultAdminEmail and DefaultAdminPassword are used when ADMIN_EMAIL and
// ADMIN_PASSWORD are not set. The password is for a first local try only.
const (
	DefaultAdminEmail    = "admin@missionflow.local"
	DefaultAdminPassword = "changeme123"
)

// AdminFromEnvironment reads ADMIN_EMAIL and ADMIN_PASSWORD.
func AdminFromEnvironment(getenv func(string) string) Admin {
	admin := Admin{Email: getenv("ADMIN_EMAIL"), Password: getenv("ADMIN_PASSWORD")}
	if admin.Email == "" {
		admin.Email = DefaultAdminEmail
	}
	if admin.Password == "" {
		admin.Password = DefaultAdminPassword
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
	if utf8.RuneCountInString(admin.Password) < auth.MinPasswordLength {
		return false, fmt.Errorf("the administrator's password must be at least %d characters", auth.MinPasswordLength)
	}
	saved, err := store.Layouts(ctx, s.DB)
	if err != nil {
		return false, err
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
			return false, err
		}
		if existing != nil {
			continue
		}
		// The layout goes first: creating the object makes its default
		// view, which takes its columns from the layout.
		if layout, ok := layouts[schema.APIName]; ok && !hasLayout[schema.APIName] {
			if err := store.SaveLayout(ctx, s.DB, schema.APIName, schema.APIName+" Layout", layout); err != nil {
				return false, err
			}
		}
		if err := objectAdmin.Create(ctx, schema); err != nil {
			return false, err
		}
		s.Log.Info("seeded object", "object", schema.APIName)
	}
	standardID, err := s.profiles(ctx)
	if err != nil {
		return false, err
	}
	return true, s.admin(ctx, admin, standardID)
}

// profiles adds the starter profiles missing by name, and returns the
// standard one's id.
func (s Seeder) profiles(ctx context.Context) (*string, error) {
	existing, err := store.Profiles(ctx, s.DB)
	if err != nil {
		return nil, err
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
			return nil, err
		}
		byName[p.Name] = p.ID
		s.Log.Info("seeded profile", "profile", p.Name)
	}
	if id, ok := byName[StandardProfile]; ok {
		return &id, nil
	}
	return nil, nil
}

func (s Seeder) admin(ctx context.Context, admin Admin, profileID *string) error {
	existing, err := store.UserByEmail(ctx, s.DB, admin.Email)
	if err != nil || existing != nil {
		if existing != nil {
			s.Log.Info("administrator already exists", "email", admin.Email)
		}
		return err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(admin.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	user := &store.User{Email: admin.Email, PasswordHash: string(hash), Name: "Administrator",
		IsAdmin: true, IsActive: true, ProfileID: profileID}
	if err := store.CreateUser(ctx, s.DB, user); err != nil {
		return err
	}
	s.Log.Info("seeded administrator", "email", user.Email)
	if admin.Password == DefaultAdminPassword {
		s.Log.Warn("the administrator has the default password; sign in and change it", "email", user.Email)
	}
	return nil
}
