package app

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// Authenticate works out who is calling, from an API token or else the
// session cookie, and carries it on the request. Nobody is turned away here:
// each route decides whether it needs a caller.
func (a *App) Authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		caller, err := a.tokenCaller(r)
		if err == nil && caller == nil {
			caller, err = a.sessionCaller(r)
		}
		if err != nil {
			a.API.WriteError(w, r, err)
			return
		}
		if caller != nil {
			r = auth.With(r, caller)
		}
		next.ServeHTTP(w, r)
	})
}

// bearerToken is the token of an "Authorization: Bearer x" header.
func bearerToken(r *http.Request) string {
	parts := strings.Split(r.Header.Get("Authorization"), " ")
	if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") {
		return ""
	}
	return parts[1]
}

func (a *App) tokenCaller(r *http.Request) (*auth.Context, error) {
	bearer := bearerToken(r)
	if !strings.HasPrefix(bearer, auth.TokenScheme) {
		return nil, nil
	}
	ctx := r.Context()
	token, err := store.TokenByHash(ctx, a.DB, auth.HashAPIToken(bearer))
	now := time.Now()
	if err != nil || token == nil || !token.IsActive || token.IsExpired(now) {
		return nil, err
	}
	user, err := a.activeUser(ctx, token.UserID)
	if err != nil || user == nil {
		return nil, err
	}
	if err := store.TouchToken(ctx, a.DB, token, now); err != nil {
		return nil, err
	}
	caller, err := a.callerFor(ctx, user)
	if err != nil {
		return nil, err
	}
	caller.TokenID = &token.ID
	return caller, nil
}

func (a *App) sessionCaller(r *http.Request) (*auth.Context, error) {
	cookie, err := r.Cookie(auth.CookieName)
	if err != nil || cookie.Value == "" {
		return nil, nil
	}
	ctx := r.Context()
	session, err := store.SessionByToken(ctx, a.DB, cookie.Value)
	if err != nil || session == nil {
		return nil, err
	}
	if session.ExpiresAt.Before(time.Now()) {
		return nil, store.DeleteSession(ctx, a.DB, cookie.Value)
	}
	user, err := a.activeUser(ctx, session.UserID)
	if err != nil || user == nil {
		return nil, err
	}
	return a.callerFor(ctx, user)
}

// activeUser is the user, or nil when they are gone or deactivated.
func (a *App) activeUser(ctx context.Context, id string) (*store.User, error) {
	user, err := store.UserByID(ctx, a.DB, id)
	if err != nil || user == nil || !user.IsActive || user.IsPluginUser() {
		return nil, err
	}
	return user, nil
}

// callerFor is the user as a caller, with every group they are in.
func (a *App) callerFor(ctx context.Context, user *store.User) (*auth.Context, error) {
	groups, err := store.UserGroups(ctx, a.DB, user.ID)
	if err != nil {
		return nil, err
	}
	return &auth.Context{
		UserID:      user.ID,
		Name:        user.Name,
		Email:       user.Email,
		IsAdmin:     user.IsAdmin,
		ProfileID:   user.ProfileID,
		Permissions: user.Permissions,
		Groups:      groups,
	}, nil
}
