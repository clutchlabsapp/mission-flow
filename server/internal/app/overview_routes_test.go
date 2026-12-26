package app

import (
	"net/http"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/autohttps"
	"github.com/clutchlabsapp/mission-flow/server/internal/config"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
	"github.com/clutchlabsapp/mission-flow/server/internal/version"
)

func TestOverviewCountsAndSizes(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	seedObjects(t, a)
	admin := &auth.Context{UserID: adaID, Name: "Ada", IsAdmin: true}
	var person, group records.Record
	callAs(t, a, admin, "POST", "/api/records/person", `{"data":{"name":"Ada"}}`, &person)
	callAs(t, a, admin, "POST", "/api/records/group", `{"data":{"name":"Club"}}`, &group)
	// The same file on two records is stored once, and counts against the
	// record it was put on first.
	upload(t, a, admin, "/api/records/person/"+person.ID+"/attachments", "a.txt", "hello", "")
	upload(t, a, admin, "/api/records/group/"+group.ID+"/attachments", "a.txt", "hello", "")
	for _, action := range []string{store.AuditUserCreated, store.AuditSignIn} {
		if err := store.WriteAudit(t.Context(), a.DB, store.AuditEntry{Action: action}); err != nil {
			t.Fatal(err)
		}
	}

	var out overviewOut
	if w := callAs(t, a, admin, "GET", "/api/admin/overview", "", &out); w.Code != http.StatusOK {
		t.Fatalf("overview = %d %s", w.Code, w.Body)
	}
	if out.Version != version.Number || out.Engine == "" || out.Types != 3 {
		t.Errorf("about = %q %q %d", out.Version, out.Engine, out.Types)
	}
	if c := out.Counts; c.Records != 2 || c.Files != 1 || c.FileBytes != 5 || c.Users < 1 {
		t.Errorf("counts = %+v", c)
	}
	sizes := map[string]int64{}
	for _, table := range out.Storage.Tables {
		sizes[table.Name] = table.Bytes
	}
	if sizes["records"] == 0 || sizes["file_links"] == 0 || out.Storage.Bytes < sizes["records"] {
		t.Errorf("storage = %+v", out.Storage)
	}
	byType := map[string]typeSizeOut{}
	for _, s := range out.ByType {
		byType[s.Object] = s
	}
	if p := byType["person"]; p.Label != "People" || p.Records != 1 || p.DataBytes == 0 || p.FileBytes != 5 {
		t.Errorf("people = %+v", p)
	}
	if g := byType["group"]; g.Records != 1 || g.FileBytes != 0 {
		t.Errorf("groups = %+v", g)
	}
	if n, ok := byType["note"]; !ok || n.Records != 0 || out.ByType[len(out.ByType)-1].Object != "note" {
		t.Errorf("an empty type is listed last: %+v", out.ByType)
	}
	if len(out.Changes) != 1 || out.Changes[0].Action != store.AuditUserCreated {
		t.Errorf("setup changes = %+v", out.Changes)
	}

	if w := callAs(t, a, standardUser, "GET", "/api/admin/overview", "", nil); w.Code != http.StatusForbidden {
		t.Errorf("as staff = %d", w.Code)
	}
}

func TestTheLargestFileIsAnAdministratorsChoice(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	seedObjects(t, a)
	admin := &auth.Context{UserID: adaID, Name: "Ada", IsAdmin: true}
	for _, mb := range []string{"0", "26", "1.5"} {
		if w := callAs(t, a, admin, "PUT", "/api/admin/file-limit", `{"maximumMB":`+mb+`}`, nil); w.Code != http.StatusBadRequest {
			t.Errorf("%s MB = %d", mb, w.Code)
		}
	}
	var person records.Record
	callAs(t, a, admin, "POST", "/api/records/person", `{"data":{"name":"Ada"}}`, &person)
	path := "/api/records/person/" + person.ID + "/attachments"
	put := func(size int) int { return upload(t, a, admin, path, "a.bin", strings.Repeat("x", size), "").Code }
	if w := callAs(t, a, admin, "PUT", "/api/admin/file-limit", `{"maximumMB":1}`, nil); w.Code != http.StatusOK {
		t.Fatalf("1 MB = %d %s", w.Code, w.Body)
	}
	if small, big := put(1<<20), put(1<<20+1); small != http.StatusOK || big != http.StatusRequestEntityTooLarge {
		t.Errorf("with 1 MB allowed: %d, %d", small, big)
	}
	var me meResponse
	callAs(t, a, admin, "GET", "/api/auth/me", "", &me)
	var out overviewOut
	callAs(t, a, admin, "GET", "/api/admin/overview", "", &out)
	if me.FileLimitMB != 1 || out.FileLimitMB != 1 || !strings.Contains(auditActions(t, a), "fileLimit.changed") {
		t.Errorf("me %d, overview %d, audit %s", me.FileLimitMB, out.FileLimitMB, auditActions(t, a))
	}
}

func TestTurningHTTPSOnAndOff(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	admin := &auth.Context{UserID: adaID, Name: "Ada", IsAdmin: true}
	put := func(caller *auth.Context, domain string) (autohttps.Status, int) {
		var status autohttps.Status
		w := callAs(t, a, caller, "PUT", "/api/admin/https", `{"domain":"`+domain+`"}`, &status)
		return status, w.Code
	}
	shown := func(caller *auth.Context) *autohttps.Status {
		var out overviewOut
		callAs(t, a, caller, "GET", "/api/admin/overview", "", &out)
		return out.HTTPS
	}
	if _, code := put(admin, "crm.example.org"); code != http.StatusNotFound || shown(admin) != nil {
		t.Errorf("with no HTTPS to turn on = %d", code)
	}

	a.HTTPS = autohttps.New(http.NotFoundHandler(), "127.0.0.1", t.TempDir(), a.Log)
	a.HTTPS.SecurePort, a.HTTPS.RedirectPort, a.HTTPS.Directory = 0, 0, "http://127.0.0.1:1/"
	t.Cleanup(func() { a.HTTPS.Use("") })
	token := "T"
	for name, caller := range map[string]*auth.Context{"operations": holding(op), "a token": {UserID: adaID, IsAdmin: true, TokenID: &token}} {
		if _, code := put(caller, "crm.example.org"); code != http.StatusForbidden || shown(caller) != nil {
			t.Errorf("as %s = %d", name, code)
		}
	}
	if _, code := put(admin, "localhost"); code != http.StatusBadRequest {
		t.Errorf("localhost = %d", code)
	}
	if status, code := put(admin, "https://CRM.example.org/"); code != http.StatusOK || status.Domain != "crm.example.org" || status.State == autohttps.Off {
		t.Errorf("on = %d %+v", code, status)
	}
	var status autohttps.Status
	callAs(t, a, admin, "GET", "/api/admin/https", "", &status)
	saved, err := store.HTTPSDomain(t.Context(), a.DB)
	if err != nil || saved != "crm.example.org" || status.Domain != saved || shown(admin).Domain != saved {
		t.Errorf("saved %q, status %+v, %v", saved, status, err)
	}
	if status, code := put(admin, ""); code != http.StatusOK || status.State != autohttps.Off {
		t.Errorf("off = %d %+v", code, status)
	}
	if saved, _ := store.HTTPSDomain(t.Context(), a.DB); saved != "" || strings.Count(auditActions(t, a), "https.changed") != 2 {
		t.Errorf("after off: %q, audit %s", saved, auditActions(t, a))
	}
}
