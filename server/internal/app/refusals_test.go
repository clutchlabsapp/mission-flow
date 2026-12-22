package app

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"golang.org/x/oauth2"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/config"
	"github.com/clutchlabsapp/mission-flow/server/internal/connections"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/email"
	"github.com/clutchlabsapp/mission-flow/server/internal/jobs"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/ratelimit"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

const nobody = "99999999-9999-9999-9999-999999999999"

// says checks one call's status and reason.
func says(t *testing.T, a *App, caller *auth.Context, status int, reason, call string) {
	t.Helper()
	parts := append(strings.SplitN(call, " ", 3), "")
	if w := callAs(t, a, caller, parts[0], parts[1], parts[2], nil); w.Code != status || !strings.Contains(w.Body.String(), reason) {
		t.Errorf("%.120s = %d %s, not %d %q", call, w.Code, w.Body, status, reason)
	}
}

func TestSettingsThatMakeNoSenseSayWhy(t *testing.T) {
	c := adminApp(t)
	a, admin := c.a, c.admin
	many := func(n int, one string) string { return strings.TrimSuffix(strings.Repeat(one+",", n), ",") }
	token := nobody
	for _, x := range []struct {
		status       int
		reason, call string
	}{
		{400, "A sidebar needs a name", `POST /api/admin/sidebars {"name":" ","groups":[]}`},
		{400, "up to 30 groups", `POST /api/admin/sidebars {"name":"S","groups":[` + many(31, `{"items":[]}`) + `]}`},
		{400, "names a profile that does not exist", `POST /api/admin/sidebars {"name":"S","groups":[],"profiles":["` + nobody + `"]}`},
		{400, "up to 100 links", `POST /api/admin/sidebars {"name":"S","groups":[{"items":[` + many(101, `{"type":"page","ref":"home"}`) + `]}]}`},
		{400, "names a view that does not exist", `POST /api/admin/sidebars {"name":"S","groups":[{"items":[{"type":"view","ref":"` + nobody + `"}]}]}`},
		{400, "A user needs a name", `POST /api/admin/users {"email":"g@example.com","name":" ","password":"a long enough password"}`},
		{400, "A user needs a name", `PATCH /api/admin/users/` + adaID + ` {"name":" "}`},
		{400, "A view needs a name", `POST /api/views {"name":" ","definition":{"objectApiName":"person","columns":["name"]}}`},
		{400, "private view cannot be the default", `POST /api/views {"name":"V","visibility":"private","isDefault":true,"definition":{"objectApiName":"person","columns":["name"]}}`},
		{400, "not both", `POST /api/views {"name":"V","definition":{"objectApiName":"person","form":{"id":"` + nobody + `"},"columns":["name"]}}`},
		{404, "form is gone", "GET /api/views/form-fields?form=" + nobody},
		{404, "Home page not found", "GET /api/home?page=" + nobody},
		{404, "Picture not found", "GET /api/help/images/nothing.png"},
		{404, "Plugin not found", "GET /api/admin/plugins/nothing/connections"},
		{404, "Question not found", `POST /api/admin/forms/lookup {"definition":{"title":"T","sections":[]},"question":"who"}`},
		{400, "payment plugin isn't installed", `POST /api/admin/forms {"name":"F","slug":"fees","definition":{"title":"F","sections":[{"fields":[{"apiName":"n","label":"N","type":"text"}]}],"payment":{"pluginId":"nothing","currency":"USD","amount":"5","description":"x"}}}`},
	} {
		says(t, a, admin, x.status, x.reason, x.call)
	}
	says(t, a, &auth.Context{UserID: adaID, IsAdmin: true, TokenID: &token}, 403, "not API tokens", `PUT /api/nav/pins {"pins":[]}`)

	form := c.make("/api/admin/forms", signUp)
	says(t, a, admin, 400, "no list screen", `POST /api/views {"name":"V","visibility":"shared","isDefault":true,"definition":{"objectApiName":"","form":{"id":"`+form+`"},"columns":["name"]}}`)
	view := c.make("/api/views", `{"name":"V","visibility":"shared","definition":{"objectApiName":"person","columns":["name"]}}`)
	board := c.make("/api/dashboards", `{"name":"B","visibility":"shared","tiles":[]}`)
	other := &auth.Context{UserID: nobody, Permissions: meta.PermissionSet{Objects: map[string]meta.ObjectPermission{"person": meta.FullAccess}}}
	says(t, a, other, 403, "can delete it", "DELETE /api/views/"+view)
	says(t, a, other, 403, "can change it", "PATCH /api/dashboards/"+board+` {"name":"Mine","tiles":[]}`)

	// Uploads that hold nothing, or too much.
	const logo = "/api/admin/branding/logo"
	person := "/api/records/person/" + c.make("/api/records/person", `{"data":{"name":"Ada"}}`) + "/attachments"
	for _, x := range []struct {
		path string
		size int
		want int
	}{{logo, 0, 400}, {logo, MaxLogoBytes + 1, 413}, {person, api.MaxBodySize + 1, 413}} {
		if w := upload(t, a, admin, x.path, "a.png", strings.Repeat("x", x.size), ""); w.Code != x.want {
			t.Errorf("%s of %d bytes = %d %s", x.path, x.size, w.Code, w.Body)
		}
	}

	// One that doesn't say its size first is cut off as it is read.
	long := httptest.NewRequest("POST", person, strings.NewReader("--b\r\nContent-Disposition: form-data; name=\"file\"; filename=\"a\"\r\n\r\n"+
		strings.Repeat("x", api.MaxBodySize)+"\r\n--b--\r\n"))
	long.ContentLength = -1
	long.Header.Set("Content-Type", "multipart/form-data; boundary=b")
	if w := serve(t, a, auth.With(long, admin)); w.Code != 413 || !strings.Contains(w.Body.String(), "under 10 MB") {
		t.Errorf("an endless upload = %d %s", w.Code, w.Body)
	}

	if _, err := a.DB.Write.Exec(`UPDATE users SET is_active = $1`, false); err != nil {
		t.Fatal(err)
	}
	says(t, a, admin, 400, "deactivated user", `POST /api/admin/tokens {"name":"T","userId":"`+adaID+`"}`)

	r := httptest.NewRequest("GET", "/api/search?q=anything", nil)
	ctx, stop := context.WithDeadline(r.Context(), time.Now().Add(-time.Second))
	defer stop()
	w := httptest.NewRecorder()
	a.router().ServeHTTP(w, auth.With(r.WithContext(ctx), admin))
	if w.Code != 503 || !strings.Contains(w.Body.String(), "took too long") {
		t.Errorf("a slow search = %d %s", w.Code, w.Body)
	}
}

func TestAViewCannotSortWhatIsEncrypted(t *testing.T) {
	c := adminApp(t)
	if _, err := c.a.DB.Write.Exec(`INSERT INTO object_definitions (id, api_name, schema, is_active) VALUES ($1, 'safe', $2, $3)`, nobody,
		`{"apiName":"safe","label":"Safe","labelPlural":"Safes","nameField":"name","fields":[{"apiName":"name","label":"Name","type":"text"},{"apiName":"code","label":"Code","type":"text","encrypted":true}]}`, true); err != nil {
		t.Fatal(err)
	}
	says(t, c.a, c.admin, 400, "cannot be filtered or sorted on", `POST /api/views {"name":"V","definition":{"objectApiName":"safe","columns":["name"],"sorts":[{"field":"code"}]}}`)
	// A total of a field that has since been hidden from some.
	view := c.make("/api/views", `{"name":"Pay","visibility":"shared","definition":{"objectApiName":"person","columns":["name"],"summarizeBy":["name"],"aggregates":[{"function":"sum","field":"salary"}]}}`)
	board := c.make("/api/dashboards", `{"name":"B","visibility":"shared","tiles":[{"id":"t1","viewId":"`+view+`","kind":"metric","measure":"sum:salary"}]}`)
	reader := &auth.Context{UserID: nobody, Permissions: meta.PermissionSet{Objects: map[string]meta.ObjectPermission{"person": meta.FullAccess},
		Fields: map[string]meta.FieldAccess{"person.salary": meta.FieldHidden}}}
	if w := callAs(t, c.a, reader, "GET", "/api/dashboards/"+board+"/run", "", nil); !strings.Contains(w.Body.String(), "totals a field you cannot see") {
		t.Errorf("a hidden total = %d %s", w.Code, w.Body)
	}
}

func TestAPictureIsSentOnce(t *testing.T) {
	c := adminApp(t)
	w := upload(t, c.a, c.admin, "/api/admin/help/images", "a.png", "\x89PNG\r\n\x1a\n", "")
	var saved map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &saved); err != nil {
		t.Fatalf("%v: %s", err, w.Body)
	}
	name := saved["name"]
	first := callAs(t, c.a, c.admin, "GET", "/api/help/images/"+name, "", nil)
	r := httptest.NewRequest("GET", "/api/help/images/"+name, nil)
	r.Header.Set("If-None-Match", first.Header().Get("ETag"))
	if w := serve(t, c.a, auth.With(r, c.admin)); first.Code != 200 || w.Code != http.StatusNotModified || w.Body.Len() != 0 {
		t.Errorf("%s: %d then %d %s", name, first.Code, w.Code, w.Body)
	}
	page := c.make("/api/admin/help", `{"title":"How","slug":"how","body":"Hello"}`)
	answers(t, c.a, c.admin, 200, `POST /api/admin/help/preview {"body":"Hi","slug":"how","pageId":"`+page+`"}`)
}

func TestEmailSettingsNotReadySayWhy(t *testing.T) {
	c := adminApp(t)
	a, admin := c.a, c.admin
	const accounts = "/api/admin/email/accounts"
	keyless := c.make(accounts, `{"name":"Keyless","fromAddress":"k@example.org","provider":"sendgrid"}`)
	office := c.make(accounts, `{"name":"Office","fromAddress":"o@example.org","provider":"office365","settings":{"clientId":"client","tenantId":"contoso"}}`)
	ready := c.make(accounts, `{"name":"Ready","fromAddress":"r@example.org","provider":"office365","settings":{"clientId":"client","tenantId":"contoso"},"secret":"s"}`)
	says(t, a, admin, 400, "Finish setting up", "POST "+accounts+"/"+keyless+`/test {}`)
	person := c.make("/api/records/person", `{"data":{"name":"Ada"}}`)
	says(t, a, admin, 400, "switched off or not set up", "POST /api/records/person/"+person+`/emails {"accountId":"`+keyless+`","to":"b@example.org","subject":"Hi","body":"Hi"}`)
	a.SignIns = nil
	says(t, a, admin, 400, "Only Office 365 and Gmail", "POST "+accounts+"/"+keyless+"/sign-in")
	says(t, a, admin, 400, "client ID and client secret", "POST "+accounts+"/"+office+"/sign-in")
	says(t, a, admin, 503, "not running", "POST "+accounts+"/"+ready+"/sign-in")

	back := func(query string) string {
		w := httptest.NewRecorder()
		a.router().ServeHTTP(w, auth.With(httptest.NewRequest("GET", emailSignInPath+"?"+query, nil), admin))
		at, _ := url.Parse(w.Header().Get("Location"))
		return at.Query().Get("signInError")
	}
	if got := back("state=x"); !strings.Contains(got, "not running") {
		t.Errorf("no email = %q", got)
	}
	tokens := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"access_token":"a","token_type":"Bearer","expires_in":3600}`))
	}))
	defer tokens.Close()
	a.SignIns = &email.SignIns{Store: a.emailStore(), Endpoint: &oauth2.Endpoint{TokenURL: tokens.URL, AuthStyle: oauth2.AuthStyleInParams}}
	if got := back("error=access_denied&error_description=No&state=" + a.SignIns.Begin(ready, adaID)); got != "access_denied: No" {
		t.Errorf("refused there = %q", got)
	}
	if got := back("code=c&state=" + a.SignIns.Begin(ready, adaID)); !strings.Contains(got, "offline access") {
		t.Errorf("no offline access = %q", got)
	}
}

func TestTheFirstAdministratorsDetailsAreChecked(t *testing.T) {
	a := testApp(t, config.Config{})
	for want, who := range map[string][2]string{"not an email address": {"ada", "Ada"}, "kept for plugins": {"ada" + store.PluginUserDomain, "Ada"}, "Type your name": {"ada@example.org", " "}} {
		_, err := a.ClaimAsAdmin(httptest.NewRecorder(), httptest.NewRequest("POST", "/", nil), who[0], who[1], "a long enough password")
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%v: %v, want %q", who, err, want)
		}
	}
}

func TestAJobIsNotStartedTwice(t *testing.T) {
	a := testApp(t, config.Config{})
	admin := &auth.Context{UserID: adaID, IsAdmin: true}
	holdReplays = true
	defer func() { holdReplays = false }()
	started, finish := make(chan struct{}), make(chan struct{})
	a.Jobs = &jobs.Scheduler{DB: a.DB, Log: a.Log, Zone: meta.Zone, Sources: []jobs.Source{func(context.Context) ([]jobs.Job, error) {
		return []jobs.Job{{ID: "slow", Name: "Slow", Default: jobs.DailyAt("00:05"),
			Run: func(context.Context) error { close(started); <-finish; return nil }}}, nil
	}}}
	answers(t, a, admin, 200, "GET /api/admin/jobs", "POST /api/admin/jobs/slow/run")
	a.Jobs.Tick(t.Context())
	<-started
	says(t, a, admin, 409, "running now", "POST /api/admin/jobs/slow/run")
	close(finish)
}

func TestLookupsThatCannotAnswerSayWhy(t *testing.T) {
	c := adminApp(t)
	person := c.make("/api/records/person", `{"data":{"name":"Ada","salary":5}}`)
	c.make("/api/admin/forms", `{"name":"Helpers","slug":"helpers","definition":{"title":"T","sections":[{"fields":[
		{"apiName":"boss","label":"Boss","type":"reference","referenceTo":"person","lookup":{"expose":["salary"]}},
		{"apiName":"most","label":"Most","type":"formula","formula":"boss.salary","formulaReturnType":"number"},
		{"apiName":"helper","label":"Helper","type":"reference","referenceTo":"person","lookup":{"filters":[{"field":"salary","op":"lte","answer":"$Form.most"}],"show":["name"]}}]}]}}`)
	const ask = "/api/forms/helpers/lookup/helper"
	if w := callAs(t, c.a, c.admin, "POST", ask, `{"values":{"boss":"`+person+`"}}`, nil); w.Code != 200 || !strings.Contains(w.Body.String(), "Ada") {
		t.Errorf("a filter on a formula = %d %s", w.Code, w.Body)
	}
	if _, err := c.a.DB.Write.Exec(`UPDATE object_definitions SET is_active = $1 WHERE api_name = 'person'`, false); err != nil {
		t.Fatal(err)
	}
	says(t, c.a, c.admin, 404, "no longer available", "POST "+ask+" {}")
	c.a.LookupLimiter = &ratelimit.Limiter{Limit: 0, Window: time.Minute}
	says(t, c.a, c.admin, 429, "Too many searches", "POST "+ask+" {}")
}

func TestTwoStepSignInThatCannotGoOnSaysWhy(t *testing.T) {
	a, handler := mfaApp(t)
	cookie, _ := signIn(t, handler)
	password := `{"password":"` + adaPassword + `"}`
	if w := send(handler, "POST", "/api/auth/mfa/recovery-codes", password, cookie); w.Code != 409 || !strings.Contains(w.Body.String(), "Set up two-step") {
		t.Errorf("codes before setup = %d %s", w.Code, w.Body)
	}
	secret := decode[map[string]string](t, send(handler, "POST", "/api/auth/mfa/setup", password, cookie).Body.String())["secret"]
	if a.DB.Flavor == db.SQLite {
		// Someone starts setup again just as this one is confirmed.
		if _, err := a.DB.Write.Exec(`CREATE TRIGGER again BEFORE UPDATE OF mfa_secret ON users BEGIN SELECT RAISE(IGNORE); END`); err != nil {
			t.Fatal(err)
		}
		confirm := func() *httptest.ResponseRecorder {
			return send(handler, "POST", "/api/auth/mfa/confirm", `{"code":"`+codeAt(t, secret, time.Now())+`"}`, cookie)
		}
		if w := confirm(); w.Code != 409 || !strings.Contains(w.Body.String(), "set up again elsewhere") {
			t.Errorf("set up twice at once = %d %s", w.Code, w.Body)
		}
		if _, err := a.DB.Write.Exec(`DROP TRIGGER again`); err != nil {
			t.Fatal(err)
		}
	}
	if w := send(handler, "POST", "/api/auth/mfa/confirm", `{"code":"`+codeAt(t, secret, time.Now())+`"}`, cookie); w.Code != 200 {
		t.Fatalf("confirm = %d %s", w.Code, w.Body)
	}
	// The secret can't be opened, as when the server's key has changed.
	if _, err := a.DB.Write.Exec(`UPDATE users SET mfa_secret = 'junk', mfa_last_step = 0`); err != nil {
		t.Fatal(err)
	}
	_, challenge := signIn(t, handler)
	w := send(handler, "POST", "/api/auth/mfa/verify", `{"ticket":"`+challenge["ticket"]+`","code":"`+codeAt(t, secret, time.Now())+`"}`)
	if w.Code != 503 || !strings.Contains(w.Body.String(), "cannot open your secret") {
		t.Errorf("a secret that can't be opened = %d %s", w.Code, w.Body)
	}
}

func TestConnectionsAndPaymentsThatCannotGoOnSayWhy(t *testing.T) {
	ctx := context.Background()
	a := testApp(t, config.Config{})
	processor := &shop{orders: map[string]map[string]string{}}
	processor.remember(t)
	var during func()
	installShop(t, a, shopPaymentLogic+`
export const webhooks = { pay(call) { return { externalIds: ["ORDER-A"] } } }
`, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if during != nil {
			during()
		}
		processor.ServeHTTP(w, r)
	}))
	admin, _ := adminWithTwoStep(t, a)
	c, _ := connections.Candidate(shopManifest.Connections[0], "shop", nil, map[string]string{"key": "k-1", "mode": "sandbox"})
	c.AccountID = "ACC1"
	if err := a.Plugins.Connections().Save(ctx, c, adaID); err != nil {
		t.Fatal(err)
	}
	const at = "/api/admin/plugins/shop/connections/"
	keys := `{"values":{"key":"k-1","mode":"sandbox"},"password":"x","code":"1"}`
	says(t, a, admin, 404, "no such connection", "PUT "+at+"other "+keys)
	says(t, a, admin, 404, "no such connection", "DELETE "+at+"other")
	says(t, a, admin, 404, "No such endpoint", `PUT /api/admin/plugins/shop/endpoints/none {"on":true}`)
	token := nobody
	sendingAccount(t, a)
	says(t, a, &auth.Context{UserID: adaID, IsAdmin: true, TokenID: &token}, 403, "not with an API token", "PUT "+at+"pay "+keys)
	says(t, a, &auth.Context{UserID: nobody, IsAdmin: true}, 401, "Unauthorized", "PUT "+at+"pay "+keys)

	pay := func() string {
		var started struct {
			Payment paymentLink `json:"payment"`
		}
		callAs(t, a, nil, "POST", "/api/forms/fee/submit", `{"values":{"name":"Bo"}}`, &started)
		return started.Payment.ID
	}
	var form formSummary
	callAs(t, a, admin, "POST", "/api/admin/forms", `{"name":"Fee","slug":"fee","definition":{"title":"Fee",
		"sections":[{"fields":[{"apiName":"name","label":"Name","type":"text"}]}],
		"payment":{"pluginId":"shop","currency":"USD","amount":"25","description":"Fee"}}}`, &form)
	payment := pay()
	processor.pay("ORDER-A", "25.00")
	callAs(t, a, nil, "GET", "/api/forms/fee/payments/"+payment+"/return", "", nil)

	// The payment changes while the service is being asked to refund it.
	var entry db.NullID
	if err := a.DB.Read.QueryRow(`SELECT id FROM form_entries`).Scan(&entry); err != nil {
		t.Fatal(err)
	}
	holdReplays = true
	defer func() { holdReplays = false }()
	during = func() {
		if _, err := a.DB.Write.Exec(`UPDATE plugin_actions SET version = version + 1`); err != nil {
			t.Error(err)
		}
	}
	says(t, a, admin, 409, "changed just now", fmt.Sprintf("POST /api/entry-forms/%s/entries/%s/payments/%s/refund", form.ID, entry.ID, payment))
	during = nil

	// A webhook about it, once the keys are for another account: the
	// service needn't send it again.
	c.AccountID = "ACC2"
	if err := a.Plugins.Connections().Save(ctx, c, adaID); err != nil {
		t.Fatal(err)
	}
	answers(t, a, nil, 200, "POST /api/hooks/shop/pay/"+c.WebhookToken()+" {}")

	a.Config.FormsNeedSignIn = true
	says(t, a, nil, 401, "Sign in to see this payment", "GET /api/forms/fee/payments/"+payment)
	a.Plugins = nil
	answers(t, a, nil, 404, "POST /api/hooks/shop/pay/token {}")
}

func TestAPluginWithNoReleasesSaysSo(t *testing.T) {
	c := adminApp(t)
	c.a.PluginSource = noReleases{}
	says(t, c.a, c.admin, 404, "has no releases", `POST /api/admin/plugins/releases {"repository":"github.com/acme/grants"}`)
}

type noReleases struct{ refusingPlugins }

func (noReleases) Releases(context.Context, string, string) ([]string, error) { return nil, nil }

func TestAnEndpointsBodyCutOffIsRefused(t *testing.T) {
	a, admin := endpointApp(t)
	installSample(t, a, "mcp")
	answers(t, a, admin, 200, `PUT /api/admin/plugins/mcp/endpoints/read {"on":true,"access":"token","write":false}`)
	r := httptest.NewRequest("POST", "/api/plugins/mcp/read", broken{})
	r.Header.Set("Authorization", tokenFor(t, a, adaID))
	w := httptest.NewRecorder()
	a.Handler().ServeHTTP(w, r)
	if w.Code != 400 || !strings.Contains(w.Body.String(), "could not be read") {
		t.Errorf("a cut-off body = %d %s", w.Code, w.Body)
	}
}
