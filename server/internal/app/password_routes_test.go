package app

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/config"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/dbtest"
	"github.com/clutchlabsapp/mission-flow/server/internal/email"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

func init() { resetRefusalTime = 0 }

const newPassword = "a-brand-new-one-7"

// mailbox takes the place of the email provider, and can refuse.
type mailbox struct {
	sent []email.Message
	fail error
}

func (m *mailbox) Send(_ context.Context, _ email.Account, message email.Message) error {
	m.sent = append(m.sent, message)
	return m.fail
}

type resetApp struct {
	*App
	t       *testing.T
	handler http.Handler
	mail    *mailbox
	log     *lockedBuffer
}

// newResetApp is Ada's account, an email account that can send, and the
// work done after each answer done at once.
func newResetApp(t *testing.T, cfg config.Config) *resetApp {
	t.Helper()
	cfg.SessionTTLDays = 14
	a := testApp(t, cfg)
	log := &lockedBuffer{}
	a.Log = slog.New(slog.NewTextHandler(log, nil))
	hash, _ := bcrypt.GenerateFromPassword([]byte(adaPassword), bcrypt.MinCost)
	seedAda(t, a, string(hash))
	sendingAccount(t, a)
	a.Later = func(work func()) { work() }
	mail := &mailbox{}
	x := &resetApp{App: a, t: t, handler: outer(t, a), mail: mail, log: log}
	a.Email = email.NewWorker(a.emailStore(), mail, a.Log)
	a.Email.Fill = a.FillEmail
	a.Email.Now = func() time.Time { return time.Now().Add(time.Second) }
	return x
}

func (x *resetApp) post(path, body string) (int, string) {
	w := send(x.handler, "POST", "/api/auth/password-reset"+path, body)
	return w.Code, w.Body.String()
}

var aCode = regexp.MustCompile(`(?m)^\d{6}$`)
var aLink = regexp.MustCompile(`(https?://\S+)/reset-password#(\S+)`)

// ask asks for a reset and is the code and link in the email that comes, or
// "" for none.
func (x *resetApp) ask(address string) (code, site, link string) {
	x.t.Helper()
	before := len(x.mail.sent)
	if status, body := x.post("", `{"email":"`+address+`"}`); status != http.StatusOK || body != `{"minutes":30}` {
		x.t.Fatalf("asking = %d %s", status, body)
	}
	x.Email.RunOnce(context.Background())
	return x.newest(before)
}

func (x *resetApp) newest(before int) (code, site, link string) {
	if len(x.mail.sent) == before {
		return "", "", ""
	}
	body := x.mail.sent[len(x.mail.sent)-1].Body
	if found := aLink.FindStringSubmatch(body); found != nil {
		site, link = found[1], found[2]
	}
	return aCode.FindString(body), site, link
}

func byCode(code string) string { return `{"email":"Ada@example.com ","code":"` + code + `"` }
func byLink(link string) string { return `{"link":"` + link + `"` }

func (x *resetApp) works(proof string) bool {
	status, body := x.post("/check", proof+`}`)
	if status != http.StatusOK && status != http.StatusBadRequest {
		x.t.Fatalf("check = %d %s", status, body)
	}
	return status == http.StatusOK
}

func (x *resetApp) finish(proof string) int {
	status, _ := x.post("/finish", proof+`,"password":"`+newPassword+`"}`)
	return status
}

func (x *resetApp) exec(query string, args ...any) {
	x.t.Helper()
	if _, err := x.DB.Write.Exec(query, args...); err != nil {
		x.t.Fatal(err)
	}
}

func (x *resetApp) password() string {
	user, err := store.UserByID(context.Background(), x.DB, adaID)
	if err != nil {
		x.t.Fatal(err)
	}
	for _, one := range []string{adaPassword, newPassword} {
		if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(one)) == nil {
			return one
		}
	}
	return ""
}

func site(t *testing.T, a *App, address string) {
	t.Helper()
	if err := store.SaveSiteAddress(context.Background(), a.DB, address); err != nil {
		t.Fatal(err)
	}
}

func TestResettingAPasswordWithACodeOrALink(t *testing.T) {
	for _, way := range []string{"code", "link"} {
		x := newResetApp(t, config.Config{})
		site(t, x.App, "https://crm.example.org")
		x.exec(`UPDATE users SET mfa_secret = 'sealed', mfa_enabled_at = $1`, x.DB.Time(time.Now()))
		tokenFor(t, x.App, adaID)
		if err := store.CreateSession(context.Background(), x.DB, "old", adaID, time.Now().Add(time.Hour)); err != nil {
			t.Fatal(err)
		}
		code, address, link := x.ask("ADA@example.com")
		if code == "" || address != "https://crm.example.org" || link == "" {
			t.Fatalf("the email: %+v", x.mail.sent)
		}
		proof, other := byCode(code), byLink(link)
		if way == "link" {
			proof, other = other, proof
		}
		// Looking doesn't use it up, and nor does a password that won't do.
		for range 3 {
			if !x.works(proof) {
				t.Fatalf("the %s doesn't work", way)
			}
		}
		if status, _ := x.post("/finish", proof+`,"password":"short"}`); status != http.StatusBadRequest {
			t.Errorf("a short password = %d", status)
		}
		status, body := x.post("/finish", proof+`,"password":"`+newPassword+`"}`)
		if status != http.StatusOK || body != `{"apiTokens":1}` || x.password() != newPassword {
			t.Fatalf("finish = %d %s", status, body)
		}
		if sessionCount(t, x.App) != 0 {
			t.Error("an old session is still open")
		}
		if x.works(proof) || x.finish(proof) == http.StatusOK || x.works(other) || x.finish(other) == http.StatusOK {
			t.Errorf("the %s, or the other way in, worked twice", way)
		}
		// They sign in as usual, two-step sign-in included.
		w := send(x.handler, "POST", "/api/auth/login", `{"email":"ada@example.com","password":"`+newPassword+`"}`)
		if !strings.Contains(w.Body.String(), `"mfa":"code"`) {
			t.Errorf("sign-in = %d %s", w.Code, w.Body)
		}
		x.Email.RunOnce(context.Background())
		if last := x.mail.sent[len(x.mail.sent)-1]; last.Kind != email.PasswordChanged || !strings.Contains(last.Body, "API tokens still work") {
			t.Errorf("the last email: %+v", last)
		}
	}
}

func TestACodeStopsWorking(t *testing.T) {
	x := newResetApp(t, config.Config{})
	site(t, x.App, "https://crm.example.org")
	expect := func(what, code, link string) {
		t.Helper()
		if x.works(byCode(code)) || x.works(byLink(link)) || x.finish(byCode(code)) == 200 || x.finish(byLink(link)) == 200 {
			t.Errorf("it still works %s", what)
		}
		x.ResetCodeLimiter.Limit, x.ResetAddressLimiter.Limit = 1000, 1000
	}
	code, _, link := x.ask("ada@example.com")
	x.exec(`UPDATE password_resets SET expires_at = $1`, x.DB.Time(time.Now().Add(-time.Second)))
	expect("after 30 minutes", code, link)

	code, _, link = x.ask("ada@example.com")
	if err := store.SetPassword(context.Background(), x.DB, adaID, "x"); err != nil {
		t.Fatal(err)
	}
	expect("after the password changed", code, link)

	code, _, link = x.ask("ada@example.com")
	newer, _, _ := x.ask("ada@example.com")
	if newer == code {
		t.Skip("the same code twice, one time in a million")
	}
	expect("after a newer one", code, link)

	wrong := "000000"
	if newer == wrong {
		wrong = "000001"
	}
	// Two were used above: the old code, tried against the newer request.
	for range store.MaxResetTries - 3 {
		x.works(byCode(wrong))
	}
	if !x.works(byCode(newer)) {
		t.Fatal("it stopped before the last try")
	}
	x.works(byCode(wrong))
	if x.works(byCode(newer)) {
		t.Error("it still works after five wrong tries")
	}

	// The fifth in an hour is the last.
	if code, _, _ := x.ask("ada@example.com"); code == "" {
		t.Error("the fifth code wasn't sent")
	}
	if code, _, _ := x.ask("ada@example.com"); code != "" {
		t.Error("a sixth code was sent within the hour")
	}
	if queued(t, x.App) != ResetsPerHour {
		t.Errorf("%d emails", queued(t, x.App))
	}
}

func TestTwoPeopleUsingOneCodeAtOnce(t *testing.T) {
	x := newResetApp(t, config.Config{})
	code, _, _ := x.ask("ada@example.com")
	handler := x.Handler()
	var wait sync.WaitGroup
	var mu sync.Mutex
	won := 0
	for range 6 {
		wait.Add(1)
		go func() {
			defer wait.Done()
			w := send(handler, "POST", "/api/auth/password-reset/finish", byCode(code)+`,"password":"`+newPassword+`"}`)
			mu.Lock()
			defer mu.Unlock()
			if w.Code == http.StatusOK {
				won++
			} else if w.Code != http.StatusBadRequest {
				t.Errorf("%d %s", w.Code, w.Body)
			}
		}()
	}
	wait.Wait()
	if won != 1 {
		t.Errorf("%d of them reset the password", won)
	}
}

func TestAskingNeverShowsWhoHasAnAccount(t *testing.T) {
	x := newResetApp(t, config.Config{})
	var later []func()
	x.Later = func(work func()) { later = append(later, work) }
	x.exec(`INSERT INTO users (id, email, password_hash, name, is_admin, is_active, kind) VALUES ($1, 'off@example.com', 'x', 'Off', $3, $3, 'person'),
		($2, 'bot@example.com', 'x', 'Bot', $3, $4, 'plugin')`, x.DB.ID(db.NewID()), x.DB.ID(db.NewID()), false, true)
	for _, address := range []string{"ada@example.com", "nobody@example.com", "off@example.com", "bot@example.com"} {
		if status, body := x.post("", `{"email":"`+address+`"}`); status != http.StatusOK || body != `{"minutes":30}` {
			t.Errorf("%s = %d %s", address, status, body)
		}
	}
	// Nothing about any of them happened before the answer.
	if len(later) != 4 || queued(t, x.App) != 0 || auditActions(t, x.App) != "" {
		t.Fatalf("%d left for later, audit %q", len(later), auditActions(t, x.App))
	}
	for _, work := range later {
		work()
	}
	if queued(t, x.App) != 1 || strings.Count(auditActions(t, x.App), store.AuditResetRefused) != 3 {
		t.Errorf("%d emails, audit %q", queued(t, x.App), auditActions(t, x.App))
	}
	known, body := x.post("/check", byCode("12345x")+`}`)
	unknown, other := x.post("/check", `{"email":"nobody@example.com","code":"12345x"}`)
	if known != unknown || body != other {
		t.Errorf("a wrong code: %d %s, %d %s", known, body, unknown, other)
	}
	// Too many tries are refused alike too.
	for range SignInEmailLimit {
		x.post("", `{"email":"nobody@example.com"}`)
	}
	if status, _ := x.post("", `{"email":"nobody@example.com"}`); status != http.StatusTooManyRequests {
		t.Errorf("asked again and again = %d", status)
	}
}

func TestNoLogHoldsACodeOrLink(t *testing.T) {
	x := newResetApp(t, config.Config{})
	site(t, x.App, "https://crm.example.org")
	x.mail.fail = errors.New("the line dropped")
	first, _, firstLink := x.ask("ada@example.com")
	// Tried again, with a new code and link; the old ones no longer work.
	x.mail.fail = nil
	x.Email.Now = func() time.Time { return time.Now().Add(2 * time.Minute) }
	x.Email.RunOnce(context.Background())
	code, _, link := x.newest(1)
	if len(x.mail.sent) != 2 || link == firstLink || x.works(byLink(firstLink)) || !x.works(byLink(link)) {
		t.Fatalf("sent %d", len(x.mail.sent))
	}
	x.works(byCode("nope"))
	x.finish(byCode(code))
	for _, table := range []string{"email_messages", "audit_log", "password_resets"} {
		rows, err := x.DB.Read.Query(`SELECT * FROM ` + table)
		if err != nil {
			t.Fatal(err)
		}
		columns, _ := rows.Columns()
		for rows.Next() {
			values := make([]any, len(columns))
			for i := range values {
				values[i] = new(any)
			}
			if err := rows.Scan(values...); err != nil {
				t.Fatal(err)
			}
			for i, value := range values {
				text, isText := (*value.(*any)).(string)
				if raw, ok := (*value.(*any)).([]byte); ok {
					text, isText = string(raw), true
				}
				if !isText || strings.HasSuffix(columns[i], "id") || strings.HasSuffix(columns[i], "_hash") || strings.HasSuffix(columns[i], "_at") {
					continue
				}
				for _, secret := range []string{first, code, link, firstLink} {
					if strings.Contains(text, secret) {
						t.Errorf("%s.%s holds %q: %s", table, columns[i], secret, text)
					}
				}
			}
		}
		rows.Close()
	}
	for _, secret := range []string{link, firstLink, " " + code} {
		if strings.Contains(x.log.String(), secret) {
			t.Errorf("the server log holds %q", secret)
		}
	}
	// The send log says what it was, and never the code.
	admin := &auth.Context{UserID: adaID, IsAdmin: true}
	var list struct{ Messages []email.Message }
	if getAs(t, x.App, admin, "/api/admin/email/messages", &list); len(list.Messages) != 2 {
		t.Errorf("send log: %+v", list)
	}
}

func TestAStaleOrUnwantedResetIsNeverSent(t *testing.T) {
	for what, change := range map[string]string{
		"asked for over an hour ago": `UPDATE password_resets SET created_at = $1`,
		"turned off since":           "",
		"changed since":              `UPDATE password_resets SET closed_at = $1`,
	} {
		x := newResetApp(t, config.Config{})
		x.post("", `{"email":"ada@example.com"}`)
		if change == "" {
			x.exec(`UPDATE users SET is_active = $1`, false)
		} else {
			x.exec(change, x.DB.Time(time.Now().Add(-61*time.Minute)))
		}
		x.Email.RunOnce(context.Background())
		var status string
		x.DB.Read.QueryRow(`SELECT status FROM email_messages`).Scan(&status)
		if len(x.mail.sent) != 0 || status != string(email.Failed) {
			t.Errorf("%s: sent %d, %s", what, len(x.mail.sent), status)
		}
	}
}

func TestAFakedAddressNeverReachesALink(t *testing.T) {
	x := newResetApp(t, config.Config{TrustedProxies: 1})
	faked := func(body, path string) int {
		r := newRequest("POST", "http://evil.example"+path, body)
		r.Header.Set("X-Forwarded-Host", "evil.example")
		w := httptest.NewRecorder()
		x.handler.ServeHTTP(w, r)
		return w.Code
	}
	saved := func() string {
		address, err := store.SiteAddress(context.Background(), x.DB)
		if err != nil {
			t.Fatal(err)
		}
		return address
	}
	// Before an administrator has signed in there is only a code.
	faked(`{"email":"ada@example.com"}`, "/api/auth/password-reset")
	x.Email.RunOnce(context.Background())
	if code, _, link := x.newest(0); code == "" || link != "" || saved() != "" {
		t.Fatalf("code %q link %q saved %q", code, link, saved())
	}
	// Someone who isn't an administrator, or gets the password wrong,
	// saves nothing.
	login := `{"email":"ada@example.com","password":"` + adaPassword + `"}`
	if faked(login, "/api/auth/login") != http.StatusOK || saved() != "" {
		t.Error("anyone's sign-in saves the address")
	}
	adminID, err := store.AdminProfileID(context.Background(), x.DB)
	if err != nil {
		t.Fatal(err)
	}
	x.exec(`UPDATE users SET is_admin = $1, profile_id = $2`, true, x.DB.ID(adminID))
	x.exec(`UPDATE profiles SET require_mfa = $1`, true)
	if faked(login, "/api/auth/login") != http.StatusOK || saved() != "" {
		t.Error("the password step alone saved the address")
	}
	x.exec(`UPDATE profiles SET require_mfa = $1`, false)
	at := func(address string) {
		r := newRequest("POST", address+"/api/auth/login", login)
		r.Header.Set("X-Forwarded-Proto", strings.Split(address, ":")[0])
		x.handler.ServeHTTP(httptest.NewRecorder(), r)
	}
	for _, address := range []string{"http://localhost:8080", "http://127.0.0.1", "http://[::1]:80"} {
		if at(address); saved() != "" {
			t.Errorf("saved %s", saved())
		}
	}
	if at("https://crm.example.org"); saved() != "https://crm.example.org" {
		t.Fatalf("saved %q", saved())
	}
	if at("https://other.example.org"); saved() != "https://crm.example.org" {
		t.Errorf("a later sign-in changed it to %q", saved())
	}
	faked(`{"email":"ada@example.com"}`, "/api/auth/password-reset")
	x.Email.RunOnce(context.Background())
	if _, site, _ := x.newest(1); site != "https://crm.example.org" {
		t.Errorf("the link goes to %q", site)
	}
}

func TestSwitchingTheSiteAddress(t *testing.T) {
	x := newResetApp(t, config.Config{})
	site(t, x.App, "https://old.example.org")
	admin := &auth.Context{UserID: adaID, IsAdmin: true, Email: "ada@example.com"}
	var status struct{ PasswordReset resetStatus }
	if getAs(t, x.App, admin, "/api/admin/overview", &status); status.PasswordReset.CurrentAddress != "http://example.com" ||
		status.PasswordReset.SiteAddress != "https://old.example.org" || len(status.PasswordReset.Missing) != 0 {
		t.Errorf("%+v", status)
	}
	put := func(caller *auth.Context, address string) int {
		return serve(t, x.App, auth.With(newRequest("PUT", "/api/admin/site-address", `{"address":"`+address+`"}`), caller)).Code
	}
	token := "T"
	if put(&auth.Context{UserID: adaID, Permissions: meta.PermissionSet{AdminTypes: meta.AdminTypes()}}, "http://example.com") != http.StatusForbidden ||
		put(&auth.Context{UserID: adaID, IsAdmin: true, TokenID: &token}, "http://example.com") != http.StatusForbidden ||
		put(admin, "http://evil.example") != http.StatusBadRequest {
		t.Error("the address was changed by someone who may not, or to one nobody is at")
	}
	if code := put(admin, "http://example.com"); code != http.StatusOK {
		t.Fatal(code)
	}
	if got, _ := store.SiteAddress(context.Background(), x.DB); got != "http://example.com" {
		t.Errorf("saved %q", got)
	}
}

func TestAnAdministratorsCodeCantBeRedirected(t *testing.T) {
	for _, on := range []string{"server", "desktop"} {
		x := newResetApp(t, config.Config{Desktop: on == "desktop"})
		site(t, x.App, "https://crm.example.org")
		x.exec(`UPDATE profiles SET permissions = '{"objects":{},"fields":{},"adminTypes":["operations"]}' WHERE id = $1`, x.DB.ID(profileID))
		// Only administrators can change the email accounts.
		code, _, link := x.ask("ada@example.com")
		if code == "" || (link == "") != x.Config.Desktop {
			t.Errorf("%s: code %q link %q", on, code, link)
		}
		x.post("", `{"email":"ada@example.com"}`)
		mailer := makeProfile(t, x.App, "Mailer", meta.AdminEmail)
		makeUser(t, x.App, "mailer@example.com", &mailer.ID)
		// One already waiting is stopped as well.
		before := len(x.mail.sent)
		x.Email.RunOnce(context.Background())
		if got := len(x.mail.sent) > before; got != x.Config.Desktop {
			t.Errorf("%s: one waiting was sent: %v", on, got)
		}
		if code, _, _ := x.ask("ada@example.com"); (code != "") != x.Config.Desktop {
			t.Errorf("%s: with someone else able to change them: %q", on, code)
		}
		x.exec(`UPDATE users SET mfa_secret = 'sealed', mfa_enabled_at = $1 WHERE id = $2`, x.DB.Time(time.Now()), x.DB.ID(adaID))
		if code, _, _ := x.ask("ada@example.com"); code == "" {
			t.Errorf("%s: with two-step sign-in, no code", on)
		}
	}
}

func TestResetsAreNotOfferedWithoutEmail(t *testing.T) {
	offered := func(x *resetApp) string { return send(x.handler, "GET", "/api/auth/password-reset", "").Body.String() }
	x := newResetApp(t, config.Config{})
	if offered(x) != `{"byEmail":true}` {
		t.Error(offered(x))
	}
	x.exec(`UPDATE email_accounts SET is_active = $1`, false)
	if status, _ := x.post("", `{"email":"ada@example.com"}`); offered(x) != `{"byEmail":false}` || status != http.StatusConflict {
		t.Error(offered(x), status)
	}
	x = newResetApp(t, config.Config{EmailLogOnly: true})
	if offered(x) != `{"byEmail":false}` {
		t.Error("offered where email is only logged")
	}
	x = newResetApp(t, config.Config{})
	x.Cipher = nil
	missing, err := x.missingForReset(context.Background())
	if err != nil || strings.Join(missing, " ") != "key" {
		t.Error(missing, err)
	}
	if err := x.withReset(httptest.NewRecorder(), newRequest("POST", "/", ""), resetProof{Link: "x"}, nil); err == nil {
		t.Error("a link worked without a key")
	}
	if _, err := x.FillEmail(context.Background(), email.Message{Kind: email.PasswordReset}); err == nil {
		t.Error("a code was made without a key")
	}
	if m, err := x.FillEmail(context.Background(), email.Message{Body: "Hi"}); err != nil || m.Body != "Hi" {
		t.Error(m, err)
	}
}

func TestChangingAPasswordInMyAccount(t *testing.T) {
	x := newResetApp(t, config.Config{})
	cookie, _ := signIn(t, x.handler)
	other, _ := signIn(t, x.handler)
	code, _, _ := x.ask("ada@example.com")
	change := func(current, next string, cookies ...*http.Cookie) int {
		return send(x.handler, "POST", "/api/auth/password", `{"currentPassword":"`+current+`","newPassword":"`+next+`"}`, cookies...).Code
	}
	if change(adaPassword, newPassword) != http.StatusUnauthorized || change("wrong", newPassword, cookie) != http.StatusForbidden ||
		change(adaPassword, "short", cookie) != http.StatusBadRequest || x.password() != adaPassword {
		t.Fatal("changed when it should not have been")
	}
	if got := change(adaPassword, newPassword, cookie); got >= 300 || x.password() != newPassword {
		t.Fatalf("change = %d", got)
	}
	if send(x.handler, "GET", "/api/auth/me", "", cookie).Code != http.StatusOK || send(x.handler, "GET", "/api/auth/me", "", other).Code != http.StatusUnauthorized {
		t.Error("this session should stay, and the other end")
	}
	if x.works(byCode(code)) {
		t.Error("an old code still works")
	}
	token := "T"
	r := auth.With(newRequest("POST", "/api/auth/password", `{}`), &auth.Context{UserID: adaID, TokenID: &token})
	if got := serve(t, x.App, r).Code; got != http.StatusForbidden {
		t.Errorf("with an API token = %d", got)
	}
}

// Saving someone read before their password changed must not put it back.
func TestSavingAPersonLeavesTheirPassword(t *testing.T) {
	x := newResetApp(t, config.Config{})
	ctx := context.Background()
	stale, _ := store.UserByID(ctx, x.DB, adaID)
	hash, _ := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.MinCost)
	if err := store.SetPassword(ctx, x.DB, adaID, string(hash)); err != nil {
		t.Fatal(err)
	}
	if err := store.UpdateUser(ctx, x.DB, stale); err != nil || x.password() != newPassword {
		t.Errorf("the old password is back: %v", err)
	}
}

// With the database failing at any point, a request is sent whole or not at
// all, and says so in the log.
func TestSendingAResetWithTheDatabaseFailing(t *testing.T) {
	x := newResetApp(t, config.Config{})
	site(t, x.App, "https://crm.example.org")
	x.exec(`UPDATE profiles SET permissions = '{"objects":{},"fields":{},"adminTypes":["operations"]}'`)
	r := newRequest("POST", "/api/auth/password-reset", "")
	log := &bytes.Buffer{}
	quiet := slog.New(slog.NewTextHandler(log, nil))
	on := func(d *db.DB) *App {
		inside := x.App.on(d)
		inside.Log = quiet
		return inside
	}
	dbtest.Take(t, x.DB).Sweep(t, dbtest.SweepOptions{Name: "asking", MaySwallow: []string{"INTO audit_log"}}, func(d *db.DB) dbtest.Outcome {
		return dbtest.Outcome{Failed: on(d).sendPasswordReset(r, "ada@example.com") != nil}
	})
	if err := x.sendPasswordReset(r, "ada@example.com"); err != nil {
		t.Fatal(err)
	}
	due, err := x.outbox().Due(context.Background(), time.Now().Add(time.Second), 1)
	if err != nil || len(due) != 1 {
		t.Fatal(due, err)
	}
	dbtest.Take(t, x.DB).Sweep(t, dbtest.SweepOptions{Name: "filling"}, func(d *db.DB) dbtest.Outcome {
		_, err := on(d).FillEmail(context.Background(), due[0])
		var permanent email.PermanentError
		if errors.As(err, &permanent) {
			return dbtest.Outcome{Failed: true, Problem: "given up on: " + err.Error()}
		}
		return dbtest.Outcome{Failed: err != nil}
	})
}

func newRequest(method, target, body string) *http.Request {
	r := httptest.NewRequest(method, target, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	return r
}

func TestChoosingWhoSendsPasswordEmails(t *testing.T) {
	x := newResetApp(t, config.Config{})
	desk := email.Account{Name: "Support desk", FromAddress: "support@example.org", Provider: email.SMTP,
		Settings: email.Settings{Host: "smtp.example.org"}, IsActive: true}
	if err := x.emailStore().Save(context.Background(), &desk); err != nil {
		t.Fatal(err)
	}
	from := func() string {
		x.t.Helper()
		code, _, _ := x.ask("ada@example.com")
		if code == "" {
			t.Fatal("no code came")
		}
		return x.mail.sent[len(x.mail.sent)-1].FromAddress
	}
	choose := func(id string) int {
		return callAs(t, x.App, holding(meta.AdminEmail), "PUT", "/api/admin/email/password-sender", `{"accountId":"`+id+`"}`, nil).Code
	}
	if got := from(); got != "office@example.org" {
		t.Errorf("with none chosen, sent from %s", got)
	}
	if code := choose(adaID); code != http.StatusNotFound {
		t.Errorf("an account that isn't there = %d", code)
	}
	if code := choose(desk.ID); code != http.StatusOK {
		t.Fatal(code)
	}
	var list struct{ PasswordSender string }
	if getAs(t, x.App, holding(meta.AdminEmail), "/api/admin/email/accounts", &list); list.PasswordSender != desk.ID {
		t.Errorf("chosen %q", list.PasswordSender)
	}
	if got := from(); got != "support@example.org" {
		t.Errorf("sent from %s", got)
	}
	// The email saying the password changed comes from there too.
	code, _, _ := x.ask("ada@example.com")
	if x.finish(byCode(code)) != http.StatusOK {
		t.Fatal("the code didn't work")
	}
	x.Email.RunOnce(context.Background())
	if last := x.mail.sent[len(x.mail.sent)-1]; last.Kind != email.PasswordChanged || last.FromAddress != "support@example.org" {
		t.Errorf("%s sent from %s", last.Kind, last.FromAddress)
	}
	// Switched off, another that can send takes over.
	x.exec(`UPDATE email_accounts SET is_active = $1 WHERE id = $2`, false, x.DB.ID(desk.ID))
	if got := from(); got != "office@example.org" {
		t.Errorf("with the chosen one off, sent from %s", got)
	}
	if code := choose(""); code != http.StatusOK {
		t.Error(code)
	}
}

// A reset link or code can't make a temporary password the lasting one: it
// is refused, the password stays as it was, still temporary, and the code or
// link still works for a password of their own.
func TestAResetCantKeepATemporaryPassword(t *testing.T) {
	for _, way := range []string{"code", "link"} {
		x := newResetApp(t, config.Config{})
		site(t, x.App, "https://crm.example.org")
		hash, _ := bcrypt.GenerateFromPassword([]byte(adaPassword), bcrypt.MinCost)
		if err := store.SetTemporaryPassword(context.Background(), x.DB, adaID, string(hash)); err != nil {
			t.Fatal(err)
		}
		code, _, link := x.ask("ada@example.com")
		proof := byCode(code)
		if way == "link" {
			proof = byLink(link)
		}
		status, body := x.post("/finish", proof+`,"password":"`+adaPassword+`"}`)
		if status != http.StatusBadRequest || !strings.Contains(body, "different from the temporary one") {
			t.Fatalf("by %s, the temporary password again = %d %s", way, status, body)
		}
		user, err := store.UserByID(context.Background(), x.DB, adaID)
		if err != nil {
			t.Fatal(err)
		}
		if x.password() != adaPassword || user.PasswordExpiresAt == nil {
			t.Errorf("by %s, the password changed or stopped being temporary: expires %v", way, user.PasswordExpiresAt)
		}
		// The refusal doesn't use up the code or link, and a password of their
		// own then works, and lasts.
		if !x.works(proof) {
			t.Fatalf("by %s, the refused password used it up", way)
		}
		if got := x.finish(proof); got != http.StatusOK {
			t.Fatalf("by %s, their own password = %d", way, got)
		}
		if user, _ = store.UserByID(context.Background(), x.DB, adaID); user.PasswordExpiresAt != nil || x.password() != newPassword {
			t.Errorf("by %s, their own password: expires %v", way, user.PasswordExpiresAt)
		}
	}
}
