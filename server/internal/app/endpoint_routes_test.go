package app

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/config"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins"
	"github.com/clutchlabsapp/mission-flow/server/internal/seed"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// installDesk installs the plugin in testdata/desk, whose endpoints are off
// until a test turns them on.
func installDesk(t *testing.T, a *App) {
	t.Helper()
	release, err := plugins.ReadRelease(os.DirFS("testdata/desk"), "https://example.com/desk")
	if err != nil {
		t.Fatal(err)
	}
	plan, err := a.pluginInstaller().Plan(t.Context(), release)
	if err != nil {
		t.Fatal(err)
	}
	plan.Enabled = true
	if _, err := a.pluginInstaller().Install(t.Context(), plan, nil); err != nil {
		t.Fatal(err)
	}
	a.Plugins.Reset()
}

// outside makes a request from outside: only its headers say who it is.
func outside(t *testing.T, a *App, method, path, body string, headers ...string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	for i := 0; i < len(headers); i += 2 {
		r.Header.Set(headers[i], headers[i+1])
	}
	w := httptest.NewRecorder()
	outer(t, a).ServeHTTP(w, r)
	return w
}

func tokenFor(t *testing.T, a *App, userID string) string {
	t.Helper()
	plain, hash, prefix := auth.NewAPIToken()
	if err := store.CreateToken(t.Context(), a.DB, &store.APIToken{Name: "Test", Prefix: prefix, UserID: userID, IsActive: true}, hash); err != nil {
		t.Fatal(err)
	}
	return "Bearer " + plain
}

func endpointApp(t *testing.T) (*App, *auth.Context) {
	t.Helper()
	a := testApp(t, config.Config{})
	for _, schema := range seed.Objects() {
		if err := a.pluginInstaller().Objects.Create(t.Context(), schema); err != nil {
			t.Fatal(err)
		}
	}
	seedAda(t, a, "x")
	return a, &auth.Context{UserID: adaID, Name: "Ada", IsAdmin: true}
}

func TestAPublicEndpoint(t *testing.T) {
	a, admin := endpointApp(t)
	installDesk(t, a)
	soon := time.Now().AddDate(0, 0, 7).Format(time.DateOnly)
	for _, body := range []string{
		`{"data":{"name":"Gala","type":"event","status":"active","startDate":"` + soon + `","description":"internal"}}`,
		`{"data":{"name":"Unannounced","type":"event","status":"planned","startDate":"` + soon + `"}}`,
		`{"data":{"name":"Appeal","type":"appeal","status":"active","startDate":"` + soon + `"}}`} {
		if w := callAs(t, a, admin, "POST", "/api/records/initiative", body, nil); w.Code != http.StatusOK {
			t.Fatalf("create = %d %s", w.Code, w.Body)
		}
	}
	const path = "/api/plugins/desk/upcoming"
	if w := outside(t, a, "GET", path, ""); w.Code != http.StatusNotFound {
		t.Errorf("before it is turned on = %d", w.Code)
	}
	const admins = "/api/admin/plugins/desk/endpoints"
	if w := callAs(t, a, &auth.Context{UserID: adaID}, "PUT", admins+"/upcoming", `{"on":true,"access":"public"}`, nil); w.Code != http.StatusForbidden {
		t.Errorf("turned on by someone else = %d", w.Code)
	}
	if w := callAs(t, a, admin, "PUT", admins+"/upcoming", `{"on":true,"access":"token"}`, nil); w.Code != http.StatusConflict {
		t.Errorf("turned on as something else = %d", w.Code)
	}
	if w := callAs(t, a, admin, "PUT", admins+"/upcoming", `{"on":true,"access":"public"}`, nil); w.Code != http.StatusOK {
		t.Fatalf("turn on = %d %s", w.Code, w.Body)
	}
	w := outside(t, a, "GET", path, "", "Origin", "https://www.example.org")
	if w.Code != http.StatusOK || w.Body.String() != `{"events":[{"name":"Gala","startDate":"`+soon+`"}]}` {
		t.Errorf("events = %d %s", w.Code, w.Body)
	}
	h := w.Header()
	if h.Get("Access-Control-Allow-Origin") != "*" || h.Get("Cache-Control") != "public, max-age=300" ||
		!strings.Contains(h.Get("Content-Security-Policy"), "sandbox") || h.Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("headers = %v", h)
	}
	if w := outside(t, a, "POST", path, "{}"); w.Code != http.StatusMethodNotAllowed || w.Header().Get("Allow") != "GET" {
		t.Errorf("POST = %d %v", w.Code, w.Header())
	}

	// A caller past the limit waits; another address does not.
	a.EndpointLimiter.Limit = 3
	if w := outside(t, a, "GET", path, ""); w.Code != http.StatusOK {
		t.Errorf("within the limit = %d", w.Code)
	}
	if w := outside(t, a, "GET", path, ""); w.Code != http.StatusTooManyRequests || w.Header().Get("Retry-After") == "" {
		t.Errorf("past the limit = %d", w.Code)
	}

	a.Plugins.FlushLogs()
	var list endpointList
	callAs(t, a, admin, "GET", admins, "", &list)
	if len(list.Endpoints) != 3 || !list.Endpoints[0].On || !strings.HasSuffix(list.Endpoints[0].URL, path) || len(list.Calls) != 2 {
		t.Errorf("list = %+v", list)
	}
	callAs(t, a, admin, "PUT", "/api/admin/plugins/desk/enabled", `{"enabled":false}`, nil)
	if w := outside(t, a, "GET", path, ""); w.Code != http.StatusNotFound {
		t.Errorf("with the plugin off = %d", w.Code)
	}
}

func TestEndpointsThatNeedAToken(t *testing.T) {
	a, admin := endpointApp(t)
	installDesk(t, a)
	const path = "/api/plugins/desk/"
	for id, write := range map[string]string{"read": "false", "write": "true"} {
		input := `{"on":true,"access":"token","write":` + write + `}`
		if w := callAs(t, a, admin, "PUT", "/api/admin/plugins/desk/endpoints/"+id, input, nil); w.Code != http.StatusOK {
			t.Fatalf("turn on %s = %d %s", id, w.Code, w.Body)
		}
	}
	var person struct {
		ID string `json:"id"`
	}
	if w := callAs(t, a, admin, "POST", "/api/records/person", `{"data":{"firstName":"Grace","lastName":"Hopper","email":"grace@example.com"}}`, &person); person.ID == "" {
		t.Fatalf("create = %d %s", w.Code, w.Body)
	}
	token := tokenFor(t, a, adaID)

	// No token, a made-up one, or only a browser session: refused.
	session := httptest.NewRequest("POST", path+"read", strings.NewReader("{}"))
	w := serve(t, a, auth.With(session, admin))
	if w.Code != http.StatusUnauthorized {
		t.Errorf("a browser session = %d", w.Code)
	}
	if w := outside(t, a, "POST", path+"read", "{}"); w.Code != http.StatusUnauthorized || w.Header().Get("WWW-Authenticate") != "Bearer" {
		t.Errorf("no token = %d %v", w.Code, w.Header())
	}
	if w := outside(t, a, "POST", path+"read", "{}", "Authorization", "Bearer mf_nope"); w.Code != http.StatusUnauthorized {
		t.Errorf("a made-up token = %d", w.Code)
	}
	if w := outside(t, a, "POST", path+"read", strings.Repeat("a", 300<<10), "Authorization", token); w.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("a large body = %d", w.Code)
	}
	if w := outside(t, a, "POST", path+"read", "{}", "Authorization", token); w.Code != http.StatusAccepted || w.Body.Len() != 0 {
		t.Errorf("an answer with no body = %d %s", w.Code, w.Body)
	}

	call := func(endpoint, body string) string {
		t.Helper()
		w := outside(t, a, "POST", path+endpoint, body, "Authorization", token)
		if w.Code != http.StatusOK {
			t.Fatalf("%s %s = %d %s", endpoint, body, w.Code, w.Body)
		}
		return w.Body.String()
	}
	const refused = `{"isError":true`
	// Ada's profile reads people and nothing else.
	if got := call("read", `{"search":"Hopper"}`); got != `{"ids":["`+person.ID+`"]}` {
		t.Errorf("find a person = %s", got)
	}
	add := `{"task":{"subject":"Call Grace","person":"` + person.ID + `","dueDate":"2027-01-15"}}`
	if got := call("write", add); got != refused+`,"message":"This plugin may not use task"}` {
		t.Errorf("add a task without access = %s", got)
	}
	if _, err := a.DB.Write.Exec(`UPDATE users SET is_admin = $1`, true); err != nil {
		t.Fatal(err)
	}
	// Now Ada may add tasks, but the read address still may not.
	if got := call("read", add); got != refused+`,"message":"This plugin may not use records.create"}` {
		t.Errorf("add a task at the read address = %s", got)
	}
	if got := call("write", add); strings.HasPrefix(got, refused) {
		t.Errorf("add a task = %s", got)
	}
	var via string
	if err := a.DB.Read.QueryRow(`SELECT via_plugin FROM events ORDER BY id DESC LIMIT 1`).Scan(&via); err != nil || via != "desk" {
		t.Errorf("the change is marked %q, %v", via, err)
	}
}
