package app

import (
	"encoding/json"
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

// installSample installs one of the plugins in examples/plugins.
func installSample(t *testing.T, a *App, folder string) {
	t.Helper()
	release, err := plugins.ReadRelease(os.DirFS("../../../examples/plugins/"+folder), "https://example.com/"+folder)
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

func TestThePublicEventsPlugin(t *testing.T) {
	a, admin := endpointApp(t)
	installSample(t, a, "events")
	soon := time.Now().AddDate(0, 0, 7).Format(time.DateOnly)
	for _, body := range []string{
		`{"data":{"name":"Gala","type":"event","status":"active","startDate":"` + soon + `","description":"internal"}}`,
		`{"data":{"name":"Unannounced","type":"event","status":"planned","startDate":"` + soon + `"}}`,
		`{"data":{"name":"Appeal","type":"appeal","status":"active","startDate":"` + soon + `"}}`} {
		if w := callAs(t, a, admin, "POST", "/api/records/initiative", body, nil); w.Code != http.StatusOK {
			t.Fatalf("create = %d %s", w.Code, w.Body)
		}
	}
	const path = "/api/plugins/eventlist/upcoming"
	if w := outside(t, a, "GET", path, ""); w.Code != http.StatusNotFound {
		t.Errorf("before it is turned on = %d", w.Code)
	}
	const admins = "/api/admin/plugins/eventlist/endpoints"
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
	if w.Code != http.StatusOK || w.Body.String() != `{"events":[{"name":"Gala","startDate":"`+soon+`","endDate":null}]}` {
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
	if len(list.Endpoints) != 1 || !list.Endpoints[0].On || !strings.HasSuffix(list.Endpoints[0].URL, path) || len(list.Calls) != 2 {
		t.Errorf("list = %+v", list)
	}
	callAs(t, a, admin, "PUT", "/api/admin/plugins/eventlist/enabled", `{"enabled":false}`, nil)
	if w := outside(t, a, "GET", path, ""); w.Code != http.StatusNotFound {
		t.Errorf("with the plugin off = %d", w.Code)
	}
}

func TestTheMCPPlugin(t *testing.T) {
	a, admin := endpointApp(t)
	installSample(t, a, "mcp")
	const path = "/api/plugins/mcp/"
	for _, body := range []string{"read", "write"} {
		input := `{"on":true,"access":"token","write":` + map[string]string{"read": "false", "write": "true"}[body] + `}`
		if w := callAs(t, a, admin, "PUT", "/api/admin/plugins/mcp/endpoints/"+body, input, nil); w.Code != http.StatusOK {
			t.Fatalf("turn on %s = %d %s", body, w.Code, w.Body)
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
	if w := outside(t, a, "POST", path+"read", `{"jsonrpc":"2.0","method":"notifications/initialized"}`, "Authorization", token); w.Code != http.StatusAccepted || w.Body.Len() != 0 {
		t.Errorf("a notification = %d %s", w.Code, w.Body)
	}

	type answer struct {
		Result struct {
			Tools   []struct{ Name string }
			Content []struct{ Text string }
			IsError bool
		}
		Error *struct{ Message string }
	}
	call := func(endpoint, method, params string) answer {
		t.Helper()
		w := outside(t, a, "POST", path+endpoint, `{"jsonrpc":"2.0","id":1,"method":"`+method+`","params":`+params+`}`, "Authorization", token)
		var out answer
		if err := json.Unmarshal(w.Body.Bytes(), &out); w.Code != http.StatusOK || err != nil {
			t.Fatalf("%s = %d %s", method, w.Code, w.Body)
		}
		return out
	}
	if n := len(call("read", "tools/list", "{}").Result.Tools); n != 3 {
		t.Errorf("read has %d tools", n)
	}
	if n := len(call("write", "tools/list", "{}").Result.Tools); n != 5 {
		t.Errorf("write has %d tools", n)
	}
	// Ada's profile reads people and nothing else.
	found := call("read", "tools/call", `{"name":"find_person","arguments":{"search":"Hopper"}}`)
	if found.Result.IsError || !strings.Contains(found.Result.Content[0].Text, person.ID) {
		t.Errorf("find_person = %+v", found)
	}
	add := `{"name":"add_task","arguments":{"subject":"Call Grace","person":"` + person.ID + `","dueDate":"2027-01-15"}}`
	if out := call("read", "tools/call", add); out.Error == nil {
		t.Errorf("add_task at the read address = %+v", out)
	}
	if out := call("write", "tools/call", add); !out.Result.IsError {
		t.Errorf("add_task without access = %+v", out)
	}
	if _, err := a.DB.Write.Exec(`UPDATE users SET is_admin = $1`, true); err != nil {
		t.Fatal(err)
	}
	if out := call("write", "tools/call", add); out.Result.IsError || out.Error != nil {
		t.Errorf("add_task = %+v", out)
	}
	note := `{"name":"add_note","arguments":{"person":"` + person.ID + `","subject":"Met","note":"Wants to help","date":"2026-12-01"}}`
	if out := call("write", "tools/call", note); out.Result.IsError || out.Error != nil {
		t.Errorf("add_note = %+v", out)
	}
	var via string
	if err := a.DB.Read.QueryRow(`SELECT via_plugin FROM events ORDER BY id DESC LIMIT 1`).Scan(&via); err != nil || via != "mcp" {
		t.Errorf("the change is marked %q, %v", via, err)
	}
}
