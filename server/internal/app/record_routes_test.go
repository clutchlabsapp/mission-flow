package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/config"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
)

// callAs sends a request as the caller, past Authenticate, and decodes a
// successful answer into into.
func callAs(t *testing.T, a *App, caller *auth.Context, method, path, body string, into any) *httptest.ResponseRecorder {
	t.Helper()
	r := auth.With(httptest.NewRequest(method, path, strings.NewReader(body)), caller)
	w := serve(t, a, r)
	if into != nil && w.Code == http.StatusOK {
		if err := json.Unmarshal(w.Body.Bytes(), into); err != nil {
			t.Fatal(err)
		}
	}
	return w
}

// loadedAt is the updatedAt key a save of record sends, saying which save of
// it the caller saw.
func loadedAt(record records.Record) string {
	stamp, err := json.Marshal(record.UpdatedAt)
	if err != nil {
		panic(err)
	}
	return `"updatedAt":` + string(stamp)
}

// A save must say which version of the record it was made from, and one
// made from a copy someone has saved since is refused and changes nothing.
func TestASaveFromAnOutOfDateCopyIsRefused(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	seedObjects(t, a)
	admin := &auth.Context{UserID: adaID, Name: "Ada", IsAdmin: true}
	var opened records.Record
	callAs(t, a, admin, "POST", "/api/records/person", `{"data":{"name":"Ada"}}`, &opened)
	path := "/api/records/person/" + opened.ID

	if w := callAs(t, a, admin, "PATCH", path, `{"data":{"name":"No stamp"}}`, nil); w.Code != http.StatusBadRequest ||
		!strings.Contains(w.Body.String(), "Value required for key 'updatedAt'.") {
		t.Errorf("without updatedAt: %d %s", w.Code, w.Body)
	}

	var first records.Record
	if w := callAs(t, a, admin, "PATCH", path, `{"data":{"name":"First"},`+loadedAt(opened)+`}`, &first); w.Code != http.StatusOK {
		t.Fatalf("up to date: %d %s", w.Code, w.Body)
	}
	if w := callAs(t, a, admin, "PATCH", path, `{"data":{"name":"Stale"},`+loadedAt(opened)+`}`, nil); w.Code != http.StatusConflict ||
		!strings.Contains(w.Body.String(), "Someone else changed this record since you opened it") {
		t.Errorf("out of date: %d %s", w.Code, w.Body)
	}
	var now records.Record
	callAs(t, a, admin, "GET", path, "", &now)
	if now.Data["name"] != "First" {
		t.Errorf("after the refused saves, name = %v", now.Data["name"])
	}

	// The copy a save returns is up to date, so saving it again works.
	if w := callAs(t, a, admin, "PATCH", path, `{"data":{"name":"Second"},`+loadedAt(first)+`}`, nil); w.Code != http.StatusOK {
		t.Errorf("from the saved copy: %d %s", w.Code, w.Body)
	}
}

func TestRecordsCanBeCreatedReadChangedAndDeleted(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	seedObjects(t, a)
	admin := &auth.Context{UserID: adaID, Name: "Ada", IsAdmin: true}

	var ada records.Record
	if w := callAs(t, a, admin, "POST", "/api/records/person", `{"data":{"name":"Ada","salary":"100","greeting":"ignored"}}`, &ada); w.Code != http.StatusOK {
		t.Fatalf("create: %d %s", w.Code, w.Body)
	}
	if ada.Data["greeting"] != "Hi Ada" || ada.Data["salary"] != 100.0 || *ada.OwnerName != "Ada" {
		t.Errorf("created = %+v", ada)
	}
	callAs(t, a, admin, "POST", "/api/records/person", `{"data":{"name":"Grace"}}`, nil)

	var page records.Page
	filters := url.QueryEscape(`[{"field":"name","op":"startsWith","value":"gr"}]`)
	callAs(t, a, admin, "GET", "/api/records/person?pageSize=5&filters="+filters, "", &page)
	if page.Total != 1 || page.Records[0].Data["name"] != "Grace" || page.PageSize != 5 {
		t.Errorf("filtered = %+v", page)
	}
	if w := callAs(t, a, admin, "GET", "/api/records/person?sortDirection=up", "", nil); w.Code != http.StatusBadRequest {
		t.Errorf("bad direction: %d", w.Code)
	}

	var changed records.Record
	callAs(t, a, admin, "PATCH", "/api/records/person/"+ada.ID, `{"data":{"name":"Ada Lovelace"},`+loadedAt(ada)+`}`, &changed)
	if changed.Data["greeting"] != "Hi Ada Lovelace" || changed.Data["salary"] != 100.0 {
		t.Errorf("changed = %+v", changed.Data)
	}
	if w := callAs(t, a, admin, "PATCH", "/api/records/person/"+ada.ID, `{"name":"x"}`, nil); w.Code != http.StatusBadRequest ||
		!strings.Contains(w.Body.String(), "Value required for key 'data'.") {
		t.Errorf("missing data: %d %s", w.Code, w.Body)
	}

	var found []records.Ref
	callAs(t, a, admin, "GET", "/api/lookup/person?q=lov", "", &found)
	if len(found) != 1 || found[0].Label != "Ada Lovelace" {
		t.Errorf("lookup = %+v", found)
	}
	callAs(t, a, admin, "GET", "/api/lookup/person?id="+strings.ToLower(ada.ID), "", &found)
	if len(found) != 1 || found[0].ID != ada.ID {
		t.Errorf("lookup by id = %+v", found)
	}

	var related []relatedResult
	if w := callAs(t, a, admin, "GET", "/api/records/person/"+ada.ID+"/related", "", &related); w.Code != http.StatusOK || len(related) != 0 {
		t.Errorf("related lists through missing fields should be skipped: %d %+v", w.Code, related)
	}

	if w := callAs(t, a, admin, "DELETE", "/api/records/person/"+ada.ID, "", nil); w.Code != http.StatusNoContent {
		t.Errorf("delete: %d %s", w.Code, w.Body)
	}
	if w := callAs(t, a, admin, "GET", "/api/records/person/"+ada.ID, "", nil); w.Code != http.StatusNotFound {
		t.Errorf("deleted record: %d", w.Code)
	}
}

func TestRecordRoutesEnforceAccess(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	seedObjects(t, a)
	for _, c := range []struct {
		method, path, body string
		want               int
	}{
		{"GET", "/api/records/note", "", http.StatusForbidden},
		{"POST", "/api/records/person", `{"data":{"name":"X"}}`, http.StatusForbidden},
		{"GET", "/api/records/nothing", "", http.StatusNotFound},
		{"GET", "/api/records/person/not-an-id", "", http.StatusNotFound},
	} {
		if w := callAs(t, a, standardUser, c.method, c.path, c.body, nil); w.Code != c.want {
			t.Errorf("%s %s = %d %s", c.method, c.path, w.Code, w.Body)
		}
	}
	r := httptest.NewRequest("GET", "/api/records/person", nil)
	w := serve(t, a, r)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("signed out: %d", w.Code)
	}
}
