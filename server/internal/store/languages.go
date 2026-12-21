// Package store keeps which languages the app offers, and which one it
// starts in. The words themselves live in the app, so this is the
// administrator's side of the choice: what to offer, what to call it, and
// whether to let people pick it yet.
package store

import (
	"context"
	"strings"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/db"
)

// FallbackLanguage is the language the app is written in, so it is always
// offered and always the last resort for a word no other language has.
const FallbackLanguage = "en"

// OfferedLanguage is one language in the administrator's list. Enabled is
// whether people may pick it: a language that is in the app but only partly
// translated is listed so its progress shows, and left unpickable.
type OfferedLanguage struct {
	Code    string `json:"code"`
	Label   string `json:"label"`
	Enabled bool   `json:"enabled"`
}

// Languages is the whole choice: what to offer, and which language to
// start in when the person has not chosen for themselves. A blank default
// means the browser's own setting decides.
type Languages struct {
	Default string            `json:"default"`
	Offered []OfferedLanguage `json:"offered"`
}

// CurrentLanguages reads the list. Nobody has saved one yet in a new app,
// which is English on its own and the browser's setting deciding.
func CurrentLanguages(ctx context.Context, d *db.DB) (out Languages, err error) {
	out = Languages{Offered: []OfferedLanguage{{Code: FallbackLanguage, Label: "English", Enabled: true}}}
	if _, _, _, err := Setting(ctx, d, "languages", &out); err != nil {
		return out, err
	}
	return out, nil
}

// SaveLanguages writes the list. The administrator's form has already
// refused an empty list or a default that is not offered; this only tidies
// what it is given, so a stray space never turns " en" into a language
// no browser matches.
func SaveLanguages(ctx context.Context, d *db.DB, in *Languages) error {
	out := Languages{Default: strings.TrimSpace(in.Default)}
	for _, one := range in.Offered {
		code := strings.TrimSpace(one.Code)
		if code == "" {
			continue
		}
		out.Offered = append(out.Offered, OfferedLanguage{
			Code:    code,
			Label:   strings.TrimSpace(one.Label),
			Enabled: one.Enabled,
		})
	}
	return SaveSetting(ctx, d.Write, d, "languages", out, nil, time.Now())
}

// OffersLanguage is true for a language a person may choose: offered, and
// enabled. A language in the app but not enabled yet is not a choice, so
// /api/auth/me refuses it rather than half-translating a screen.
func OffersLanguage(ctx context.Context, d *db.DB, code string) bool {
	in, err := CurrentLanguages(ctx, d)
	if err != nil {
		return false
	}
	return EnabledLanguage(in.Offered, code)
}

// EnabledLanguage looks one code up in a list that is already in hand.
func EnabledLanguage(offered []OfferedLanguage, code string) bool {
	for _, one := range offered {
		if one.Code == code {
			return one.Enabled
		}
	}
	return false
}
