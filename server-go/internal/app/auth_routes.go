package app

import (
	"net/http"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/clutchlabsapp/mission-flow/server-go/internal/api"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/store"
)

func (a *App) authRoutes(router *api.Router) {
	router.HandleWriter("POST /api/auth/login", a.login)
	router.HandleWriter("POST /api/auth/logout", a.logout)
	router.Handle("GET /api/auth/me", a.me)
}

// login checks an email and password and starts a session. A wrong email
// and a wrong password look the same to the caller, but are logged: a run of
// failures against one address is what an administrator needs to see.
func (a *App) login(w http.ResponseWriter, r *http.Request) (any, error) {
	user, token, expires, err := a.signIn(r)
	if err != nil {
		return nil, err
	}
	http.SetCookie(w, &http.Cookie{
		Name:     auth.CookieName,
		Value:    token,
		Path:     "/",
		Expires:  expires,
		Secure:   a.BrowserIsOnHTTPS(r),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	return user.Public(), nil
}

func (a *App) signIn(r *http.Request) (*store.User, string, time.Time, error) {
	var input struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := api.DecodeRequired(r, &input, "email", "password"); err != nil {
		return nil, "", time.Time{}, err
	}
	ctx := r.Context()
	email := strings.ToLower(input.Email)
	user, err := store.UserByEmail(ctx, a.DB, email)
	if err != nil {
		return nil, "", time.Time{}, err
	}
	if user == nil || !user.IsActive ||
		bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(input.Password)) != nil {
		a.Audit(r, store.AuditSignInFailed, AuditOptions{ActorEmail: email})
		return nil, "", time.Time{}, api.Fail(http.StatusUnauthorized, "Invalid email or password")
	}

	if err := store.DeleteExpiredSessions(ctx, a.DB); err != nil {
		a.Log.Warn("could not remove expired sessions", "error", err)
	}
	token := auth.NewSessionToken()
	expires := time.Now().Add(time.Duration(a.Config.SessionTTLDays) * 24 * time.Hour)
	if err := store.CreateSession(ctx, a.DB, token, user.ID, expires); err != nil {
		return nil, "", time.Time{}, err
	}
	// No target: the actor already names who signed in.
	a.Audit(r, store.AuditSignIn, AuditOptions{ActorEmail: user.Email})
	return user, token, expires, nil
}

// logout ends the session and clears the cookie.
func (a *App) logout(w http.ResponseWriter, r *http.Request) (any, error) {
	if cookie, err := r.Cookie(auth.CookieName); err == nil {
		if err := store.DeleteSession(r.Context(), a.DB, cookie.Value); err != nil {
			return nil, err
		}
		a.Audit(r, store.AuditSignOut, AuditOptions{})
	}
	http.SetCookie(w, &http.Cookie{
		Name:     auth.CookieName,
		Value:    "",
		Path:     "/",
		Expires:  time.Unix(0, 0),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	return nil, nil
}

type meResponse struct {
	User        store.PublicUser   `json:"user"`
	Permissions meta.PermissionSet `json:"permissions"`
}

// me is the signed-in user and their permissions.
func (a *App) me(r *http.Request) (any, error) {
	caller, err := auth.Require(r)
	if err != nil {
		return nil, err
	}
	user, err := store.UserByID(r.Context(), a.DB, caller.UserID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, api.Fail(http.StatusUnauthorized, "Unauthorized")
	}
	return meResponse{User: user.Public(), Permissions: caller.Permissions}, nil
}
