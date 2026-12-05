package app

import (
	"net/http"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server-go/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/config"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/records"
)

func TestCommentsCanBePostedListedAndDeleted(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	seedObjects(t, a)
	admin := &auth.Context{UserID: adaID, Name: "Ada", IsAdmin: true}
	var person records.Record
	callAs(t, a, admin, "POST", "/api/records/person", `{"data":{"name":"Ada"}}`, &person)
	base := "/api/records/person/" + person.ID + "/comments"

	var posted records.Comment
	if w := callAs(t, a, admin, "POST", base, `{"body":"Hello"}`, &posted); w.Code != http.StatusOK || posted.Body != "Hello" {
		t.Fatalf("post = %d %s", w.Code, w.Body)
	}
	if w := callAs(t, a, admin, "POST", base, `{}`, nil); w.Code != http.StatusBadRequest {
		t.Errorf("no body = %d", w.Code)
	}
	var feed []records.Comment
	callAs(t, a, admin, "GET", base, "", &feed)
	if len(feed) != 1 || feed[0].ID != posted.ID || *feed[0].AuthorName != "Ada" {
		t.Errorf("feed = %+v", feed)
	}
	if w := callAs(t, a, admin, "DELETE", base+"/"+posted.ID, "", nil); w.Code != http.StatusNoContent {
		t.Errorf("delete = %d %s", w.Code, w.Body)
	}
	if w := callAs(t, a, admin, "DELETE", base+"/"+posted.ID, "", nil); w.Code != http.StatusNotFound {
		t.Errorf("delete again = %d", w.Code)
	}
}
