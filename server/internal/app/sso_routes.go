package app

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/connections"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/email"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/must"
	"github.com/clutchlabsapp/mission-flow/server/internal/oidc"
	"github.com/clutchlabsapp/mission-flow/server/internal/sso"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// Single sign-on: signing in with an OpenID Connect identity provider an
// administrator sets up under Setup › Single sign-on. Each provider is a
// connection kept under connections.SystemPlugin, so its client secret is
// sealed like a plugin's keys, and no plugin can use it.
//
// The provider sends people back here, and MissionFlow checks its answer,
// finds or makes their account, gives them the profile the provider's rules
// pick from their groups, and starts the session. Passwords keep working
// beside it.
func (a *App) ssoRoutes(router *api.Router) {
	router.Handle("GET /api/auth/sso/providers", a.ssoProviders)
	router.HandleWriter("GET /api/auth/sso/{provider}/start", a.startSSO)
	router.HandleWriter("GET /api/auth/sso/{provider}/callback", a.finishSSO)
	// The admin screen uses the plugins' connection addresses, under the
	// id no plugin can have: connections.SystemPlugin.
	router.Handle("GET /api/admin/plugins/_sso/connections", a.ssoSettings)
	router.Handle("PUT /api/admin/plugins/_sso/connections/{connection}", a.saveSSO)
	router.Handle("DELETE /api/admin/plugins/_sso/connections/{connection}", a.deleteSSO)
}

const (
	ssoCookie = "mission-flow-sso"
	ssoPath   = "/api/auth/sso/"
	// ssoTrip is how long someone has to sign in with the provider.
	ssoTrip = 10 * time.Minute
)

// ssoProvider is a saved provider, read, or a 404. Only enabled ones unless
// any is asked for, as a test sign-in is.
func (a *App) ssoProvider(ctx context.Context, slug string, any bool) (*sso.Provider, error) {
	none := api.Fail(http.StatusNotFound, "There is no such way to sign in")
	if a.Config.Desktop || !sso.ValidSlug(slug) {
		return nil, none
	}
	saved, err := a.Plugins.Connections().Find(ctx, connections.SystemPlugin, slug)
	if err != nil {
		return nil, err
	}
	if saved == nil {
		return nil, none
	}
	p, err := sso.Read(saved)
	if err != nil {
		a.Log.Warn("a single sign-on provider can't be read", "provider", slug, "error", err)
		return nil, none
	}
	if !p.Enabled && !any {
		return nil, none
	}
	return p, nil
}

// ssoChoice is a button on the sign-in page.
type ssoChoice struct {
	Slug string `json:"slug"`
	Name string `json:"name"`
}

func (a *App) ssoProviders(r *http.Request) (any, error) {
	choices := []ssoChoice{}
	if a.Config.Desktop {
		return choices, nil
	}
	saved, err := a.Plugins.Connections().List(r.Context(), connections.SystemPlugin)
	if err != nil {
		return nil, err
	}
	for i := range saved {
		if p, err := sso.Read(&saved[i]); err == nil && p.Enabled {
			choices = append(choices, ssoChoice{p.Slug, p.Name})
		}
	}
	return choices, nil
}

// ssoAttempt is one trip to a provider, kept sealed in a cookie so only the
// browser that started it can finish it.
type ssoAttempt struct {
	oidc.Attempt
	Provider string `json:"provider"`
	Next     string `json:"next"`
	// Tester is the administrator trying the provider out, or "" for
	// signing in.
	Tester  string    `json:"tester,omitempty"`
	Expires time.Time `json:"expires"`
}

// ssoCallback is the redirect URI an administrator gives the provider.
func (a *App) ssoCallback(r *http.Request, slug string) string {
	return a.siteOrigin(r) + ssoPath + slug + "/callback"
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

func (a *App) setSSOCookie(w http.ResponseWriter, r *http.Request, value string, age int) {
	http.SetCookie(w, &http.Cookie{Name: ssoCookie, Value: value, Path: ssoPath, MaxAge: age,
		Secure: a.BrowserIsOnHTTPS(r), HttpOnly: true, SameSite: http.SameSiteLaxMode})
}

// startSSO sends someone to the provider. With test=1 it is an
// administrator trying the provider out, which signs nobody in.
func (a *App) startSSO(w http.ResponseWriter, r *http.Request) (any, error) {
	ctx := r.Context()
	slug, next := r.PathValue("provider"), localPath(r.URL.Query().Get("next"))
	tester := ""
	if r.URL.Query().Get("test") != "" {
		caller, err := auth.RequireType(r, meta.AdminUsers)
		if err != nil {
			return nil, err
		}
		tester = caller.UserID
	}
	p, err := a.ssoProvider(ctx, slug, tester != "")
	if err != nil {
		if api.IsNotFound(err) {
			return ssoFailed(w, r, next, tester, "off")
		}
		return nil, err
	}
	attempt := ssoAttempt{Attempt: oidc.NewAttempt(), Provider: slug, Next: next, Tester: tester, Expires: time.Now().Add(ssoTrip)}
	address, err := a.OIDC.AuthURL(ctx, p.Config, attempt.Attempt, a.ssoCallback(r, slug), p.Params)
	if err != nil {
		a.Log.Warn("a single sign-on provider did not answer", "provider", slug, "error", err)
		return ssoFailed(w, r, next, tester, "provider")
	}
	sealed, err := a.Cipher.Seal(string(must.Get(json.Marshal(attempt))), "sso", "attempt")
	if err != nil {
		return nil, err
	}
	a.setSSOCookie(w, r, sealed.(string), int(ssoTrip.Seconds()))
	http.Redirect(w, r, address, http.StatusFound)
	return api.Written{}, nil
}

// takeSSOAttempt is the trip this browser started, which can be finished
// once.
func (a *App) takeSSOAttempt(w http.ResponseWriter, r *http.Request) *ssoAttempt {
	cookie, err := r.Cookie(ssoCookie)
	if err != nil {
		return nil
	}
	a.setSSOCookie(w, r, "", -1)
	// Only text sealed here opens to something else.
	text, _ := a.Cipher.Open(cookie.Value, "sso", "attempt").(string)
	var attempt ssoAttempt
	if text == cookie.Value || json.Unmarshal([]byte(text), &attempt) != nil ||
		attempt.Provider != r.PathValue("provider") || time.Now().After(attempt.Expires) ||
		attempt.State == "" || attempt.State != r.URL.Query().Get("state") {
		return nil
	}
	return &attempt
}

// ssoFailed takes someone back to the sign-in page, or a tester to the
// admin screen, with the reason as a word the page has a message for.
func ssoFailed(w http.ResponseWriter, r *http.Request, next, tester, reason string) (any, error) {
	query := url.Values{"ssoError": {reason}}
	page := "/login"
	if tester != "" {
		page = "/admin/single-sign-on"
	} else {
		query.Set("redirect", next)
	}
	http.Redirect(w, r, page+"?"+query.Encode(), http.StatusFound)
	return api.Written{}, nil
}

// ssoTest is what a test sign-in received, for the administrator to see.
type ssoTest struct {
	Provider string         `json:"provider"`
	Claims   map[string]any `json:"claims"`
	// GroupClaim is where groups were looked for, and Groups what was
	// there; HasGroups is false when the claim wasn't sent at all.
	GroupClaim string   `json:"groupClaim"`
	Groups     []string `json:"groups"`
	HasGroups  bool     `json:"hasGroups"`
	// Rule is the position of the rule that matched, or -1; ProfileID is
	// the profile that gives, "" for none.
	Rule      int    `json:"rule"`
	ProfileID string `json:"profileId"`
	// Refusal is why a real sign-in would be turned away, or "".
	Refusal string `json:"refusal"`
}

// finishSSO takes someone the provider sent back.
func (a *App) finishSSO(w http.ResponseWriter, r *http.Request) (any, error) {
	ctx := r.Context()
	attempt := a.takeSSOAttempt(w, r)
	if attempt == nil {
		return ssoFailed(w, r, "/", "", "expired")
	}
	failed := func(reason string) (any, error) { return ssoFailed(w, r, attempt.Next, attempt.Tester, reason) }
	if attempt.Tester != "" {
		if caller := auth.From(r); caller == nil || caller.TokenID != nil || caller.UserID != attempt.Tester || !caller.Can(meta.AdminUsers) {
			return ssoFailed(w, r, "/", "", "expired")
		}
	}
	p, err := a.ssoProvider(ctx, attempt.Provider, attempt.Tester != "")
	if err != nil {
		if api.IsNotFound(err) {
			return failed("off")
		}
		return nil, err
	}
	// What an address says is anyone's to write, so it is not shown.
	if r.URL.Query().Get("error") != "" {
		return failed("refused")
	}
	claims, err := a.OIDC.Exchange(ctx, p.Config, attempt.Attempt, r.URL.Query().Get("code"), a.ssoCallback(r, p.Slug))
	if err != nil {
		a.Log.Warn("a single sign-on could not be checked", "provider", p.Slug, "error", err)
		return failed("provider")
	}
	address := strings.TrimSpace(claims.Text("email"))
	refusal := ""
	profileID := p.Profile(claims)
	switch {
	case claims.Text("sub") == "":
		refusal = "provider"
	case !email.IsAddress(address) || !claims.True("email_verified") || !p.Allows(address) ||
		strings.HasSuffix(strings.ToLower(address), store.PluginUserDomain):
		refusal = "email"
	case profileID == "":
		refusal = "noRule"
	}
	if attempt.Tester != "" {
		test := ssoTest{Provider: p.Slug, Claims: claims, GroupClaim: p.GroupClaim, Groups: claims.List(p.GroupClaim),
			HasGroups: claims.Has(p.GroupClaim), Rule: p.Rule(claims.List(p.GroupClaim)), ProfileID: profileID, Refusal: refusal}
		if test.Groups == nil {
			test.Groups = []string{}
		}
		// After the #, which browsers keep out of logs and referrers.
		http.Redirect(w, r, "/admin/single-sign-on?"+url.Values{"tested": {p.Slug}}.Encode()+"#"+
			url.Values{"result": {base64.RawURLEncoding.EncodeToString(must.Get(json.Marshal(test)))}}.Encode(), http.StatusFound)
		return api.Written{}, nil
	}
	refused := func(reason string) (any, error) {
		a.Audit(r, store.AuditSignInFailed, AuditOptions{ActorEmail: address, Detail: map[string]any{"with": p.Name, "reason": reason}})
		return failed(reason)
	}
	if refusal != "" {
		return refused(refusal)
	}
	user, reason, err := a.ssoUser(r, p, claims, address, profileID)
	if err != nil {
		return nil, err
	}
	if reason != "" {
		return refused(reason)
	}
	if !p.TrustMFA {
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
	}
	if _, err := a.startSessionWith(w, r, user, map[string]any{"with": p.Name}); err != nil {
		return nil, err
	}
	http.Redirect(w, r, attempt.Next, http.StatusFound)
	return api.Written{}, nil
}

// ssoUser is the person the provider vouched for, found, linked or made,
// with their name, email and profile brought up to date; or the reason
// they are turned away.
func (a *App) ssoUser(r *http.Request, p *sso.Provider, claims oidc.Claims, address, profileID string) (*store.User, string, error) {
	ctx := r.Context()
	subject := claims.Text("sub")
	var user *store.User
	reason := ""
	err := a.DB.InTx(ctx, func(d *db.DB) error {
		profile, err := store.ProfileByID(ctx, d, profileID)
		if err != nil {
			return err
		}
		// The default profile may not open Setup; a rule's may.
		if profile == nil || (!claims.Has(p.GroupClaim) && (profile.IsAdmin() || profile.Permissions.HoldsAdmin())) {
			reason = "noRule"
			return nil
		}
		found, err := store.UserBySSO(ctx, d, p.Slug, subject)
		if err != nil {
			return err
		}
		if found == nil {
			if found, err = store.UserByEmail(ctx, d, address); err != nil {
				return err
			}
			if found != nil && found.SSOConnectionID != "" {
				reason = "taken"
				return nil
			}
		}
		if found != nil && (!found.IsActive || found.IsPluginUser()) {
			reason = "inactive"
			return nil
		}
		if found == nil {
			found, err = a.on(d).createSSOUser(r, p, claims, address, profile)
		} else {
			err = a.on(d).updateSSOUser(r, p, found, claims, address, profile)
		}
		if err != nil {
			return err
		}
		if found.SSOConnectionID != p.Slug || found.SSOSubject != subject {
			if err := store.LinkSSO(ctx, d, found.ID, p.Slug, subject); err != nil {
				return err
			}
			a.on(d).Audit(r, store.AuditUserUpdated, AuditOptions{ActorEmail: address, Target: "user", TargetID: found.ID,
				Detail: map[string]any{"email": address, "signsInWith": p.Name}})
		}
		user, err = store.UserByID(ctx, d, found.ID)
		return err
	})
	return user, reason, err
}

// ssoName is the name the provider gives, or the start of the email.
func ssoName(claims oidc.Claims, address string) string {
	if name, err := checkName(claims.Text("name")); err == nil {
		return name
	}
	name, _, _ := strings.Cut(address, "@")
	return name
}

// createSSOUser makes an account for someone new. Nobody knows its
// password: moved to passwords later, they set one with Forgot password.
func (a *App) createSSOUser(r *http.Request, p *sso.Provider, claims oidc.Claims, address string, profile *store.Profile) (*store.User, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(auth.NewSessionToken()), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	made := &store.User{Email: address, Name: ssoName(claims, address), PasswordHash: string(hash), IsActive: true, ProfileID: &profile.ID}
	if err := store.CreateUser(r.Context(), a.DB, made); err != nil {
		return nil, err
	}
	a.Audit(r, store.AuditUserCreated, AuditOptions{ActorEmail: made.Email, Target: "user", TargetID: made.ID,
		Detail: map[string]any{"email": made.Email, "profile": profile.Name, "with": p.Name}})
	return made, nil
}

// updateSSOUser brings someone's name, email and profile into line with
// what the provider says. The last administrator keeps their profile, so a
// change of groups can't lock everyone out of Setup.
func (a *App) updateSSOUser(r *http.Request, p *sso.Provider, u *store.User, claims oidc.Claims, address string, profile *store.Profile) error {
	ctx := r.Context()
	detail := map[string]any{"with": p.Name}
	if !strings.EqualFold(u.Email, address) {
		switch err := store.SetUserEmail(ctx, a.DB, u.ID, address); {
		case errors.Is(err, store.ErrEmailTaken):
			a.Log.Warn("a single sign-on gave an email someone else has", "provider", p.Slug, "user", u.ID)
		case err != nil:
			return err
		default:
			detail["email"] = map[string]string{"from": u.Email, "to": strings.ToLower(address)}
		}
	}
	changed := *u
	if name := ssoName(claims, address); name != u.Name {
		detail["name"] = map[string]string{"from": u.Name, "to": name}
		changed.Name = name
	}
	if u.ProfileID == nil || *u.ProfileID != profile.ID {
		keep := false
		if u.IsAdmin && !profile.IsAdmin() {
			others, err := store.OtherActiveAdmins(ctx, a.DB, u.ID)
			if err != nil {
				return err
			}
			keep = others == 0
		}
		if !keep {
			from := ""
			if u.ProfileName != nil {
				from = *u.ProfileName
			}
			detail["profile"] = map[string]string{"from": from, "to": profile.Name}
			changed.ProfileID = &profile.ID
		}
	}
	if len(detail) == 1 {
		return nil
	}
	if err := store.UpdateUser(ctx, a.DB, &changed); err != nil {
		return err
	}
	a.Audit(r, store.AuditUserUpdated, AuditOptions{ActorEmail: address, Target: "user", TargetID: u.ID, Detail: detail})
	return nil
}

// ssoView is a provider as the admin screen shows it, without its secret.
type ssoView struct {
	Slug        string            `json:"slug"`
	Settings    map[string]string `json:"settings"`
	SecretsSet  []string          `json:"secretsSet"`
	RedirectURI string            `json:"redirectUri"`
	UpdatedAt   *time.Time        `json:"updatedAt,omitempty"`
}

// ssoSettings is every provider, the fields they have, and where their
// redirect URIs start. The Users and access permission type looks after
// who can sign in; Oversight may look.
func (a *App) ssoSettings(r *http.Request) (any, error) {
	if _, err := auth.RequireType(r, meta.AdminUsers, meta.AdminOversight); err != nil {
		return nil, err
	}
	saved, err := a.Plugins.Connections().List(r.Context(), connections.SystemPlugin)
	if err != nil {
		return nil, err
	}
	views := []ssoView{}
	for _, c := range saved {
		views = append(views, ssoView{Slug: c.ConnectionID, Settings: c.Settings, SecretsSet: c.SecretsSet,
			RedirectURI: a.ssoCallback(r, c.ConnectionID), UpdatedAt: c.UpdatedAt})
	}
	return map[string]any{"providers": views, "fields": sso.Definition.Fields, "redirectBase": a.siteOrigin(r) + ssoPath,
		"desktop": a.Config.Desktop}, nil
}

// checkSSO is the first problem with a provider's settings: its rules,
// profiles and addresses, and whether the provider answers.
func (a *App) checkSSO(r *http.Request, c *connections.Connection) error {
	p, err := sso.Read(c)
	if err != nil {
		return api.Fail(http.StatusBadRequest, err.Error())
	}
	if len(p.Rules) == 0 {
		return api.Fail(http.StatusBadRequest, "Add at least one profile rule")
	}
	caller := auth.From(r)
	for i, rule := range p.Rules {
		if len(rule.Groups) == 0 || rule.ProfileID == "" {
			return api.BadRequest("Profile rule %d needs at least one group and a profile", i+1)
		}
		for _, group := range rule.Groups {
			if strings.TrimSpace(group) == "" || len(group) > 200 {
				return api.BadRequest("Profile rule %d has a group that is empty or too long", i+1)
			}
		}
		if _, err := a.givenProfile(r, caller, &rule.ProfileID); err != nil {
			return err
		}
	}
	profile, err := store.ProfileByID(r.Context(), a.DB, p.DefaultProfile)
	if err != nil {
		return err
	}
	if profile == nil {
		return api.Fail(http.StatusBadRequest, "Select the default profile")
	}
	if profile.IsAdmin() || profile.Permissions.HoldsAdmin() {
		return api.Fail(http.StatusBadRequest, "The default profile can't be one that opens any part of Setup")
	}
	if err := a.OIDC.Check(r.Context(), p.Config); err != nil {
		return api.BadRequest("The provider didn't answer as expected. Check the issuer URL and any endpoint overrides: %v", err)
	}
	return nil
}

// saveSSO sets up or changes a provider. As for plugins' keys, it takes the
// administrator's password and a two-step code, and every administrator
// is emailed. A different issuer must be confirmed, and forgets who
// signed in with the old one.
func (a *App) saveSSO(r *http.Request) (any, error) {
	if _, err := auth.RequireType(r, meta.AdminUsers); err != nil {
		return nil, err
	}
	ctx := r.Context()
	slug := r.PathValue("connection")
	if !sso.ValidSlug(slug) {
		return nil, api.Fail(http.StatusBadRequest, "A provider's short name uses lowercase letters, digits and dashes")
	}
	if !a.Cipher.IsConfigured() {
		return nil, connections.ErrNeedsKey
	}
	user, err := a.reconfirmingUser(r)
	if err != nil {
		return nil, err
	}
	var input connectionInput
	if err := api.Decode(r, &input); err != nil {
		return nil, err
	}
	sender, err := a.systemSender(ctx)
	if err != nil {
		return nil, err
	}
	keys := a.Plugins.Connections()
	saved, err := keys.Find(ctx, connections.SystemPlugin, slug)
	if err != nil {
		return nil, err
	}
	def := sso.Definition
	def.ID = slug
	candidate, err := connections.Candidate(def, connections.SystemPlugin, saved, input.Values)
	if err != nil {
		return nil, err
	}
	if err := a.checkSSO(r, candidate); err != nil {
		return nil, err
	}
	issuer := candidate.Settings[sso.Issuer]
	if saved != nil && saved.AccountID != issuer && input.ConfirmAccount != issuer {
		return map[string]any{"confirmAccount": accountChange{
			Message: fmt.Sprintf("The issuer changed from %s to %s. Everyone who signed in with the old one will be linked again "+
				"by email the next time they sign in. Confirm to switch.", saved.AccountID, issuer),
			AccountFrom: saved.AccountID, AccountTo: issuer, NameTo: candidate.Settings[sso.DisplayName]}}, nil
	}
	// The password and code are checked last, so a mistake above doesn't use
	// up a code.
	if err := a.checkPasswordAgain(r, user, input.Password); err != nil {
		return nil, err
	}
	if kind, err := a.checkCode(r, user, strings.TrimSpace(input.Code), false); err != nil || kind == "" {
		if err == nil {
			err = api.Fail(http.StatusForbidden, "That two-step code isn't right, or was already used. Wait for the next one")
		}
		return nil, err
	}
	moved := saved != nil && saved.AccountID != issuer
	candidate.AccountID, candidate.AccountName = issuer, candidate.Settings[sso.DisplayName]
	err = a.DB.InTx(ctx, func(d *db.DB) error {
		if err := (connections.Store{DB: d, Cipher: a.Cipher}).Save(ctx, candidate, user.ID); err != nil {
			return err
		}
		if moved {
			return store.UnlinkSSO(ctx, d, slug)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	name := candidate.Settings[sso.DisplayName]
	detail := map[string]any{"provider": name, "slug": slug, "issuer": issuer, "enabled": candidate.Settings[sso.Enabled] == sso.On}
	if moved {
		detail["previousIssuer"] = saved.AccountID
	}
	a.Audit(r, store.AuditSSOSaved, AuditOptions{Target: "sso", TargetID: slug, Detail: detail})
	what := "changed"
	if saved == nil {
		what = "added"
	}
	a.emailAdmins(ctx, sender, fmt.Sprintf("Single sign-on %s in MissionFlow", what),
		fmt.Sprintf("%s (%s) %s the single sign-on provider %s at %s.\n\nIssuer: %s\n\n"+
			"If you didn't expect this, remove it under Setup › Single sign-on, and change your MissionFlow password.\n",
			user.Name, user.Email, what, name, time.Now().UTC().Format("2 January 2006 15:04 UTC"), issuer), user.ID)
	return ssoView{Slug: slug, Settings: candidate.Settings, SecretsSet: candidate.SecretsSet,
		RedirectURI: a.ssoCallback(r, slug), UpdatedAt: candidate.UpdatedAt}, nil
}

// deleteSSO removes a provider, and forgets who signed in with it. Their
// accounts stay.
func (a *App) deleteSSO(r *http.Request) (any, error) {
	caller, err := auth.RequireType(r, meta.AdminUsers)
	if err != nil {
		return nil, err
	}
	ctx := r.Context()
	slug := r.PathValue("connection")
	saved, err := a.Plugins.Connections().Find(ctx, connections.SystemPlugin, slug)
	if err != nil {
		return nil, err
	}
	if saved == nil {
		return nil, api.Fail(http.StatusNotFound, "There is no such provider")
	}
	err = a.DB.InTx(ctx, func(d *db.DB) error {
		if err := (connections.Store{DB: d, Cipher: a.Cipher}).Delete(ctx, connections.SystemPlugin, slug); err != nil {
			return err
		}
		return store.UnlinkSSO(ctx, d, slug)
	})
	if err != nil {
		return nil, err
	}
	name := saved.Settings[sso.DisplayName]
	a.Audit(r, store.AuditSSODeleted, AuditOptions{Target: "sso", TargetID: slug, Detail: map[string]any{"provider": name, "slug": slug}})
	if sender, err := a.systemSender(ctx); err == nil {
		a.emailAdmins(ctx, sender, "Single sign-on removed in MissionFlow",
			fmt.Sprintf("%s removed the single sign-on provider %s. People who used it sign in with a password now.\n", caller.Name, name), "")
	}
	return nil, nil
}
