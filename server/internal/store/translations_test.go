package store

import (
	"context"
	"fmt"
	"sync"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/testdb"
)

func TestTranslations(t *testing.T) {
	ctx := context.Background()
	d := testdb.Migrated(t)
	save := func(code string, rows ...TranslationRow) {
		t.Helper()
		if err := SaveTranslations(ctx, d, code, rows); err != nil {
			t.Fatal(err)
		}
	}
	save("es", TranslationRow{Key: " nav.home ", Text: " Inicio ", Source: "Home", Reviewed: true},
		TranslationRow{Key: "org.object.club.label", Text: "Club"}, TranslationRow{Key: " ", Text: "Ghost"})
	save("fr", TranslationRow{Key: "nav.home", Text: "Accueil"})
	saved, err := SavedTranslations(ctx, d, "es")
	if err != nil || len(saved) != 2 || saved[0] != (TranslationRow{Key: "nav.home", Text: "Inicio", Source: "Home", Reviewed: true}) {
		t.Errorf("saved = %+v, %v", saved, err)
	}
	app, err := AppWords(ctx, d, "es")
	if err != nil || len(app) != 1 || app["nav.home"] != "Inicio" {
		t.Errorf("app = %v, %v", app, err)
	}
	org, err := OrganizationWords(ctx, d, "es")
	if err != nil || len(org) != 1 || org["org.object.club.label"] != "Club" {
		t.Errorf("org = %v, %v", org, err)
	}
	// Every change to the app's words moves the stamp up, a word put back
	// included; a change to another language or to the organization's doesn't.
	before, err := TranslationStamps(ctx, d)
	if err != nil {
		t.Fatal(err)
	}
	save("es", TranslationRow{Key: "nav.home", Text: ""}, TranslationRow{Key: "org.object.club.label", Text: "Peña"})
	after, err := TranslationStamps(ctx, d)
	if err != nil || after["es"] <= before["es"] || after["fr"] != before["fr"] {
		t.Errorf("stamps %v then %v, %v", before, after, err)
	}
	if app, _ := AppWords(ctx, d, "es"); len(app) != 0 {
		t.Errorf("put back = %v", app)
	}
}

func TestPeopleSavingWordsAtOnceKeepThemAll(t *testing.T) {
	ctx := context.Background()
	d := testdb.Migrated(t)
	var all sync.WaitGroup
	for i := range 20 {
		all.Add(1)
		go func() {
			defer all.Done()
			rows := []TranslationRow{{Key: fmt.Sprintf("word.%d", i), Text: "x"}, {Key: "a.shared", Text: fmt.Sprint(i)}}
			if err := SaveTranslations(ctx, d, "es", rows); err != nil {
				t.Error(err)
			}
		}()
	}
	all.Wait()
	saved, err := SavedTranslations(ctx, d, "es")
	stamps, _ := TranslationStamps(ctx, d)
	if err != nil || len(saved) != 21 || stamps["es"] != 40 {
		t.Errorf("%d words, stamp %d, %v", len(saved), stamps["es"], err)
	}
}
