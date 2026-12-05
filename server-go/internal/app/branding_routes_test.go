package app

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server-go/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/config"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/store"
)

func TestBrandingRoutes(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	admin := &auth.Context{UserID: adaID, Name: "Ada", IsAdmin: true}

	w := httptest.NewRecorder()
	a.Handler().ServeHTTP(w, httptest.NewRequest("GET", "/api/branding", nil))
	if w.Code != http.StatusOK {
		t.Errorf("signed out = %d", w.Code)
	}
	if w := callAs(t, a, standardUser, "PUT", "/api/admin/branding", `{"appName":"X"}`, nil); w.Code != http.StatusForbidden {
		t.Errorf("not an admin = %d", w.Code)
	}
	for _, body := range []string{`{"appName":" "}`, `{"defaultMode":"dim"}`, `{"light":{"accent":"red;}","sidebar":"#000"}}`} {
		if w := callAs(t, a, admin, "PUT", "/api/admin/branding", body, nil); w.Code != http.StatusBadRequest {
			t.Errorf("%s = %d", body, w.Code)
		}
	}
	var b store.PublicBranding
	callAs(t, a, admin, "PUT", "/api/admin/branding", `{"appName":" Acme ","dark":{"accent":"ABC","sidebar":"#001122"}}`, &b)
	if b.AppName != "Acme" || b.Dark.Accent != "#abc" || b.Light.Accent != "#1b7f6b" {
		t.Errorf("updated = %+v", b)
	}

	if w := upload(t, a, admin, "/api/admin/branding/logo", "logo.png", "<html>", ""); w.Code != http.StatusBadRequest {
		t.Errorf("not an image = %d", w.Code)
	}
	if w := upload(t, a, admin, "/api/admin/branding/logo", "logo.txt", "\x89PNG\r\n", ""); w.Code != http.StatusOK {
		t.Fatalf("logo = %d %s", w.Code, w.Body)
	}
	w = httptest.NewRecorder()
	a.Handler().ServeHTTP(w, httptest.NewRequest("GET", "/api/branding/logo", nil))
	if w.Code != http.StatusOK || w.Header().Get("Content-Type") != "image/png" {
		t.Errorf("logo read = %d %v", w.Code, w.Header())
	}
	callAs(t, a, admin, "DELETE", "/api/admin/branding/logo", "", &b)
	if b.HasLogo {
		t.Error("logo kept")
	}
	if w := callAs(t, a, admin, "GET", "/api/branding/logo", "", nil); w.Code != http.StatusNotFound {
		t.Errorf("no logo = %d", w.Code)
	}
}
