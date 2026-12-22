package store

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/db"
)

// Palette is the colours an administrator may change, per theme. Greys,
// borders and shadows belong to the built-in bases, so no choice here can
// make a screen unreadable.
type Palette struct {
	Accent  string `json:"accent"`
	Sidebar string `json:"sidebar"`
}

// ThemeMode is which theme a browser starts in, until its person chooses.
type ThemeMode string

const (
	ThemeLight  ThemeMode = "light"
	ThemeDark   ThemeMode = "dark"
	ThemeSystem ThemeMode = "system"
)

// Branding is the look of the app: a name, a logo and two small palettes.
type Branding struct {
	AppName     string
	DefaultMode ThemeMode
	Light, Dark Palette
	Logo        []byte
	LogoType    *string
	UpdatedAt   time.Time
}

// PublicBranding is what any page, the sign-in screen included, reads.
type PublicBranding struct {
	AppName     string    `json:"appName"`
	DefaultMode ThemeMode `json:"defaultMode"`
	Light       Palette   `json:"light"`
	Dark        Palette   `json:"dark"`
	HasLogo     bool      `json:"hasLogo"`
	LogoIsSVG   bool      `json:"logoIsSvg"`
	// LogoVersion changes with the logo, so the image can be cached hard.
	LogoVersion *string `json:"logoVersion,omitempty"`
}

func (b *Branding) Public() PublicBranding {
	p := PublicBranding{AppName: b.AppName, DefaultMode: b.DefaultMode, Light: b.Light, Dark: b.Dark, HasLogo: b.Logo != nil}
	if p.HasLogo {
		version := strconv.FormatInt(b.UpdatedAt.Unix(), 10)
		p.LogoVersion = &version
		p.LogoIsSVG = b.LogoType != nil && strings.HasPrefix(*b.LogoType, "image/svg")
	}
	return p
}

// DefaultBranding is a fresh install's look.
func DefaultBranding() Branding {
	return Branding{AppName: "MissionFlow", DefaultMode: ThemeSystem,
		Light: Palette{Accent: "#1b7f6b", Sidebar: "#08312a"}, Dark: Palette{Accent: "#3dbb9e", Sidebar: "#101c1a"}}
}

// brandingSetting is the look as its setting keeps it. The logo is a
// setting of its own, so saving one never undoes the other.
type brandingSetting struct {
	AppName     string    `json:"appName"`
	DefaultMode ThemeMode `json:"defaultMode"`
	Light       Palette   `json:"light"`
	Dark        Palette   `json:"dark"`
}

// logoSetting is the logo's type; its bytes are the setting's file.
type logoSetting struct {
	Type string `json:"type"`
}

// CurrentBranding reads the branding, or the defaults before any is saved.
// UpdatedAt is when the logo last changed.
func CurrentBranding(ctx context.Context, d *db.DB) (Branding, error) {
	b := DefaultBranding()
	saved := brandingSetting{AppName: b.AppName, DefaultMode: b.DefaultMode, Light: b.Light, Dark: b.Dark}
	if _, _, _, err := Setting(ctx, d, "branding", &saved); err != nil {
		return b, err
	}
	b.AppName, b.DefaultMode, b.Light, b.Dark = saved.AppName, saved.DefaultMode, saved.Light, saved.Dark
	var logo logoSetting
	data, updated, found, err := Setting(ctx, d, "logo", &logo)
	if err != nil || !found || data == nil || logo.Type == "" {
		return b, err
	}
	b.Logo, b.LogoType, b.UpdatedAt = data, &logo.Type, updated
	return b, nil
}

// SaveBranding writes the name, mode and colours. It leaves the logo alone.
func SaveBranding(ctx context.Context, d *db.DB, b *Branding) error {
	return SaveSetting(ctx, d.Write, d, "branding",
		brandingSetting{AppName: b.AppName, DefaultMode: b.DefaultMode, Light: b.Light, Dark: b.Dark}, nil, time.Now())
}

// SaveLogo writes the logo, or removes it when logo is nil. The icon is an
// SVG logo drawn as a PNG, for browsers that can't show an SVG in a tab; it
// is nil for other logos. The two change together, so neither outlives the
// logo it belongs to.
func SaveLogo(ctx context.Context, d *db.DB, logo []byte, contentType string, icon []byte) error {
	tx, err := d.Write.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `DELETE FROM settings WHERE name IN ($1, $2)`, "logo", "logo_icon"); err != nil {
		return err
	}
	now := time.Now()
	if logo != nil {
		if err := SaveSetting(ctx, tx, d, "logo", logoSetting{Type: contentType}, logo, now); err != nil {
			return err
		}
	}
	if logo != nil && icon != nil {
		if err := SaveSetting(ctx, tx, d, "logo_icon", logoSetting{Type: "image/png"}, icon, now); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// LogoIcon is the PNG saved with an SVG logo, or nil.
func LogoIcon(ctx context.Context, d *db.DB) ([]byte, error) {
	var kind logoSetting
	data, _, _, err := Setting(ctx, d, "logo_icon", &kind)
	return data, err
}
