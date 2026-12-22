// Package store keeps the words an administrator has changed for a language
// other than the one the app is written in. Only the changes are kept: the
// words that ship with the app stay in the app, and a saved word wins over
// the one it replaces, so an edit lands without a new build.
package store

import (
	"context"
	"strings"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/db"
)

// TranslationRow is one word an administrator has set. Text is the word as
// people see it. Source is the English it was translated from, kept so the
// screen can say when the English has moved on since the translation was
// made. Reviewed is whether someone has read the word back and is happy with
// it, as opposed to it arriving from a machine. Blank text removes the word,
// so an edit can be undone one at a time.
type TranslationRow struct {
	Key      string `json:"key"`
	Text     string `json:"text"`
	Source   string `json:"source"`
	Reviewed bool   `json:"reviewed"`
}

// Translations is one language's saved words, keyed by the key the app asks
// with. Keys are built from api names, never from the English, so renaming a
// field keeps the translations people wrote for it.
type Translations struct {
	Words map[string]TranslationRow `json:"words"`
}

// The settings row for a language's words. One row per language, so saving
// Spanish never touches French, and a language nobody has edited has no row
// at all rather than an empty one.
const translationsPrefix = "translations-"

func translationName(code string) string {
	return translationsPrefix + code
}

// CurrentTranslations reads one language's saved words. A language nobody
// has edited yet comes back with nothing in it, which is not an error: the
// app's own words are all that is left.
func CurrentTranslations(ctx context.Context, d *db.DB, code string) (Translations, error) {
	out := Translations{Words: map[string]TranslationRow{}}
	if _, _, _, err := Setting(ctx, d, translationName(code), &out); err != nil {
		return out, err
	}
	if out.Words == nil {
		out.Words = map[string]TranslationRow{}
	}
	return out, nil
}

// SaveTranslations writes the rows it is given, leaving every other word
// alone. Two administrators editing different languages, or different words
// of one language, cannot overwrite each other, because neither sends the
// whole list. A blank text drops that one word back to the app's own.
func SaveTranslations(ctx context.Context, d *db.DB, code string, rows []TranslationRow) error {
	saved, err := CurrentTranslations(ctx, d, code)
	if err != nil {
		return err
	}
	for _, one := range rows {
		key := strings.TrimSpace(one.Key)
		if key == "" {
			continue
		}
		text := strings.TrimSpace(one.Text)
		if text == "" {
			saved.Words = withoutTranslation(saved.Words, key)
			continue
		}
		saved.Words[key] = TranslationRow{
			Key:      key,
			Text:     text,
			Source:   strings.TrimSpace(one.Source),
			Reviewed: one.Reviewed,
		}
	}
	return SaveSetting(ctx, d.Write, d, translationName(code), saved, nil, time.Now())
}

// withoutTranslation is one language's saved words with one key left out,
// which is how a word goes back to the app's own.
func withoutTranslation(words map[string]TranslationRow, drop string) map[string]TranslationRow {
	out := map[string]TranslationRow{}
	for key, one := range words {
		if key != drop {
			out[key] = one
		}
	}
	return out
}

// TranslationWords is the saved words of one language as a plain map, which
// is what the app needs to lay over its own: one read serves every word on
// the screen. The English a word was translated from stays on the server,
// where the screen that edits it can show it beside the translation.
func TranslationWords(ctx context.Context, d *db.DB, code string) (map[string]string, error) {
	in, err := CurrentTranslations(ctx, d, code)
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	for key, one := range in.Words {
		if one.Text != "" {
			out[key] = one.Text
		}
	}
	return out, nil
}

// OutdatedTranslation is true when the English a translation was made from
// is no longer the English there now, so the word needs reading again. A
// translation with no source recorded cannot be compared, and is not called
// out: the screen shows the English beside it either way.
func OutdatedTranslation(row TranslationRow, source string) bool {
	return row.Source != "" && source != "" && row.Source != source
}
