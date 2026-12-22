package app

import (
	"bytes"
	"encoding/base64"
	"errors"
	"image"
	"image/png"
	"io"
	"net/http"
	"strings"

	"golang.org/x/image/draw"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/must"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"

	_ "image/gif"
	_ "image/jpeg"

	_ "golang.org/x/image/webp"
)

const (
	// iconSize is the browser tab icon's width and height: enough for a
	// sharp tab, bookmark or shortcut on any screen.
	iconSize = 192
	// maxIconPixels is the largest logo decoded to make the icon. A small
	// file can unpack into a huge image.
	maxIconPixels = 40_000_000
	// defaultIcon and defaultIconPNG are the MissionFlow logo, part of the
	// web app.
	defaultIcon    = "/logo.svg"
	defaultIconPNG = "/logo.png"
)

// brandingIcon is the browser tab's icon: the logo fitted into a square, or
// the MissionFlow logo when none has been uploaded. The address with a
// version is cached hard, as the logo's is; the plain one, which the page
// asks for before it knows the branding, is rechecked.
func (a *App) brandingIcon(w http.ResponseWriter, r *http.Request) (any, error) {
	return a.sendIcon(w, r, false)
}

// brandingIconPNG is the same icon, always as a PNG, for browsers that can't
// show an SVG in a tab.
func (a *App) brandingIconPNG(w http.ResponseWriter, r *http.Request) (any, error) {
	return a.sendIcon(w, r, true)
}

func (a *App) sendIcon(w http.ResponseWriter, r *http.Request, asPNG bool) (any, error) {
	b, err := store.CurrentBranding(r.Context(), a.DB)
	if err != nil {
		return nil, err
	}
	headers := w.Header()
	headers.Set("Cache-Control", "no-cache")
	if b.Logo == nil || b.LogoType == nil {
		target := defaultIcon
		if asPNG {
			target = defaultIconPNG
		}
		http.Redirect(w, r, target, http.StatusFound)
		return api.Written{}, nil
	}
	var saved []byte
	if asPNG && b.Public().LogoIsSVG {
		if saved, err = store.LogoIcon(r.Context(), a.DB); err != nil {
			return nil, err
		}
		if saved == nil {
			return nil, api.Fail(http.StatusNotFound, "This SVG logo was uploaded without a PNG. Upload it again in Setup › Branding to make one")
		}
	}
	version := *b.Public().LogoVersion
	tag := `"icon-` + version + `"`
	headers.Set("ETag", tag)
	if r.URL.Query().Get("v") == version {
		headers.Set("Cache-Control", "public, max-age=31536000, immutable")
	}
	if r.Header.Get("If-None-Match") == tag {
		w.WriteHeader(http.StatusNotModified)
		return api.Written{}, nil
	}
	icon, kind := saved, "image/png"
	if saved == nil {
		icon, kind = squareIcon(b.Logo, *b.LogoType)
	}
	headers.Set("Content-Type", kind)
	headers.Set("Content-Security-Policy", "default-src 'none'; img-src data:; style-src 'unsafe-inline'; sandbox")
	headers.Set("X-Content-Type-Options", "nosniff")
	w.Write(icon)
	return api.Written{}, nil
}

// uploadedIcon reads the PNG sent with an SVG logo, or nil when there is none.
// It is redrawn, so only a real picture of the right size is ever stored.
func uploadedIcon(r *http.Request) ([]byte, error) {
	part, _, err := r.FormFile("icon")
	if errors.Is(err, http.ErrMissingFile) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer part.Close()
	sent, err := io.ReadAll(io.LimitReader(part, MaxLogoBytes+1))
	if err != nil {
		return nil, err
	}
	if len(sent) > MaxLogoBytes {
		return nil, api.Fail(http.StatusRequestEntityTooLarge, "The icon must be under 512 KB")
	}
	icon, kind := squareIcon(sent, "")
	if kind != "image/png" {
		return nil, api.Fail(http.StatusBadRequest, "The icon must be a PNG image")
	}
	return icon, nil
}

// squareIcon fits a logo into a square without stretching or cropping it,
// centered on a transparent background. An SVG stays an SVG, so it is sharp
// at any size; other images become a PNG. One that can't be read is
// returned as it is, for the browser to try.
func squareIcon(logo []byte, kind string) ([]byte, string) {
	if strings.HasPrefix(kind, "image/svg") {
		return []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64">` +
			`<image width="64" height="64" preserveAspectRatio="xMidYMid meet" href="data:image/svg+xml;base64,` +
			base64.StdEncoding.EncodeToString(logo) + `"/></svg>`), "image/svg+xml"
	}
	config, _, err := image.DecodeConfig(bytes.NewReader(logo))
	if err != nil || config.Width < 1 || config.Height < 1 || config.Width > maxIconPixels/config.Height {
		return logo, kind
	}
	source, _, err := image.Decode(bytes.NewReader(logo))
	if err != nil {
		return logo, kind
	}
	longest := max(config.Width, config.Height)
	width := max(config.Width*iconSize/longest, 1)
	height := max(config.Height*iconSize/longest, 1)
	left, top := (iconSize-width)/2, (iconSize-height)/2
	square := image.NewRGBA(image.Rect(0, 0, iconSize, iconSize))
	draw.CatmullRom.Scale(square, image.Rect(left, top, left+width, top+height), source, source.Bounds(), draw.Src, nil)
	var out bytes.Buffer
	must.Do(png.Encode(&out, square)) // a small square, into memory
	return out.Bytes(), "image/png"
}
