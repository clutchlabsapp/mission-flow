package app

import (
	"errors"
	"net/http"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/mfa"
	"github.com/clutchlabsapp/mission-flow/server/internal/must"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// Two-step sign-in: a code from an authenticator app after the password.
// Each person may turn it on; a profile can require it.
//
// Signing in with it takes two requests. The password step (login) answers
// with a ticket, signed and short-lived, instead of a session; the code step
// (verify) takes the ticket and a code and starts the session. Someone whose
// profile requires it, and who has not set it up, sets it up with their
// ticket (setup, then confirm) and is signed in when they confirm.
func (a *App) mfaRoutes(router *api.Router) {
	router.HandleWriter("POST /api/auth/mfa/verify", a.verifyMFA)
	router.Handle("POST /api/auth/mfa/setup", a.setupMFA)
	router.HandleWriter("POST /api/auth/mfa/confirm", a.confirmMFA)
	router.Handle("POST /api/auth/mfa/disable", a.disableMFA)
	router.Handle("POST /api/auth/mfa/recovery-codes", a.renewRecoveryCodes)
	router.Handle("POST /api/admin/users/{id}/reset-mfa", a.together((*App).resetUserMFA))
}

// mfaChallengeResponse is the password step's answer when a code is needed.
type mfaChallengeResponse struct {
	// MFA is mfa.PurposeCode (type a code) or mfa.PurposeEnroll (set it up).
	MFA    string `json:"mfa"`
	Ticket string `json:"ticket"`
}

// mfaChallenge is what a user who typed the right password must do next,
// or nil when they can be signed in.
func (a *App) mfaChallenge(user *store.User) (*mfaChallengeResponse, error) {
	purpose := ""
	switch {
	case user.MFAEnabled:
		purpose = mfa.PurposeCode
		// Fail closed: without the key no code can be checked. (Startup
		// refuses to run without it while secrets are stored, so this is a
		// key removed while the server runs.)
		if !mfa.Available(a.Cipher) {
			return nil, api.Fail(http.StatusServiceUnavailable,
				"Two-step sign-in is not working: the server's ENCRYPTION_KEY is not set. Ask an administrator")
		}
	case user.MFARequired && mfa.Available(a.Cipher):
		purpose = mfa.PurposeEnroll
	default:
		// Not required; or required, but it cannot be set up without the
		// key. The Admin profile requires it from the start, and refusing
		// here would lock every administrator of a server without the key
		// out of the Setup screens that explain it. Setup warns instead.
		return nil, nil
	}
	// Available has seen that there is a key to sign with.
	ticket := must.Get(mfa.Ticket{Purpose: purpose, UserID: user.ID, Expires: time.Now().Add(mfa.TicketLifetime),
		Password: mfa.PasswordFingerprint(user.PasswordHash)}.Sign(a.Cipher))
	return &mfaChallengeResponse{MFA: purpose, Ticket: ticket}, nil
}

// ticketUser is the user a ticket was given to, while it is still good: not
// expired, the user still active, and their password unchanged.
func (a *App) ticketUser(r *http.Request, text, purpose string) (*store.User, error) {
	expired := api.Fail(http.StatusUnauthorized, "That took too long. Please sign in again")
	ticket, err := mfa.ReadTicket(a.Cipher, text, purpose, time.Now())
	if err != nil {
		return nil, expired
	}
	user, err := a.activeUser(r.Context(), ticket.UserID)
	if err != nil {
		return nil, err
	}
	if user == nil || mfa.PasswordFingerprint(user.PasswordHash) != ticket.Password {
		return nil, expired
	}
	// A ticket to set up two-step sign-in is spent once it is set up, so it
	// cannot replace the secret; one to type a code needs a secret to check.
	if (purpose == mfa.PurposeEnroll && (user.MFAEnabled || !user.MFARequired)) ||
		(purpose == mfa.PurposeCode && !user.MFAEnabled) {
		return nil, expired
	}
	return user, nil
}

// allowAttempt counts one code or password attempt against the user and the
// client's address.
func (a *App) allowAttempt(r *http.Request, userID string) error {
	addressOK := a.SignInAddressLimiter == nil || a.SignInAddressLimiter.Allow(a.ClientIP(r))
	userOK := a.MFALimiter == nil || a.MFALimiter.Allow(userID)
	if !addressOK || !userOK {
		return tooManyAttempts()
	}
	return nil
}

// verifyMFA is the code step of signing in. The code is from the app, or
// one of the user's recovery codes.
func (a *App) verifyMFA(w http.ResponseWriter, r *http.Request) (any, error) {
	var input struct {
		Ticket string `json:"ticket"`
		Code   string `json:"code"`
	}
	if err := api.DecodeRequired(r, &input, "ticket", "code"); err != nil {
		return nil, err
	}
	user, err := a.ticketUser(r, input.Ticket, mfa.PurposeCode)
	if err != nil {
		return nil, err
	}
	if err := a.allowAttempt(r, user.ID); err != nil {
		a.Audit(r, store.AuditMFAFailed, AuditOptions{ActorEmail: user.Email})
		retryAfter(w, err)
		return nil, err
	}
	// The code is used up only if the person is signed in with it.
	var used string
	err = a.DB.InTx(r.Context(), func(d *db.DB) error {
		inside := a.on(d)
		var err error
		if used, err = inside.checkCode(r, user, input.Code, true); err != nil || used == "" {
			return err
		}
		_, err = inside.startSession(w, r, user)
		return err
	})
	if err != nil {
		return nil, err
	}
	if used == "" {
		a.Audit(r, store.AuditMFAFailed, AuditOptions{ActorEmail: user.Email})
		return nil, api.Fail(http.StatusUnauthorized, "That code is not right. Check the time on your phone, or use a recovery code")
	}
	return user.Public(), nil
}

// checkCode checks a code against the user's secret, and uses it up. It
// returns "app" or "recovery" for the kind of code that matched, or "" for
// none. Recovery codes count only when allowRecovery is set.
func (a *App) checkCode(r *http.Request, user *store.User, code string, allowRecovery bool) (string, error) {
	ctx := r.Context()
	stored, err := store.UserMFA(ctx, a.DB, user.ID)
	if err != nil || !stored.Enabled() {
		return "", err
	}
	if mfa.LooksLikeCode(code) {
		secret, ok := mfa.Open(a.Cipher, stored.Secret)
		if !ok {
			return "", api.Fail(http.StatusServiceUnavailable,
				"Two-step sign-in is not working: the server cannot open your secret with its ENCRYPTION_KEY. Ask an administrator")
		}
		step, ok := mfa.Check(secret, code, time.Now())
		if !ok {
			return "", nil
		}
		fresh, err := store.UseMFAStep(ctx, a.DB, user.ID, step)
		if err != nil || !fresh {
			return "", err
		}
		// A secret sealed under a key since replaced moves to the current
		// one, so the old key can be retired.
		if !a.Cipher.IsCurrent(stored.Secret) {
			if sealed, err := mfa.Seal(a.Cipher, secret); err == nil {
				if err := store.ResealMFA(ctx, a.DB, user.ID, sealed); err != nil {
					a.Log.Warn("could not re-encrypt a two-step sign-in secret", "error", err)
				}
			}
		}
		return "app", nil
	}
	if !allowRecovery {
		return "", nil
	}
	found, err := store.UseRecoveryCode(ctx, a.DB, user.ID, mfa.HashRecoveryCode(code))
	if err != nil || !found {
		return "", err
	}
	a.Audit(r, store.AuditRecoveryCodeUsed, AuditOptions{ActorEmail: user.Email,
		Detail: map[string]any{"left": len(stored.Recovery) - 1}})
	return "recovery", nil
}

// mfaSubject is who a setup or confirm request is for: the signed-in user,
// or, with a ticket, someone part-way through signing in whose profile
// requires two-step sign-in. viaTicket says which.
func (a *App) mfaSubject(r *http.Request, ticket string) (user *store.User, viaTicket bool, err error) {
	if ticket != "" {
		user, err := a.ticketUser(r, ticket, mfa.PurposeEnroll)
		return user, true, err
	}
	caller, err := auth.Require(r)
	if err != nil {
		return nil, false, err
	}
	// An API token is a program, not a person with a phone.
	if caller.TokenID != nil {
		return nil, false, api.Fail(http.StatusForbidden, "Two-step sign-in is set up by the person, in the app")
	}
	user, err = a.activeUser(r.Context(), caller.UserID)
	if err == nil && user == nil {
		err = api.Fail(http.StatusUnauthorized, "Unauthorized")
	}
	return user, false, err
}

// checkPasswordAgain asks a signed-in user for their password before a
// change to their two-step sign-in, so a session left open on a shared
// computer cannot change it.
func (a *App) checkPasswordAgain(r *http.Request, user *store.User, password string) error {
	if err := a.allowAttempt(r, user.ID); err != nil {
		return err
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) != nil {
		return api.Fail(http.StatusForbidden, "That password is not right")
	}
	return nil
}

func (a *App) mfaAvailable() error {
	if !mfa.Available(a.Cipher) {
		return api.Fail(http.StatusConflict,
			"Two-step sign-in needs the server's ENCRYPTION_KEY to be set. Ask an administrator")
	}
	return nil
}

// setupMFA makes a new secret and shows it, as a QR code and as text. It
// is not used until a code from it is confirmed; until then any secret
// already in use keeps working.
func (a *App) setupMFA(r *http.Request) (any, error) {
	var input struct {
		Ticket   string `json:"ticket"`
		Password string `json:"password"`
	}
	if err := api.Decode(r, &input); err != nil {
		return nil, err
	}
	if err := a.mfaAvailable(); err != nil {
		return nil, err
	}
	user, viaTicket, err := a.mfaSubject(r, input.Ticket)
	if err != nil {
		return nil, err
	}
	if !viaTicket {
		if err := a.checkPasswordAgain(r, user, input.Password); err != nil {
			return nil, err
		}
	}
	branding, err := store.CurrentBranding(r.Context(), a.DB)
	if err != nil {
		return nil, err
	}
	setup, err := mfa.NewSetup(a.Cipher, branding.AppName, user.Email)
	if err != nil {
		return nil, err
	}
	if err := store.SetPendingMFA(r.Context(), a.DB, user.ID, setup.Sealed); err != nil {
		return nil, err
	}
	return setup, nil
}

// confirmResponse is a setup confirmed: the recovery codes, shown this once,
// and the user, signed in when they came with a ticket.
type confirmResponse struct {
	RecoveryCodes []string          `json:"recoveryCodes"`
	User          *store.PublicUser `json:"user,omitempty"`
}

// confirmMFA turns two-step sign-in on, once a code from the new secret
// shows the app has it. Every other session is signed out.
func (a *App) confirmMFA(w http.ResponseWriter, r *http.Request) (any, error) {
	var input struct {
		Ticket string `json:"ticket"`
		Code   string `json:"code"`
	}
	if err := api.DecodeRequired(r, &input, "code"); err != nil {
		return nil, err
	}
	if err := a.mfaAvailable(); err != nil {
		return nil, err
	}
	user, viaTicket, err := a.mfaSubject(r, input.Ticket)
	if err != nil {
		return nil, err
	}
	ctx := r.Context()
	if err := a.allowAttempt(r, user.ID); err != nil {
		retryAfter(w, err)
		return nil, err
	}
	stored, err := store.UserMFA(ctx, a.DB, user.ID)
	if err != nil {
		return nil, err
	}
	secret, ok := mfa.Open(a.Cipher, stored.Pending)
	if !ok {
		return nil, api.Fail(http.StatusConflict, "Start setting up two-step sign-in again")
	}
	step, ok := mfa.Check(secret, input.Code, time.Now())
	if !ok {
		return nil, api.Fail(http.StatusBadRequest, "That code is not right. Check the time on your phone and try the newest code")
	}
	codes, hashes := mfa.NewRecoveryCodes()
	response := confirmResponse{RecoveryCodes: codes}
	// All or nothing: were it left on after an error, the person would never
	// have seen their recovery codes.
	err = a.DB.InTx(ctx, func(d *db.DB) error {
		return a.on(d).turnOnMFA(w, r, user, viaTicket, func() error {
			return store.EnableMFA(ctx, d, user.ID, stored.Pending, step, hashes)
		})
	})
	if errors.Is(err, store.ErrMFAChanged) {
		return nil, api.Fail(http.StatusConflict, "Two-step sign-in was set up again elsewhere. Start again")
	}
	if err != nil {
		return nil, err
	}
	a.Audit(r, store.AuditMFAEnabled, AuditOptions{ActorEmail: user.Email, Target: "user", TargetID: user.ID,
		Detail: map[string]any{"replaced": stored.Enabled()}})
	if viaTicket {
		public := user.Public()
		public.MFAEnabled = true
		response.User = &public
	}
	return response, nil
}

// turnOnMFA saves two-step sign-in and ends the sessions from before it.
// Someone signing in gets a new one; someone signed in already keeps
// theirs, so one stolen before does not outlive the change.
func (a *App) turnOnMFA(w http.ResponseWriter, r *http.Request, user *store.User, signingIn bool, save func() error) error {
	if err := save(); err != nil {
		return err
	}
	if signingIn {
		if err := store.DeleteUserSessions(r.Context(), a.DB, user.ID); err != nil {
			return err
		}
		_, err := a.startSession(w, r, user)
		return err
	}
	cookie, err := r.Cookie(auth.CookieName)
	if err != nil {
		return nil
	}
	return store.DeleteOtherSessions(r.Context(), a.DB, user.ID, cookie.Value)
}

// disableMFA turns the user's own two-step sign-in off, unless their
// profile requires it.
func (a *App) disableMFA(r *http.Request) (any, error) {
	var input struct {
		Password string `json:"password"`
	}
	if err := api.DecodeRequired(r, &input, "password"); err != nil {
		return nil, err
	}
	user, _, err := a.mfaSubject(r, "")
	if err != nil {
		return nil, err
	}
	if user.MFARequired {
		return nil, api.Fail(http.StatusForbidden, "Your profile requires two-step sign-in, so it cannot be turned off")
	}
	if err := a.checkPasswordAgain(r, user, input.Password); err != nil {
		return nil, err
	}
	if err := store.ResetMFA(r.Context(), a.DB, user.ID); err != nil {
		return nil, err
	}
	a.Audit(r, store.AuditMFADisabled, AuditOptions{Target: "user", TargetID: user.ID})
	return nil, nil
}

// renewRecoveryCodes replaces the user's recovery codes: the old ones stop
// working, and the new ones are shown this once.
func (a *App) renewRecoveryCodes(r *http.Request) (any, error) {
	var input struct {
		Password string `json:"password"`
	}
	if err := api.DecodeRequired(r, &input, "password"); err != nil {
		return nil, err
	}
	user, _, err := a.mfaSubject(r, "")
	if err != nil {
		return nil, err
	}
	if !user.MFAEnabled {
		return nil, api.Fail(http.StatusConflict, "Set up two-step sign-in first")
	}
	if err := a.checkPasswordAgain(r, user, input.Password); err != nil {
		return nil, err
	}
	codes, hashes := mfa.NewRecoveryCodes()
	if err := store.SetRecoveryCodes(r.Context(), a.DB, user.ID, hashes); err != nil {
		return nil, err
	}
	a.Audit(r, store.AuditRecoveryCodesReset, AuditOptions{Target: "user", TargetID: user.ID})
	return confirmResponse{RecoveryCodes: codes}, nil
}

// resetUserMFA is an administrator turning someone's two-step sign-in off,
// for a lost phone. They are signed out; if their profile requires it, they
// set it up again when they next sign in.
func (a *App) resetUserMFA(r *http.Request) (any, error) {
	caller, err := auth.RequireType(r, meta.AdminUsers)
	if err != nil {
		return nil, err
	}
	ctx := r.Context()
	user, err := store.UserByID(ctx, a.DB, r.PathValue("id"))
	if err != nil {
		return nil, err
	}
	if user == nil || user.IsPluginUser() {
		return nil, api.Fail(http.StatusNotFound, "User not found")
	}
	if err := checkMayChange(caller, user); err != nil {
		return nil, err
	}
	if err := store.ResetMFA(ctx, a.DB, user.ID); err != nil {
		return nil, err
	}
	if err := store.DeleteUserSessions(ctx, a.DB, user.ID); err != nil {
		return nil, err
	}
	a.Audit(r, store.AuditMFAReset, AuditOptions{Target: "user", TargetID: user.ID,
		Detail: map[string]any{"email": user.Email}})
	user.MFAEnabled = false
	return user.Public(), nil
}

// mfaStatus is the signed-in user's two-step sign-in, for their account
// page.
type mfaStatus struct {
	// Available is false on a server without ENCRYPTION_KEY.
	Available     bool `json:"available"`
	Enabled       bool `json:"enabled"`
	Required      bool `json:"required"`
	RecoveryCodes int  `json:"recoveryCodesLeft"`
}

func (a *App) mfaStatus(r *http.Request, user *store.User) (mfaStatus, error) {
	status := mfaStatus{Available: mfa.Available(a.Cipher), Enabled: user.MFAEnabled, Required: user.MFARequired}
	if user.MFAEnabled {
		stored, err := store.UserMFA(r.Context(), a.DB, user.ID)
		if err != nil {
			return status, err
		}
		status.RecoveryCodes = len(stored.Recovery)
	}
	return status, nil
}
