package app

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/cipher"
	"github.com/clutchlabsapp/mission-flow/server/internal/config"
	"github.com/clutchlabsapp/mission-flow/server/internal/forms"
	"github.com/clutchlabsapp/mission-flow/server/internal/ratelimit"
)

const signUp = `{"name":"Sign up","slug":"sign-up","definition":{
	"title":"Join us","statuses":["New","Called","Done"],"sections":[{"fields":[
		{"apiName":"name","label":"Your name","type":"text","required":true},
		{"apiName":"rich","label":"Rich?","type":"checkbox"},
		{"apiName":"salary","label":"Salary","type":"currency","hiddenWhen":"NOT(rich)"}]}],
	"successMessage":"Welcome!"}}`

type refuseAll struct{}

func (refuseAll) Allow(*http.Request, forms.Form, string) error {
	return api.Fail(http.StatusForbidden, "Please prove you are a person")
}

func TestFormsAreBuiltByAdminsAndFilledInByAnyone(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	admin := &auth.Context{UserID: adaID, Name: "Ada", IsAdmin: true}

	var made formSummary
	if w := callAs(t, a, admin, "POST", "/api/admin/forms", signUp, &made); w.Code != 200 || made.Definition.Statuses[1] != "Called" {
		t.Fatalf("create: %d %s", w.Code, w.Body)
	}
	if w := callAs(t, a, admin, "POST", "/api/admin/forms", signUp, nil); w.Code != http.StatusConflict {
		t.Errorf("a second form at the same link: %d", w.Code)
	}
	if w := callAs(t, a, admin, "POST", "/api/admin/forms", strings.Replace(signUp, `"type":"currency"`, `"type":"formula"`, 1), nil); w.Code != 400 {
		t.Errorf("a formula question: %d %s", w.Code, w.Body)
	}
	if w := callAs(t, a, &auth.Context{UserID: adaID}, "GET", "/api/admin/forms", "", nil); w.Code != http.StatusForbidden {
		t.Errorf("a non-admin listed forms: %d", w.Code)
	}

	// The public page shows the questions and nothing about statuses. It is
	// read as the browser reads it.
	var page struct {
		Title       string
		SubmitLabel string
		Statuses    []string
		Sections    []struct {
			Fields []struct {
				Label      string
				Required   bool
				HiddenWhen *string
			}
		}
	}
	if w := callAs(t, a, nil, "GET", "/api/forms/sign-up", "", &page); w.Code != 200 || page.Title != "Join us" ||
		page.SubmitLabel != "Submit" || page.Statuses != nil || page.Sections[0].Fields[0].Label != "Your name" ||
		!page.Sections[0].Fields[0].Required || *page.Sections[0].Fields[2].HiddenWhen != "NOT(rich)" {
		t.Fatalf("page: %d %s", w.Code, w.Body)
	}

	var reply map[string]string
	if w := callAs(t, a, nil, "POST", "/api/forms/sign-up/submit", `{"values":{"name":"Ann","salary":5}}`, &reply); w.Code != 200 ||
		reply["message"] != "Welcome!" {
		t.Fatalf("submit: %d %s", w.Code, w.Body)
	}
	entries, total, err := forms.Entries(t.Context(), a.DB, made.ID, forms.EntryQuery{})
	if err != nil || total != 1 || entries[0].Status != "New" || entries[0].Data["name"] != "Ann" || entries[0].Data["salary"] != nil {
		t.Fatalf("saved %+v %v", entries, err)
	}
	if w := callAs(t, a, nil, "POST", "/api/forms/sign-up/submit", `{"values":{}}`, nil); w.Code != 422 ||
		!strings.Contains(w.Body.String(), "Your name is required") {
		t.Errorf("blank: %d %s", w.Code, w.Body)
	}

	a.FormGuard = refuseAll{}
	if w := callAs(t, a, nil, "POST", "/api/forms/sign-up/submit", `{"values":{"name":"Bot"}}`, nil); w.Code != http.StatusForbidden {
		t.Errorf("the guard was skipped: %d", w.Code)
	}
	a.FormGuard = nil

	closed := strings.Replace(signUp, `"slug"`, `"isActive":false,"slug"`, 1)
	var after formSummary
	if w := callAs(t, a, admin, "PUT", "/api/admin/forms/"+made.ID, closed, &after); w.Code != 200 || after.Entries != 1 {
		t.Fatalf("close: %d %s", w.Code, w.Body)
	}
	if w := callAs(t, a, nil, "GET", "/api/forms/sign-up", "", nil); w.Code != http.StatusGone {
		t.Errorf("a closed form: %d", w.Code)
	}
	if w := callAs(t, a, nil, "GET", "/api/forms/nope", "", nil); w.Code != http.StatusNotFound {
		t.Errorf("no form: %d", w.Code)
	}
	if w := callAs(t, a, admin, "DELETE", "/api/admin/forms/"+made.ID, "", nil); w.Code >= 300 {
		t.Errorf("delete: %d", w.Code)
	}
	if got := auditActions(t, a); got != "form.created form.updated form.deleted" {
		t.Errorf("audit: %s", got)
	}
}

func TestFormSubmissionsAreLimitedPerAddress(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	admin := &auth.Context{UserID: adaID, Name: "Ada", IsAdmin: true}
	callAs(t, a, admin, "POST", "/api/admin/forms", signUp, nil)
	a.FormLimiter = &ratelimit.Limiter{Limit: 1, Window: time.Hour}
	first := callAs(t, a, nil, "POST", "/api/forms/sign-up/submit", `{"values":{"name":"Ann"}}`, nil)
	second := callAs(t, a, nil, "POST", "/api/forms/sign-up/submit", `{"values":{"name":"Ann"}}`, nil)
	if first.Code != 200 || second.Code != http.StatusTooManyRequests {
		t.Errorf("got %d then %d", first.Code, second.Code)
	}
}

func TestEncryptedAnswersAreSealedAtRestAndOpenForAdmins(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	admin := &auth.Context{UserID: adaID, Name: "Ada", IsAdmin: true}
	secret := strings.Replace(signUp, `"type":"text","required":true`, `"type":"text","required":true,"encrypted":true`, 1)

	a.Cipher = &cipher.Cipher{}
	if w := callAs(t, a, admin, "POST", "/api/admin/forms", secret, nil); w.Code != 400 || !strings.Contains(w.Body.String(), "ENCRYPTION_KEY") {
		t.Fatalf("without a key: %d %s", w.Code, w.Body)
	}
	a.Cipher = testCipher
	var made formSummary
	if w := callAs(t, a, admin, "POST", "/api/admin/forms", secret, &made); w.Code != 200 {
		t.Fatalf("create: %d %s", w.Code, w.Body)
	}
	if w := callAs(t, a, nil, "POST", "/api/forms/sign-up/submit", `{"values":{"name":"Ann Hidden"}}`, nil); w.Code != 200 {
		t.Fatalf("submit: %d %s", w.Code, w.Body)
	}
	var raw string
	a.DB.Read.QueryRow(`SELECT data FROM form_entries`).Scan(&raw)
	if strings.Contains(raw, "Ann Hidden") {
		t.Errorf("stored in the clear: %s", raw)
	}
	var page entryPage
	if w := callAs(t, a, admin, "GET", "/api/entry-forms/"+made.ID+"/entries", "", &page); w.Code != 200 || page.Entries[0].Data["name"] != "Ann Hidden" {
		t.Fatalf("entries: %d %s", w.Code, w.Body)
	}
	var feed struct {
		Events []struct{ Data map[string]any }
	}
	if w := callAs(t, a, admin, "GET", "/api/events", "", &feed); w.Code != 200 || len(feed.Events) != 1 ||
		feed.Events[0].Data["answers"].(map[string]any)["name"] != "Ann Hidden" {
		t.Fatalf("feed: %d %s", w.Code, w.Body)
	}

	// Switching it off opens what is stored.
	if w := callAs(t, a, admin, "PUT", "/api/admin/forms/"+made.ID, signUp, nil); w.Code != 200 {
		t.Fatalf("update: %d %s", w.Code, w.Body)
	}
	a.DB.Read.QueryRow(`SELECT data FROM form_entries`).Scan(&raw)
	if !strings.Contains(raw, "Ann Hidden") {
		t.Errorf("still sealed: %s", raw)
	}
}

// A form with a confirmation emails the address the person gave, once
// their entry is saved, and the public page does not reveal the setup.
func TestFormConfirmationsAreQueued(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	admin := &auth.Context{UserID: adaID, IsAdmin: true}
	var account emailAccountView
	callAs(t, a, admin, "POST", "/api/admin/email/accounts", `{"name":"Office","fromAddress":"hello@example.org",
		"provider":"sendgrid","secret":"SG.key"}`, &account)
	form := func(accountID string) string {
		return `{"name":"Sign up","slug":"sign-up","definition":{"title":"Join us","sections":[{"fields":[
			{"apiName":"name","label":"Your name","type":"text"},
			{"apiName":"email","label":"Email","type":"email","encrypted":true}]}],
			"confirmationEmail":{"accountId":"` + accountID + `","toQuestion":"email","subject":"Thanks","body":"We got it.","attachPdf":true}}}`
	}
	if w := callAs(t, a, admin, "POST", "/api/admin/forms", form("0F8FAD5B-D9CB-469F-A165-70867728950E"), nil); w.Code != http.StatusBadRequest {
		t.Errorf("an unknown account: %d %s", w.Code, w.Body)
	}
	var made formSummary
	if w := callAs(t, a, admin, "POST", "/api/admin/forms", form(account.ID), &made); w.Code != 200 {
		t.Fatalf("create: %d %s", w.Code, w.Body)
	}
	if w := callAs(t, a, nil, "GET", "/api/forms/sign-up", "", nil); strings.Contains(w.Body.String(), "We got it") {
		t.Errorf("the public page shows the confirmation: %s", w.Body)
	}
	callAs(t, a, nil, "POST", "/api/forms/sign-up/submit", `{"values":{"name":"Ann"}}`, nil)
	if w := callAs(t, a, nil, "POST", "/api/forms/sign-up/submit", `{"values":{"name":"Bo","email":"bo@example.org"}}`, nil); w.Code != 200 {
		t.Fatalf("submit: %d %s", w.Code, w.Body)
	}
	queued, err := a.outbox().Recent(t.Context(), "", 10, 0)
	if err != nil || len(queued) != 1 {
		t.Fatalf("queued %+v %v", queued, err)
	}
	m := queued[0]
	if m.ToAddress != "bo@example.org" || m.Subject != "Thanks" || m.Body != "We got it." || *m.FormID != made.ID || m.EntryID == nil {
		t.Errorf("queued %+v", m)
	}
	files, err := a.outbox().Attachments(t.Context(), m.ID)
	if err != nil || len(files) != 1 || files[0].ContentType != "application/pdf" || !strings.HasPrefix(string(files[0].Data), "%PDF-") {
		t.Errorf("the entry's PDF: %+v %v", files, err)
	}
}
