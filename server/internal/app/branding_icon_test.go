package app

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/config"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

func redPNG(t *testing.T, width, height int) []byte {
	t.Helper()
	picture := image.NewRGBA(image.Rect(0, 0, width, height))
	for i := 0; i < len(picture.Pix); i += 4 {
		picture.Pix[i], picture.Pix[i+3] = 255, 255
	}
	var out bytes.Buffer
	if err := png.Encode(&out, picture); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func TestIconFitsTheLogoInASquare(t *testing.T) {
	for name, c := range map[string]struct{ width, height, filled int }{
		"wide":  {400, 100, iconSize * iconSize / 4},
		"tall":  {50, 100, iconSize * iconSize / 2},
		"small": {8, 8, iconSize * iconSize},
	} {
		icon, kind := squareIcon(redPNG(t, c.width, c.height), "image/png")
		decoded, _, err := image.Decode(bytes.NewReader(icon))
		if err != nil || kind != "image/png" || decoded.Bounds() != image.Rect(0, 0, iconSize, iconSize) {
			t.Fatalf("%s: %s %v", name, kind, err)
		}
		filled := 0
		for y := range iconSize {
			for x := range iconSize {
				if color.RGBAModel.Convert(decoded.At(x, y)) == (color.RGBA{R: 255, A: 255}) {
					filled++
				}
			}
		}
		if filled != c.filled {
			t.Errorf("%s: %d pixels filled, want %d", name, filled, c.filled)
		}
	}
	if icon, kind := squareIcon([]byte("\x89PNG\r\n"), "image/png"); string(icon) != "\x89PNG\r\n" || kind != "image/png" {
		t.Error("an unreadable logo should be sent as it is")
	}
	if icon, kind := squareIcon([]byte("<svg/>"), "image/svg+xml"); kind != "image/svg+xml" ||
		!strings.Contains(string(icon), `viewBox="0 0 64 64"`) || !strings.Contains(string(icon), "xMidYMid meet") {
		t.Errorf("svg: %s %s", kind, icon)
	}
}

func TestIconRoute(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	admin := &auth.Context{UserID: adaID, IsAdmin: true}
	get := func(path, tag string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", path, nil)
		r.Header.Set("If-None-Match", tag)
		w := httptest.NewRecorder()
		a.Handler().ServeHTTP(w, r)
		return w
	}
	if w := get("/api/branding/icon", ""); w.Code != http.StatusFound || w.Header().Get("Location") != "/logo.svg" {
		t.Fatalf("no logo: %d %s", w.Code, w.Header().Get("Location"))
	}
	var b store.PublicBranding
	if w := upload(t, a, admin, "/api/admin/branding/logo", "logo.png", string(redPNG(t, 40, 10)), ""); w.Code != 200 {
		t.Fatalf("upload: %d %s", w.Code, w.Body)
	}
	callAs(t, a, nil, "GET", "/api/branding", "", &b)
	w := get("/api/branding/icon", "")
	if w.Code != 200 || w.Header().Get("Content-Type") != "image/png" || w.Header().Get("Cache-Control") != "no-cache" {
		t.Fatalf("icon: %d %v", w.Code, w.Header())
	}
	if again := get("/api/branding/icon", w.Header().Get("ETag")); again.Code != http.StatusNotModified {
		t.Errorf("unchanged icon: %d", again.Code)
	}
	if w := get("/api/branding/icon?v="+*b.LogoVersion, ""); !strings.Contains(w.Header().Get("Cache-Control"), "immutable") {
		t.Errorf("versioned icon: %v", w.Header())
	}
}

func TestAnSVGLogoKeepsAPNGForOlderBrowsers(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	admin := &auth.Context{UserID: adaID, IsAdmin: true}
	send := func(icon []byte) int {
		var body bytes.Buffer
		form := multipart.NewWriter(&body)
		part, _ := form.CreateFormFile("file", "logo.svg")
		part.Write([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 4 4"/>`))
		if icon != nil {
			part, _ = form.CreateFormFile("icon", "icon.png")
			part.Write(icon)
		}
		form.Close()
		r := httptest.NewRequest("POST", "/api/admin/branding/logo", &body)
		r.Header.Set("Content-Type", form.FormDataContentType())
		w := httptest.NewRecorder()
		a.router().ServeHTTP(w, auth.With(r, admin))
		return w.Code
	}
	get := func(path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		a.Handler().ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		return w
	}
	if w := get("/api/branding/icon.png"); w.Code != http.StatusFound || w.Header().Get("Location") != "/logo.png" {
		t.Errorf("no logo: %d %s", w.Code, w.Header().Get("Location"))
	}
	if code := send([]byte("<svg/>")); code != http.StatusBadRequest {
		t.Errorf("an icon that isn't a picture: %d", code)
	}
	if code := send(redPNG(t, 64, 64)); code != http.StatusOK {
		t.Fatalf("upload: %d", code)
	}
	w := get("/api/branding/icon.png")
	size, kind, err := image.DecodeConfig(w.Body)
	if err != nil || kind != "png" || size.Width != iconSize || w.Header().Get("Content-Type") != "image/png" {
		t.Errorf("png: %d %s %v", w.Code, kind, err)
	}
	if w := get("/api/branding/icon"); w.Header().Get("Content-Type") != "image/svg+xml" {
		t.Errorf("svg: %v", w.Header())
	}
	if code := send(nil); code != http.StatusOK {
		t.Fatalf("upload without an icon: %d", code)
	}
	if w := get("/api/branding/icon.png"); w.Code != http.StatusNotFound {
		t.Errorf("an old logo's icon was kept: %d", w.Code)
	}
}

// The web app carries its own copies of the logos, since the image is built
// from the web folder alone.
func TestTheWebAppsLogosMatchTheRepositorys(t *testing.T) {
	for _, name := range []string{"logo.svg", "logo-dark.svg"} {
		want, err := os.ReadFile("../../../" + name)
		if err != nil {
			t.Fatal(err)
		}
		if got, _ := os.ReadFile("../../../web/public/" + name); !bytes.Equal(got, want) {
			t.Errorf("web/public/%s differs from %s: copy it over", name, name)
		}
	}
}
