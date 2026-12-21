package app

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"golang.org/x/crypto/bcrypt"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/mfa"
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
	if err := auth.CheckPassword(password); err != nil {
		return "", api.Fail(http.StatusBadRequest, err.Error())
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
	// isAdmin, from before administrators were a profile, means the Admin
	// profile.
	if input.IsAdmin && input.ProfileID == nil {
		adminID, err := store.AdminProfileID(r.Context(), a.DB)
		if err != nil {
			return nil, err
		}
		input.ProfileID = &adminID
	}
	profile, err := a.profileName(r, input.ProfileID)
	if err != nil {
		return nil, err
	}
	user := store.User{Email: email, Name: strings.TrimSpace(input.Name), PasswordHash: hash,
		IsActive: true, ProfileID: input.ProfileID}
	if err := store.CreateUser(r.Context(), a.DB, &user); errors.Is(err, store.ErrEmailTaken) {
		return nil, api.Fail(http.StatusConflict, "A user with that email already exists")
	} else if err != nil {
		return nil, err
	}
	created, err := store.UserByID(r.Context(), a.DB, user.ID)
	if err != nil {
		return nil, err
	}
	a.Audit(r, store.AuditUserCreated, AuditOptions{Target: "user", TargetID: user.ID,
		Detail: map[string]any{"email": user.Email, "isAdmin": created.IsAdmin, "profile": profile}})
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
		Language  *string    `json:"language"`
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
	adminID, err := store.AdminProfileID(r.Context(), a.DB)
	if err != nil {
		return nil, err
	}
	// isAdmin, from before administrators were a profile: true moves them onto
	// the Admin profile, false off it to none, unless a profile is named too.
	if input.IsAdmin != nil && !input.ProfileID.Set && *input.IsAdmin != user.IsAdmin {
		input.ProfileID.Set, input.ProfileID.Value = true, nil
		if *input.IsAdmin {
			input.ProfileID.Value = &adminID
		}
	}
	if input.ProfileID.Set {
		name, err := a.profileName(r, input.ProfileID.Value)
		if err != nil {
			return nil, err
		}
		user.ProfileID = input.ProfileID.Value
		changed["profile"] = name
		if !user.MFAEnabled && input.ProfileID.Value != nil {
			profile, err := store.ProfileByID(r.Context(), a.DB, *input.ProfileID.Value)
			if err != nil {
				return nil, err
			}
			// Onto a profile requiring two-step sign-in without it: signed out,
			// to set it up when they sign in again.
			signOut = signOut || profile.RequireMFA
		}
	}
	// An administrator cannot lock themselves out.
	nowAdmin := user.ProfileID != nil && *user.ProfileID == adminID
	if self && user.IsAdmin && !nowAdmin {
		return nil, api.Fail(http.StatusBadRequest, "You cannot remove your own admin access")
	}
	if nowAdmin != user.IsAdmin {
		changed["isAdmin"] = nowAdmin
	}
	user.IsAdmin = nowAdmin
	if input.IsActive != nil {
		if self && !*input.IsActive {
			return nil, api.Fail(http.StatusBadRequest, "You cannot deactivate yourself")
		}
		user.IsActive = *input.IsActive
		changed["isActive"] = user.IsActive
		signOut = signOut || !user.IsActive
	}
	// Which language someone reads is the administrator's to set as well as
	// the person's own, and it is held to the same list the picker offers.
	if input.Language != nil {
		code := strings.TrimSpace(*input.Language)
		if code != "" && !store.OffersLanguage(r.Context(), a.DB, code) {
			return nil, api.Fail(http.StatusBadRequest, "Choose a language this app offers")
		}
		user.Language, changed["language"] = code, code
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
	RequireMFA  bool               `json:"requireMfa"`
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
	into.RequireMFA = input.RequireMFA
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
	if err := a.checkRequireMFA(false, profile.RequireMFA); err != nil {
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
	wasRequired, name := profile.RequireMFA, profile.Name
	if err := readProfile(r, profile); err != nil {
		return nil, err
	}
	// The Admin profile keeps its name; its permissions mean nothing, since
	// administrators skip them, so none are kept.
	if profile.IsAdmin() {
		if profile.Name != name {
			return nil, api.Fail(http.StatusBadRequest, "The Admin profile is built in, so it cannot be renamed")
		}
		profile.Permissions = meta.PermissionSet{Objects: map[string]meta.ObjectPermission{}, Fields: map[string]meta.FieldAccess{}}
	}
	if err := a.checkRequireMFA(wasRequired, profile.RequireMFA); err != nil {
		return nil, err
	}
	if err := a.saveProfile(r, profile); err != nil {
		return nil, err
	}
	// Once required, the profile's people without it are signed out, and set
	// it up when they sign in again.
	if profile.RequireMFA && !wasRequired {
		if err := store.DeleteSessionsWithoutMFA(r.Context(), a.DB, profile.ID); err != nil {
			return nil, err
		}
	}
	a.Audit(r, store.AuditProfileUpdated, AuditOptions{Target: "profile", TargetID: profile.ID,
		Detail: map[string]any{"name": profile.Name, "permissions": permissionDetail(profile.Permissions),
			"requireMfa": profile.RequireMFA}})
	return profile, nil
}

// checkRequireMFA refuses to start requiring two-step sign-in on a server
// that cannot do it: everyone on the profile would be locked out. A profile
// that already requires it may be saved as it is.
func (a *App) checkRequireMFA(was, now bool) error {
	if now && !was && !mfa.Available(a.Cipher) {
		return api.Fail(http.StatusBadRequest,
			"Two-step sign-in needs the server's ENCRYPTION_KEY to be set before a profile can require it")
	}
	return nil
}

func (a *App) deleteProfile(r *http.Request) (any, error) {
	profile, err := a.findProfile(r)
	if err != nil {
		return nil, err
	}
	if profile.IsAdmin() {
		return nil, api.Fail(http.StatusConflict, "The Admin profile is built in, so it cannot be deleted")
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
