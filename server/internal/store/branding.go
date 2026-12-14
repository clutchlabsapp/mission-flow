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

// brandingSetting is the branding as its setting keeps it; the logo is the
// setting's file.
type brandingSetting struct {
	AppName     string    `json:"appName"`
	DefaultMode ThemeMode `json:"defaultMode"`
	Light       Palette   `json:"light"`
	Dark        Palette   `json:"dark"`
	LogoType    *string   `json:"logoType"`
}

// CurrentBranding reads the branding, or the defaults before any is saved.
func CurrentBranding(ctx context.Context, d *db.DB) (Branding, error) {
	b := DefaultBranding()
	saved := brandingSetting{AppName: b.AppName, DefaultMode: b.DefaultMode, Light: b.Light, Dark: b.Dark}
	logo, updated, found, err := Setting(ctx, d, "branding", &saved)
	if err != nil || !found {
		return b, err
	}
	return Branding{AppName: saved.AppName, DefaultMode: saved.DefaultMode, Light: saved.Light, Dark: saved.Dark,
		Logo: logo, LogoType: saved.LogoType, UpdatedAt: updated}, nil
}

// SaveBranding writes the branding setting.
func SaveBranding(ctx context.Context, d *db.DB, b *Branding) error {
	b.UpdatedAt = time.Now()
	return SaveSetting(ctx, d.Write, d, "branding",
		brandingSetting{AppName: b.AppName, DefaultMode: b.DefaultMode, Light: b.Light, Dark: b.Dark, LogoType: b.LogoType},
		b.Logo, b.UpdatedAt)
}
