// Package webapp serves the built web app from the API process, so one
// server answers both the browser and integrations, and whatever sits in
// front needs to know nothing but where to forward.
package webapp

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"os"
	"path"
	"strings"
	"sync"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/must"
)

//go:embed all:site
var embedded embed.FS

// Built is the web app embedded in the binary, or nil when the binary was
// built without one.
func Built() fs.FS {
	site := must.Get(fs.Sub(embedded, "site"))
	if !hasIndex(site) {
		return nil
	}
	return site
}

// Folder is a build on disk, for WEB_ROOT. Nothing outside it can be read,
// symbolic links included.
func Folder(dir string) (fs.FS, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	site := root.FS()
	if !hasIndex(site) {
		root.Close()
		return nil, fmt.Errorf("%s has no index.html, or this user cannot read it", dir)
	}
	return site, nil
}

func hasIndex(site fs.FS) bool {
	info, err := fs.Stat(site, "index.html")
	return err == nil && !info.IsDir()
}

// ReservedPrefixes are the paths the server answers itself. Everything
// else is the app's, including paths that match no file: that is what makes
// a deep link work on a refresh.
var ReservedPrefixes = []string{"/api", "/health"}

// AssetPrefix holds Vite's content-hashed files. A miss there is a 404, not
// the app's page: the name means exact bytes, so a miss is usually a browser
// holding an old page open across a deploy, and HTML where a script was
// expected would show up as a baffling syntax error.
const AssetPrefix = "/assets/"

// embedFolder holds what a form on another site needs. The form's script
// fetches its words from there, which a browser only allows across sites
// when told to. The files are the same for everyone, so any site may.
const embedFolder = "embed/"

// Handler serves the app from site, and passes everything else to next.
func Handler(site fs.FS, next http.Handler) http.Handler {
	return &handler{site: site, next: next}
}

type handler struct {
	site  fs.FS
	next  http.Handler
	etags sync.Map
}

func (h *handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if (r.Method != http.MethodGet && r.Method != http.MethodHead) || reserved(r.URL.Path) {
		h.next.ServeHTTP(w, r)
		return
	}
	name, hashed := h.resolve(r.URL.Path)
	if strings.HasPrefix(name, embedFolder) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
	}
	if name == "" {
		http.NotFound(w, r)
		return
	}
	h.serve(w, r, name, hashed)
}

func reserved(urlPath string) bool {
	for _, prefix := range ReservedPrefixes {
		if urlPath == prefix || strings.HasPrefix(urlPath, prefix+"/") {
			return true
		}
	}
	return false
}

// resolve maps a URL path to a file, falling back to index.html, or ""
// for a missing build file.
func (h *handler) resolve(urlPath string) (name string, hashed bool) {
	cleaned := path.Clean("/" + urlPath)
	name = strings.TrimPrefix(cleaned, "/")
	if name != "" && fs.ValidPath(name) {
		if info, err := fs.Stat(h.site, name); err == nil && !info.IsDir() {
			return name, strings.HasPrefix(cleaned, AssetPrefix)
		}
	}
	if strings.HasPrefix(cleaned, AssetPrefix) {
		return "", false
	}
	return "index.html", false
}

// encodings are the pre-compressed variants the build writes, best first.
var encodings = []struct{ token, suffix string }{{"br", ".br"}, {"gzip", ".gz"}}

func (h *handler) serve(w http.ResponseWriter, r *http.Request, name string, hashed bool) {
	accepted := acceptedEncodings(r.Header.Get("Accept-Encoding"))
	sent, encoding := name, ""
	for _, e := range encodings {
		if accepted[e.token] {
			if info, err := fs.Stat(h.site, name+e.suffix); err == nil && !info.IsDir() {
				sent, encoding = name+e.suffix, e.token
				break
			}
		}
	}
	file, err := h.site.Open(sent)
	if err != nil {
		http.Error(w, "Not Found", http.StatusNotFound)
		return
	}
	defer file.Close()
	info, err := file.Stat()
	content, ok := file.(io.ReadSeeker)
	if err != nil || !ok {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	// Before the headers, so a failure is never cached as the file.
	tag, err := h.etag(sent, info, content)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	header := w.Header()
	// The type is the original's: a browser that asked for JavaScript must
	// be told it got JavaScript, however it was encoded.
	header.Set("Content-Type", contentType(name))
	if encoding != "" {
		header.Set("Content-Encoding", encoding)
	}
	// Always, so a shared cache never hands one encoding to a client that
	// asked for another.
	header.Set("Vary", "Accept-Encoding")
	if hashed {
		header.Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		// index.html above all must be rechecked, or a deploy never arrives.
		header.Set("Cache-Control", "no-cache")
	}
	header.Set("ETag", tag)
	http.ServeContent(w, r, "", time.Time{}, content)
}

// webTypes are fixed rather than read from the system: on Windows the
// registry can map .js to text/plain, and browsers refuse such a module.
var webTypes = map[string]string{
	".html": "text/html; charset=utf-8", ".js": "text/javascript; charset=utf-8",
	".mjs": "text/javascript; charset=utf-8", ".css": "text/css; charset=utf-8",
	".json": "application/json", ".map": "application/json", ".svg": "image/svg+xml",
	".png": "image/png", ".jpg": "image/jpeg", ".jpeg": "image/jpeg", ".gif": "image/gif",
	".webp": "image/webp", ".ico": "image/x-icon", ".woff": "font/woff", ".woff2": "font/woff2",
	".txt": "text/plain; charset=utf-8", ".wasm": "application/wasm",
	".webmanifest": "application/manifest+json",
}

func contentType(name string) string {
	ext := strings.ToLower(path.Ext(name))
	if kind, ok := webTypes[ext]; ok {
		return kind
	}
	if kind := mime.TypeByExtension(ext); kind != "" {
		return kind
	}
	return "application/octet-stream"
}

// etag is a hash of the bytes sent, so each encoding gets its own. It is
// worked out once per file version.
func (h *handler) etag(name string, info fs.FileInfo, content io.ReadSeeker) (string, error) {
	key := fmt.Sprintf("%s|%d|%d", name, info.Size(), info.ModTime().UnixNano())
	if tag, ok := h.etags.Load(key); ok {
		return tag.(string), nil
	}
	digest := sha256.New()
	if _, err := io.Copy(digest, content); err != nil {
		return "", err
	}
	if _, err := content.Seek(0, io.SeekStart); err != nil {
		return "", err
	}
	tag := `"` + hex.EncodeToString(digest.Sum(nil))[:32] + `"`
	h.etags.Store(key, tag)
	return tag, nil
}

// acceptedEncodings are the tokens of an Accept-Encoding header, less any
// refused with q=0.
func acceptedEncodings(header string) map[string]bool {
	accepted := map[string]bool{}
	for _, part := range strings.Split(header, ",") {
		pieces := strings.Split(part, ";")
		token := strings.ToLower(strings.TrimSpace(pieces[0]))
		refused := false
		for _, param := range pieces[1:] {
			if q := strings.ReplaceAll(strings.TrimSpace(param), " ", ""); q == "q=0" || q == "q=0.0" || q == "q=0.00" || q == "q=0.000" {
				refused = true
			}
		}
		if token != "" && !refused {
			accepted[token] = true
		}
	}
	return accepted
}
