package store

import (
	"context"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/testdb"
)

func TestLanguages(t *testing.T) {
	ctx := context.Background()
	d := testdb.Migrated(t)
	// Nothing saved yet: English on its own, and no administrator has
	// chosen a default, so the browser decides.
	start, err := CurrentLanguages(ctx, d)
	if err != nil || start.Default != "" || start.Offered[0].Code != "en" || !start.Offered[0].Enabled {
		t.Fatal(start, err)
	}
	// An offered language the app does not have words for yet is still
	// listed, so the administrator can see how far it has to go.
	next := Languages{
		Default: "es",
		Offered: []OfferedLanguage{
			{Code: "en", Label: "English", Enabled: true},
			{Code: "es", Label: "Spanish", Enabled: false},
			{Code: "pt", Label: "Portuguese"},
		},
	}
	if err := SaveLanguages(ctx, d, &next); err != nil {
		t.Fatal(err)
	}
	saved, err := CurrentLanguages(ctx, d)
	if err != nil || saved.Default != "es" || len(saved.Offered) != 3 || saved.Offered[1].Enabled {
		t.Errorf("read = %+v, %v", saved, err)
	}
	if saved.Offered[2].Label != "Portuguese" {
		t.Errorf("labels = %+v", saved.Offered)
	}
	// Saving again replaces the whole list rather than adding to it.
	if err := SaveLanguages(ctx, d, &Languages{Offered: []OfferedLanguage{{Code: "en"}}}); err != nil {
		t.Fatal(err)
	}
	if again, err := CurrentLanguages(ctx, d); err != nil || again.Default != "" || len(again.Offered) != 1 {
		t.Errorf("again = %+v, %v", again, err)
	}
}
