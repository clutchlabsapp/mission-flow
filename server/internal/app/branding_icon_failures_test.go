package app

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
)

// iconForm is an upload with the files given, by the part's name.
func iconForm(t *testing.T, path string, files map[string][]byte) *http.Request {
	t.Helper()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	for name, content := range files {
		part, err := form.CreateFormFile(name, name+".svg")
		if err != nil {
			t.Fatal(err)
		}
		part.Write(content)
	}
	form.Close()
	r := httptest.NewRequest("POST", path, &body)
	r.Header.Set("Content-Type", form.FormDataContentType())
	return r
}

func TestTheTabIconReportsWhatFails(t *testing.T) {
	c := adminApp(t)
	const logo = "/api/admin/branding/logo"
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`)
	if w := serve(t, c.a, auth.With(iconForm(t, logo, map[string][]byte{"file": svg, "icon": redPNG(t, 8, 8)}), c.admin)); w.Code != 200 {
		t.Fatalf("upload = %d %s", w.Code, w.Body)
	}
	// Each is replayed with the database failing.
	answers(t, c.a, c.admin, 200, "GET /api/branding/icon", "GET /api/branding/icon.png")
	large := map[string][]byte{"file": svg, "icon": make([]byte, MaxLogoBytes+1)}
	if w := serve(t, c.a, auth.With(iconForm(t, logo, large), c.admin)); w.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("a large icon = %d %s", w.Code, w.Body)
	}

	// An icon set aside on disk that is gone, or that can't be read.
	for name, instead := range map[string]func(string) error{
		"gone":     func(string) error { return nil },
		"a folder": func(at string) error { return os.Mkdir(at, 0o700) },
	} {
		folder := t.TempDir()
		t.Setenv("TMPDIR", folder)
		r := iconForm(t, logo, map[string][]byte{"icon": redPNG(t, 8, 8)})
		if err := r.ParseMultipartForm(-10 << 20); err != nil {
			t.Fatal(err)
		}
		kept, _ := filepath.Glob(folder + "/*")
		if len(kept) != 1 || os.Remove(kept[0]) != nil || instead(kept[0]) != nil {
			t.Fatalf("set aside as %v", kept)
		}
		if icon, err := uploadedIcon(r); err == nil {
			t.Errorf("%s: read %d bytes", name, len(icon))
		}
	}

	// A picture that says its size and then stops is sent as it is.
	cut := redPNG(t, 50, 50)[:40]
	if icon, _ := squareIcon(cut, "image/png"); !bytes.Equal(icon, cut) {
		t.Error("a picture cut short was redrawn")
	}
}
