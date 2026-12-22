package app

import (
	"net/http"
	"strings"
	"sync"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// firstAdmin lets one first-run sign-up through at a time, so two can't
// both find the database empty.
var firstAdmin sync.Mutex

// ClaimAsAdmin makes the first administrator on a database with no users,
// and signs them in: the desktop app's first-run screen, where the person
// who installed MissionFlow chooses their own email and password. Once
// anyone has an account it refuses, so it can't add a second administrator.
func (a *App) ClaimAsAdmin(w http.ResponseWriter, r *http.Request, email, name, password string) (*store.User, error) {
	firstAdmin.Lock()
	defer firstAdmin.Unlock()
	ctx := r.Context()
	users, err := store.Users(ctx, a.DB)
	if err != nil {
		return nil, err
	}
	if len(users) > 0 {
		return nil, api.Fail(http.StatusConflict, "MissionFlow is already set up. Sign in instead")
	}
	email = strings.TrimSpace(email)
	if local, domain, found := strings.Cut(email, "@"); !found || local == "" || domain == "" || strings.Contains(domain, "@") {
		return nil, api.Fail(http.StatusBadRequest, "That is not an email address")
	}
	if strings.HasSuffix(strings.ToLower(email), store.PluginUserDomain) {
		return nil, api.Fail(http.StatusBadRequest, "Addresses ending "+store.PluginUserDomain+" are kept for plugins")
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, api.Fail(http.StatusBadRequest, "Type your name")
	}
	hash, err := passwordHash(password)
	if err != nil {
		return nil, err
	}
	adminID, err := store.AdminProfileID(ctx, a.DB)
	if err != nil {
		return nil, err
	}
	user := &store.User{Email: email, PasswordHash: hash, Name: name, IsAdmin: true, IsActive: true, ProfileID: &adminID}
	// Together: an account without the sign-in would be told "already set up"
	// when they try again.
	err = a.DB.InTx(ctx, func(d *db.DB) error {
		if err := store.CreateUser(ctx, d, user); err != nil {
			return err
		}
		_, err := a.on(d).startSession(w, r, user)
		return err
	})
	if err != nil {
		return nil, err
	}
	return user, nil
}

// HasUsers says whether anyone has an account yet.
func (a *App) HasUsers(r *http.Request) (bool, error) {
	users, err := store.Users(r.Context(), a.DB)
	return len(users) > 0, err
}
