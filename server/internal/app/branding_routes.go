package app

import (
	"io"
	"net/http"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/files"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// MaxLogoBytes keeps the logo small enough to send with every page.
const MaxLogoBytes = 512 * 1024

// Branding. Reading needs no session, since the sign-in page is branded
// too; changing it is an administrator's job.
func (a *App) brandingRoutes(router *api.Router) {
	router.Handle("GET /api/branding", a.branding)
	router.HandleWriter("GET /api/branding/logo", a.brandingLogo)
	router.HandleWriter("GET /api/branding/icon", a.brandingIcon)
	router.HandleWriter("GET /api/branding/icon.png", a.brandingIconPNG)
	router.Handle("PUT /api/admin/branding", a.together((*App).updateBranding))
	router.Handle("POST /api/admin/branding/logo", a.together((*App).uploadLogo))
	router.Handle("DELETE /api/admin/branding/logo", a.together((*App).deleteLogo))
}

func (a *App) branding(r *http.Request) (any, error) {
	b, err := store.CurrentBranding(r.Context(), a.DB)
	if err != nil {
		return nil, err
	}
	languages, err := a.readableLanguages(r.Context())
	if err != nil {
		return nil, err
	}
	return brandingOut{PublicBranding: b.Public(), Languages: languages, TimeZone: meta.Zone().String()}, nil
}

// brandingOut is what the app reads before it draws anything: the look, the
// languages it may draw it in, and the time zone it shows moments in.
type brandingOut struct {
	store.PublicBranding
	Languages languagesOut `json:"languages"`
	TimeZone  string       `json:"timeZone"`
}

// brandingLogo is cached hard, since its URL carries the logo's version,
// and sandboxed, since an SVG is markup a browser would otherwise run.
func (a *App) brandingLogo(w http.ResponseWriter, r *http.Request) (any, error) {
	b, err := store.CurrentBranding(r.Context(), a.DB)
	if err != nil {
		return nil, err
	}
	if b.Logo == nil || b.LogoType == nil {
		return nil, api.Fail(http.StatusNotFound, "No logo has been uploaded")
	}
	headers := w.Header()
	headers.Set("Content-Type", *b.LogoType)
	headers.Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; sandbox")
	headers.Set("X-Content-Type-Options", "nosniff")
	headers.Set("Cache-Control", "public, max-age=31536000, immutable")
	w.Write(b.Logo)
	return api.Written{}, nil
}

func (a *App) updateBranding(r *http.Request) (any, error) {
	if _, err := auth.RequireType(r, meta.AdminLook); err != nil {
		return nil, err
	}
	var input struct {
		AppName     *string          `json:"appName"`
		DefaultMode *store.ThemeMode `json:"defaultMode"`
		Light       *store.Palette   `json:"light"`
		Dark        *store.Palette   `json:"dark"`
	}
	if err := api.Decode(r, &input); err != nil {
		return nil, err
	}
	b, err := store.CurrentBranding(r.Context(), a.DB)
	if err != nil {
		return nil, err
	}
	if input.AppName != nil {
		name := strings.TrimSpace(*input.AppName)
		if name == "" || len([]rune(name)) > 60 {
			return nil, api.Fail(http.StatusBadRequest, "The app name must be between 1 and 60 characters")
		}
		b.AppName = name
	}
	if input.DefaultMode != nil {
		switch *input.DefaultMode {
		case store.ThemeLight, store.ThemeDark, store.ThemeSystem:
			b.DefaultMode = *input.DefaultMode
		default:
			return nil, api.Fail(http.StatusBadRequest, "The default mode must be light, dark or system")
		}
	}
	for _, theme := range []struct {
		name  string
		input *store.Palette
		into  *store.Palette
	}{{"light", input.Light, &b.Light}, {"dark", input.Dark, &b.Dark}} {
		if theme.input == nil {
			continue
		}
		accent, err := hexColour(theme.input.Accent, theme.name+" accent colour")
		if err != nil {
			return nil, err
		}
		sidebar, err := hexColour(theme.input.Sidebar, theme.name+" navigation colour")
		if err != nil {
			return nil, err
		}
		*theme.into = store.Palette{Accent: accent, Sidebar: sidebar}
	}
	if err := store.SaveBranding(r.Context(), a.DB, &b); err != nil {
		return nil, err
	}
	return b.Public(), nil
}

// hexColour accepts only a plain hex colour: the value lands in a
// stylesheet, so nothing that could carry more CSS with it.
func hexColour(value, label string) (string, error) {
	digits := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(value)), "#")
	valid := len(digits) == 3 || len(digits) == 6
	for _, c := range digits {
		valid = valid && (c >= '0' && c <= '9' || c >= 'a' && c <= 'f')
	}
	if !valid {
		return "", api.BadRequest("The %s must be a hex colour such as #1b7f6b", label)
	}
	return "#" + digits, nil
}

// uploadLogo takes a multipart "file". The bytes decide the type. An SVG can
// come with an "icon", the same logo drawn as a PNG by the browser.
func (a *App) uploadLogo(r *http.Request) (any, error) {
	if _, err := auth.RequireType(r, meta.AdminLook); err != nil {
		return nil, err
	}
	part, header, err := r.FormFile("file")
	if err != nil {
		return nil, api.Fail(http.StatusBadRequest, "Send the logo as multipart form data, under 'file'")
	}
	defer part.Close()
	logo, err := io.ReadAll(io.LimitReader(part, MaxLogoBytes+1))
	if err != nil {
		return nil, err
	}
	if len(logo) == 0 {
		return nil, api.Fail(http.StatusBadRequest, "The file is empty")
	}
	if len(logo) > MaxLogoBytes {
		return nil, api.Fail(http.StatusRequestEntityTooLarge, "The logo must be under 512 KB")
	}
	kind := files.ContentType(logo, header.Filename, "")
	if !strings.HasPrefix(kind, "image/") {
		return nil, api.Fail(http.StatusBadRequest, "The logo must be a PNG, JPEG, GIF, WebP or SVG image")
	}
	var icon []byte
	if strings.HasPrefix(kind, "image/svg") {
		if icon, err = uploadedIcon(r); err != nil {
			return nil, err
		}
	}
	if err := store.SaveLogo(r.Context(), a.DB, logo, kind, icon); err != nil {
		return nil, err
	}
	b, err := store.CurrentBranding(r.Context(), a.DB)
	return b.Public(), err
}

func (a *App) deleteLogo(r *http.Request) (any, error) {
	if _, err := auth.RequireType(r, meta.AdminLook); err != nil {
		return nil, err
	}
	if err := store.SaveLogo(r.Context(), a.DB, nil, "", nil); err != nil {
		return nil, err
	}
	b, err := store.CurrentBranding(r.Context(), a.DB)
	return b.Public(), err
}
