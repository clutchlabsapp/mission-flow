package app

import (
	"net/http"
	"regexp"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// Languages. Which languages the app offers, and which it starts in, is an
// administrator's choice; which one a person reads is their own, made at
// /api/auth/me. Reading the list needs a session, since it is only ever used
// to build the picker a signed-in person sees.
func (a *App) languageRoutes(router *api.Router) {
	router.Handle("GET /api/languages", a.languages)
	router.Handle("PUT /api/admin/languages", a.updateLanguages)
}

// languageOut is one offered language as the app shows it. Label is what the
// picker says; Enabled is whether people may pick it yet, which a language
// that is only partly translated is not.
type languageOut struct {
	Code    string `json:"code"`
	Label   string `json:"label"`
	Enabled bool   `json:"enabled"`
}

type languagesOut struct {
	Default string        `json:"default"`
	Offered []languageOut `json:"offered"`
}

func (a *App) languages(r *http.Request) (any, error) {
	if _, err := auth.Require(r); err != nil {
		return nil, err
	}
	return a.languagesOut(r)
}

func (a *App) languagesOut(r *http.Request) (any, error) {
	in, err := store.CurrentLanguages(r.Context(), a.DB)
	if err != nil {
		return nil, err
	}
	out := languagesOut{Default: in.Default}
	for _, one := range in.Offered {
		out.Offered = append(out.Offered, languageOut{Code: one.Code, Label: one.Label, Enabled: one.Enabled})
	}
	return out, nil
}

// updateLanguages replaces the offered list. English stays in it, and stays
// pickable: it is the language the app is written in, so it is the last
// resort for any word another language has not reached yet.
func (a *App) updateLanguages(r *http.Request) (any, error) {
	if _, err := auth.RequireAdmin(r); err != nil {
		return nil, err
	}
	var input struct {
		Default string        `json:"default"`
		Offered []languageOut `json:"offered"`
	}
	if err := api.DecodeRequired(r, &input); err != nil {
		return nil, err
	}
	chosen := strings.TrimSpace(input.Default)
	if input.Offered == nil {
		input.Offered = []languageOut{}
	}
	offered := []store.OfferedLanguage{}
	seen := map[string]bool{}
	for _, one := range input.Offered {
		code := strings.TrimSpace(one.Code)
		if !languageCode.MatchString(code) {
			return nil, api.Fail(http.StatusBadRequest, "A language code looks like en or es-MX")
		}
		if seen[code] {
			return nil, api.Fail(http.StatusBadRequest, "Each language can be offered once")
		}
		seen[code] = true
		label := strings.TrimSpace(one.Label)
		if label == "" {
			return nil, api.Fail(http.StatusBadRequest, "Each language needs a name to show, such as Spanish")
		}
		if code == store.FallbackLanguage && !one.Enabled {
			return nil, api.Fail(http.StatusBadRequest, "English stays pickable: it is the language the app is written in")
		}
		offered = append(offered, store.OfferedLanguage{Code: code, Label: label, Enabled: one.Enabled})
	}
	if !seen[store.FallbackLanguage] {
		return nil, api.Fail(http.StatusBadRequest, "English stays offered: it is the language the app is written in")
	}
	// The default is what a person who has not chosen gets, so it has to be
	// something they would be allowed to pick. Blank leaves it to the browser.
	if chosen != "" && !store.EnabledLanguage(offered, chosen) {
		return nil, api.Fail(http.StatusBadRequest, "The default must be a language people can pick")
	}
	if err := store.SaveLanguages(r.Context(), a.DB, &store.Languages{Default: chosen, Offered: offered}); err != nil {
		return nil, err
	}
	return a.languagesOut(r)
}

// languageCode is a BCP 47 tag as the app uses one: a base tag, and an
// optional region. It is what a browser's own setting is matched against.
var languageCode = regexp.MustCompile(`^[a-z]{2,3}(-[a-z0-9]+)*$`)
