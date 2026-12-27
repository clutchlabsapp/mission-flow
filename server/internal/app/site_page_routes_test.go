package app

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// seedSession signs Ada in, returning her session's cookie.
func seedSession(t *testing.T, a *App) string {
	t.Helper()
	token := "session-" + adaID
	if err := store.CreateSession(t.Context(), a.DB, token, adaID, time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	return token
}

// page opens an address as a visitor: through the pages and on to the app.
func page(t *testing.T, a *App, address string, headers ...string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest("GET", address, nil)
	for i := 0; i < len(headers); i += 2 {
		r.Header.Set(headers[i], headers[i+1])
	}
	w := httptest.NewRecorder()
	app := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("the app")) })
	a.PublicPages(app).ServeHTTP(w, r)
	return w
}

func TestPublicPages(t *testing.T) {
	a, admin := endpointApp(t)
	installDesk(t, a)
	for _, body := range []string{`{"data":{"name":"Gala","type":"event","status":"active"}}`, `{"data":{"name":"Hidden","type":"event","status":"planned"}}`} {
		if w := callAs(t, a, admin, "POST", "/api/records/initiative", body, nil); w.Code != http.StatusOK {
			t.Fatalf("create = %d %s", w.Code, w.Body)
		}
	}
	if w := page(t, a, "/events"); w.Body.String() != "the app" {
		t.Errorf("a page that is off = %d %s", w.Code, w.Body)
	}
	const admins = "/api/admin/plugins/desk/pages"
	if w := callAs(t, a, &auth.Context{UserID: adaID}, "PUT", admins+"/events", `{"on":true,"address":"/events"}`, nil); w.Code != http.StatusForbidden {
		t.Errorf("turned on by someone else = %d", w.Code)
	}
	for address, want := range map[string]int{"/login": http.StatusBadRequest, "/Events": http.StatusBadRequest, "/f/x": http.StatusBadRequest} {
		if w := callAs(t, a, admin, "PUT", admins+"/events", `{"on":true,"address":"`+address+`"}`, nil); w.Code != want {
			t.Errorf("turned on at %s = %d %s", address, w.Code, w.Body)
		}
	}
	if w := callAs(t, a, admin, "PUT", admins+"/events", `{"on":true,"address":"/events/"}`, nil); w.Code != http.StatusOK {
		t.Fatalf("turn on = %d %s", w.Code, w.Body)
	}
	// Two pages can't share an address.
	if w := callAs(t, a, admin, "PUT", admins+"/story", `{"on":true,"address":"/events"}`, nil); w.Code != http.StatusConflict {
		t.Errorf("a second page at the same address = %d %s", w.Code, w.Body)
	}

	w := page(t, a, "/events", "Accept-Language", "fr-CA,en;q=0.5")
	body, policy := w.Body.String(), w.Header().Get("Content-Security-Policy")
	if w.Code != http.StatusOK || !strings.Contains(body, "<td>Gala</td>") || strings.Contains(body, "Hidden") || !strings.Contains(body, "Writing was refused") {
		t.Errorf("the page = %d %s", w.Code, body)
	}
	if !strings.Contains(policy, "sandbox") || strings.Contains(policy, "allow-same-origin") || !strings.Contains(policy, "frame-ancestors 'none'") ||
		w.Header().Get("Set-Cookie") != "" || strings.Contains(body, "Se connecter") {
		t.Errorf("headers = %v", w.Header())
	}
	if w := page(t, a, "/events/"); w.Code != http.StatusOK {
		t.Errorf("with a slash at the end = %d", w.Code)
	}
	if w := page(t, a, "/events?missing=1"); w.Code != http.StatusNotFound || !strings.Contains(w.Header().Get("Content-Security-Policy"), "sandbox") {
		t.Errorf("a page that says not found = %d %v", w.Code, w.Header())
	}

	// The plugin's own HTML keeps nothing that runs.
	callAs(t, a, admin, "PUT", admins+"/story", `{"on":true,"address":"/our-story"}`, nil)
	w = page(t, a, "/our-story")
	if body := w.Body.String(); w.Code != http.StatusOK || !strings.Contains(body, "<h1>&lt;b&gt;Desk&lt;/b&gt;</h1>") ||
		strings.Contains(body, "<script") || strings.Contains(body, "onclick") || !strings.Contains(w.Header().Get("Content-Security-Policy"), "sandbox") {
		t.Errorf("the plugin's html = %d %s", w.Code, body)
	}

	// The front page is for visitors who aren't signed in.
	if w := page(t, a, "/"); w.Body.String() != "the app" {
		t.Errorf("/ with no front page = %s", w.Body)
	}
	if w := callAs(t, a, admin, "PUT", admins+"/events", `{"on":true,"address":"/events","front":true}`, nil); w.Code != http.StatusOK {
		t.Fatalf("make it the front page = %d %s", w.Code, w.Body)
	}
	if w := page(t, a, "/", "Accept-Language", "fr-CA,en;q=0.5"); !strings.Contains(w.Body.String(), `href="/login">Se connecter</a>`) {
		t.Errorf("the front page = %d %s", w.Code, w.Body)
	}
	cookie := seedSession(t, a)
	if w := page(t, a, "/", "Cookie", auth.CookieName+"="+cookie); w.Body.String() != "the app" {
		t.Errorf("/ signed in = %s", w.Body)
	}
	// Only one page is the front page.
	callAs(t, a, admin, "PUT", admins+"/story", `{"on":true,"address":"/our-story","front":true}`, nil)
	var list []sitePageView
	callAs(t, a, admin, "GET", admins, "", &list)
	if len(list) != 2 || list[0].Front || !list[1].Front || !list[0].On || !strings.HasSuffix(list[0].URL, "/events") {
		t.Errorf("list = %+v", list)
	}

	// Turned off, the page and the front page are gone.
	callAs(t, a, admin, "PUT", admins+"/story", `{"on":false}`, nil)
	if w := page(t, a, "/our-story"); w.Body.String() != "the app" {
		t.Errorf("a page turned off = %s", w.Body)
	}
	if w := page(t, a, "/"); w.Body.String() != "the app" {
		t.Errorf("/ after the front page went off = %s", w.Body)
	}
	callAs(t, a, admin, "PUT", "/api/admin/plugins/desk/enabled", `{"enabled":false}`, nil)
	if w := page(t, a, "/events"); w.Body.String() != "the app" {
		t.Errorf("with the plugin off = %s", w.Body)
	}

	audit, err := store.ReadAudit(t.Context(), a.DB, store.AuditQuery{Families: []string{"plugin"}, PageSize: 100})
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]int{}
	for _, e := range audit.Entries {
		seen[e.Action]++
	}
	if seen[store.AuditPluginPageOn] != 2 || seen[store.AuditPluginPageOff] != 1 || seen[store.AuditPluginFrontPage] != 3 {
		t.Errorf("audit = %v", seen)
	}
}

// A page without an origin of its own, such as a sandboxed public page,
// can't use anyone's cookie: not to change anything, nor to read.
func TestNullOriginsAreRefused(t *testing.T) {
	a, _ := endpointApp(t)
	cookie := seedSession(t, a)
	for _, method := range []string{"GET", "POST"} {
		w := outside(t, a, method, "/api/records/person", "{}", "Cookie", auth.CookieName+"="+cookie, "Origin", "null")
		if w.Code != http.StatusForbidden {
			t.Errorf("%s with Origin null = %d %s", method, w.Code, w.Body)
		}
	}
	if w := outside(t, a, "GET", "/api/records/person", "", "Cookie", auth.CookieName+"="+cookie); w.Code != http.StatusOK {
		t.Errorf("an ordinary read = %d %s", w.Code, w.Body)
	}
}
