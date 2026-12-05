package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strconv"
	"time"

	"github.com/clutchlabsapp/mission-flow/server-go/internal/db"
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

// brandingID is the one row's id, so reads never have to guess.
const brandingID = "00000000-0000-0000-0000-0000000000B1"

// DefaultBranding is a fresh install's look.
func DefaultBranding() Branding {
	return Branding{AppName: "Mission Flow", DefaultMode: ThemeSystem,
		Light: Palette{Accent: "#1b7f6b", Sidebar: "#08312a"}, Dark: Palette{Accent: "#3dbb9e", Sidebar: "#101c1a"}}
}

// CurrentBranding reads the branding, or the defaults before any is saved.
func CurrentBranding(ctx context.Context, d *db.DB) (Branding, error) {
	b := DefaultBranding()
	var light, dark []byte
	var updated db.NullTime
	var logoType sql.NullString
	err := d.Read.QueryRowContext(ctx, `SELECT app_name, default_mode, light, dark, logo, logo_type, updated_at FROM branding WHERE id = $1`,
		d.ID(brandingID)).Scan(&b.AppName, &b.DefaultMode, &light, &dark, &b.Logo, &logoType, &updated)
	if errors.Is(err, sql.ErrNoRows) {
		return DefaultBranding(), nil
	}
	if err != nil {
		return b, err
	}
	b.LogoType, b.UpdatedAt = text(logoType), updated.Time
	if err := json.Unmarshal(light, &b.Light); err != nil {
		return b, err
	}
	return b, json.Unmarshal(dark, &b.Dark)
}

// SaveBranding writes the one branding row.
func SaveBranding(ctx context.Context, d *db.DB, b *Branding) error {
	light, _ := json.Marshal(b.Light)
	dark, _ := json.Marshal(b.Dark)
	b.UpdatedAt = time.Now()
	_, err := d.Write.ExecContext(ctx, `INSERT INTO branding (id, app_name, default_mode, light, dark, logo, logo_type, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (id) DO UPDATE SET app_name = excluded.app_name, default_mode = excluded.default_mode,
			light = excluded.light, dark = excluded.dark, logo = excluded.logo, logo_type = excluded.logo_type,
			updated_at = excluded.updated_at`,
		d.ID(brandingID), b.AppName, string(b.DefaultMode), string(light), string(dark), b.Logo, b.LogoType, d.Time(b.UpdatedAt))
	return err
}
