package app

import (
	"net/http"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/config"
	"github.com/clutchlabsapp/mission-flow/server/internal/events"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
)

func TestTheFeedAndHistoryAreServed(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	seedObjects(t, a)
	admin := &auth.Context{UserID: adaID, Name: "Ada", IsAdmin: true}
	var ada records.Record
	callAs(t, a, admin, "POST", "/api/records/person", `{"data":{"name":"Ada"}}`, &ada)
	callAs(t, a, admin, "POST", "/api/records/group", `{"data":{"name":"Team"}}`, nil)
	callAs(t, a, admin, "PATCH", "/api/records/person/"+ada.ID, `{"data":{"name":"Ada L"},`+loadedAt(ada)+`}`, nil)

	var page events.Page
	callAs(t, a, admin, "GET", "/api/events?object=person,%20group&type=created&limit=1", "", &page)
	if len(page.Events) != 1 || !page.HasMore || page.Cursor != 1 {
		t.Errorf("page = %+v", page)
	}
	var cursor map[string]int64
	callAs(t, a, admin, "GET", "/api/events/cursor", "", &cursor)
	if cursor["cursor"] != 3 {
		t.Errorf("cursor = %v", cursor)
	}
	if w := callAs(t, a, admin, "GET", "/api/events?after=x", "", nil); w.Code != http.StatusBadRequest {
		t.Errorf("bad cursor: %d", w.Code)
	}

	var history records.HistoryPage
	callAs(t, a, admin, "GET", "/api/records/person/"+ada.ID+"/history?pageSize=1", "", &history)
	if history.Total != 2 || len(history.Entries) != 1 || history.Entries[0].ChangeType != "updated" {
		t.Errorf("history = %+v", history)
	}
}
