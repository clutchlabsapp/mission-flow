package app

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// The emails the app writes itself, in the language of whoever they go to.
// Their words are translated like the server's messages, but here rather than
// in a browser: an administrator's own words first, then the ones the web app
// ships, then English. TestServerWords collects them, so write each as one
// literal inside phrase(...).

// phrase puts one text into a language, and fills in each {name} from the pairs
// after it.
type phrase func(text string, pairs ...string) string

// emailLanguage is the language to write to someone in: the one they chose,
// or else the one the page that asked was in. Blank is English.
func (a *App) emailLanguage(ctx context.Context, user *store.User, page string) (string, error) {
	offered, err := store.CurrentLanguages(ctx, a.DB)
	if err != nil {
		return "", err
	}
	for _, code := range []string{user.Language, page} {
		if code != "" && store.EnabledLanguage(offered.Offered, code) {
			if code == store.FallbackLanguage {
				return "", nil
			}
			return code, nil
		}
	}
	return "", nil
}

// phrasesIn is the words of a language. Blank is English.
func (a *App) phrasesIn(ctx context.Context, language string) (phrase, error) {
	words := map[string]string{}
	if language != "" && a.Site != nil {
		// The English says which key each text has.
		keys, shipped := a.shippedWords("server"), a.shippedWords(language)
		saved, err := store.AppWords(ctx, a.DB, language)
		if err != nil {
			return nil, err
		}
		for key, english := range keys {
			if saved[key] != "" {
				words[english] = saved[key]
			} else if shipped[key] != "" {
				words[english] = shipped[key]
			}
		}
	}
	return func(text string, pairs ...string) string {
		if translated := words[text]; translated != "" {
			text = translated
		}
		fill := make([]string, len(pairs))
		for i, one := range pairs {
			if fill[i] = one; i%2 == 0 {
				fill[i] = "{" + one + "}"
			}
		}
		return strings.NewReplacer(fill...).Replace(text)
	}, nil
}

// shippedWords is one of the word lists built with the web app. A language
// an administrator added has none. One that can't be read is only logged: an
// email in English is better than none.
func (a *App) shippedWords(name string) map[string]string {
	raw, err := fs.ReadFile(a.Site, "embed/words/"+name+".json")
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	var words map[string]string
	if err == nil {
		err = json.Unmarshal(raw, &words)
	}
	if err != nil {
		a.Log.Error("could not read the words for an email", "list", name, "error", err)
		return nil
	}
	return words
}
