package app

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/config"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
)

func upload(t *testing.T, a *App, caller *auth.Context, path, filename, content, role string) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	part, _ := form.CreateFormFile("file", filename)
	part.Write([]byte(content))
	if role != "" {
		form.WriteField("role", role)
	}
	form.Close()
	r := httptest.NewRequest("POST", path, &body)
	r.Header.Set("Content-Type", form.FormDataContentType())
	w := serve(t, a, auth.With(r, caller))
	return w
}

func TestFilesCanBeUploadedListedDownloadedAndRemoved(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	seedObjects(t, a)
	admin := &auth.Context{UserID: adaID, Name: "Ada", IsAdmin: true}
	var person records.Record
	callAs(t, a, admin, "POST", "/api/records/person", `{"data":{"name":"Ada"}}`, &person)
	base := "/api/records/person/" + person.ID + "/attachments"

	w := upload(t, a, admin, base, "résumé.svg", `<svg onload="alert(1)">`, "")
	var attached records.Attachment
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &attached) != nil ||
		attached.ContentType != "image/svg+xml" || attached.Filename != "résumé.svg" {
		t.Fatalf("upload = %d %s", w.Code, w.Body)
	}
	if w := upload(t, a, admin, base, "a.txt", "x", "cover"); w.Code != http.StatusBadRequest {
		t.Errorf("bad role = %d", w.Code)
	}
	if w := callAs(t, a, admin, "POST", base, `{"file":"x"}`, nil); w.Code != http.StatusBadRequest {
		t.Errorf("not multipart = %d", w.Code)
	}

	var list []records.Attachment
	callAs(t, a, admin, "GET", base, "", &list)
	if len(list) != 1 || list[0].ID != attached.ID {
		t.Errorf("list = %+v", list)
	}

	w = callAs(t, a, admin, "GET", "/api/files/"+attached.FileID, "", nil)
	h := w.Header()
	if w.Code != http.StatusOK || w.Body.String() != `<svg onload="alert(1)">` ||
		h.Get("Content-Type") != "image/svg+xml" || !strings.Contains(h.Get("Content-Security-Policy"), "sandbox") ||
		h.Get("Content-Disposition") != "attachment; filename*=utf-8''r%C3%A9sum%C3%A9.svg" {
		t.Errorf("download = %d %v %s", w.Code, h, w.Body)
	}
	r := auth.With(httptest.NewRequest("GET", "/api/files/"+attached.FileID, nil), admin)
	r.Header.Set("If-None-Match", h.Get("ETag"))
	w = serve(t, a, r)
	if w.Code != http.StatusNotModified || w.Body.Len() != 0 {
		t.Errorf("cached = %d", w.Code)
	}

	if w := callAs(t, a, admin, "DELETE", base+"/"+attached.ID, "", nil); w.Code != http.StatusNoContent {
		t.Errorf("detach = %d %s", w.Code, w.Body)
	}
	if w := callAs(t, a, admin, "GET", "/api/files/"+attached.FileID, "", nil); w.Code != http.StatusNotFound {
		t.Errorf("after detach = %d", w.Code)
	}
	var actions []string
	rows, _ := a.DB.Read.Query(`SELECT action FROM audit_log WHERE action LIKE 'file.%' ORDER BY at`)
	for rows.Next() {
		var action string
		rows.Scan(&action)
		actions = append(actions, action)
	}
	rows.Close()
	if strings.Join(actions, ",") != "file.attached,file.detached" {
		t.Errorf("audit = %v", actions)
	}
}

// A file's id is not a key: only someone who can read a live record the file
// is on gets its bytes. Everyone else is told it is not found, so the answer
// does not even say the file exists.
func TestFilesDownloadOnlyThroughRecordsTheCallerCanRead(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	seedObjects(t, a)
	private := `{"apiName":"person","label":"Person","labelPlural":"People","nameField":"name","sharingModel":"private","fields":[
		{"apiName":"name","label":"Name","type":"text"}]}`
	if _, err := a.DB.Write.Exec(`UPDATE object_definitions SET schema = $1 WHERE api_name = 'person'`, private); err != nil {
		t.Fatal(err)
	}
	admin := &auth.Context{UserID: adaID, Name: "Ada", IsAdmin: true}
	var secret records.Record
	callAs(t, a, admin, "POST", "/api/records/person", `{"data":{"name":"Bo"}}`, &secret)
	var attached records.Attachment
	if w := upload(t, a, admin, "/api/records/person/"+secret.ID+"/attachments", "notes.txt", "private notes", ""); w.Code != http.StatusOK ||
		json.Unmarshal(w.Body.Bytes(), &attached) != nil {
		t.Fatalf("upload = %d %s", w.Code, w.Body)
	}
	file := "/api/files/" + attached.FileID

	const otherID = "0B1C2D3E-4F50-4617-8293-A4B5C6D7E8F9"
	if _, err := a.DB.Write.Exec(`INSERT INTO users (id, email, password_hash, name, is_admin, is_active, kind)
		VALUES ($1, 'cy@example.com', 'x', 'Cy', $2, $3, 'person')`, otherID, false, true); err != nil {
		t.Fatal(err)
	}
	as := func(perm meta.ObjectPermission) *auth.Context {
		return &auth.Context{UserID: otherID, Permissions: meta.PermissionSet{
			Objects: map[string]meta.ObjectPermission{"person": perm}}}
	}
	for _, c := range []struct {
		name string
		who  *auth.Context
		want int
	}{
		{"a visitor", nil, http.StatusUnauthorized},
		{"someone who cannot read people", as(meta.ObjectPermission{}), http.StatusNotFound},
		{"someone who reads people but not this one", as(meta.ObjectPermission{Read: true}), http.StatusNotFound},
		{"someone who sees every person", as(meta.ObjectPermission{Read: true, ViewAll: true}), http.StatusOK},
	} {
		w := callAs(t, a, c.who, "GET", file, "", nil)
		if w.Code != c.want {
			t.Errorf("%s: download = %d, want %d", c.name, w.Code, c.want)
		}
		if c.want != http.StatusOK && strings.Contains(w.Body.String(), "private notes") {
			t.Errorf("%s: got the bytes", c.name)
		}
	}
	if w := callAs(t, a, as(meta.ObjectPermission{Read: true}), "GET", "/api/files/not-an-id", "", nil); w.Code != http.StatusNotFound {
		t.Errorf("a bad id = %d", w.Code)
	}

	// The same bytes on a record of their own share the id, and that record
	// is enough: they already hold what they would download.
	owner := as(meta.ObjectPermission{Create: true, Read: true, Edit: true, Delete: true})
	var mine records.Record
	if w := callAs(t, a, owner, "POST", "/api/records/person", `{"data":{"name":"Mine"}}`, &mine); w.Code != http.StatusOK {
		t.Fatalf("create = %d %s", w.Code, w.Body)
	}
	var copied records.Attachment
	if w := upload(t, a, owner, "/api/records/person/"+mine.ID+"/attachments", "copy.txt", "private notes", ""); w.Code != http.StatusOK ||
		json.Unmarshal(w.Body.Bytes(), &copied) != nil || copied.FileID != attached.FileID {
		t.Fatalf("copy = %d %s", w.Code, w.Body)
	}
	if w := callAs(t, a, owner, "GET", file, "", nil); w.Code != http.StatusOK {
		t.Errorf("through their own record = %d", w.Code)
	}

	// A record in the recycle bin no longer opens its files.
	viewer := as(meta.ObjectPermission{Read: true, ViewAll: true})
	if w := callAs(t, a, owner, "DELETE", "/api/records/person/"+mine.ID, "", nil); w.Code != http.StatusNoContent {
		t.Fatalf("delete their own = %d %s", w.Code, w.Body)
	}
	if w := callAs(t, a, admin, "DELETE", "/api/records/person/"+secret.ID, "", nil); w.Code != http.StatusNoContent {
		t.Fatalf("delete = %d %s", w.Code, w.Body)
	}
	if w := callAs(t, a, viewer, "GET", file, "", nil); w.Code != http.StatusNotFound {
		t.Errorf("after the records were deleted = %d", w.Code)
	}
}
