package app

import (
	"net/http"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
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
