package app

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/connections"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/email"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/oidc"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// Single sign-on: signing in with an account from an outside provider, such
// as Google or Microsoft Entra. A plugin only describes the provider. The
// provider sends people back here, and MissionFlow checks its answer and
// starts the session; no plugin code runs, so none can let anyone in.
//
// Someone first connects their account on My account, with their password.
// The provider's permanent id for them is kept, and only that id signs them
// in: never an email address, which can pass from one person to another.
//
// The desktop app has no address a provider could send people back to, so
// it offers none of this.
func (a *App) signInRoutes(router *api.Router) {
	router.Handle("GET /api/sign-in", a.signInChoices)
	router.HandleWriter("GET /api/sign-in/{plugin}/start", a.startSignIn)
	router.HandleWriter("GET /api/sign-in/{plugin}/return", a.finishSignIn)
	router.Handle("GET /api/sign-in/mine", a.mySignIns)
	router.HandleWriter("POST /api/sign-in/{plugin}/connect", a.connectSignIn)
	router.Handle("DELETE /api/sign-in/{plugin}/connect", a.disconnectSignIn)
	router.Handle("GET /api/admin/plugins/{id}/sign-in", a.signInSettings)
	router.Handle("PUT /api/admin/plugins/{id}/sign-in", a.saveSignInSettings)
}

const (
	signInCookie = "mission-flow-sign-in"
	// signInTrip is how long someone has to sign in with the provider.
	signInTrip = 10 * time.Minute
)

// provider is a plugin's sign-in, set up and ready.
type provider struct {
	plugin *plugins.Installed
	signIn plugins.SignIn
	config oidc.Config
	// organization is whose accounts may sign in, as the provider names it.
	organization string
}

// approval is what an administrator turns on creating users for.
func (p *provider) approval() string { return p.signIn.Organization.Claim + "=" + p.organization }

// providerOf is a plugin's sign-in with a connection's keys. Nil when the
// keys aren't saved.
func providerOf(p *plugins.Installed, keys *connections.Connection) (*provider, error) {
	s := p.Manifest.SignIn
	if s == nil || keys == nil {
		return nil, nil
	}
	def := p.Manifest.FindConnection(s.Connection)
	issuer, err := plugins.FillBlanks(s.Issuer, keys.Settings)
	if err != nil {
		return nil, err
	}
	return &provider{plugin: p, signIn: *s, organization: keys.Settings[s.Organization.Field],
		config: oidc.Config{Issuer: issuer, Hosts: def.Hosts, Scope: s.Scopes(),
			ClientID: keys.Value(def.Auth.Username), ClientSecret: keys.Value(def.Auth.Password)}}, nil
}

// provider is the sign-in of a plugin that is on, or a 404.
func (a *App) provider(ctx context.Context, pluginID string) (*provider, error) {
	none := api.Fail(http.StatusNotFound, "There is no such way to sign in")
	if a.Config.Desktop {
		return nil, none
	}
	p, err := a.pluginInstaller().Find(ctx, pluginID)
	if err != nil {
		return nil, err
	}
	if p == nil || !p.IsActive || !p.Enabled || p.Manifest.SignIn == nil {
		return nil, none
	}
	keys, err := a.Plugins.Connections().Find(ctx, p.PluginID, p.Manifest.SignIn.Connection)
	if err != nil {
		return nil, err
	}
	found, err := providerOf(p, keys)
	if err == nil && found == nil {
		err = none
	}
	return found, err
}

// providers are all the sign-ins that work now.
func (a *App) providers(ctx context.Context) ([]*provider, error) {
	found := []*provider{}
	if a.Config.Desktop {
		return found, nil
	}
	installed, err := a.pluginInstaller().List(ctx)
	if err != nil {
		return nil, err
	}
	for i := range installed {
		if installed[i].Manifest.SignIn == nil || !installed[i].IsActive || !installed[i].Enabled {
			continue
		}
		p, err := a.provider(ctx, installed[i].PluginID)
		if api.IsNotFound(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		found = append(found, p)
	}
	return found, nil
}

// signInChoice is a button on the sign-in page.
type signInChoice struct {
	Plugin string `json:"plugin"`
	Label  string `json:"label"`
}

func (a *App) signInChoices(r *http.Request) (any, error) {
	found, err := a.providers(r.Context())
	if err != nil {
		return nil, err
	}
	choices := []signInChoice{}
	for _, p := range found {
		choices = append(choices, signInChoice{p.plugin.PluginID, p.signIn.Label})
	}
	return choices, nil
}

// signInAttempt is one trip to a provider, kept sealed in a cookie so it
// can only be finished by the browser that started it.
type signInAttempt struct {
	oidc.Attempt
	Plugin string `json:"plugin"`
	Next   string `json:"next"`
	// Connect is the user connecting an account, or "" for signing in.
	Connect string    `json:"connect"`
	Expires time.Time `json:"expires"`
}

func (a *App) signInReturnURL(r *http.Request, pluginID string) string {
	return a.siteOrigin(r) + "/api/sign-in/" + pluginID + "/return"
}

// localPath is a path in the app to go on to, or "/" for anything else, so
// a link can't use signing in to send someone to another site.
func localPath(path string) string {
	u, err := url.Parse(path)
	if err != nil || len(path) > 500 || !strings.HasPrefix(path, "/") || strings.HasPrefix(path, "//") ||
		strings.ContainsAny(path, "\\\r\n\t") || u.IsAbs() || u.Host != "" {
		return "/"
	}
	return path
}

// beginSignIn starts a trip, and gives the provider's address for it.
func (a *App) beginSignIn(w http.ResponseWriter, r *http.Request, p *provider, next, connect string) (string, error) {
	attempt := signInAttempt{Attempt: oidc.NewAttempt(), Plugin: p.plugin.PluginID, Next: next, Connect: connect,
		Expires: time.Now().Add(signInTrip)}
	extra := url.Values{"prompt": {"select_account"}}
	if p.signIn.Organization.Claim == plugins.ClaimGoogle {
		extra.Set("hd", p.organization)
	}
	address, err := a.OIDC.AuthURL(r.Context(), p.config, attempt.Attempt, a.signInReturnURL(r, p.plugin.PluginID), extra)
	if err != nil {
		a.Log.Warn("a sign-in provider did not answer", "plugin", p.plugin.PluginID, "error", err)
		return "", api.Fail(http.StatusBadGateway, p.signIn.Label+" could not be reached. Try again, or sign in with your password")
	}
	text, err := json.Marshal(attempt)
	if err != nil {
		return "", err
	}
	sealed, err := a.Cipher.Seal(string(text), "signIn", "attempt")
	if err != nil {
		return "", err
	}
	a.setSignInCookie(w, r, sealed.(string), int(signInTrip.Seconds()))
	return address, nil
}

func (a *App) setSignInCookie(w http.ResponseWriter, r *http.Request, value string, age int) {
	http.SetCookie(w, &http.Cookie{Name: signInCookie, Value: value, Path: "/api/sign-in/", MaxAge: age,
		Secure: a.BrowserIsOnHTTPS(r), HttpOnly: true, SameSite: http.SameSiteLaxMode})
}

// takeAttempt is the trip this browser started, which can be finished once.
func (a *App) takeAttempt(w http.ResponseWriter, r *http.Request) *signInAttempt {
	cookie, err := r.Cookie(signInCookie)
	if err != nil {
		return nil
	}
	a.setSignInCookie(w, r, "", -1)
	// Only text sealed here opens to something else.
	text, _ := a.Cipher.Open(cookie.Value, "signIn", "attempt").(string)
	var attempt signInAttempt
	if text == cookie.Value || json.Unmarshal([]byte(text), &attempt) != nil ||
		attempt.Plugin != r.PathValue("plugin") || time.Now().After(attempt.Expires) ||
		attempt.State == "" || attempt.State != r.URL.Query().Get("state") {
		return nil
	}
	return &attempt
}

func (a *App) allowSignInTrip(r *http.Request) bool {
	return a.SignInTripLimiter == nil || a.SignInTripLimiter.Allow(a.ClientIP(r))
}

// startSignIn sends someone to the provider.
func (a *App) startSignIn(w http.ResponseWriter, r *http.Request) (any, error) {
	next := localPath(r.URL.Query().Get("next"))
	if !a.allowSignInTrip(r) {
		return signInFailed(w, r, next, "", "tooMany")
	}
	p, err := a.provider(r.Context(), r.PathValue("plugin"))
	if err != nil {
		if api.IsNotFound(err) {
			return signInFailed(w, r, next, "", "off")
		}
		return nil, err
	}
	address, err := a.beginSignIn(w, r, p, next, "")
	if err != nil {
		return signInFailed(w, r, next, "", "provider")
	}
	http.Redirect(w, r, address, http.StatusFound)
	return api.Written{}, nil
}

// signInFailed takes someone back to the page they started from, with the
// reason as a word the page has a message for.
func signInFailed(w http.ResponseWriter, r *http.Request, next, connect, reason string) (any, error) {
	query := url.Values{"signInError": {reason}}
	page := "/account"
	if connect == "" {
		page = "/login"
		query.Set("redirect", next)
	}
	http.Redirect(w, r, page+"?"+query.Encode(), http.StatusFound)
	return api.Written{}, nil
}

// identity is who the provider says someone is: its permanent id for them,
// or "" when the answer isn't from the right organization.
func (p *provider) identity(claims oidc.Claims) string {
	if p.organization == "" || !strings.EqualFold(claims.Text(p.signIn.Organization.Claim), p.organization) {
		return ""
	}
	if p.signIn.Organization.Claim == plugins.ClaimEntra {
		if claims.Text("oid") == "" {
			return ""
		}
		return strings.ToLower(claims.Text("tid") + ":" + claims.Text("oid"))
	}
	return claims.Text("sub")
}

// address is the email the provider gives for someone.
func (p *provider) address(claims oidc.Claims) string {
	for _, name := range []string{"email", "preferred_username"} {
		if text := strings.TrimSpace(claims.Text(name)); email.IsAddress(text) {
			return text
		}
	}
	return ""
}

// finishSignIn takes someone the provider sent back.
func (a *App) finishSignIn(w http.ResponseWriter, r *http.Request) (any, error) {
	ctx := r.Context()
	attempt := a.takeAttempt(w, r)
	if attempt == nil {
		return signInFailed(w, r, "/", "", "expired")
	}
	failed := func(reason string) (any, error) { return signInFailed(w, r, attempt.Next, attempt.Connect, reason) }
	if !a.allowSignInTrip(r) {
		return failed("tooMany")
	}
	p, err := a.provider(ctx, attempt.Plugin)
	if err != nil {
		if api.IsNotFound(err) {
			return failed("off")
		}
		return nil, err
	}
	// What an address says is anyone's to write, so it is not shown.
	if refusal := r.URL.Query().Get("error"); refusal != "" {
		return failed("refused")
	}
	claims, err := a.OIDC.Exchange(ctx, p.config, attempt.Attempt, r.URL.Query().Get("code"), a.signInReturnURL(r, attempt.Plugin))
	if err != nil {
		a.Log.Warn("a sign-in could not be checked", "plugin", attempt.Plugin, "error", err)
		return failed("provider")
	}
	subject := p.identity(claims)
	if subject == "" {
		a.Audit(r, store.AuditSignInFailed, AuditOptions{ActorEmail: p.address(claims), Detail: map[string]any{"with": p.signIn.Label}})
		return failed("organization")
	}
	if attempt.Connect != "" {
		return a.saveConnected(w, r, p, attempt, subject, p.address(claims))
	}
	user, reason, err := a.signedInUser(r, p, claims, subject)
	if err != nil {
		return nil, err
	}
	if reason != "" {
		a.Audit(r, store.AuditSignInFailed, AuditOptions{ActorEmail: p.address(claims), Detail: map[string]any{"with": p.signIn.Label}})
		return failed(reason)
	}
	challenge, err := a.mfaChallenge(user)
	if err != nil {
		return failed("twoStep")
	}
	if challenge != nil {
		// After the #, which browsers keep out of logs and referrers.
		http.Redirect(w, r, "/login?"+url.Values{"redirect": {attempt.Next}}.Encode()+"#"+
			url.Values{"mfa": {challenge.MFA}, "ticket": {challenge.Ticket}}.Encode(), http.StatusFound)
		return api.Written{}, nil
	}
	if _, err := a.startSessionWith(w, r, user, map[string]any{"with": p.signIn.Label}); err != nil {
		return nil, err
	}
	http.Redirect(w, r, attempt.Next, http.StatusFound)
	return api.Written{}, nil
}

// signedInUser is the user an outside account belongs to, or the reason
// there is none.
func (a *App) signedInUser(r *http.Request, p *provider, claims oidc.Claims, subject string) (*store.User, string, error) {
	ctx := r.Context()
	saved, err := store.FindSignIn(ctx, a.DB, p.plugin.PluginID, p.config.Issuer, subject)
	if err != nil {
		return nil, "", err
	}
	if saved != nil {
		user, err := a.activeUser(ctx, saved.UserID)
		if err != nil || user != nil {
			return user, "", err
		}
		return nil, "inactive", nil
	}
	settings, err := store.SignInSettingsFor(ctx, a.DB, p.plugin.PluginID)
	if err != nil {
		return nil, "", err
	}
	if !settings.CreateUsers || settings.Issuer != p.config.Issuer || settings.Organization != p.approval() {
		return nil, "notConnected", nil
	}
	return a.createSignedInUser(r, p, claims, subject, settings.ProfileID)
}

// createSignedInUser makes an account for someone new, on the profile an
// administrator chose, which can't hold any admin permission.
func (a *App) createSignedInUser(r *http.Request, p *provider, claims oidc.Claims, subject, profileID string) (*store.User, string, error) {
	ctx := r.Context()
	address := p.address(claims)
	if address == "" || (p.signIn.Organization.Claim == plugins.ClaimGoogle && !claims.True("email_verified")) ||
		strings.HasSuffix(strings.ToLower(address), store.PluginUserDomain) {
		return nil, "noEmail", nil
	}
	name, err := checkName(claims.Text("name"))
	if err != nil {
		name, _, _ = strings.Cut(address, "@")
	}
	// Nobody knows this password. They can set one with Forgot password.
	hash, err := bcrypt.GenerateFromPassword([]byte(auth.NewSessionToken()), bcrypt.DefaultCost)
	if err != nil {
		return nil, "", err
	}
	var user *store.User
	reason := ""
	err = a.DB.InTx(ctx, func(d *db.DB) error {
		profile, err := store.ProfileByID(ctx, d, profileID)
		if err != nil {
			return err
		}
		if profile == nil || profile.IsAdmin() || profile.Permissions.HoldsAdmin() {
			reason = "notConnected"
			return nil
		}
		made := &store.User{Email: address, Name: name, PasswordHash: string(hash), IsActive: true, ProfileID: &profile.ID}
		if err := store.CreateUser(ctx, d, made); errors.Is(err, store.ErrEmailTaken) {
			reason = "emailTaken"
			return nil
		} else if err != nil {
			return err
		}
		if err := store.SaveSignIn(ctx, d, store.SignIn{PluginID: p.plugin.PluginID, UserID: made.ID,
			Issuer: p.config.Issuer, Subject: subject, Account: address}); err != nil {
			return err
		}
		if user, err = store.UserByID(ctx, d, made.ID); err != nil {
			return err
		}
		a.on(d).Audit(r, store.AuditUserCreated, AuditOptions{ActorEmail: made.Email, Target: "user", TargetID: made.ID,
			Detail: map[string]any{"email": made.Email, "profile": profile.Name, "with": p.signIn.Label}})
		return nil
	})
	if err != nil {
		return nil, "", err
	}
	return user, reason, nil
}

// connectSignIn sends someone signed in to the provider, to connect their
// account there. It takes their password, so a session left open on a
// shared computer can't be used to add another way in.
func (a *App) connectSignIn(w http.ResponseWriter, r *http.Request) (any, error) {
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
	p, err := a.provider(r.Context(), r.PathValue("plugin"))
	if err != nil {
		return nil, err
	}
	if err := a.checkPasswordAgain(r, user, input.Password); err != nil {
		return nil, err
	}
	address, err := a.beginSignIn(w, r, p, "/account", user.ID)
	if err != nil {
		return nil, err
	}
	return map[string]string{"url": address}, nil
}

func (a *App) saveConnected(w http.ResponseWriter, r *http.Request, p *provider, attempt *signInAttempt, subject, account string) (any, error) {
	caller := auth.From(r)
	if caller == nil || caller.TokenID != nil || caller.UserID != attempt.Connect {
		return signInFailed(w, r, "/account", "", "expired")
	}
	err := store.SaveSignIn(r.Context(), a.DB, store.SignIn{PluginID: p.plugin.PluginID, UserID: caller.UserID,
		Issuer: p.config.Issuer, Subject: subject, Account: account})
	if errors.Is(err, store.ErrSignInTaken) {
		return signInFailed(w, r, "", attempt.Connect, "taken")
	}
	if err != nil {
		return nil, err
	}
	a.Audit(r, store.AuditSignInConnected, AuditOptions{Target: "user", TargetID: caller.UserID,
		Detail: map[string]any{"with": p.signIn.Label, "account": account}})
	http.Redirect(w, r, "/account?"+url.Values{"signInConnected": {p.plugin.PluginID}}.Encode(), http.StatusFound)
	return api.Written{}, nil
}

// mySignIn is one provider on My account.
type mySignIn struct {
	signInChoice
	Connected bool   `json:"connected"`
	Account   string `json:"account"`
}

func (a *App) mySignIns(r *http.Request) (any, error) {
	user, _, err := a.mfaSubject(r, "")
	if err != nil {
		return nil, err
	}
	found, err := a.providers(r.Context())
	if err != nil {
		return nil, err
	}
	saved, err := store.SignIns(r.Context(), a.DB, user.ID)
	if err != nil {
		return nil, err
	}
	list := []mySignIn{}
	for _, p := range found {
		mine := mySignIn{signInChoice: signInChoice{p.plugin.PluginID, p.signIn.Label}}
		for _, s := range saved {
			if s.PluginID == p.plugin.PluginID && s.Issuer == p.config.Issuer {
				mine.Connected, mine.Account = true, s.Account
			}
		}
		list = append(list, mine)
	}
	return list, nil
}

func (a *App) disconnectSignIn(r *http.Request) (any, error) {
	user, _, err := a.mfaSubject(r, "")
	if err != nil {
		return nil, err
	}
	pluginID := r.PathValue("plugin")
	saved, err := store.SignIns(r.Context(), a.DB, user.ID)
	if err != nil {
		return nil, err
	}
	if !slices.ContainsFunc(saved, func(s store.SignIn) bool { return s.PluginID == pluginID }) {
		return nil, nil
	}
	if err := store.DeleteSignIn(r.Context(), a.DB, pluginID, user.ID); err != nil {
		return nil, err
	}
	a.Audit(r, store.AuditSignInDisconnected, AuditOptions{Target: "user", TargetID: user.ID, Detail: map[string]any{"with": pluginID}})
	return nil, nil
}

// signInSettingsView is a plugin's sign-in, for Setup.
type signInSettingsView struct {
	Label string `json:"label"`
	// ReturnURL is what the provider must be told to send people back to.
	ReturnURL string `json:"returnUrl"`
	// Ready is its connection's keys being saved.
	Ready       bool   `json:"ready"`
	CreateUsers bool   `json:"createUsers"`
	ProfileID   string `json:"profileId"`
	// Desktop is where none of it works.
	Desktop bool `json:"desktop"`
}

// pluginSignIn is an installed plugin that describes a sign-in, with its
// provider when its keys are saved.
func (a *App) pluginSignIn(r *http.Request, types ...meta.AdminType) (*plugins.Installed, *provider, error) {
	installed, err := a.installedPluginFor(r, types...)
	if err != nil {
		return nil, nil, err
	}
	if installed.Manifest.SignIn == nil {
		return nil, nil, api.Fail(http.StatusNotFound, "This plugin has no sign-in")
	}
	keys, err := a.Plugins.Connections().Find(r.Context(), installed.PluginID, installed.Manifest.SignIn.Connection)
	if err != nil {
		return nil, nil, err
	}
	p, err := providerOf(installed, keys)
	return installed, p, err
}

func (a *App) signInSettings(r *http.Request) (any, error) {
	installed, p, err := a.pluginSignIn(r, meta.AdminPlugins, meta.AdminOversight)
	if err != nil {
		return nil, err
	}
	saved, err := store.SignInSettingsFor(r.Context(), a.DB, installed.PluginID)
	if err != nil {
		return nil, err
	}
	return a.signInView(r, installed, p, saved), nil
}

func (a *App) signInView(r *http.Request, installed *plugins.Installed, p *provider, saved store.SignInSettings) signInSettingsView {
	return signInSettingsView{Label: installed.Manifest.SignIn.Label, ReturnURL: a.signInReturnURL(r, installed.PluginID),
		Ready: p != nil, Desktop: a.Config.Desktop, ProfileID: saved.ProfileID,
		CreateUsers: saved.CreateUsers && p != nil && saved.Issuer == p.config.Issuer && saved.Organization == p.approval()}
}

// saveSignInSettings turns creating accounts on or off. It adds users, so
// it takes the permission for users as well as the one for plugins.
func (a *App) saveSignInSettings(r *http.Request) (any, error) {
	installed, p, err := a.pluginSignIn(r, meta.AdminPlugins)
	if err != nil {
		return nil, err
	}
	caller, err := auth.RequireType(r, meta.AdminUsers)
	if err != nil {
		return nil, err
	}
	var input struct {
		CreateUsers bool   `json:"createUsers"`
		ProfileID   string `json:"profileId"`
	}
	if err := api.DecodeRequired(r, &input, "createUsers"); err != nil {
		return nil, err
	}
	saved := store.SignInSettings{}
	profileName := ""
	if input.CreateUsers {
		if p == nil {
			return nil, api.Fail(http.StatusConflict, "Save the connection's keys first")
		}
		profile, err := store.ProfileByID(r.Context(), a.DB, input.ProfileID)
		if err != nil {
			return nil, err
		}
		if profile == nil {
			return nil, api.Fail(http.StatusBadRequest, "Select the profile new accounts get")
		}
		if profile.IsAdmin() || profile.Permissions.HoldsAdmin() {
			return nil, api.Fail(http.StatusBadRequest, "New accounts can't get a profile that opens any part of Setup")
		}
		if profileName, err = a.givenProfile(r, caller, &profile.ID); err != nil {
			return nil, err
		}
		saved = store.SignInSettings{CreateUsers: true, ProfileID: profile.ID, Issuer: p.config.Issuer, Organization: p.approval()}
	}
	if err := store.SaveSignInSettings(r.Context(), a.DB, installed.PluginID, saved); err != nil {
		return nil, err
	}
	detail := map[string]any{"plugin": installed.Name, "createUsers": saved.CreateUsers}
	if profileName != "" {
		detail["profile"] = profileName
	}
	a.Audit(r, store.AuditSignInSettings, AuditOptions{Target: "plugin", TargetID: installed.PluginID, Detail: detail})
	return a.signInView(r, installed, p, saved), nil
}

// checkSignInKeys is the account a sign-in connection's keys are for, once
// the provider answers. A wrong client secret shows only when someone signs
// in, as providers check it only then.
func (a *App) checkSignInKeys(ctx context.Context, installed *plugins.Installed, candidate *connections.Connection) (string, error) {
	p, err := providerOf(installed, candidate)
	if err != nil {
		return "", err
	}
	if err := a.OIDC.Check(ctx, p.config); err != nil {
		a.Log.Warn("a sign-in provider's keys could not be checked", "plugin", installed.PluginID, "error", err)
		return "", api.Fail(http.StatusBadRequest, "The provider didn't answer as expected. Check what you typed: "+err.Error())
	}
	return p.organization, nil
}
