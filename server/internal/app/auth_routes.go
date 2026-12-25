package app

import (
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/must"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

func (a *App) authRoutes(router *api.Router) {
	router.HandleWriter("POST /api/auth/login", a.login)
	router.HandleWriter("POST /api/auth/logout", a.logout)
	router.Handle("GET /api/auth/me", a.me)
	router.Handle("PATCH /api/auth/me", a.updateMe)
	router.Handle("GET /api/auth/pronouns", a.pronouns)
}

// login checks an email and password and starts a session. A wrong email
// and a wrong password look the same to the caller, but are logged: a run of
// failures against one address is what an administrator needs to see.
//
// Someone with two-step sign-in, or whose profile requires it, gets no
// session yet: they get a ticket, and finish with a code (or by setting it
// up) at the MFA routes.
func (a *App) login(w http.ResponseWriter, r *http.Request) (any, error) {
	user, err := a.checkPassword(r)
	if err != nil {
		retryAfter(w, err)
		return nil, err
	}
	if challenge, err := a.mfaChallenge(user); challenge != nil || err != nil {
		return challenge, err
	}
	if _, err := a.startSession(w, r, user); err != nil {
		return nil, err
	}
	return user.Public(), nil
}

// retryAfter tells a client that was rate limited when to try again.
func retryAfter(w http.ResponseWriter, err error) {
	var abort api.Abort
	if errors.As(err, &abort) && abort.Status == http.StatusTooManyRequests {
		w.Header().Set("Retry-After", strconv.Itoa(int(SignInWindow.Seconds())))
	}
}

// startSession signs a user in: a new session, its cookie, and the audit
// entry. It returns the session's token.
func (a *App) startSession(w http.ResponseWriter, r *http.Request, user *store.User) (string, error) {
	return a.startSessionWith(w, r, user, nil)
}

// sessionEnds is when a session started now ends. One that a temporary
// password may have started ends no later than the password does.
func (a *App) sessionEnds(user *store.User) time.Time {
	now := time.Now()
	ends := now.Add(time.Duration(a.Config.SessionTTLDays) * 24 * time.Hour)
	if t := user.PasswordExpiresAt; t != nil && t.After(now) && t.Before(ends) {
		return *t
	}
	return ends
}

// startSessionWith is startSession, with more to say in the audit entry.
func (a *App) startSessionWith(w http.ResponseWriter, r *http.Request, user *store.User, detail map[string]any) (string, error) {
	ctx := r.Context()
	if err := store.DeleteExpiredSessions(ctx, a.DB); err != nil {
		a.Log.Warn("could not remove expired sessions", "error", err)
	}
	token := auth.NewSessionToken()
	expires := a.sessionEnds(user)
	err := a.DB.InTx(ctx, func(d *db.DB) error {
		if err := store.CreateSession(ctx, d, token, user.ID, expires); err != nil {
			return err
		}
		return a.on(d).rememberSite(r, user)
	})
	if err != nil {
		return "", err
	}
	// No target: the actor already names who signed in.
	a.Audit(r, store.AuditSignIn, AuditOptions{ActorEmail: user.Email, Detail: detail})
	http.SetCookie(w, &http.Cookie{
		Name:     auth.CookieName,
		Value:    token,
		Path:     "/",
		Expires:  expires,
		Secure:   a.BrowserIsOnHTTPS(r),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	return token, nil
}

// unknownUserHash is a hash of nothing anyone can type, at the cost real
// passwords are hashed with.
var unknownUserHash = must.Get(bcrypt.GenerateFromPassword([]byte(auth.NewSessionToken()), bcrypt.DefaultCost))

// checkPassword is the first step of signing in: the user whose email and
// password were sent, or why not.
func (a *App) checkPassword(r *http.Request) (*store.User, error) {
	var input struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := api.DecodeRequired(r, &input, "email", "password"); err != nil {
		return nil, err
	}
	ctx := r.Context()
	email := strings.ToLower(strings.TrimSpace(input.Email))
	// Both limits count every attempt, so a script learns nothing from which
	// one stops it, and each attempt costs a bcrypt comparison worth capping.
	addressOK := a.SignInAddressLimiter == nil || a.SignInAddressLimiter.Allow(a.ClientIP(r))
	emailOK := a.SignInEmailLimiter == nil || a.SignInEmailLimiter.Allow(email)
	if !addressOK || !emailOK {
		a.Audit(r, store.AuditSignInFailed, AuditOptions{ActorEmail: email})
		return nil, tooManyAttempts()
	}
	user, err := store.UserByEmail(ctx, a.DB, email)
	if err != nil {
		return nil, err
	}
	// With no such user, compare against a stand-in hash anyway, so a wrong
	// email takes as long as a wrong password and does not reveal who has an
	// account.
	hash := unknownUserHash
	if user != nil {
		hash = []byte(user.PasswordHash)
	}
	matched := bcrypt.CompareHashAndPassword(hash, []byte(input.Password)) == nil
	if user == nil || !user.IsActive || user.IsPluginUser() || !matched {
		a.Audit(r, store.AuditSignInFailed, AuditOptions{ActorEmail: email})
		return nil, api.Fail(http.StatusUnauthorized, "Invalid email or password")
	}
	// A password set before it was banned still matches; it is refused all
	// the same.
	if auth.IsBannedPassword(input.Password) {
		a.Audit(r, store.AuditSignInFailed, AuditOptions{ActorEmail: email})
		return nil, api.Fail(http.StatusForbidden,
			"This password is no longer allowed. Ask an administrator to set you a new one")
	}
	if user.PasswordExpiresAt != nil && !time.Now().Before(*user.PasswordExpiresAt) {
		a.Audit(r, store.AuditSignInFailed, AuditOptions{ActorEmail: email})
		return nil, api.Fail(http.StatusForbidden,
			"This password was temporary, and it has expired. Ask an administrator to set you a new one")
	}
	return user, nil
}

func tooManyAttempts() error {
	return api.Fail(http.StatusTooManyRequests, "Too many sign-in attempts. Please wait a few minutes and try again.")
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
	MFA         mfaStatus          `json:"mfa"`
	// FileLimitMB is the largest file they can put on a record.
	FileLimitMB int `json:"fileLimitMB"`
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
	status, err := a.mfaStatus(r, user)
	if err != nil {
		return nil, err
	}
	limit, err := store.FileLimit(r.Context(), a.DB)
	if err != nil {
		return nil, err
	}
	return meResponse{User: user.Public(), Permissions: caller.Permissions, MFA: status, FileLimitMB: limit >> 20}, nil
}

// MinNameLetters is the fewest letters a name may have.
const MinNameLetters = 2

// MaxNameLength is the longest name, in characters.
const MaxNameLength = 100

// checkName is a name tidied up, or why it cannot be used.
func checkName(name string) (string, error) {
	name = strings.Join(strings.Fields(name), " ")
	letters := 0
	for _, r := range name {
		if unicode.IsLetter(r) {
			letters++
		}
	}
	switch {
	case letters < MinNameLetters:
		return "", api.Fail(http.StatusBadRequest, "A name needs at least two letters")
	case utf8.RuneCountInString(name) > MaxNameLength:
		return "", api.Fail(http.StatusBadRequest, "A name can be up to 100 characters")
	}
	return name, nil
}

// MaxPronunciationLength is the longest name pronunciation, in characters.
const MaxPronunciationLength = 200

// updateMe changes what the signed-in person says about themselves: their
// name, pronouns and how to say their name. Each is optional; only what is
// sent changes. Not their email: it is how they sign in, so only an
// administrator changes it. Nor their profile, which is what they may do.
func (a *App) updateMe(r *http.Request) (any, error) {
	user, _, err := a.mfaSubject(r, "")
	if err != nil {
		return nil, err
	}
	var input struct {
		Name              *string `json:"name"`
		Pronouns          *string `json:"pronouns"`
		NamePronunciation *string `json:"namePronunciation"`
		Language          *string `json:"language"`
	}
	if err := api.Decode(r, &input); err != nil {
		return nil, err
	}
	changed := map[string]any{}
	if input.Name != nil {
		name, err := checkName(*input.Name)
		if err != nil {
			return nil, err
		}
		if name != user.Name {
			user.Name, changed["name"] = name, name
		}
	}
	if input.Pronouns != nil && *input.Pronouns != user.Pronouns {
		choices, _, err := store.Pronouns(r.Context(), a.DB)
		if err != nil {
			return nil, err
		}
		// Blank is not saying; anything else is one of the choices.
		if *input.Pronouns != "" && !slices.Contains(choices, *input.Pronouns) {
			return nil, api.Fail(http.StatusBadRequest, "Choose pronouns from the list")
		}
		user.Pronouns, changed["pronouns"] = *input.Pronouns, *input.Pronouns
	}
	if input.NamePronunciation != nil {
		said := strings.Join(strings.Fields(*input.NamePronunciation), " ")
		if utf8.RuneCountInString(said) > MaxPronunciationLength {
			return nil, api.Fail(http.StatusBadRequest, "A name pronunciation can be up to 200 characters")
		}
		if said != user.NamePronunciation {
			user.NamePronunciation, changed["namePronunciation"] = said, said
		}
	}
	if input.Language != nil && *input.Language != user.Language {
		code := strings.TrimSpace(*input.Language)
		// Blank is not choosing: the browser's own setting decides again.
		// Anything else is one of the languages this install offers.
		if err := a.offersLanguage(r, code); err != nil {
			return nil, err
		}
		user.Language, changed["language"] = code, code
	}
	if len(changed) > 0 {
		if err := store.UpdateUser(r.Context(), a.DB, user); err != nil {
			return nil, err
		}
		changed["email"], changed["by"] = user.Email, "themselves"
		a.Audit(r, store.AuditUserUpdated, AuditOptions{Target: "user", TargetID: user.ID, Detail: changed})
	}
	return user.Public(), nil
}

// pronouns are the pronouns people can choose for themselves.
func (a *App) pronouns(r *http.Request) (any, error) {
	if _, err := auth.Require(r); err != nil {
		return nil, err
	}
	choices, _, err := store.Pronouns(r.Context(), a.DB)
	if err != nil {
		return nil, err
	}
	return map[string]any{"choices": choices}, nil
}
