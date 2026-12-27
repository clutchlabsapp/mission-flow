package app

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/email"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/must"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// Passwords people change themselves: in My account, knowing the old one, or
// from the sign-in page with a code sent to their email.
//
// A reset is three requests. The first asks for the email and always gets
// the same answer. The second checks the code, or the secret from the
// email's link, without using it up: email scanners open links. The third
// sends it again with the new password. The person then signs in as usual,
// two-step sign-in included.
func (a *App) passwordRoutes(router *api.Router) {
	router.HandleWriter("POST /api/auth/password", a.changePassword)
	router.Handle("GET /api/auth/password-reset", a.passwordResetOffered)
	router.HandleWriter("POST /api/auth/password-reset", a.requestPasswordReset)
	router.HandleWriter("POST /api/auth/password-reset/check", a.checkPasswordReset)
	router.HandleWriter("POST /api/auth/password-reset/finish", a.finishPasswordReset)
	router.Handle("PUT /api/admin/site-address", a.switchSiteAddress)
}

const (
	// ResetLifetime is how long a code and link work once sent.
	ResetLifetime = 30 * time.Minute
	// ResetsPerHour is how many codes one account is sent an hour. With
	// store.MaxResetTries, a stranger gets 25 guesses at a million codes.
	ResetsPerHour = 5
	// resetGoesStale is how long after a request its email may still go out.
	resetGoesStale = time.Hour
)

// resetRefusalTime is the least time a refused code takes to answer, so how
// long it took doesn't show whether there was an account to check it
// against. Tests shorten it.
var resetRefusalTime = 400 * time.Millisecond

// changePassword is the signed-in person choosing a new password. Their
// other sessions end, so one stolen before does not outlive the change.
func (a *App) changePassword(w http.ResponseWriter, r *http.Request) (any, error) {
	caller, err := auth.Require(r)
	if err != nil {
		return nil, err
	}
	if caller.TokenID != nil {
		return nil, api.Fail(http.StatusForbidden, "A password is changed by the person, in the app")
	}
	var input struct {
		Current string `json:"currentPassword"`
		New     string `json:"newPassword"`
	}
	if err := api.DecodeRequired(r, &input, "currentPassword", "newPassword"); err != nil {
		return nil, err
	}
	ctx := r.Context()
	user, err := a.activeUser(ctx, caller.UserID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, api.Fail(http.StatusUnauthorized, "Unauthorized")
	}
	if err := a.checkPasswordAgain(r, user, input.Current); err != nil {
		retryAfter(w, err)
		return nil, err
	}
	if err := checkNewPassword(user, input.New); err != nil {
		return nil, err
	}
	hash, err := passwordHash(input.New)
	if err != nil {
		return nil, err
	}
	keep := ""
	if cookie, err := r.Cookie(auth.CookieName); err == nil {
		keep = cookie.Value
	}
	err = a.DB.InTx(ctx, func(d *db.DB) error {
		if err := store.SetPassword(ctx, d, user.ID, hash); err != nil {
			return err
		}
		return store.DeleteOtherSessions(ctx, d, user.ID, keep)
	})
	if err != nil {
		return nil, err
	}
	a.Audit(r, store.AuditPasswordChanged, AuditOptions{Target: "user", TargetID: user.ID,
		Detail: map[string]any{"email": user.Email}})
	return nil, nil
}

// checkNewPassword refuses to keep a temporary password for good.
func checkNewPassword(user *store.User, password string) error {
	if user.PasswordExpiresAt != nil && bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) == nil {
		return api.Fail(http.StatusBadRequest, "Choose a password that's different from the temporary one")
	}
	return nil
}

// resetAccount is the email account password emails are sent from: the one
// chosen in Setup, or while that can't send, the first by name that is on and
// ready, so nobody is locked out over it. Nil if none.
func (a *App) resetAccount(ctx context.Context) (*email.Account, error) {
	accounts, err := a.emailStore().Accounts(ctx)
	if err != nil {
		return nil, err
	}
	chosen, err := store.PasswordSender(ctx, a.DB)
	if err != nil {
		return nil, err
	}
	var first *email.Account
	for _, account := range accounts {
		if !account.IsActive || !account.IsReady() {
			continue
		}
		if account.ID == chosen {
			return &account, nil
		}
		if first == nil {
			first = &account
		}
	}
	return first, nil
}

// missingForReset is what stops passwords being reset by email: "key" with
// no ENCRYPTION_KEY to sign codes with, "delivery" when email is only
// logged, and "account" with no email account that can send.
func (a *App) missingForReset(ctx context.Context) ([]string, error) {
	missing := []string{}
	if !a.Cipher.IsConfigured() {
		missing = append(missing, "key")
	}
	if a.Config.EmailLogOnly {
		missing = append(missing, "delivery")
	}
	account, err := a.resetAccount(ctx)
	if account == nil {
		missing = append(missing, "account")
	}
	return missing, err
}

// passwordResetOffered tells the sign-in page whether to offer a code by
// email, or to say to ask an administrator.
func (a *App) passwordResetOffered(r *http.Request) (any, error) {
	missing, err := a.missingForReset(r.Context())
	if err != nil {
		return nil, err
	}
	return map[string]bool{"byEmail": len(missing) == 0}, nil
}

func tooManyResets() error {
	return api.Fail(http.StatusTooManyRequests, "Too many tries. Please wait a few minutes and try again.")
}

// requestPasswordReset takes an email and always gives the same answer.
// Whether it has an account is only looked up after that.
func (a *App) requestPasswordReset(w http.ResponseWriter, r *http.Request) (any, error) {
	var input struct {
		Email string `json:"email"`
	}
	if err := api.DecodeRequired(r, &input, "email"); err != nil {
		return nil, err
	}
	address := strings.ToLower(strings.TrimSpace(input.Email))
	addressOK, emailOK := a.ResetAddressLimiter.Allow(a.ClientIP(r)), a.ResetEmailLimiter.Allow(address)
	if !addressOK || !emailOK {
		a.auditResetRefused(r, address, "too many requests")
		err := tooManyResets()
		retryAfter(w, err)
		return nil, err
	}
	missing, err := a.missingForReset(r.Context())
	if err != nil {
		return nil, err
	}
	if len(missing) > 0 {
		return nil, api.Fail(http.StatusConflict, "Passwords can't be reset by email here. Ask an administrator to set you a new one")
	}
	// The request's context ends with its answer; the work goes on.
	later := r.WithContext(context.WithoutCancel(r.Context()))
	a.Later(func() {
		if err := a.sendPasswordReset(later, address); err != nil {
			a.Log.Error("could not send a password reset", "error", err)
		}
	})
	return map[string]int{"minutes": int(ResetLifetime.Minutes())}, nil
}

func (a *App) auditResetRefused(r *http.Request, address, reason string) {
	a.Audit(r, store.AuditResetRefused, AuditOptions{ActorEmail: address, Detail: map[string]any{"reason": reason}})
}

// sendPasswordReset queues the email with a code, when the address has an
// account that may have one.
func (a *App) sendPasswordReset(r *http.Request, address string) error {
	ctx := r.Context()
	user, err := store.UserByEmail(ctx, a.DB, address)
	if err != nil {
		return err
	}
	if user == nil || !user.IsActive || user.IsPluginUser() {
		a.auditResetRefused(r, address, "no active account")
		return nil
	}
	refusal, err := a.resetRefusal(ctx, user)
	if err != nil {
		return err
	}
	if refusal != "" {
		a.auditResetRefused(r, address, refusal)
		return nil
	}
	account, err := a.resetAccount(ctx)
	if err != nil {
		return err
	}
	if account == nil {
		a.auditResetRefused(r, address, "no email account can send")
		return nil
	}
	page, err := a.emailLanguage(ctx, user, requestedLanguage(r))
	if err != nil {
		return err
	}
	err = a.DB.InTx(ctx, func(d *db.DB) error {
		inside := a.on(d)
		m, err := inside.resetEmail(ctx, account, user, page, "", "")
		if err != nil {
			return err
		}
		if err := inside.queueEmail(ctx, &m); err != nil {
			return err
		}
		made, err := store.CreatePasswordReset(ctx, d, user.ID, m.ID, page, ResetsPerHour, time.Now().Add(-time.Hour))
		if err != nil {
			return err
		}
		if !made {
			return errTooManyCodes
		}
		inside.Audit(r, store.AuditResetRequested, AuditOptions{ActorEmail: address, Target: "user", TargetID: user.ID})
		return nil
	})
	if errors.Is(err, errTooManyCodes) {
		a.auditResetRefused(r, address, err.Error())
		return nil
	}
	return err
}

// errTooManyCodes undoes a request past ResetsPerHour.
var errTooManyCodes = errors.New("this account was sent too many codes in the last hour")

// resetRefusal is why someone may not have a code, or "". Whoever can change
// the email accounts could send everyone's codes to themselves. So on a
// server, someone with an admin permission gets one only if two-step sign-in
// would still stop that person, or only administrators can change them.
func (a *App) resetRefusal(ctx context.Context, user *store.User) (string, error) {
	if a.Config.Desktop || !user.HoldsAdmin() || user.MFAEnabled {
		return "", nil
	}
	others, err := a.othersManageEmail(ctx)
	if err != nil || !others {
		return "", err
	}
	return "has admin permissions without two-step sign-in, and people who aren't administrators can change the email accounts", nil
}

// othersManageEmail is whether anyone who isn't an administrator can change
// the email accounts.
func (a *App) othersManageEmail(ctx context.Context) (bool, error) {
	users, err := store.Users(ctx, a.DB)
	if err != nil {
		return false, err
	}
	for _, user := range users {
		if user.IsActive && !user.IsAdmin && user.Permissions.HasAdmin(meta.AdminEmail) {
			return true, nil
		}
	}
	return false, nil
}

// resetEmail is the email with a code and, unless link is empty, a link. An
// empty code is one still to come. page is the language of the page that asked.
func (a *App) resetEmail(ctx context.Context, account *email.Account, user *store.User, page, code, link string) (email.Message, error) {
	branding, err := store.CurrentBranding(ctx, a.DB)
	if err != nil {
		return email.Message{}, err
	}
	language, err := a.emailLanguage(ctx, user, page)
	if err != nil {
		return email.Message{}, err
	}
	phrase, err := a.phrasesIn(ctx, language)
	if err != nil {
		return email.Message{}, err
	}
	if code == "" {
		code = phrase("(added as this email is sent, and not kept here)")
	}
	parts := []string{
		phrase("Hello {name},", "name", user.Name),
		phrase("Someone asked to reset your {app} password. If it was you, type this code on the page where you asked:", "app", branding.AppName),
		code,
	}
	if link != "" {
		parts = append(parts, phrase("Or open this link:"), link)
	}
	parts = append(parts,
		phrase("It works once, for {minutes} minutes.", "minutes", strconv.Itoa(int(ResetLifetime.Minutes()))),
		phrase("If it wasn't you, ignore this email. Your password stays the same. Don't give the code to anyone, even someone who says they work here."))
	return email.Message{AccountID: &account.ID, FromAddress: account.FromAddress, ToAddress: user.Email, Kind: email.PasswordReset,
		Subject: phrase("Reset your {app} password", "app", branding.AppName), Body: strings.Join(parts, "\n\n")}, nil
}

// signReset is what is stored for a code or link: useless without the server's
// key, so a copy of the database can't be searched for the code.
func (a *App) signReset(kind, id, secret string) string {
	mac := hmac.New(sha256.New, a.Cipher.SigningKey("password-reset-v1"))
	mac.Write([]byte(kind + "|" + strings.ToUpper(id) + "|" + secret))
	return hex.EncodeToString(mac.Sum(nil))
}

// FillEmail finishes a message as it is sent. A password reset gets its code
// and link only now, so neither is ever in the send log, and each try sends
// new ones.
func (a *App) FillEmail(ctx context.Context, m email.Message) (email.Message, error) {
	if m.Kind != email.PasswordReset {
		return m, nil
	}
	giveUp := func(reason string) (email.Message, error) { return m, email.PermanentError{Err: errors.New(reason)} }
	if !a.Cipher.IsConfigured() {
		return giveUp("the server's ENCRYPTION_KEY is not set")
	}
	err := a.DB.InTx(ctx, func(d *db.DB) error {
		inside := a.on(d)
		reset, err := store.PasswordResetByMessage(ctx, d, m.ID)
		if err != nil {
			return err
		}
		if reset == nil || time.Since(reset.CreatedAt) > resetGoesStale {
			return email.PermanentError{Err: errors.New("the password reset is no longer wanted")}
		}
		user, err := inside.activeUser(ctx, reset.UserID)
		if err != nil {
			return err
		}
		if user == nil {
			return email.PermanentError{Err: errors.New("the account is no longer active")}
		}
		// Who can change the email accounts may have changed since.
		refusal, err := inside.resetRefusal(ctx, user)
		if err != nil {
			return err
		}
		if refusal != "" {
			return email.PermanentError{Err: errors.New("this person " + refusal)}
		}
		site := ""
		if !a.Config.Desktop {
			if site, err = store.SiteAddress(ctx, d); err != nil {
				return err
			}
		}
		code := fmt.Sprintf("%06d", must.Get(rand.Int(rand.Reader, big.NewInt(1_000_000))).Int64())
		link := ""
		reset.CodeHash, reset.LinkHash = a.signReset("code", reset.ID, code), ""
		if site != "" {
			raw := make([]byte, 32)
			rand.Read(raw)
			secret := base64.RawURLEncoding.EncodeToString(raw)
			reset.LinkHash = a.signReset("link", "", secret)
			// After the #, which browsers never send, so no log has it.
			link = site + "/reset-password#" + secret
		}
		armed, err := store.ArmPasswordReset(ctx, d, *reset, time.Now().Add(ResetLifetime))
		if err != nil {
			return err
		}
		if !armed {
			return email.PermanentError{Err: errors.New("the password reset is no longer wanted")}
		}
		filled, err := inside.resetEmail(ctx, &email.Account{}, user, reset.Language, code, link)
		m.Subject, m.Body = filled.Subject, filled.Body
		return err
	})
	return m, err
}

// resetProof is what shows someone got the email: its code, with their
// address, or the secret from its link.
type resetProof struct {
	Email string `json:"email"`
	Code  string `json:"code"`
	Link  string `json:"link"`
}

// errReset is a code or link that doesn't work, whatever the reason.
func (p resetProof) errReset() error {
	if p.Link != "" {
		return api.Fail(http.StatusBadRequest, "This link has expired or was already used. Ask for a new one")
	}
	return api.Fail(http.StatusBadRequest, "That code isn't right, or no longer works. Check it, or ask for a new one")
}

// withReset checks a proof and, when it is good, does work in the same
// transaction. A wrong code is counted, and refused no faster than
// resetRefusalTime.
func (a *App) withReset(w http.ResponseWriter, r *http.Request, proof resetProof,
	work func(a *App, user *store.User, reset *store.PasswordReset) error) error {
	began := time.Now()
	proof.Email = strings.ToLower(strings.TrimSpace(proof.Email))
	proof.Code = strings.NewReplacer(" ", "", "-", "").Replace(strings.TrimSpace(proof.Code))
	if proof.Link == "" && (proof.Email == "" || proof.Code == "") {
		return api.Fail(http.StatusBadRequest, "Type the code from the email")
	}
	addressOK := a.ResetAddressLimiter.Allow(a.ClientIP(r))
	codeOK := proof.Link != "" || a.ResetCodeLimiter.Allow(proof.Email)
	if !addressOK || !codeOK {
		a.auditResetRefused(r, proof.Email, "too many tries")
		err := tooManyResets()
		retryAfter(w, err)
		return err
	}
	if !a.Cipher.IsConfigured() {
		return proof.errReset()
	}
	good := false
	err := a.DB.InTx(r.Context(), func(d *db.DB) error {
		inside := a.on(d)
		user, reset, err := inside.provenReset(r.Context(), proof)
		if err != nil || user == nil {
			// The count of a wrong code is kept.
			return err
		}
		good = true
		return work(inside, user, reset)
	})
	if err != nil || good {
		return err
	}
	a.auditResetRefused(r, proof.Email, "wrong or expired code or link")
	select {
	case <-time.After(resetRefusalTime - time.Since(began)):
	case <-r.Context().Done():
	}
	return proof.errReset()
}

// provenReset is the request a proof is for, and whose it is. Nil when the
// proof is no good.
func (a *App) provenReset(ctx context.Context, proof resetProof) (*store.User, *store.PasswordReset, error) {
	if proof.Link != "" {
		reset, err := store.PasswordResetByLink(ctx, a.DB, a.signReset("link", "", proof.Link), time.Now())
		if err != nil || reset == nil {
			return nil, nil, err
		}
		user, err := a.activeUser(ctx, reset.UserID)
		return user, reset, err
	}
	user, err := store.UserByEmail(ctx, a.DB, proof.Email)
	if err != nil || user == nil || !user.IsActive || user.IsPluginUser() {
		return nil, nil, err
	}
	reset, err := store.OpenPasswordReset(ctx, a.DB, user.ID, time.Now())
	if err != nil || reset == nil {
		return nil, nil, err
	}
	left, err := store.CountResetTry(ctx, a.DB, reset.ID)
	if err != nil || !left || !hmac.Equal([]byte(a.signReset("code", reset.ID, proof.Code)), []byte(reset.CodeHash)) {
		return nil, nil, err
	}
	return user, reset, store.UncountResetTry(ctx, a.DB, reset.ID)
}

// checkPasswordReset is whether a code or link works, before the person
// chooses a password. It answers with whose it is, for the password manager.
func (a *App) checkPasswordReset(w http.ResponseWriter, r *http.Request) (any, error) {
	var proof resetProof
	if err := api.Decode(r, &proof); err != nil {
		return nil, err
	}
	var address string
	err := a.withReset(w, r, proof, func(_ *App, user *store.User, _ *store.PasswordReset) error {
		address = user.Email
		return nil
	})
	if err != nil {
		return nil, err
	}
	return map[string]string{"email": address}, nil
}

// finishPasswordReset uses a code or link up and saves the new password. The
// person is signed out everywhere, and told by email. Their two-step sign-in
// and API tokens stay as they are; the answer counts the tokens, so the page
// can remind them.
func (a *App) finishPasswordReset(w http.ResponseWriter, r *http.Request) (any, error) {
	var input struct {
		resetProof
		Password string `json:"password"`
	}
	if err := api.DecodeRequired(r, &input, "password"); err != nil {
		return nil, err
	}
	// Before the code, so a password that can't be used doesn't use it up.
	if err := auth.CheckPassword(input.Password); err != nil {
		return nil, api.Fail(http.StatusBadRequest, err.Error())
	}
	ctx := r.Context()
	var tokens int
	err := a.withReset(w, r, input.resetProof, func(a *App, user *store.User, reset *store.PasswordReset) error {
		won, err := store.ClosePasswordReset(ctx, a.DB, reset.ID)
		if err != nil {
			return err
		}
		if !won {
			return input.errReset()
		}
		if err := checkNewPassword(user, input.Password); err != nil {
			return err
		}
		hash, err := passwordHash(input.Password)
		if err != nil {
			return err
		}
		if err := store.SetPassword(ctx, a.DB, user.ID, hash); err != nil {
			return err
		}
		if err := store.DeleteUserSessions(ctx, a.DB, user.ID); err != nil {
			return err
		}
		if tokens, err = store.WorkingTokens(ctx, a.DB, user.ID, time.Now()); err != nil {
			return err
		}
		a.Audit(r, store.AuditPasswordReset, AuditOptions{ActorEmail: user.Email, Target: "user", TargetID: user.ID,
			Detail: map[string]any{"email": user.Email}})
		return a.tellPasswordChanged(ctx, user, requestedLanguage(r), tokens)
	})
	if err != nil {
		return nil, err
	}
	return map[string]int{"apiTokens": tokens}, nil
}

// tellPasswordChanged emails someone that their password was reset, in case
// it wasn't them.
func (a *App) tellPasswordChanged(ctx context.Context, user *store.User, page string, tokens int) error {
	account, err := a.resetAccount(ctx)
	if err != nil || account == nil {
		return err
	}
	branding, err := store.CurrentBranding(ctx, a.DB)
	if err != nil {
		return err
	}
	language, err := a.emailLanguage(ctx, user, page)
	if err != nil {
		return err
	}
	phrase, err := a.phrasesIn(ctx, language)
	if err != nil {
		return err
	}
	parts := []string{
		phrase("Hello {name},", "name", user.Name),
		phrase("Your {app} password was just reset, and you were signed out everywhere. If it was you, there's nothing more to do.", "app", branding.AppName),
		phrase("If it wasn't you, tell an administrator straight away."),
	}
	if tokens > 0 {
		parts = append(parts, phrase("Your API tokens still work. If someone else may have had your password, ask an administrator to review them."))
	}
	return a.queueEmail(ctx, &email.Message{AccountID: &account.ID, FromAddress: account.FromAddress, ToAddress: user.Email,
		Kind: email.PasswordChanged, Subject: phrase("Your {app} password was changed", "app", branding.AppName),
		Body: strings.Join(parts, "\n\n")})
}

// isLoopback is an address only this computer reaches, such as localhost.
func isLoopback(address string) bool {
	parsed, err := url.Parse(address)
	if err != nil || parsed.Hostname() == "" {
		return true
	}
	host := strings.ToLower(parsed.Hostname())
	ip := net.ParseIP(host)
	return host == "localhost" || strings.HasSuffix(host, ".localhost") || ip != nil && (ip.IsLoopback() || ip.IsUnspecified())
}

// rememberSite saves this server's address the first time an administrator
// signs in, for the links in emails. It is never taken from anyone else's
// request: a faked address there would send a real email with a link to
// someone else's site.
func (a *App) rememberSite(r *http.Request, user *store.User) error {
	address := a.siteOrigin(r)
	if !user.IsAdmin || a.Config.Desktop || isLoopback(address) {
		return nil
	}
	return store.RememberSiteAddress(r.Context(), a.DB, address)
}

// resetStatus is how password resets stand, for the Setup overview.
type resetStatus struct {
	// Missing is what stops them, as missingForReset says; empty when they
	// work.
	Missing []string `json:"missing"`
	Desktop bool     `json:"desktop"`
	// SiteAddress is where the links go. CurrentAddress is where the
	// administrator asking is now, when it is somewhere else.
	SiteAddress    string `json:"siteAddress"`
	CurrentAddress string `json:"currentAddress,omitempty"`
	// AdminsNeedMFA is set while anyone with an admin permission needs
	// two-step sign-in to get a code.
	AdminsNeedMFA bool `json:"adminsNeedMfa"`
}

func (a *App) resetStatus(r *http.Request) (resetStatus, error) {
	ctx := r.Context()
	status := resetStatus{Desktop: a.Config.Desktop}
	var err error
	if status.Missing, err = a.missingForReset(ctx); err != nil || status.Desktop {
		return status, err
	}
	if status.AdminsNeedMFA, err = a.othersManageEmail(ctx); err != nil {
		return status, err
	}
	if status.SiteAddress, err = store.SiteAddress(ctx, a.DB); err != nil {
		return status, err
	}
	caller := auth.From(r)
	if here := a.siteOrigin(r); caller.IsAdmin && caller.TokenID == nil && here != status.SiteAddress && !isLoopback(here) {
		status.CurrentAddress = here
	}
	return status, nil
}

// switchSiteAddress makes the address an administrator is using now the one
// links go to. They send the address they were shown, and it must be the one
// they are at.
func (a *App) switchSiteAddress(r *http.Request) (any, error) {
	caller, err := auth.Require(r)
	if err != nil {
		return nil, err
	}
	if !caller.IsAdmin || caller.TokenID != nil {
		return nil, api.Fail(http.StatusForbidden, "Only an administrator can change the site address, in the app")
	}
	var input struct {
		Address string `json:"address"`
	}
	if err := api.DecodeRequired(r, &input, "address"); err != nil {
		return nil, err
	}
	here := a.siteOrigin(r)
	if a.Config.Desktop || isLoopback(here) || input.Address != here {
		return nil, api.Fail(http.StatusBadRequest, "Open MissionFlow at the new address first, then switch to it")
	}
	was, err := store.SiteAddress(r.Context(), a.DB)
	if err != nil {
		return nil, err
	}
	if err := store.SaveSiteAddress(r.Context(), a.DB, here); err != nil {
		return nil, err
	}
	a.Audit(r, store.AuditSiteAddressChanged, AuditOptions{Detail: map[string]any{"name": here, "was": was}})
	return map[string]string{"siteAddress": here}, nil
}
