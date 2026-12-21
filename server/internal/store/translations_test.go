package store

import (
	"context"
	"testing"
)

func TestTranslations(t *testing.T) {
	ctx := context.Background()
	d := testDB(t)
	// Nobody has edited Spanish yet, which is not an error: the app's own
	// words are all there is.
	start, err := CurrentTranslations(ctx, d, "es")
	if err != nil || len(start.Words) != 0 {
		t.Fatal(start, err)
	}
	// Two words saved by one administrator, one of them still a machine's
	// guess nobody has read back.
	if err := SaveTranslations(ctx, d, "es", []TranslationRow{
		{Key: "nav.page.home", Text: "Starte", Source: "Home", Reviewed: true},
		{Key: "object.mentor.field.name.label", Text: "Name", Source: "Name", Reviewed: false},
	}); err != nil {
		t.Fatal(err)
	}
	saved, err := CurrentTranslations(ctx, d, "es")
	if err != nil || len(saved.Words) != 2 {
		t.Errorf("read = %+v, %v", saved, err)
	}
	if row := saved.Words["nav.page.home"]; row.Text != "Starte" || row.Source != "Home" || !row.Reviewed {
		t.Errorf("row = %+v", row)
	}
	// A second administrator saves one word of the same language. Neither
	// sent the whole list, so neither can undo the other's word.
	if err := SaveTranslations(ctx, d, "es", []TranslationRow{
		{Key: "welcome.title", Text: "Welcome", Source: "Welcome", Reviewed: true},
	}); err != nil {
		t.Fatal(err)
	}
	if both, err := CurrentTranslations(ctx, d, "es"); err != nil || len(both.Words) != 3 {
		t.Errorf("both = %+v, %v", both, err)
	}
	// French has its own row, so editing it cannot reach Spanish.
	if err := SaveTranslations(ctx, d, "fr", []TranslationRow{
		{Key: "nav.page.home", Text: "Hausen", Source: "Home", Reviewed: true},
	}); err != nil {
		t.Fatal(err)
	}
	if french, err := CurrentTranslations(ctx, d, "fr"); err != nil || len(french.Words) != 1 || french.Words["nav.page.home"].Text != "Hausen" {
		t.Errorf("french = %+v, %v", french, err)
	}
	if spanish, err := CurrentTranslations(ctx, d, "es"); err != nil || spanish.Words["nav.page.home"].Text != "Starte" {
		t.Errorf("spanish = %+v, %v", spanish, err)
	}
	// A blank text drops that one word back to the app's own, and a stray
	// space or a blank key cannot create a word no screen can ask for.
	if err := SaveTranslations(ctx, d, "es", []TranslationRow{
		{Key: "nav.page.home", Text: "  "},
		{Key: "  ", Text: "Ghost"},
	}); err != nil {
		t.Fatal(err)
	}
	if dropped, err := CurrentTranslations(ctx, d, "es"); err != nil || len(dropped.Words) != 2 || dropped.Words["nav.page.home"].Text != "" {
		t.Errorf("dropped = %+v, %v", dropped, err)
	}
	// The app lays the words over its own as a plain map.
	words, err := TranslationWords(ctx, d, "es")
	if err != nil || len(words) != 2 || words["welcome.title"] != "Welcome" {
		t.Errorf("words = %+v, %v", words, err)
	}
	// A language nobody has edited has no row at all, rather than an empty
	// one that every screen would have to read.
	if _, err := CurrentTranslations(ctx, d, "de"); err != nil {
		t.Errorf("de = %v", err)
	}
}

func TestOutdatedTranslations(t *testing.T) {
	// The English moved on after the word was written, so it needs reading
	// again.
	if !OutdatedTranslation(TranslationRow{Text: "Starte", Source: "Home"}, "Front page") {
		t.Error("a changed source should read as outdated")
	}
	// The English is the same, so the word still matches it.
	if OutdatedTranslation(TranslationRow{Text: "Starte", Source: "Home"}, "Home") {
		t.Error("an unchanged source should not")
	}
	// A word with no English recorded cannot be compared, so it is not
	// called out; the screen shows the English beside it either way.
	if OutdatedTranslation(TranslationRow{Text: "Starte"}, "Home") || OutdatedTranslation(TranslationRow{Text: "Starte", Source: "Home"}, "") {
		t.Error("a source either side is missing should not read as outdated")
	}
}
