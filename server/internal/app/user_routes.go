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

// Users and profiles. Users and access works with people who hold no admin
// permission type; Profiles edits profiles, and is needed to give anyone a
// profile that holds a type, take one away, or change someone who has one.
// Without that, resetting an administrator's password would be a way to
// become them.
func (a *App) userRoutes(router *api.Router) {
	router.Handle("GET /api/admin/users", a.adminUsers)
	router.Handle("POST /api/admin/users", a.together((*App).createUser))
	router.Handle("PATCH /api/admin/users/{id}", a.together((*App).updateUser))
	router.Handle("GET /api/admin/profiles", a.adminProfiles)
	router.Handle("POST /api/admin/profiles", a.together((*App).createProfile))
	router.Handle("GET /api/admin/profiles/{id}", a.adminProfile)
	router.Handle("PUT /api/admin/profiles/{id}", a.together((*App).updateProfile))
	router.Handle("DELETE /api/admin/profiles/{id}", a.deleteProfile)
}

func (a *App) adminUsers(r *http.Request) (any, error) {
	if _, err := auth.RequireType(r, meta.AdminUsers, meta.AdminProfiles); err != nil {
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

var errHoldsAdmin = api.Fail(http.StatusForbidden,
	"This person holds an admin permission type, so changing them also needs the Profiles admin permission type")

// checkMayChange refuses someone who works with users changing a person who
// holds an admin permission type, unless they can edit profiles too.
func checkMayChange(caller *auth.Context, user *store.User) error {
	if user.HoldsAdmin() && !caller.Can(meta.AdminProfiles) {
		return errHoldsAdmin
	}
	return nil
}

// givenProfile checks a profile exists and the caller may give it, and is
// its name, for the audit detail.
func (a *App) givenProfile(r *http.Request, caller *auth.Context, id *string) (string, error) {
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
	if profile.Permissions.HoldsAdmin() && !caller.Can(meta.AdminProfiles) {
		return "", api.Fail(http.StatusForbidden,
			"The "+profile.Name+" profile holds admin permission types, so giving it needs the Profiles admin permission type")
	}
	return profile.Name, nil
}

func (a *App) createUser(r *http.Request) (any, error) {
	caller, err := auth.RequireType(r, meta.AdminUsers)
	if err != nil {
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
	profile, err := a.givenProfile(r, caller, input.ProfileID)
	if err != nil {
		return nil, err
	}
	user := store.User{Email: email, Name: strings.TrimSpace(input.Name), PasswordHash: hash,
		IsActive: true, ProfileID: input.ProfileID, PasswordExpiresAt: store.TemporaryPasswordEnds()}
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

// userInput is a change to a person. What it leaves out stays as it is.
type userInput struct {
	Name      *string    `json:"name"`
	Password  *string    `json:"password"`
	IsAdmin   *bool      `json:"isAdmin"`
	IsActive  *bool      `json:"isActive"`
	ProfileID optionalID `json:"profileId"`
	Language  *string    `json:"language"`
}

// userChange is a person being changed: what to put in the audit log, and
// whether the change signs them out.
type userChange struct {
	user    *store.User
	audited map[string]any
	signOut bool
}

// updateUser changes a person. Users and access may change anything about
// them; Profiles, alone, only which profile they have.
func (a *App) updateUser(r *http.Request) (any, error) {
	caller, err := auth.RequireType(r, meta.AdminUsers, meta.AdminProfiles)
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
	if err := checkMayChange(caller, user); err != nil {
		return nil, err
	}
	var input userInput
	if err := api.Decode(r, &input); err != nil {
		return nil, err
	}
	if (input.Name != nil || input.Password != nil || input.IsActive != nil) && !caller.Can(meta.AdminUsers) {
		return nil, auth.NeedsType(meta.AdminUsers)
	}
	change := userChange{user: user, audited: map[string]any{}}
	wasAdmin := user.IsAdmin && user.IsActive
	if err := change.nameAndPassword(input); err != nil {
		return nil, err
	}
	if err := a.changeProfile(r, caller, &change, input); err != nil {
		return nil, err
	}
	if err := change.active(caller, input); err != nil {
		return nil, err
	}
	if wasAdmin && !(user.IsAdmin && user.IsActive) {
		if err := a.keepAnAdmin(r, user); err != nil {
			return nil, err
		}
	}
	// Which language someone reads is the administrator's to set as well as
	// the person's own, and it is held to the same list the picker offers.
	if input.Language != nil {
		code := strings.TrimSpace(*input.Language)
		if err := a.offersLanguage(r, code); err != nil {
			return nil, err
		}
		user.Language, change.audited["language"] = code, code
	}
	if err := store.UpdateUser(r.Context(), a.DB, user); err != nil {
		return nil, err
	}
	if input.Password != nil {
		// Only the person themselves chooses one that lasts.
		set := store.SetTemporaryPassword
		if user.ID == caller.UserID {
			set = store.SetPassword
		}
		if err := set(r.Context(), a.DB, user.ID, user.PasswordHash); err != nil {
			return nil, err
		}
	}
	if change.signOut {
		if err := store.DeleteUserSessions(r.Context(), a.DB, user.ID); err != nil {
			return nil, err
		}
	}
	change.audited["email"] = user.Email
	a.Audit(r, store.AuditUserUpdated, AuditOptions{Target: "user", TargetID: user.ID, Detail: change.audited})
	updated, err := store.UserByID(r.Context(), a.DB, user.ID)
	if err != nil {
		return nil, err
	}
	return updated.Public(), nil
}

func (c *userChange) nameAndPassword(input userInput) error {
	if input.Name != nil {
		if strings.TrimSpace(*input.Name) == "" {
			return api.Fail(http.StatusBadRequest, "A user needs a name")
		}
		c.user.Name = strings.TrimSpace(*input.Name)
		c.audited["name"] = c.user.Name
	}
	if input.Password != nil {
		hash, err := passwordHash(*input.Password)
		if err != nil {
			return err
		}
		c.user.PasswordHash = hash
		// The fact of a reset is audited; the password never is.
		c.audited["passwordReset"], c.signOut = true, true
	}
	return nil
}

// changeProfile moves someone to another profile, and with it on or off
// being an administrator.
func (a *App) changeProfile(r *http.Request, caller *auth.Context, c *userChange, input userInput) error {
	adminID, err := store.AdminProfileID(r.Context(), a.DB)
	if err != nil {
		return err
	}
	to := input.ProfileID
	// isAdmin, from before administrators were a profile: true moves them onto
	// the Admin profile, false off it to none, unless a profile is named too.
	if input.IsAdmin != nil && !to.Set && *input.IsAdmin != c.user.IsAdmin {
		to = optionalID{Set: true}
		if *input.IsAdmin {
			to.Value = &adminID
		}
	}
	if to.Set {
		name, err := a.givenProfile(r, caller, to.Value)
		if err != nil {
			return err
		}
		c.user.ProfileID = to.Value
		c.audited["profile"] = name
		if !c.user.MFAEnabled && to.Value != nil {
			profile, err := store.ProfileByID(r.Context(), a.DB, *to.Value)
			if err != nil {
				return err
			}
			// Onto a profile requiring two-step sign-in without it: signed out,
			// to set it up when they sign in again.
			c.signOut = c.signOut || profile.RequireMFA
		}
	}
	nowAdmin := c.user.ProfileID != nil && *c.user.ProfileID == adminID
	// An administrator cannot lock themselves out.
	if c.user.ID == caller.UserID && c.user.IsAdmin && !nowAdmin {
		return api.Fail(http.StatusBadRequest, "You cannot remove your own admin access")
	}
	if nowAdmin != c.user.IsAdmin {
		c.audited["isAdmin"] = nowAdmin
	}
	c.user.IsAdmin = nowAdmin
	return nil
}

func (c *userChange) active(caller *auth.Context, input userInput) error {
	if input.IsActive == nil {
		return nil
	}
	if c.user.ID == caller.UserID && !*input.IsActive {
		return api.Fail(http.StatusBadRequest, "You cannot deactivate yourself")
	}
	c.user.IsActive = *input.IsActive
	c.audited["isActive"] = c.user.IsActive
	c.signOut = c.signOut || !c.user.IsActive
	return nil
}

// keepAnAdmin refuses to take the last active administrator away. Someone
// who is not an administrator can take the profile from one, but never from
// the last.
func (a *App) keepAnAdmin(r *http.Request, user *store.User) error {
	others, err := store.OtherActiveAdmins(r.Context(), a.DB, user.ID)
	if err != nil {
		return err
	}
	if others == 0 {
		return api.Fail(http.StatusConflict, "This is the only active administrator. Put someone else on the Admin profile first")
	}
	return nil
}

// profileChoice is a profile to pick from, for the Setup pages that name
// profiles without editing them.
type profileChoice struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Builtin string `json:"builtin,omitempty"`
	// HoldsAdmin is a profile only Profiles can give to someone.
	HoldsAdmin bool `json:"holdsAdmin,omitempty"`
}

// adminProfiles is every profile: in full for those who edit them, and to
// pick from for those who give them to people, pages, screens or email.
func (a *App) adminProfiles(r *http.Request) (any, error) {
	caller, err := auth.RequireType(r, meta.AdminProfiles, meta.AdminUsers, meta.AdminLook, meta.AdminEmail, meta.AdminPlugins, meta.AdminOversight)
	if err != nil {
		return nil, err
	}
	profiles, err := store.Profiles(r.Context(), a.DB)
	if err != nil || caller.Can(meta.AdminProfiles) {
		return profiles, err
	}
	choices := make([]profileChoice, len(profiles))
	for i, p := range profiles {
		choices[i] = profileChoice{ID: p.ID, Name: p.Name, Builtin: p.Builtin, HoldsAdmin: p.Permissions.HoldsAdmin()}
	}
	return choices, nil
}

func (a *App) findProfile(r *http.Request) (*store.Profile, error) {
	if _, err := auth.RequireType(r, meta.AdminProfiles); err != nil {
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
	if err := input.Permissions.CheckAdminTypes(); err != nil {
		return api.Fail(http.StatusBadRequest, strings.ToUpper(err.Error()[:1])+err.Error()[1:])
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
	if _, err := auth.RequireType(r, meta.AdminProfiles); err != nil {
		return nil, err
	}
	var profile store.Profile
	if err := readProfile(r, &profile); err != nil {
		return nil, err
	}
	if err := a.checkRequireMFA(r, false, &profile); err != nil {
		return nil, err
	}
	if err := a.saveProfile(r, &profile); err != nil {
		return nil, err
	}
	a.Audit(r, store.AuditProfileCreated, AuditOptions{Target: "profile", TargetID: profile.ID,
		Detail: map[string]any{"name": profile.Name, "permissions": permissionDetail(profile.Permissions)}})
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
		if held := profile.Permissions.AdminTypes; held != nil && len(held) < len(meta.AdminTypes()) {
			return nil, api.Fail(http.StatusBadRequest, "The Admin profile always has every admin permission type")
		}
		profile.Permissions = meta.PermissionSet{Objects: map[string]meta.ObjectPermission{}, Fields: map[string]meta.FieldAccess{}}
	}
	if err := a.checkRequireMFA(r, wasRequired, profile); err != nil {
		return nil, err
	}
	if err := a.saveProfile(r, profile); err != nil {
		return nil, err
	}
	if profile.IsAdmin() {
		profile.Permissions.AdminTypes = meta.AdminTypes()
	}
	if profile.RequireMFA && !wasRequired {
		if err := a.signOutWithoutMFA(r, profile); err != nil {
			return nil, err
		}
	}
	a.Audit(r, store.AuditProfileUpdated, AuditOptions{Target: "profile", TargetID: profile.ID,
		Detail: map[string]any{"name": profile.Name, "permissions": permissionDetail(profile.Permissions),
			"requireMfa": profile.RequireMFA}})
	return profile, nil
}

// signOutWithoutMFA signs out the people a new two-step sign-in requirement
// covers who have not set it up, to do so when they sign in again. The
// Admin profile's covers every profile holding an admin permission type.
func (a *App) signOutWithoutMFA(r *http.Request, profile *store.Profile) error {
	// A server without the key can't set it up, and doesn't ask for it.
	if !mfa.Available(a.Cipher) {
		return nil
	}
	covered := []string{profile.ID}
	if profile.IsAdmin() {
		all, err := store.Profiles(r.Context(), a.DB)
		if err != nil {
			return err
		}
		for _, p := range all {
			if !p.IsAdmin() && p.Permissions.HoldsAdmin() {
				covered = append(covered, p.ID)
			}
		}
	}
	for _, id := range covered {
		if err := store.DeleteSessionsWithoutMFA(r.Context(), a.DB, id); err != nil {
			return err
		}
	}
	return nil
}

// checkRequireMFA settles whether a profile being saved requires two-step
// sign-in. One that holds an admin permission type follows the Admin
// profile, whatever was asked. For the rest it refuses to start requiring it
// on a server that cannot do it: everyone on the profile would be locked
// out. A profile that already requires it may be saved as it is.
func (a *App) checkRequireMFA(r *http.Request, was bool, profile *store.Profile) error {
	if !profile.IsAdmin() && profile.Permissions.HoldsAdmin() {
		required, err := store.AdminRequiresMFA(r.Context(), a.DB)
		profile.RequireMFA = required
		return err
	}
	if profile.RequireMFA && !was && !mfa.Available(a.Cipher) {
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
	if len(p.AdminTypes) > 0 {
		detail["adminTypes"] = p.AdminTypes
	}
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
