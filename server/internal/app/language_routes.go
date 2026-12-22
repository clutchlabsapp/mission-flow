package app

import (
	"context"
	"net/http"
	"regexp"
	"slices"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// Languages. An administrator chooses which ones people may read the app in
// and writes their words; each person picks their own at /api/auth/me. The
// list itself comes with GET /api/branding, which the app always asks for
// first, so an install with one language never makes a request about them.
func (a *App) languageRoutes(router *api.Router) {
	router.HandleWriter("GET /api/languages/{code}/words", a.languageWords)
	router.Handle("GET /api/admin/languages", a.adminLanguages)
	router.Handle("PUT /api/admin/languages", a.together((*App).updateLanguages))
	router.Handle("GET /api/admin/translations/{code}", a.translations)
	router.Handle("PATCH /api/admin/translations/{code}", a.together((*App).patchTranslations))
}

// languageOut is one offered language. Enabled is whether people may pick
// it yet. Stamp changes whenever the words saved for it do, and is 0 when
// none are: the browser keeps the words it has until the stamp moves.
type languageOut struct {
	Code    string `json:"code"`
	Label   string `json:"label"`
	Enabled bool   `json:"enabled"`
	Stamp   int64  `json:"stamp,omitempty"`
}

type languagesOut struct {
	Default string        `json:"default"`
	Offered []languageOut `json:"offered"`
}

// offeredLanguages is every language on the list, with its stamp.
func (a *App) offeredLanguages(ctx context.Context) (languagesOut, error) {
	return a.languageList(ctx, func(store.OfferedLanguage) bool { return true })
}

// readableLanguages is the ones people may read in, which is all the app
// hears of until an administrator opens the Languages screen.
func (a *App) readableLanguages(ctx context.Context) (languagesOut, error) {
	return a.languageList(ctx, func(one store.OfferedLanguage) bool { return one.Enabled })
}

func (a *App) languageList(ctx context.Context, keep func(store.OfferedLanguage) bool) (languagesOut, error) {
	out := languagesOut{Offered: []languageOut{}}
	saved, err := store.CurrentLanguages(ctx, a.DB)
	if err != nil {
		return out, err
	}
	out.Default = saved.Default
	for _, one := range saved.Offered {
		if keep(one) {
			out.Offered = append(out.Offered, languageOut{Code: one.Code, Label: one.Label, Enabled: one.Enabled})
		}
	}
	// With English alone there are no words to keep track of.
	if len(out.Offered) < 2 {
		return out, nil
	}
	stamps, err := store.TranslationStamps(ctx, a.DB)
	for i := range out.Offered {
		out.Offered[i].Stamp = stamps[out.Offered[i].Code]
	}
	return out, err
}

// languageWords is what administrators have saved over the app's own words.
// It is open to everyone, as the sign-in page and public forms speak too, and
// holds nothing of the organization's: its own words are put into the
// answers that carry them. The address carries the stamp, so a browser may
// keep the answer.
func (a *App) languageWords(w http.ResponseWriter, r *http.Request) (any, error) {
	code, err := translationCode(r)
	if err != nil {
		return nil, err
	}
	words, err := store.AppWords(r.Context(), a.DB, code)
	if err != nil {
		return nil, err
	}
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	return words, nil
}

// adminLanguagesOut adds how far each language has come. The app counts its
// own words; the server counts the organization's.
type adminLanguagesOut struct {
	languagesOut
	// OrgWords is how many words the organization has to translate.
	OrgWords int `json:"orgWords"`
	// Saved is the keys written for each language: the organization's that
	// still exist, and all of the app's.
	Saved map[string][]string `json:"saved"`
}

func (a *App) adminLanguages(r *http.Request) (any, error) {
	if _, err := auth.RequireType(r, meta.AdminLook); err != nil {
		return nil, err
	}
	return a.adminLanguagesOut(r.Context())
}

func (a *App) adminLanguagesOut(ctx context.Context) (any, error) {
	offered, err := a.offeredLanguages(ctx)
	if err != nil {
		return nil, err
	}
	inventory, err := a.translationWords(ctx)
	if err != nil {
		return nil, err
	}
	out := adminLanguagesOut{languagesOut: offered, OrgWords: len(inventory), Saved: map[string][]string{}}
	for _, one := range offered.Offered {
		rows, err := store.SavedTranslations(ctx, a.DB, one.Code)
		if err != nil {
			return nil, err
		}
		keys := []string{}
		for _, row := range rows {
			if _, exists := inventory[row.Key]; exists || !strings.HasPrefix(row.Key, store.OrgWords) {
				keys = append(keys, row.Key)
			}
		}
		out.Saved[one.Code] = keys
	}
	return out, nil
}

// maxLanguages keeps the list, which every page load carries, short.
const maxLanguages = 50

// updateLanguages replaces the offered list. English stays in it, and stays
// pickable: it is the last resort for any word another language lacks.
func (a *App) updateLanguages(r *http.Request) (any, error) {
	if _, err := auth.RequireType(r, meta.AdminLook); err != nil {
		return nil, err
	}
	var input struct {
		Default string        `json:"default"`
		Offered []languageOut `json:"offered"`
	}
	if err := api.DecodeRequired(r, &input); err != nil {
		return nil, err
	}
	if len(input.Offered) > maxLanguages {
		return nil, api.Fail(http.StatusBadRequest, "Offer 50 languages or fewer")
	}
	chosen := strings.TrimSpace(input.Default)
	offered := []store.OfferedLanguage{}
	seen := map[string]bool{}
	for _, one := range input.Offered {
		code := strings.TrimSpace(one.Code)
		if !languageCode.MatchString(code) || len(code) > 35 {
			return nil, api.Fail(http.StatusBadRequest, "A language code looks like es or pt-br")
		}
		if rightToLeft(code) {
			return nil, api.Fail(http.StatusBadRequest, "Languages written right to left aren't supported yet")
		}
		if seen[code] {
			return nil, api.Fail(http.StatusBadRequest, "Each language can be offered once")
		}
		seen[code] = true
		label := strings.TrimSpace(one.Label)
		if label == "" || len([]rune(label)) > 60 {
			return nil, api.Fail(http.StatusBadRequest, "Each language needs a name of 1 to 60 characters, such as Spanish")
		}
		if code == store.FallbackLanguage && !one.Enabled {
			return nil, api.Fail(http.StatusBadRequest, "English stays pickable: it is the language the app is written in")
		}
		offered = append(offered, store.OfferedLanguage{Code: code, Label: label, Enabled: one.Enabled})
	}
	if !seen[store.FallbackLanguage] {
		return nil, api.Fail(http.StatusBadRequest, "English stays offered: it is the language the app is written in")
	}
	// The default is what someone who has not chosen gets, so it has to be
	// one they could pick. Blank leaves it to their browser.
	if chosen != "" && !store.EnabledLanguage(offered, chosen) {
		return nil, api.Fail(http.StatusBadRequest, "The default must be a language people can pick")
	}
	if err := store.SaveLanguages(r.Context(), a.DB, &store.Languages{Default: chosen, Offered: offered}); err != nil {
		return nil, err
	}
	return a.adminLanguagesOut(r.Context())
}

// languageCode is a language tag in lower case: a language, then perhaps a
// script or a region.
var languageCode = regexp.MustCompile(`^[a-z]{2,3}(-[a-z0-9]+)*$`)

// rightToLeft is whether a language is written right to left, by its usual
// script or the one its tag names. The screens are only laid out the other
// way for now.
func rightToLeft(code string) bool {
	parts := strings.Split(code, "-")
	for _, part := range parts[1:] {
		if len(part) == 4 {
			return slices.Contains([]string{"arab", "hebr", "syrc", "thaa", "nkoo", "adlm", "rohg"}, part)
		}
	}
	return slices.Contains([]string{"ar", "arc", "ckb", "dv", "fa", "he", "iw", "ji", "ks", "nqo", "ps", "sd", "syr", "ug", "ur", "yi"}, parts[0])
}

// offersLanguage refuses a choice of language that isn't on offer. Blank is
// not choosing.
func (a *App) offersLanguage(r *http.Request, code string) error {
	if code == "" {
		return nil
	}
	offered, err := store.OffersLanguage(r.Context(), a.DB, code)
	if err != nil {
		return err
	}
	if !offered {
		return api.Fail(http.StatusBadRequest, "Choose a language this app offers")
	}
	return nil
}

// requestedLanguage is the language the app says it is being read in, or
// blank for English.
func requestedLanguage(r *http.Request) string {
	code := strings.TrimSpace(r.Header.Get("X-Language"))
	if code == store.FallbackLanguage || !languageCode.MatchString(code) {
		return ""
	}
	return code
}

// translationsBody is the organization's words in English, and every word
// saved for the language. The app adds its own words to the first.
type translationsBody struct {
	Source map[string]string      `json:"source"`
	Saved  []store.TranslationRow `json:"saved"`
}

func (a *App) translations(r *http.Request) (any, error) {
	if _, err := auth.RequireType(r, meta.AdminLook); err != nil {
		return nil, err
	}
	code, err := translationCode(r)
	if err != nil {
		return nil, err
	}
	inventory, err := a.translationWords(r.Context())
	if err != nil {
		return nil, err
	}
	saved, err := store.SavedTranslations(r.Context(), a.DB, code)
	if err != nil {
		return nil, err
	}
	return translationsBody{Source: inventory, Saved: saved}, nil
}

const (
	maxTranslationRows = 20000
	maxTranslationText = 20000
)

// patchTranslations saves the words it is sent and leaves the rest alone. A
// blank text puts a word back to the app's own.
func (a *App) patchTranslations(r *http.Request) (any, error) {
	if _, err := auth.RequireType(r, meta.AdminLook); err != nil {
		return nil, err
	}
	code, err := translationCode(r)
	if err != nil {
		return nil, err
	}
	var input struct {
		Rows []store.TranslationRow `json:"rows"`
	}
	if err := api.DecodeRequired(r, &input); err != nil {
		return nil, err
	}
	if input.Rows == nil {
		return nil, api.Fail(http.StatusBadRequest, "Send the words you changed")
	}
	if len(input.Rows) > maxTranslationRows {
		return nil, api.Fail(http.StatusBadRequest, "Save 20,000 words or fewer at a time")
	}
	inventory, err := a.translationWords(r.Context())
	if err != nil {
		return nil, err
	}
	for i := range input.Rows {
		one := &input.Rows[i]
		one.Key = strings.TrimSpace(one.Key)
		if len(one.Key) > 500 || len(one.Text) > maxTranslationText || len(one.Source) > maxTranslationText {
			return nil, api.Fail(http.StatusBadRequest, "A translation can be up to 20,000 characters")
		}
		// The web app knows its own keys; the organization's must exist.
		if _, exists := inventory[one.Key]; !exists && strings.HasPrefix(one.Key, store.OrgWords) {
			return nil, api.Fail(http.StatusBadRequest, "No word to translate is called "+one.Key)
		}
	}
	if err := store.SaveTranslations(r.Context(), a.DB, code, input.Rows); err != nil {
		return nil, err
	}
	return store.SavedTranslations(r.Context(), a.DB, code)
}

// translationCode is the language in the address. English is refused: there
// is nothing to translate it into.
func translationCode(r *http.Request) (string, error) {
	code := strings.TrimSpace(r.PathValue("code"))
	if !languageCode.MatchString(code) || len(code) > 35 {
		return "", api.Fail(http.StatusBadRequest, "A language code looks like es or pt-br")
	}
	if code == store.FallbackLanguage {
		return "", api.Fail(http.StatusBadRequest, "English is the language the app is written in, not one to translate into")
	}
	return code, nil
}
