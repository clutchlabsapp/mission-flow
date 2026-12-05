package app

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/config"
	"github.com/clutchlabsapp/mission-flow/server/internal/forms"
	"github.com/clutchlabsapp/mission-flow/server/internal/ratelimit"
)

const signUp = `{"name":"Sign up","slug":"sign-up","objectApiName":"person","definition":{
	"title":"Join us","sections":[{"fields":[
		{"fieldApiName":"name","label":"Your name","required":true},
		{"fieldApiName":"salary","showWhen":"name = 'Rich'"}]}],
	"successMessage":"Welcome!"}}`

type refuseAll struct{}

func (refuseAll) Allow(*http.Request, forms.Form, string) error {
	return api.Fail(http.StatusForbidden, "Please prove you are a person")
}

func TestFormsAreBuiltByAdminsAndFilledInByAnyone(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	seedObjects(t, a)
	admin := &auth.Context{UserID: adaID, Name: "Ada", IsAdmin: true}

	var made formSummary
	if w := callAs(t, a, admin, "POST", "/api/admin/forms", signUp, &made); w.Code != 200 || made.ObjectLabel != "Person" ||
		made.OwnerID == nil || *made.OwnerID != adaID {
		t.Fatalf("create: %d %s", w.Code, w.Body)
	}
	if w := callAs(t, a, admin, "POST", "/api/admin/forms", signUp, nil); w.Code != http.StatusConflict {
		t.Errorf("a second form at the same link: %d", w.Code)
	}
	if w := callAs(t, a, admin, "POST", "/api/admin/forms", strings.Replace(signUp, `"salary"`, `"greeting"`, 1), nil); w.Code != 400 ||
		!strings.Contains(w.Body.String(), "calculated") {
		t.Errorf("a formula question: %d %s", w.Code, w.Body)
	}
	if w := callAs(t, a, &auth.Context{UserID: adaID}, "GET", "/api/admin/forms", "", nil); w.Code != http.StatusForbidden {
		t.Errorf("a non-admin listed forms: %d", w.Code)
	}

	// The public page shows the questions as worded, and nothing hidden.
	// FieldDef's own decoder would swallow showWhen, so the page is read
	// as the browser reads it.
	var page struct {
		Title    string
		Sections []struct {
			Fields []struct {
				Label    string
				Required bool
				ShowWhen *string
			}
		}
	}
	if w := callAs(t, a, nil, "GET", "/api/forms/sign-up", "", &page); w.Code != 200 || page.Title != "Join us" ||
		page.Sections[0].Fields[0].Label != "Your name" || !page.Sections[0].Fields[0].Required ||
		*page.Sections[0].Fields[1].ShowWhen != "name = 'Rich'" {
		t.Fatalf("page: %d %s", w.Code, w.Body)
	}

	var reply map[string]string
	if w := callAs(t, a, nil, "POST", "/api/forms/sign-up/submit", `{"values":{"name":"Ann","salary":5}}`, &reply); w.Code != 200 ||
		reply["message"] != "Welcome!" {
		t.Fatalf("submit: %d %s", w.Code, w.Body)
	}
	var data, actor string
	if err := a.DB.Read.QueryRow(`SELECT r.data, e.actor_kind FROM records r JOIN events e ON e.record_id = r.id
		WHERE r.object_api_name = 'person'`).Scan(&data, &actor); err != nil {
		t.Fatal(err)
	}
	var values map[string]any
	json.Unmarshal([]byte(data), &values)
	if values["name"] != "Ann" || values["salary"] != nil || actor != "guest" {
		t.Errorf("saved %s by %s", data, actor)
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
	if w := callAs(t, a, admin, "PUT", "/api/admin/forms/"+made.ID, closed, nil); w.Code != 200 {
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
	seedObjects(t, a)
	admin := &auth.Context{UserID: adaID, Name: "Ada", IsAdmin: true}
	callAs(t, a, admin, "POST", "/api/admin/forms", signUp, nil)
	a.FormLimiter = &ratelimit.Limiter{Limit: 1, Window: time.Hour}
	first := callAs(t, a, nil, "POST", "/api/forms/sign-up/submit", `{"values":{"name":"Ann"}}`, nil)
	second := callAs(t, a, nil, "POST", "/api/forms/sign-up/submit", `{"values":{"name":"Ann"}}`, nil)
	if first.Code != 200 || second.Code != http.StatusTooManyRequests {
		t.Errorf("got %d then %d", first.Code, second.Code)
	}
}
