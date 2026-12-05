package app

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server-go/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/config"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/records"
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
	w := httptest.NewRecorder()
	a.router().ServeHTTP(w, auth.With(r, caller))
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
	w = httptest.NewRecorder()
	a.router().ServeHTTP(w, r)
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
