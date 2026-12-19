package app

import (
	"bytes"
	"net/http"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/config"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
)

func TestEntriesPrintAsPDF(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	admin := &auth.Context{UserID: adaID, Name: "Ada", IsAdmin: true}
	var made formSummary
	callAs(t, a, admin, "POST", "/api/admin/forms", signUp, &made)
	callAs(t, a, nil, "POST", "/api/forms/sign-up/submit", `{"values":{"name":"Ann","rich":true,"salary":120000}}`, nil)
	callAs(t, a, nil, "POST", "/api/forms/sign-up/submit", `{"values":{"name":"Bo"}}`, nil)
	base := "/api/entry-forms/" + made.ID + "/entries"
	var page entryPage
	callAs(t, a, admin, "GET", base, "", &page)
	first, second := page.Entries[0].ID, page.Entries[1].ID

	w := callAs(t, a, admin, "GET", base+"/"+first+"/pdf", "", nil)
	if w.Code != 200 || w.Header().Get("Content-Type") != "application/pdf" || !bytes.HasPrefix(w.Body.Bytes(), []byte("%PDF-")) {
		t.Fatalf("one entry: %d %s", w.Code, w.Header())
	}
	if got := w.Header().Get("Content-Disposition"); got != `attachment; filename=sign-up-`+first[:8]+`.pdf` {
		t.Errorf("file name: %s", got)
	}

	w = callAs(t, a, admin, "POST", base+"/pdf", `{"ids":["`+first+`","`+second+`","`+first+`"]}`, nil)
	if w.Code != 200 || !bytes.HasPrefix(w.Body.Bytes(), []byte("%PDF-")) ||
		!strings.Contains(w.Header().Get("Content-Disposition"), "sign-up-2-entries.pdf") {
		t.Fatalf("several entries: %d %s", w.Code, w.Header())
	}
	for body, code := range map[string]int{
		`{"ids":[]}`: http.StatusBadRequest,
		`{"ids":["` + first + `","00000000-0000-4000-8000-000000000000"]}`: http.StatusNotFound,
		`{"ids":["` + strings.Repeat(`x","`, MaxPrintedEntries) + `x"]}`:   http.StatusBadRequest,
	} {
		if w := callAs(t, a, admin, "POST", base+"/pdf", body, nil); w.Code != code {
			t.Errorf("%.40s: %d, want %d", body, w.Code, code)
		}
	}

	user := &auth.Context{UserID: adaID, Name: "Ada"}
	if w := callAs(t, a, user, "GET", base+"/"+first+"/pdf", "", nil); w.Code != http.StatusForbidden {
		t.Errorf("someone the form doesn't name printed an entry: %d", w.Code)
	}
	if w := callAs(t, a, user, "POST", base+"/pdf", `{"ids":["`+first+`"]}`, nil); w.Code != http.StatusForbidden {
		t.Errorf("someone the form doesn't name printed entries: %d", w.Code)
	}
}

func TestAnEntrysPDFCanBeSavedToARecord(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	seedObjects(t, a)
	admin := &auth.Context{UserID: adaID, Name: "Ada", IsAdmin: true}
	var made formSummary
	callAs(t, a, admin, "POST", "/api/admin/forms", signUp, &made)
	callAs(t, a, nil, "POST", "/api/forms/sign-up/submit", `{"values":{"name":"Ann"}}`, nil)
	base := "/api/entry-forms/" + made.ID + "/entries"
	var page entryPage
	callAs(t, a, admin, "GET", base, "", &page)
	save := base + "/" + page.Entries[0].ID + "/pdf/save"
	var person records.Record
	callAs(t, a, admin, "POST", "/api/records/person", `{"data":{"name":"Ann"}}`, &person)

	var saved records.Attachment
	if w := callAs(t, a, admin, "POST", save, `{"object":"person","recordId":"`+person.ID+`"}`, &saved); w.Code != 200 ||
		saved.ContentType != "application/pdf" || !strings.HasPrefix(saved.Filename, "sign-up-") {
		t.Fatalf("save: %d %s", w.Code, w.Body)
	}
	var list []records.Attachment
	if callAs(t, a, admin, "GET", "/api/records/person/"+person.ID+"/attachments", "", &list); len(list) != 1 {
		t.Errorf("the record's files: %+v", list)
	}
	if w := callAs(t, a, admin, "POST", save, `{"object":"person","recordId":"00000000-0000-4000-8000-000000000000"}`, nil); w.Code != http.StatusNotFound {
		t.Errorf("a missing record: %d", w.Code)
	}
	if w := callAs(t, a, admin, "POST", save, `{"object":"nothing","recordId":"`+person.ID+`"}`, nil); w.Code != http.StatusNotFound {
		t.Errorf("a missing object: %d", w.Code)
	}
}
