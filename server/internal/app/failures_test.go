package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/oauth2"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/cipher"
	"github.com/clutchlabsapp/mission-flow/server/internal/config"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/dbtest"
	"github.com/clutchlabsapp/mission-flow/server/internal/email"
	"github.com/clutchlabsapp/mission-flow/server/internal/forms"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins"
	"github.com/clutchlabsapp/mission-flow/server/internal/ratelimit"
	"github.com/clutchlabsapp/mission-flow/server/internal/seed"
)

// answers checks each call, "METHOD path body", gets the status it should.
func answers(t *testing.T, a *App, caller *auth.Context, want int, calls ...string) {
	t.Helper()
	for _, call := range calls {
		parts := append(strings.SplitN(call, " ", 3), "")
		if w := callAs(t, a, caller, parts[0], parts[1], parts[2], nil); w.Code != want {
			t.Errorf("%s = %d, not %d: %s", call, w.Code, want, w.Body)
		}
	}
}

// make posts something and gives its id.
func (c maker) make(path, body string) string {
	c.t.Helper()
	var out struct {
		ID string `json:"id"`
	}
	if w := callAs(c.t, c.a, c.admin, "POST", path, body, &out); w.Code != http.StatusOK || out.ID == "" {
		c.t.Fatalf("POST %s = %d %s", path, w.Code, w.Body)
	}
	return out.ID
}

type maker struct {
	t     *testing.T
	a     *App
	admin *auth.Context
}

func adminApp(t *testing.T) maker {
	t.Helper()
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	seedObjects(t, a)
	return maker{t, a, &auth.Context{UserID: adaID, Name: "Ada", Email: "ada@example.com", IsAdmin: true}}
}

// sweepApp fails each database call of work, which is given the app over a
// copy of the database and says whether it reported a failure.
func sweepApp(t *testing.T, a *App, options dbtest.SweepOptions, work func(a *App) error) {
	t.Helper()
	options.MaySwallow = append(options.MaySwallow, bestEffort...)
	dbtest.Take(t, a.DB).Sweep(t, options, func(d *db.DB) dbtest.Outcome {
		return dbtest.Outcome{Failed: work(a.onDatabase(d, io.Discard)) != nil}
	})
}

// broken is a body whose sender hangs up.
type broken struct{}

func (broken) Read([]byte) (int, error) { return 0, errors.New("the line dropped") }

// Every kind of link in the sidebar, each read from its own table.
func TestTheSidebarReadsEveryKindOfLink(t *testing.T) {
	c := adminApp(t)
	c.a.PluginSource = &screenPlugins{fakePlugins{commit: strings.Repeat("a", 40)}}
	answers(t, c.a, c.admin, 200, `POST /api/admin/plugins/install {"repository":"github.com/acme/grants","tag":"v1.0.0","commit":"`+strings.Repeat("a", 40)+`"}`)
	view := c.make("/api/views", `{"name":"All","visibility":"shared","definition":{"objectApiName":"person","columns":["name"]}}`)
	board := c.make("/api/dashboards", `{"name":"Board","tiles":[]}`)
	form := c.make("/api/admin/forms", signUp)
	page := c.make("/api/admin/help", `{"title":"How we work","slug":"how-we-work","body":"Hello"}`)
	for _, pin := range [][2]string{{"dashboard", board}, {"form", form}, {"help", page}, {"screen", "grants/counter"}, {"view", view}} {
		answers(t, c.a, c.admin, 200, `PUT /api/nav/pins {"pins":[{"type":"`+pin[0]+`","ref":"`+pin[1]+`"}]}`)
		w := callAs(t, c.a, c.admin, "GET", "/api/nav", "", nil)
		if w.Code != 200 || !strings.Contains(w.Body.String(), `"type":"`+pin[0]+`"`) {
			t.Errorf("%s: %d %s", pin[0], w.Code, w.Body)
		}
	}
	answers(t, c.a, c.admin, 200, "GET /api/navigation", "GET /api/admin/sidebar-options")
}

func TestRequestsThatMakeNoSenseAreTurnedDown(t *testing.T) {
	c := adminApp(t)
	person := c.make("/api/records/person", `{"data":{"name":"Ada"}}`)
	token := callAs(t, c.a, c.admin, "POST", "/api/admin/tokens", `{"name":"T","userId":"`+adaID+`"}`, nil).Body.String()
	token = token[strings.Index(token, `"id":"`)+6:][:36]
	account := c.make("/api/admin/email/accounts", `{"name":"Office","fromAddress":"office@example.org","provider":"sendgrid","secret":"SG.key"}`)
	view := `{"name":"V","definition":{"objectApiName":"person","columns":["nope.name"]}}`
	a := c.a
	a.PluginSource = refusingPlugins{}
	answers(t, a, c.admin, 400,
		"GET /api/records/person?page=x",
		"GET /api/records/person?filters=x",
		"GET /api/events?limit=x",
		"GET /api/admin/email/messages?status=lost",
		`PATCH /api/admin/tokens/`+token+` {"expiresAt":"soon"}`,
		`PATCH /api/admin/tokens/`+token+` {"expiresAt":"2001-01-01T00:00:00Z"}`,
		`PATCH /api/admin/email/accounts/`+account+` {"name":"","fromAddress":"office@example.org","provider":"sendgrid"}`,
		`POST /api/admin/email/accounts/`+account+`/test {"to":"nobody"}`,
		`PATCH /api/admin/users/`+adaID+` {"password":"short"}`,
		`POST /api/admin/profiles {"name":" ","permissions":{}}`,
		`PATCH /api/admin/email/accounts/`+account+` {"name":"Office","fromAddress":"office@example.org","provider":"sendgrid","allowedProfiles":["nobody"]}`,
		"POST /api/views "+view,
		`PUT /api/admin/branding {"dark":{"accent":"#000000","sidebar":"red;}"}}`,
		`PUT /api/admin/plugins/x/screens/y [`,
		`POST /api/plugin-screens/x/y [`,
		`POST /api/admin/plugins/releases {"repository":"github.com/acme/grants"}`,
		`POST /api/admin/plugins/preview {"repository":"github.com/acme/grants","tag":"v1.0.0"}`,
		`PUT /api/admin/plugins/x/screens/y {"profiles":["`+adaID+`"]}`)
	answers(t, a, c.admin, 404, "POST /api/admin/objects/nothing/fields/total/recount", "POST /api/admin/objects/person/fields/name/recount",
		"POST /api/admin/email/messages/"+adaID+"/retry")
	answers(t, a, c.admin, 200, "GET /api/records/group/"+c.make("/api/records/group", `{"data":{"name":"G"}}`)+"/related")
	if w := postForm(t, a, c.admin, "/api/admin/import/person/preview", "Name\nAda\n", map[string]string{"hasHeader": "maybe"}, nil); w.Code != 400 {
		t.Errorf("hasHeader = %d %s", w.Code, w.Body)
	}
	// A form with no file in it.
	r := httptest.NewRequest("POST", "/api/records/person/"+person+"/attachments", strings.NewReader("--b\r\nContent-Disposition: form-data; name=\"role\"\r\n\r\ninline\r\n--b--\r\n"))
	r.Header.Set("Content-Type", "multipart/form-data; boundary=b")
	if w := serve(t, a, auth.With(r, c.admin)); w.Code != 400 {
		t.Errorf("no file = %d %s", w.Code, w.Body)
	}
}

// refusingPlugins is a repository that can't be read.
type refusingPlugins struct{}

var errRefused = api.Fail(http.StatusBadRequest, "The repository couldn't be read")

func (refusingPlugins) Releases(context.Context, string, string) ([]string, error) {
	return nil, errRefused
}

func (refusingPlugins) Fetch(context.Context, string, string, string) (plugins.Release, error) {
	return plugins.Release{}, errRefused
}

// A sender that hangs up mid-request changes nothing.
func TestABodyCutOffIsRefused(t *testing.T) {
	c := adminApp(t)
	for _, call := range []string{"POST /api/hooks/shop/pay/token", "POST /api/records/person", "POST /api/admin/objects"} {
		method, path, _ := strings.Cut(call, " ")
		w := httptest.NewRecorder()
		c.a.router().ServeHTTP(w, auth.With(httptest.NewRequest(method, path, broken{}), c.admin))
		if w.Code < 400 {
			t.Errorf("%s = %d %s", call, w.Code, w.Body)
		}
	}
	// An upload set aside on disk, where something else has taken its place.
	for _, path := range []string{"/api/records/person/" + c.make("/api/records/person", `{"data":{"name":"Ada"}}`) + "/attachments", "/api/admin/branding/logo"} {
		folder := t.TempDir()
		t.Setenv("TMPDIR", folder)
		var body bytes.Buffer
		form := multipart.NewWriter(&body)
		part, _ := form.CreateFormFile("file", "a.png")
		part.Write([]byte("\x89PNG\r\n"))
		form.Close()
		r := httptest.NewRequest("POST", path, &body)
		r.Header.Set("Content-Type", form.FormDataContentType())
		if err := r.ParseMultipartForm(-10 << 20); err != nil {
			t.Fatal(err)
		}
		kept, _ := filepath.Glob(folder + "/*")
		if len(kept) != 1 || os.Remove(kept[0]) != nil || os.Mkdir(kept[0], 0o700) != nil {
			t.Fatalf("set aside as %v", kept)
		}
		w := httptest.NewRecorder()
		c.a.router().ServeHTTP(w, auth.With(r, c.admin))
		if w.Code != http.StatusInternalServerError {
			t.Errorf("%s = %d %s", path, w.Code, w.Body)
		}
	}
	if got := (&App{}).ClientIP(&http.Request{RemoteAddr: "pipe"}); got != "pipe" {
		t.Errorf("address = %q", got)
	}
	// Help that can't be read leaves the pages written here.
	c.a.HelpDocs = unreadable{}
	if found := c.a.shippedHelp(); len(found) != 0 {
		t.Errorf("found %v", found)
	}
}

// unreadable is documentation on a disk that fails.
type unreadable struct{}

func (unreadable) Open(string) (fs.File, error) { return nil, fs.ErrPermission }

func TestARollupIsRecountedWhole(t *testing.T) {
	c := adminApp(t)
	answers(t, c.a, c.admin, 200,
		`POST /api/admin/objects {"apiName":"pet","label":"Pet","labelPlural":"Pets","nameField":"name","fields":[{"apiName":"name","label":"Name","type":"text"},{"apiName":"keeper","label":"Keeper","type":"reference","referenceTo":"person"}]}`,
		`POST /api/admin/objects {"apiName":"keeper","label":"Keeper","labelPlural":"Keepers","nameField":"name","fields":[{"apiName":"name","label":"Name","type":"text"}]}`,
		`POST /api/admin/objects {"apiName":"toy","label":"Toy","labelPlural":"Toys","nameField":"name","fields":[{"apiName":"name","label":"Name","type":"text"},{"apiName":"keeper","label":"Keeper","type":"reference","referenceTo":"keeper"}]}`,
		`PUT /api/admin/objects/keeper {"apiName":"keeper","label":"Keeper","labelPlural":"Keepers","nameField":"name","fields":[{"apiName":"name","label":"Name","type":"text"},{"apiName":"toys","label":"Toys","type":"rollup","rollup":{"object":"toy","via":"keeper","function":"count"}}]}`,
		"POST /api/admin/objects/keeper/fields/toys/recount")
	person := c.make("/api/records/person", `{"data":{"name":"Ada"}}`)
	c.make("/api/records/pet", `{"data":{"name":"Rex","keeper":"`+person+`"}}`)
	if w := callAs(t, c.a, c.admin, "GET", "/api/records/person/"+person+"/related", "", nil); w.Code != 200 || !strings.Contains(w.Body.String(), "Rex") {
		t.Errorf("related = %d %s", w.Code, w.Body)
	}
}

func TestAnAdministratorIsAddedTheOldWay(t *testing.T) {
	a := testApp(t, config.Config{})
	if err := (seed.Seeder{DB: a.DB, Cipher: a.Cipher, Log: a.Log}).Unclaimed(t.Context()); err != nil {
		t.Fatal(err)
	}
	c := maker{t, a, &auth.Context{UserID: adaID, Name: "Ada", IsAdmin: true}}
	answers(t, c.a, c.admin, 200, `POST /api/admin/users {"email":"grace@example.com","name":"Grace","password":"a long enough password","isAdmin":true}`)
	answers(t, c.a, c.admin, 400, `POST /api/admin/users {"email":"g2@example.com","name":"Grace","password":"short","isAdmin":true}`)
}

func TestTheFirstAdministratorIsAllOrNothing(t *testing.T) {
	a := testApp(t, config.Config{})
	if err := (seed.Seeder{DB: a.DB, Cipher: a.Cipher, Log: a.Log}).Unclaimed(t.Context()); err != nil {
		t.Fatal(err)
	}
	claim := func(a *App) error {
		_, err := a.ClaimAsAdmin(httptest.NewRecorder(), httptest.NewRequest("POST", "/", nil), "ada@example.com", "Ada", "a long enough password")
		return err
	}
	if _, err := a.ClaimAsAdmin(httptest.NewRecorder(), httptest.NewRequest("POST", "/", nil), "ada@example.com", "Ada", "short"); err == nil {
		t.Error("took a short password")
	}
	sweepApp(t, a, dbtest.SweepOptions{Name: "claiming"}, claim)
	if err := claim(a); err != nil {
		t.Fatal(err)
	}
	if err := claim(a); err == nil {
		t.Error("claimed twice")
	}
}

// A message can go again once it has failed, and not before.
func TestOnlyAFailedEmailIsRetried(t *testing.T) {
	c := adminApp(t)
	c.a.Email = &email.Worker{}
	m := email.Message{FromAddress: "a@example.org", ToAddress: "b@example.org", Subject: "Hi", Body: "Hi"}
	if err := c.a.queueEmail(t.Context(), &m); err != nil {
		t.Fatal(err)
	}
	answers(t, c.a, c.admin, 409, "POST /api/admin/email/messages/"+m.ID+"/retry")
	if _, err := c.a.DB.Write.Exec(`UPDATE email_messages SET status = 'failed'`); err != nil {
		t.Fatal(err)
	}
	answers(t, c.a, c.admin, 200, "POST /api/admin/email/messages/"+m.ID+"/retry", "GET /api/admin/email/messages?status=queued")
}

// A sign-in that can't be kept says so on the email screen.
func TestAnEmailSignInThatFailsSaysWhy(t *testing.T) {
	c := adminApp(t)
	tokens := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.FormValue("code") != "good" {
			w.WriteHeader(400)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"access_token":"a","token_type":"Bearer","expires_in":3600,"refresh_token":"r"}`))
	}))
	defer tokens.Close()
	c.a.SignIns = &email.SignIns{Store: c.a.emailStore(), Endpoint: &oauth2.Endpoint{TokenURL: tokens.URL, AuthStyle: oauth2.AuthStyleInParams}}
	id := c.make("/api/admin/email/accounts", `{"name":"Microsoft","fromAddress":"team@example.org","provider":"office365","settings":{"clientId":"client","tenantId":"contoso"},"secret":"client-secret"}`)
	ask := func(a *App, method, path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		a.router().ServeHTTP(w, auth.With(httptest.NewRequest(method, path, nil), c.admin))
		return w
	}
	begin := func(a *App) string {
		var begun struct{ URL string }
		_ = json.Unmarshal(ask(a, "POST", "/api/admin/email/accounts/"+id+"/sign-in").Body.Bytes(), &begun)
		sent, _ := url.Parse(begun.URL)
		return sent.Query().Get("state")
	}
	finish := func(a *App, state, code string) error {
		to := ask(a, "GET", emailSignInPath+"?state="+state+"&code="+code).Header().Get("Location")
		if at, _ := url.Parse(to); at.Query().Get("connected") == "" {
			return errors.New(at.Query().Get("signInError"))
		}
		return nil
	}
	if err := finish(c.a, begin(c.a), "bad"); err == nil || !strings.Contains(err.Error(), "refused the sign-in") {
		t.Errorf("a refused code: %v", err)
	}
	sweepApp(t, c.a, dbtest.SweepOptions{Name: "finishing an email sign-in"}, func(a *App) error { return finish(a, begin(a), "good") })
	state := begin(c.a)
	answers(t, c.a, c.admin, 204, "DELETE /api/admin/email/accounts/"+id)
	if err := finish(c.a, state, "good"); err == nil || !strings.Contains(err.Error(), "gone") {
		t.Errorf("a deleted account: %v", err)
	}
}

// Logging a sent email on the person never half-happens.
func TestLoggingAnEmailIsAllOrNothing(t *testing.T) {
	a := testApp(t, config.Config{})
	if _, err := (seed.Seeder{DB: a.DB, Cipher: a.Cipher, Log: a.Log}).Run(t.Context(), seed.Admin{Email: "admin@example.org", Password: "a long enough password"}, false); err != nil {
		t.Fatal(err)
	}
	var admin db.NullID
	if err := a.DB.Read.QueryRow(`SELECT id FROM users`).Scan(&admin); err != nil {
		t.Fatal(err)
	}
	service := a.newRecordService(&auth.Context{UserID: admin.ID, IsAdmin: true})
	schemas, err := service.Schemas(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.Create(t.Context(), schemas["person"], map[string]any{"firstName": "Grace", "lastName": "Hopper", "email": "grace@example.org"}, nil); err != nil {
		t.Fatal(err)
	}
	form := "00000000-0000-0000-0000-000000000001"
	m := email.Message{ID: "1", ToAddress: "grace@example.org", Subject: "Hi", Body: "Hi", FormID: &form}
	sweepApp(t, a, dbtest.SweepOptions{Name: "logging an email"}, func(a *App) error { return a.logEmailInteraction(t.Context(), m) })
	// A failure is logged; the email has gone either way.
	if _, err := a.DB.Write.Exec(`DELETE FROM users`); err != nil {
		t.Fatal(err)
	}
	log := &lockedBuffer{}
	a.onDatabase(a.DB, log).LogEmailInteraction(t.Context(), m)
	if !strings.Contains(log.String(), "not logged as an interaction") {
		t.Errorf("log = %s", log)
	}
}

func TestTwoStepSignInTurnsAwayWhatItShould(t *testing.T) {
	a := testApp(t, config.Config{SessionTTLDays: 14})
	ada, secret := adminWithTwoStep(t, a)
	password := `{"password":"` + adaPassword + `"}`
	answers(t, a, ada, 403, `POST /api/auth/mfa/recovery-codes {"password":"wrong"}`)

	// A secret kept under the old key still works, and moves to the new one.
	a.Cipher = &cipher.Cipher{Current: cipher.Derive("another test key that is long enough"), Previous: testCipher.Current}
	handler := outer(t, a)
	_, ticket := signIn(t, handler)
	if w := send(handler, "POST", "/api/auth/mfa/verify", `{"ticket":"`+ticket["ticket"]+`","code":"`+codeAt(t, secret, time.Now())+`"}`); w.Code != 200 {
		t.Fatalf("verify = %d %s", w.Code, w.Body)
	}
	var stored string
	if err := a.DB.Read.QueryRow(`SELECT mfa_secret FROM users`).Scan(&stored); err != nil || !a.Cipher.IsCurrent(stored) {
		t.Errorf("still under the old key: %v", err)
	}

	// Without the browser's cookie there is no other session to tell apart.
	var setup struct{ Secret string }
	if w := callAs(t, a, ada, "POST", "/api/auth/mfa/setup", password, &setup); w.Code != 200 {
		t.Fatalf("setup = %d %s", w.Code, w.Body)
	}
	answers(t, a, ada, 200, `POST /api/auth/mfa/confirm {"code":"`+codeAt(t, setup.Secret, time.Now())+`"}`)

	// An address too long for a QR code is a failure, not a setup without one.
	if _, err := a.DB.Write.Exec(`UPDATE users SET email = $1`, strings.Repeat("a", 4000)); err != nil {
		t.Fatal(err)
	}
	answers(t, a, ada, 500, "POST /api/auth/mfa/setup "+password)

	a.MFALimiter = &ratelimit.Limiter{Limit: 0, Window: time.Minute}
	answers(t, a, ada, 429, "POST /api/auth/mfa/setup "+password, `POST /api/auth/mfa/confirm {"code":"000000"}`)
	a.MFALimiter, a.Cipher = nil, &cipher.Cipher{}
	answers(t, a, ada, 400, `POST /api/admin/profiles {"name":"Strict","permissions":{},"requireMfa":true}`)
	answers(t, a, ada, 409, "POST /api/auth/mfa/setup "+password, `POST /api/auth/mfa/confirm {"code":"000000"}`)
}

func TestConnectionKeysAreCheckedBeforeTheyAreKept(t *testing.T) {
	a := testApp(t, config.Config{})
	installShop(t, a, verifyLogic, accounts)
	sendingAccount(t, a)
	ada, secret := adminWithTwoStep(t, a)
	const path = "PUT /api/admin/plugins/shop/connections/pay "
	keys := func(mode, password string) string {
		return `{"values":{"key":"k-1","mode":"` + mode + `"},"password":"` + password + `","code":"` + codeAt(t, secret, time.Now()) + `"}`
	}
	answers(t, a, ada, 400, path+keys("pretend", adaPassword))
	answers(t, a, ada, 403, path+keys("sandbox", "wrong"))
	if saved, err := a.Plugins.Connections().Find(t.Context(), "shop", "pay"); saved != nil || err != nil {
		t.Errorf("kept %+v, %v", saved, err)
	}
}

// A form that picks a person, and emails its PDF.
const visitForm = `{"name":"Visit","slug":"visit","definition":{"title":"Visit","sections":[{"fields":[
	{"apiName":"email","label":"Email","type":"email","encrypted":true},
	{"apiName":"who","label":"Who","type":"reference","referenceTo":"person","lookup":{"expose":["salary"]}},
	{"apiName":"cost","label":"Cost","type":"formula","formula":"who.salary * 2","formulaReturnType":"currency"}]}],
	"confirmationEmail":{"accountId":"ACCOUNT","toQuestion":"email","subject":"Thanks","body":"We got it.","attachPdf":true}}}`

func TestAFormsAnswersArePrintedAndKeptWhole(t *testing.T) {
	c := adminApp(t)
	a := c.a
	person := c.make("/api/records/person", `{"data":{"name":"Ann","salary":10}}`)
	account := c.make("/api/admin/email/accounts", `{"name":"Office","fromAddress":"office@example.org","provider":"sendgrid","secret":"SG.key"}`)
	form := c.make("/api/admin/forms", strings.Replace(visitForm, "ACCOUNT", account, 1))
	answers(t, a, nil, 200, `POST /api/forms/visit/submit {"values":{"email":"ann@example.org","who":"`+person+`"}}`)
	if w := callAs(t, a, nil, "POST", "/api/forms/visit/submit", `{"values":{"who":"nonsense"}}`, nil); w.Code < 400 || w.Code >= 500 {
		t.Errorf("an id that isn't one = %d %s", w.Code, w.Body)
	}
	answers(t, a, nil, 200, `POST /api/forms/visit/lookup/who {"values":{"who":"nonsense"}}`)
	var none lookupReply
	if w := callAs(t, a, nil, "POST", "/api/forms/visit/lookup/who", `{"id":"nonsense"}`, &none); w.Code != 200 || len(none.Choices) != 0 {
		t.Errorf("choices for an id that isn't one = %d %s", w.Code, w.Body)
	}
	var page entryPage
	callAs(t, a, c.admin, "GET", "/api/entry-forms/"+form+"/entries", "", &page)
	answers(t, a, c.admin, 200, "GET /api/entry-forms/"+form+"/entries/"+page.Entries[0].ID+"/pdf")

	f, err := forms.ByID(t.Context(), a.DB, form)
	if err != nil {
		t.Fatal(err)
	}
	entry := page.Entries[0].Entry
	entry.Data = map[string]any{"who": person}
	sweepApp(t, a, dbtest.SweepOptions{Name: "naming a PDF's answers"}, func(a *App) error { _, err := a.formLabels(t.Context(), *f, entry); return err })
	log := &lockedBuffer{}
	a.onDatabase(a.DB, log).confirmEntry(t.Context(), *f, entry, "not an address")
	if !strings.Contains(log.String(), "form confirmation not sent") {
		t.Errorf("log = %s", log)
	}

	if read, failed := a.formRecords(t.Context(), nil); read("person", "nonsense") != nil || failed() != nil {
		t.Error("read a record by an id that isn't one")
	}
	answers(t, a, c.admin, 400, `POST /api/admin/forms/lookup {"question":"who","definition":{"title":"V","sections":[{"fields":[{"apiName":"who","label":"Who","type":"reference","referenceTo":"spaceship"}]}]}}`)
	entry.Data = map[string]any{"email": strings.Repeat("word ", 2_000_000)}
	if _, err := a.printEntries(t.Context(), *f, []forms.Entry{entry}, nil); err == nil {
		t.Error("printed a PDF past its longest")
	}

	// Without the key, an answer to keep secret is refused, not stored bare.
	a.Cipher = &cipher.Cipher{}
	if w := callAs(t, a, nil, "POST", "/api/forms/visit/submit", `{"values":{"email":"ann@example.org"}}`, nil); w.Code < 400 {
		t.Errorf("without the key = %d %s", w.Code, w.Body)
	}
	if _, total, err := forms.Entries(t.Context(), a.DB, form, forms.EntryQuery{}); err != nil || total != 1 {
		t.Errorf("%d entries, %v", total, err)
	}
}

// A dashboard with a view of a form's entries, some grouped by a person.
func TestADashboardShowsAFormsEntries(t *testing.T) {
	c := adminApp(t)
	person := c.make("/api/records/person", `{"data":{"name":"Ann"}}`)
	form := c.make("/api/admin/forms", `{"name":"V","slug":"visits","definition":{"title":"V","sections":[{"fields":[{"apiName":"site","label":"Site","type":"text"},{"apiName":"who","label":"Who","type":"reference","referenceTo":"person"}]}]}}`)
	answers(t, c.a, nil, 200, `POST /api/forms/visits/submit {"values":{"site":"N","who":"`+person+`"}}`)
	view := c.make("/api/views", `{"name":"By person","definition":{"objectApiName":"","form":{"id":"`+form+`"},"columns":["site"],"summarizeBy":["who"],"aggregates":[{"function":"count"}]}}`)
	// One line to a page, so a group's person can be on another page.
	bo := c.make("/api/records/person", `{"data":{"name":"Bo"}}`)
	answers(t, c.a, nil, 200, `POST /api/forms/visits/submit {"values":{"site":"S","who":"`+bo+`"}}`)
	paged := c.make("/api/views", `{"name":"Paged","visibility":"shared","definition":{"objectApiName":"","form":{"id":"`+form+`"},"columns":["site"],"summarizeBy":["who"],"showRows":true,"rowLimit":1,"aggregates":[{"function":"count"}]}}`)
	answers(t, c.a, c.admin, 200, "GET /api/views/"+paged+"/run", "GET /api/admin/sidebar-options")
	board := c.make("/api/dashboards", `{"name":"Board","visibility":"shared","tiles":[{"viewId":"`+view+`"},{"viewId":"`+paged+`"}]}`)
	answers(t, c.a, standardUser, 200, "GET /api/dashboards/"+board+"/run", "GET /api/navigation", "GET /api/nav")
	answers(t, c.a, c.admin, 200, "GET /api/dashboards/"+board+"/run", "GET /api/views/"+view+"/run")
	// The form drops the question the view is about.
	answers(t, c.a, c.admin, 200, `PUT /api/admin/forms/`+form+` {"name":"V","slug":"visits","definition":{"title":"V","sections":[{"fields":[{"apiName":"site","label":"Site","type":"text"}]}]}}`)
	answers(t, c.a, c.admin, 400, "GET /api/views/"+view+"/run")
	answers(t, c.a, c.admin, 200, "GET /api/dashboards/"+board+"/run")
}
