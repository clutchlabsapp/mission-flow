package store

import (
	"context"
	"strconv"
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
	// LogoVersion changes with the logo, so the image can be cached hard.
	LogoVersion *string `json:"logoVersion,omitempty"`
}

func (b *Branding) Public() PublicBranding {
	p := PublicBranding{AppName: b.AppName, DefaultMode: b.DefaultMode, Light: b.Light, Dark: b.Dark, HasLogo: b.Logo != nil}
	if p.HasLogo {
		version := strconv.FormatInt(b.UpdatedAt.Unix(), 10)
		p.LogoVersion = &version
	}
	return p
}

// DefaultBranding is a fresh install's look.
func DefaultBranding() Branding {
	return Branding{AppName: "Mission Flow", DefaultMode: ThemeSystem,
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

// SaveLogo writes the logo, or removes it when logo is nil.
func SaveLogo(ctx context.Context, d *db.DB, logo []byte, contentType string) error {
	if logo == nil {
		_, err := d.Write.ExecContext(ctx, `DELETE FROM settings WHERE name = $1`, "logo")
		return err
	}
	return SaveSetting(ctx, d.Write, d, "logo", logoSetting{Type: contentType}, logo, time.Now())
}
