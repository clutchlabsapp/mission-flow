package app

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/clutchlabsapp/mission-flow/server/internal/config"
	"github.com/clutchlabsapp/mission-flow/server/internal/email"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// speaks gives an app the word lists a build ships, cut down to a few, and
// the languages it offers.
func (x *resetApp) speaks(codes ...string) {
	x.t.Helper()
	x.Site = fstest.MapFS{
		"embed/words/server.json": {Data: []byte(`{"server.hello":"Hello {name},","server.resetYourPassword":"Reset your {app} password",
			"server.orOpenThisLink":"Or open this link:","server.yourPasswordWasChanged":"Your {app} password was changed"}`)},
		"embed/words/es.json": {Data: []byte(`{"server.hello":"Hola, {name}:","server.resetYourPassword":"Restablece tu contraseña de {app}",
			"server.yourPasswordWasChanged":"Tu contraseña de {app} ha cambiado"}`)},
		"embed/words/fr.json": {Data: []byte(`{"server.hello":"Bonjour {name},"}`)},
	}
	offered := []store.OfferedLanguage{{Code: "en", Label: "English", Enabled: true}, {Code: "fr", Label: "French"}}
	for _, code := range codes {
		offered = append(offered, store.OfferedLanguage{Code: code, Label: code, Enabled: true})
	}
	if err := store.SaveLanguages(context.Background(), x.DB, &store.Languages{Offered: offered}); err != nil {
		x.t.Fatal(err)
	}
}

// from sends a request as a page in a language does, and is the newest email.
func (x *resetApp) from(language, path, body string) email.Message {
	x.t.Helper()
	r := httptest.NewRequest("POST", "/api/auth/password-reset"+path, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("X-Language", language)
	w := httptest.NewRecorder()
	x.handler.ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		x.t.Fatalf("%s = %d %s", path, w.Code, w.Body)
	}
	x.Email.RunOnce(context.Background())
	return x.mail.sent[len(x.mail.sent)-1]
}

func TestPasswordEmailsAreInTheReadersLanguage(t *testing.T) {
	x := newResetApp(t, config.Config{})
	x.speaks("es", "sw")
	if err := store.SaveTranslations(context.Background(), x.DB, "sw", []store.TranslationRow{{Key: "server.hello", Text: "Habari {name},"}}); err != nil {
		t.Fatal(err)
	}
	const ask = `{"email":"ada@example.com"}`
	for _, one := range []struct{ chosen, page, hello string }{
		{"", "", "Hello "},
		{"", "es", "Hola, "},
		// What someone chose wins over the page, which a stranger may be on.
		{"en", "es", "Hello "},
		{"es", "sw", "Hola, "},
		// Not switched on, or not there at all.
		{"", "fr", "Hello "},
		{"fr", "es", "Hola, "},
		{"", "../../es", "Hello "},
		// One an administrator added has only the words they wrote.
		{"", "sw", "Habari "},
	} {
		x.exec(`UPDATE users SET language = $1`, one.chosen)
		x.exec(`DELETE FROM password_resets`)
		if m := x.from(one.page, "", ask); !strings.HasPrefix(m.Body, one.hello) || strings.Contains(m.Subject+m.Body, "{") {
			t.Errorf("chose %q on a page in %q: %s\n%s", one.chosen, one.page, m.Subject, m.Body)
		}
	}
}

func TestAPasswordEmailMixesInEnglishForMissingWords(t *testing.T) {
	x := newResetApp(t, config.Config{})
	x.speaks("es")
	x.exec(`UPDATE users SET name = $1`, "{app} Ada")
	m := x.from("es", "", `{"email":"ada@example.com"}`)
	// A name is never read as a place to fill in.
	if !strings.HasPrefix(m.Body, "Hola, {app} Ada:\n\nSomeone asked") || !strings.HasPrefix(m.Subject, "Restablece tu contraseña de ") {
		t.Errorf("%s\n%s", m.Subject, m.Body)
	}
	// The log shows the same words, and that the code isn't kept.
	var body string
	x.DB.Read.QueryRow(`SELECT body FROM email_messages`).Scan(&body)
	if !strings.HasPrefix(body, "Hola, ") || !strings.Contains(body, "not kept here") {
		t.Errorf("logged: %s", body)
	}
	// An administrator's own words win, also in the note that it changed.
	if err := store.SaveTranslations(context.Background(), x.DB, "es", []store.TranslationRow{{Key: "server.hello", Text: "Buenas, {name}:"}}); err != nil {
		t.Fatal(err)
	}
	m = x.from("es", "/finish", byCode(aCode.FindString(m.Body))+`,"password":"`+newPassword+`"}`)
	if m.Kind != email.PasswordChanged || !strings.HasPrefix(m.Subject, "Tu contraseña de ") || !strings.HasPrefix(m.Body, "Buenas, {app} Ada:") {
		t.Errorf("%s\n%s", m.Subject, m.Body)
	}
}

func TestAnUnreadableWordListSendsEnglish(t *testing.T) {
	x := newResetApp(t, config.Config{})
	x.speaks("es")
	x.Site.(fstest.MapFS)["embed/words/es.json"] = &fstest.MapFile{Data: []byte("{")}
	if m := x.from("es", "", `{"email":"ada@example.com"}`); !strings.HasPrefix(m.Body, "Hello ") {
		t.Errorf("%s", m.Body)
	}
	if !strings.Contains(x.log.String(), "could not read the words") {
		t.Error("nothing was logged")
	}
}
