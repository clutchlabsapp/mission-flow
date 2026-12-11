package app

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// Users and profiles, for administrators.
func (a *App) userRoutes(router *api.Router) {
	router.Handle("GET /api/admin/users", a.adminUsers)
	router.Handle("POST /api/admin/users", a.createUser)
	router.Handle("PATCH /api/admin/users/{id}", a.updateUser)
	router.Handle("GET /api/admin/profiles", a.adminProfiles)
	router.Handle("POST /api/admin/profiles", a.createProfile)
	router.Handle("GET /api/admin/profiles/{id}", a.adminProfile)
	router.Handle("PUT /api/admin/profiles/{id}", a.updateProfile)
	router.Handle("DELETE /api/admin/profiles/{id}", a.deleteProfile)
}

func (a *App) adminUsers(r *http.Request) (any, error) {
	if _, err := auth.RequireAdmin(r); err != nil {
		return nil, err
	}
	users, err := store.Users(r.Context(), a.DB)
	if err != nil {
		return nil, err
	}
	list := make([]store.PublicUser, len(users))
	for i := range users {
		list[i] = users[i].Public()
	}
	return list, nil
}

// optionalID tells a key left out from one sent as null, which clears it.
type optionalID struct {
	Set   bool
	Value *string
}

func (o *optionalID) UnmarshalJSON(data []byte) error {
	o.Set = true
	return json.Unmarshal(data, &o.Value)
}

func passwordHash(password string) (string, error) {
	if utf8.RuneCountInString(password) < auth.MinPasswordLength {
		return "", api.Fail(http.StatusBadRequest, "Password must be at least 10 characters")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(hash), err
}

// profileName checks a profile exists, for the audit detail.
func (a *App) profileName(r *http.Request, id *string) (string, error) {
	if id == nil {
		return "None", nil
	}
	profile, err := store.ProfileByID(r.Context(), a.DB, *id)
	if err != nil {
		return "", err
	}
	if profile == nil {
		return "", api.Fail(http.StatusBadRequest, "Unknown profile")
	}
	return profile.Name, nil
}

func (a *App) createUser(r *http.Request) (any, error) {
	if _, err := auth.RequireAdmin(r); err != nil {
		return nil, err
	}
	var input struct {
		Email     string  `json:"email"`
		Name      string  `json:"name"`
		Password  string  `json:"password"`
		IsAdmin   bool    `json:"isAdmin"`
		ProfileID *string `json:"profileId"`
	}
	if err := api.DecodeRequired(r, &input, "email", "name", "password"); err != nil {
		return nil, err
	}
	email := strings.TrimSpace(input.Email)
	if local, domain, found := strings.Cut(email, "@"); !found || local == "" || domain == "" || strings.Contains(domain, "@") {
		return nil, api.Fail(http.StatusBadRequest, "That is not an email address")
	}
	// Plugins' users have these addresses; a person's account may not.
	if strings.HasSuffix(strings.ToLower(email), store.PluginUserDomain) {
		return nil, api.Fail(http.StatusBadRequest, "Addresses ending "+store.PluginUserDomain+" are kept for plugins")
	}
	if strings.TrimSpace(input.Name) == "" {
		return nil, api.Fail(http.StatusBadRequest, "A user needs a name")
	}
	hash, err := passwordHash(input.Password)
	if err != nil {
		return nil, err
	}
	profile, err := a.profileName(r, input.ProfileID)
	if err != nil {
		return nil, err
	}
	user := store.User{Email: email, Name: strings.TrimSpace(input.Name), PasswordHash: hash,
		IsAdmin: input.IsAdmin, IsActive: true, ProfileID: input.ProfileID}
	if err := store.CreateUser(r.Context(), a.DB, &user); errors.Is(err, store.ErrEmailTaken) {
		return nil, api.Fail(http.StatusConflict, "A user with that email already exists")
	} else if err != nil {
		return nil, err
	}
	a.Audit(r, store.AuditUserCreated, AuditOptions{Target: "user", TargetID: user.ID,
		Detail: map[string]any{"email": user.Email, "isAdmin": user.IsAdmin, "profile": profile}})
	created, err := store.UserByID(r.Context(), a.DB, user.ID)
	if err != nil {
		return nil, err
	}
	return created.Public(), nil
}

func (a *App) updateUser(r *http.Request) (any, error) {
	caller, err := auth.RequireAdmin(r)
	if err != nil {
		return nil, err
	}
	user, err := store.UserByID(r.Context(), a.DB, r.PathValue("id"))
	if err != nil {
		return nil, err
	}
	if user == nil || user.IsPluginUser() {
		return nil, api.Fail(http.StatusNotFound, "User not found")
	}
	var input struct {
		Name      *string    `json:"name"`
		Password  *string    `json:"password"`
		IsAdmin   *bool      `json:"isAdmin"`
		IsActive  *bool      `json:"isActive"`
		ProfileID optionalID `json:"profileId"`
	}
	if err := api.Decode(r, &input); err != nil {
		return nil, err
	}
	self := user.ID == caller.UserID
	changed := map[string]any{}
	signOut := false
	if input.Name != nil {
		if strings.TrimSpace(*input.Name) == "" {
			return nil, api.Fail(http.StatusBadRequest, "A user needs a name")
		}
		user.Name = strings.TrimSpace(*input.Name)
		changed["name"] = user.Name
	}
	if input.Password != nil {
		if user.PasswordHash, err = passwordHash(*input.Password); err != nil {
			return nil, err
		}
		// The fact of a reset is audited; the password never is.
		changed["passwordReset"], signOut = true, true
	}
	if input.ProfileID.Set {
		name, err := a.profileName(r, input.ProfileID.Value)
		if err != nil {
			return nil, err
		}
		user.ProfileID = input.ProfileID.Value
		changed["profile"] = name
	}
	// An administrator cannot lock themselves out.
	if input.IsAdmin != nil {
		if self && !*input.IsAdmin {
			return nil, api.Fail(http.StatusBadRequest, "You cannot remove your own admin access")
		}
		user.IsAdmin = *input.IsAdmin
		changed["isAdmin"] = user.IsAdmin
	}
	if input.IsActive != nil {
		if self && !*input.IsActive {
			return nil, api.Fail(http.StatusBadRequest, "You cannot deactivate yourself")
		}
		user.IsActive = *input.IsActive
		changed["isActive"] = user.IsActive
		signOut = signOut || !user.IsActive
	}
	if err := store.UpdateUser(r.Context(), a.DB, user); err != nil {
		return nil, err
	}
	if signOut {
		if err := store.DeleteUserSessions(r.Context(), a.DB, user.ID); err != nil {
			return nil, err
		}
	}
	changed["email"] = user.Email
	a.Audit(r, store.AuditUserUpdated, AuditOptions{Target: "user", TargetID: user.ID, Detail: changed})
	updated, err := store.UserByID(r.Context(), a.DB, user.ID)
	if err != nil {
		return nil, err
	}
	return updated.Public(), nil
}

func (a *App) adminProfiles(r *http.Request) (any, error) {
	if _, err := auth.RequireAdmin(r); err != nil {
		return nil, err
	}
	return store.Profiles(r.Context(), a.DB)
}

func (a *App) findProfile(r *http.Request) (*store.Profile, error) {
	if _, err := auth.RequireAdmin(r); err != nil {
		return nil, err
	}
	profile, err := store.ProfileByID(r.Context(), a.DB, r.PathValue("id"))
	if err == nil && profile == nil {
		err = api.Fail(http.StatusNotFound, "Profile not found")
	}
	return profile, err
}

func (a *App) adminProfile(r *http.Request) (any, error) {
	return a.findProfile(r)
}

// profileInput is a profile as the admin screen sends it.
type profileInput struct {
	Name        string             `json:"name"`
	Description *string            `json:"description"`
	Permissions meta.PermissionSet `json:"permissions"`
}

func readProfile(r *http.Request, into *store.Profile) error {
	var input profileInput
	if err := api.DecodeRequired(r, &input, "name", "permissions"); err != nil {
		return err
	}
	if strings.TrimSpace(input.Name) == "" {
		return api.Fail(http.StatusBadRequest, "A profile needs a name")
	}
	into.Name, into.Description, into.Permissions = strings.TrimSpace(input.Name), input.Description, input.Permissions
	return nil
}

func (a *App) saveProfile(r *http.Request, profile *store.Profile) error {
	err := store.SaveProfile(r.Context(), a.DB, profile)
	if errors.Is(err, store.ErrProfileNameTaken) {
		return api.Fail(http.StatusConflict, "A profile with that name already exists")
	}
	return err
}

func (a *App) createProfile(r *http.Request) (any, error) {
	if _, err := auth.RequireAdmin(r); err != nil {
		return nil, err
	}
	var profile store.Profile
	if err := readProfile(r, &profile); err != nil {
		return nil, err
	}
	if err := a.saveProfile(r, &profile); err != nil {
		return nil, err
	}
	a.Audit(r, store.AuditProfileCreated, AuditOptions{Target: "profile", TargetID: profile.ID,
		Detail: map[string]any{"name": profile.Name}})
	return profile, nil
}

// updateProfile audits the whole permission set, not a diff: "what could
// this profile do after the change" is what a permissions audit asks.
func (a *App) updateProfile(r *http.Request) (any, error) {
	profile, err := a.findProfile(r)
	if err != nil {
		return nil, err
	}
	if err := readProfile(r, profile); err != nil {
		return nil, err
	}
	if err := a.saveProfile(r, profile); err != nil {
		return nil, err
	}
	a.Audit(r, store.AuditProfileUpdated, AuditOptions{Target: "profile", TargetID: profile.ID,
		Detail: map[string]any{"name": profile.Name, "permissions": permissionDetail(profile.Permissions)}})
	return profile, nil
}

func (a *App) deleteProfile(r *http.Request) (any, error) {
	profile, err := a.findProfile(r)
	if err != nil {
		return nil, err
	}
	if profile.UserCount > 0 {
		return nil, api.Fail(http.StatusConflict, "Reassign this profile's users before deleting it")
	}
	if err := store.DeleteProfile(r.Context(), a.DB, profile.ID); err != nil {
		return nil, err
	}
	a.Audit(r, store.AuditProfileDeleted, AuditOptions{Target: "profile", TargetID: profile.ID,
		Detail: map[string]any{"name": profile.Name}})
	return nil, nil
}

// permissionDetail is a permission set as plain lists, for the audit log:
// what each object grants, and each field not left editable.
func permissionDetail(p meta.PermissionSet) map[string]any {
	objects := map[string]any{}
	for name, perm := range p.Objects {
		var granted []string
		for _, g := range []struct {
			on   bool
			name string
		}{{perm.Create, "create"}, {perm.Read, "read"}, {perm.Edit, "edit"}, {perm.Delete, "delete"},
			{perm.ViewAll, "viewAll"}, {perm.ModifyAll, "modifyAll"}} {
			if g.on {
				granted = append(granted, g.name)
			}
		}
		if len(granted) > 0 {
			objects[name] = granted
		}
	}
	detail := map[string]any{"objects": objects}
	fields := map[string]any{}
	for key, access := range p.Fields {
		if access != meta.FieldEdit {
			fields[key] = access
		}
	}
	if len(fields) > 0 {
		detail["fields"] = fields
	}
	return detail
}
