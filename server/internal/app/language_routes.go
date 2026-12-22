package app

import (
	"net/http"
	"regexp"
	"sort"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// Languages. Which languages the app offers, and which it starts in, is an
// administrator's choice; which one a person reads is their own, made at
// /api/auth/me. Reading the list needs a session, since it is only ever used
// to build the picker a signed-in person sees.
func (a *App) languageRoutes(router *api.Router) {
	router.Handle("GET /api/languages", a.languages)
	router.Handle("PUT /api/admin/languages", a.updateLanguages)
	// The words an administrator can rewrite for one language, and the edits
	// they have made. Reading and editing them is admin-only: it is the
	// Object Manager's equivalent for wording, and a person reading the app
	// in Spanish has no need to see the English a word came from.
	router.Handle("GET /api/admin/translations/{code}", a.translations)
	router.Handle("PATCH /api/admin/translations/{code}", a.patchTranslations)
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
	// Words is the saved edits for the language the request asked for, as a
	// plain key -> text map the app lays over its own wording. It rides on
	// this call rather than a new open route: the app already reads the
	// offered list before it draws a screen, so one read gives it both the
	// list and the words for the language it settled on. Empty when the
	// request asked for no language, or for English, which has no edits.
	Words map[string]string `json:"words"`
	// Inventory is every word the server holds: a plugin's text, an object's
	// labels and fields, as a key -> English map the app lays its own words
	// beside. It comes back whatever the language asked for, since the words
	// are English and the list is what the coverage bar and the admin's
	// translations screen measure against.
	Inventory map[string]string `json:"inventory"`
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
	inventory, err := a.translationWords(r.Context())
	if err != nil {
		return nil, err
	}
	out.Inventory = inventory
	// The app says which language it has settled on, so the words come back
	// for that one. A request that names none gets none: the browser decides
	// on the web side, and it asks again once it knows.
	if code := requestedLanguage(r); code != "" {
		words, err := store.TranslationWords(r.Context(), a.DB, code)
		if err != nil {
			return nil, err
		}
		out.Words = words
	}
	return out, nil
}

// updateLanguages replaces the offered list. English stays in it, and stays
// pickable: it is the language the app is written in, so it is the last
// resort for any word another language has not reached yet.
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

// requestedLanguage is the language the app has settled on, sent by the web
// app as an explicit header on its calls so the server can answer in the
// same words the person is reading. A header that is blank or not a code
// the app understands means "not told", which is left to the browser.
func requestedLanguage(r *http.Request) string {
	code := strings.TrimSpace(r.Header.Get("X-Language"))
	if code == "" || code == store.FallbackLanguage || !languageCode.MatchString(code) {
		return ""
	}
	return code
}

// translations lists the words an administrator can rewrite for one language
// and the edits already saved for it. Source is the app's own English for
// every word the server knows: a plugin's text, an object's labels and
// fields. The web app adds the words it carries in itself, keyed by its own
// catalog, and joins them on the screen. Saved is what has been edited, with
// the English each was made from, so the screen can call a word outdated.
func (a *App) translations(r *http.Request) (any, error) {
	if _, err := auth.RequireType(r, meta.AdminLook); err != nil {
		return nil, err
	}
	code, err := a.translationCode(r)
	if err != nil {
		return nil, err
	}
	inventory, err := a.translationWords(r.Context())
	if err != nil {
		return nil, err
	}
	out := translationsBody{}
	out.Source = inventory
	saved, err := store.CurrentTranslations(r.Context(), a.DB, code)
	if err != nil {
		return nil, err
	}
	for _, one := range saved.Words {
		out.Saved = append(out.Saved, one)
	}
	sortTranslationRows(out.Saved)
	return out, nil
}

// translationsBody is the GET's answer: the words there are to translate,
// and the words someone has already chosen.
type translationsBody struct {
	Source map[string]string      `json:"source"`
	Saved  []store.TranslationRow `json:"saved"`
}

// patchTranslations saves the words an administrator changed, and only those
// it changed, so two people editing different words of one language cannot
// overwrite each other. A blank text drops one word back to the app's own.
func (a *App) patchTranslations(r *http.Request) (any, error) {
	if _, err := auth.RequireType(r, meta.AdminLook); err != nil {
		return nil, err
	}
	code, err := a.translationCode(r)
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
	// A word the server owns -- a plugin's or an object's -- has to be one it
	// really has: an api name that no longer exists is a typo, not a word to
	// save. Words the web app carries in itself are keyed by its own catalog,
	// which the server does not hold, so those pass through unjudged.
	inventory, err := a.translationWords(r.Context())
	if err != nil {
		return nil, err
	}
	for _, one := range input.Rows {
		key := strings.TrimSpace(one.Key)
		if key == "" {
			continue
		}
		if (strings.HasPrefix(key, "plugin.") || strings.HasPrefix(key, "object.")) && inventory[key] == "" {
			return nil, api.Fail(http.StatusBadRequest, "No word to translate is called "+key)
		}
	}
	if err := store.SaveTranslations(r.Context(), a.DB, code, input.Rows); err != nil {
		return nil, err
	}
	// The screen reads the saved words back so it can show the state of every
	// word it now has, including the ones this call did not touch.
	saved, err := store.CurrentTranslations(r.Context(), a.DB, code)
	if err != nil {
		return nil, err
	}
	out := []store.TranslationRow{}
	for _, one := range saved.Words {
		out = append(out, one)
	}
	sortTranslationRows(out)
	return out, nil
}

// translationCode reads the language from the path and refuses English: it is
// the language the app is written in, so there is nothing to translate it
// into, and editing it would only make the app disagree with itself.
func (a *App) translationCode(r *http.Request) (string, error) {
	code := strings.TrimSpace(r.PathValue("code"))
	if !languageCode.MatchString(code) {
		return "", api.Fail(http.StatusBadRequest, "A language code looks like en or es-MX")
	}
	if code == store.FallbackLanguage {
		return "", api.Fail(http.StatusBadRequest, "English is the language the app is written in, not one to translate into")
	}
	return code, nil
}

// sortTranslationRows puts a language's saved words in key order, so the
// screen shows the same list in the same place every time it is opened, and
// two people reading it see the same order. The source list arrives in key
// order already, from the inventory.
func sortTranslationRows(rows []store.TranslationRow) {
	sort.Slice(rows, func(i, j int) bool { return rows[i].Key < rows[j].Key })
}
