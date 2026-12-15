package app

import (
	"net/http"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/config"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/ratelimit"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
)

func TestSearchAllRoute(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	seedObjects(t, a)
	admin := &auth.Context{UserID: adaID, Name: "Ada", IsAdmin: true}
	for _, body := range []string{`{"data":{"name":"Zebra Ada","salary":10}}`, `{"data":{"name":"Bea","salary":20}}`} {
		callAs(t, a, admin, "POST", "/api/records/person", body, nil)
	}
	reader := &auth.Context{UserID: adaID, Permissions: meta.PermissionSet{
		Objects: map[string]meta.ObjectPermission{"person": {Read: true}},
	}}

	var found records.SearchResults
	if w := callAs(t, a, reader, "GET", "/api/search?q=zebra", "", &found); w.Code != http.StatusOK {
		t.Fatalf("search: %d %s", w.Code, w.Body)
	}
	if len(found.Groups) != 1 || found.Groups[0].ObjectAPIName != "person" || found.Groups[0].Matches[0].Label != "Zebra Ada" {
		t.Errorf("found %+v", found)
	}
	if w := callAs(t, a, reader, "GET", "/api/search?q=ze", "", nil); w.Code != http.StatusBadRequest {
		t.Errorf("short term: %d", w.Code)
	}
	if w := send(a.Handler(), "GET", "/api/search?q=zebra", ""); w.Code != http.StatusUnauthorized {
		t.Errorf("signed out: %d", w.Code)
	}

	a.SearchLimiter = &ratelimit.Limiter{Limit: 1, Window: SearchWindow}
	callAs(t, a, reader, "GET", "/api/search?q=zebra", "", nil)
	if w := callAs(t, a, reader, "GET", "/api/search?q=zebra", "", nil); w.Code != http.StatusTooManyRequests {
		t.Errorf("past the limit: %d", w.Code)
	}
}
