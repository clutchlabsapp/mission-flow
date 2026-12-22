package webapp

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
)

func site() fstest.MapFS {
	return fstest.MapFS{
		"index.html":           {Data: []byte("<html>app</html>")},
		"favicon.svg":          {Data: []byte("<svg/>")},
		"assets/app-abc.js":    {Data: []byte("console.log(1)")},
		"assets/app-abc.js.br": {Data: []byte("brotli")},
		"assets/app-abc.js.gz": {Data: []byte("gzip")},
		"assets/dir/x.txt":     {Data: []byte("x")},
	}
}

func get(t *testing.T, h http.Handler, method, target string, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(method, target, nil)
	for k, v := range headers {
		r.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestServesFilesDeepLinksAndPassesTheAPIOn(t *testing.T) {
	api := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(299) })
	h := Handler(site(), api)

	for _, tc := range []struct {
		method, path, body, kind, cache string
		code                            int
	}{
		{"GET", "/", "<html>app</html>", "text/html; charset=utf-8", "no-cache", 200},
		{"GET", "/records/person/123", "<html>app</html>", "text/html; charset=utf-8", "no-cache", 200},
		{"GET", "/favicon.svg", "<svg/>", "image/svg+xml", "no-cache", 200},
		{"GET", "/assets/app-abc.js", "console.log(1)", "text/javascript; charset=utf-8", "public, max-age=31536000, immutable", 200},
		{"GET", "/assets/gone-123.js", "", "", "", 404},
		{"GET", "/assets/dir", "", "", "", 404},
		{"GET", "/../../etc/passwd", "<html>app</html>", "text/html; charset=utf-8", "no-cache", 200},
		{"GET", "/api/records", "", "", "", 299},
		{"GET", "/health", "", "", "", 299},
		{"GET", "/healthy", "<html>app</html>", "text/html; charset=utf-8", "no-cache", 200},
		{"POST", "/records", "", "", "", 299},
	} {
		w := get(t, h, tc.method, tc.path, nil)
		if w.Code != tc.code || (tc.code == 200 && (w.Body.String() != tc.body || w.Header().Get("Content-Type") != tc.kind ||
			w.Header().Get("Cache-Control") != tc.cache)) {
			t.Errorf("%s %s: %d %q %v", tc.method, tc.path, w.Code, w.Body, w.Header())
		}
	}
}

func TestPicksPrecompressedVariantsAndRevalidates(t *testing.T) {
	h := Handler(site(), http.NotFoundHandler())
	for accept, want := range map[string]string{
		"gzip, br":         "brotli",
		"br;q=0, gzip":     "gzip",
		"deflate":          "console.log(1)",
		"":                 "console.log(1)",
		"BR ; q=0 , gzip ": "gzip",
	} {
		w := get(t, h, "GET", "/assets/app-abc.js", map[string]string{"Accept-Encoding": accept})
		if w.Body.String() != want || w.Header().Get("Vary") != "Accept-Encoding" ||
			w.Header().Get("Content-Type") != "text/javascript; charset=utf-8" {
			t.Errorf("%q: %q %v", accept, w.Body, w.Header())
		}
	}
	first := get(t, h, "GET", "/assets/app-abc.js", map[string]string{"Accept-Encoding": "br"})
	plain := get(t, h, "GET", "/assets/app-abc.js", nil)
	tag := first.Header().Get("ETag")
	if tag == "" || tag == plain.Header().Get("ETag") || first.Header().Get("Content-Encoding") != "br" {
		t.Errorf("etags %q %q", tag, plain.Header().Get("ETag"))
	}
	if w := get(t, h, "GET", "/assets/app-abc.js", map[string]string{"Accept-Encoding": "br", "If-None-Match": tag}); w.Code != 304 {
		t.Errorf("revalidation: %d", w.Code)
	}
	if w := get(t, h, "HEAD", "/", nil); w.Code != 200 || w.Body.Len() != 0 {
		t.Errorf("HEAD: %d %q", w.Code, w.Body)
	}
}

func TestFolderStaysInsideItsRoot(t *testing.T) {
	outside := t.TempDir()
	os.WriteFile(filepath.Join(outside, "secret.txt"), []byte("secret"), 0o600)
	dir := t.TempDir()
	if _, err := Folder(dir); err == nil {
		t.Error("a folder without index.html was accepted")
	}
	os.WriteFile(filepath.Join(dir, "index.html"), []byte("app"), 0o600)
	if err := os.Symlink(filepath.Join(outside, "secret.txt"), filepath.Join(dir, "leak.txt")); err != nil {
		t.Skip("no symlinks here")
	}
	folder, err := Folder(dir)
	if err != nil {
		t.Fatal(err)
	}
	w := get(t, Handler(folder, http.NotFoundHandler()), "GET", "/leak.txt", nil)
	if w.Body.String() == "secret" {
		t.Error("a link out of the folder was followed")
	}
}

func TestOnlyTheEmbeddedFormsFilesAreOpenToOtherSites(t *testing.T) {
	files := site()
	files["embed/words/es.json"] = &fstest.MapFile{Data: []byte("{}")}
	h := Handler(files, http.NotFoundHandler())
	for path, want := range map[string]string{"/embed/words/es.json": "*", "/": "", "/assets/app-abc.js": "", "/embed/none": ""} {
		if got := get(t, h, "GET", path, nil).Header().Get("Access-Control-Allow-Origin"); got != want {
			t.Errorf("%s: %q, not %q", path, got, want)
		}
	}
}
