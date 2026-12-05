package app

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http/httptest"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server-go/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/config"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/importer"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/store"
)

func postForm(t *testing.T, a *App, caller *auth.Context, path, content string, fields map[string]string, into any) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	part, _ := form.CreateFormFile("file", "people.csv")
	part.Write([]byte(content))
	for name, value := range fields {
		form.WriteField(name, value)
	}
	form.Close()
	r := httptest.NewRequest("POST", path, &body)
	r.Header.Set("Content-Type", form.FormDataContentType())
	w := httptest.NewRecorder()
	a.router().ServeHTTP(w, auth.With(r, caller))
	if into != nil && w.Code < 300 {
		if err := json.Unmarshal(w.Body.Bytes(), into); err != nil {
			t.Fatal(err)
		}
	}
	return w
}

func TestImportPreviewsAndRuns(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	seedObjects(t, a)
	admin := &auth.Context{UserID: adaID, Name: "Ada", IsAdmin: true}
	file := "Name,Salary\nAda,100\nBob,lots\n"

	var preview importer.Preview
	if w := postForm(t, a, admin, "/api/admin/import/person/preview", file, nil, &preview); w.Code != 200 ||
		preview.TotalRows != 2 || preview.Suggested[0] != "name" || preview.Suggested[1] != "salary" {
		t.Fatalf("preview %d %s", w.Code, w.Body)
	}
	mapping := `{"columns":{"0":"name","1":"salary"},"hasHeader":true,"matchField":null}`
	var check importer.Result
	postForm(t, a, admin, "/api/admin/import/person/run", file, map[string]string{"mapping": mapping, "dryRun": "true"}, &check)
	var result importer.Result
	postForm(t, a, admin, "/api/admin/import/person/run", file, map[string]string{"mapping": mapping}, &result)
	if !check.DryRun || check.Created != 1 || result.DryRun || result.Created != 1 || result.Failed != 1 || result.Problems[0].Line != 3 {
		t.Errorf("check %+v, result %+v", check, result)
	}
	audit, err := store.ReadAudit(context.Background(), a.DB, store.AuditQuery{Action: store.AuditDataImported})
	if err != nil || audit.Total != 1 {
		t.Errorf("audit = %+v, %v", audit, err)
	}

	user := &auth.Context{UserID: adaID, Name: "Ada"}
	for name, w := range map[string]*httptest.ResponseRecorder{
		"not admin": postForm(t, a, user, "/api/admin/import/person/preview", file, nil, nil),
		"no object": postForm(t, a, admin, "/api/admin/import/nope/preview", file, nil, nil),
		"bad map":   postForm(t, a, admin, "/api/admin/import/person/run", file, map[string]string{"mapping": "{"}, nil),
		"bad flag":  postForm(t, a, admin, "/api/admin/import/person/run", file, map[string]string{"mapping": mapping, "dryRun": "maybe"}, nil),
		"not text":  postForm(t, a, admin, "/api/admin/import/person/preview", "\x00\x01\x02", nil, nil),
	} {
		if w.Code < 400 {
			t.Errorf("%s: %d", name, w.Code)
		}
	}
}
