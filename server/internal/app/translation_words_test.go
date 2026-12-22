// The words an administrator can rewrite are named by keys built from api
// names. This checks the shape of those keys for the kinds of text that
// hold them, so a translation stays put when a label is reworded and the
// admin's list matches what a person's screens get translated.
package app

import (
	"context"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/config"
)

const wordsSchema = `{
  "apiName": "club", "label": "Club", "labelPlural": "Clubs", "nameField": "name",
  "description": "Who belongs to what",
  "fields": [
    {"apiName": "name", "label": "Name", "type": "text"},
    {"apiName": "tier", "label": "Tier", "type": "picklist", "picklistValues": [
      {"value": "captain", "label": "Captain", "active": true},
      {"value": "retired", "label": "Retired", "active": false}]},
    {"apiName": "coach", "label": "Coach", "type": "reference", "referenceTo": "person",
     "relationshipName": "coached by"},
    {"apiName": "kit", "label": "Kit", "type": "repeat", "fields": [
      {"apiName": "shirt", "label": "Shirt", "type": "text", "helpText": "What colour is it"}]},
    {"apiName": "joined", "label": "Joined", "type": "date"}
  ],
  "validationRules": [
    {"apiName": "noFuture", "label": "Not in the future", "condition": "joined > NOW()",
     "errorMessage": "That date has not arrived yet", "active": true}
  ]
}`

func TestTranslationWordKeys(t *testing.T) {
	a := testApp(t, config.Config{})
	if _, err := a.DB.Write.Exec(`INSERT INTO object_definitions (id, api_name, schema, is_active) VALUES ($1, $2, $3, $4)`,
		"55555555-5555-5555-5555-555555555555", "club", wordsSchema, true); err != nil {
		t.Fatal(err)
	}
	all, err := a.translationWords(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []struct{ key, text string }{
		{"org.object.club.label", "Club"},
		{"org.object.club.labelPlural", "Clubs"},
		{"org.object.club.description", "Who belongs to what"},
		{"org.object.club.field.tier.label", "Tier"},
		{"org.object.club.field.tier.option.captain.label", "Captain"},
		{"org.object.club.field.coach.relationship", "coached by"},
		{"org.object.club.field.kit.field.shirt.label", "Shirt"},
		{"org.object.club.field.kit.field.shirt.help", "What colour is it"},
		{"org.object.club.rule.noFuture.label", "Not in the future"},
		{"org.object.club.rule.noFuture.error", "That date has not arrived yet"},
	} {
		if all[want.key] != want.text {
			t.Errorf("word %s = %q", want.key, all[want.key])
		}
	}
	// A field with no help, no choices and no rules adds no keys, and a
	// choice switched off is no longer offered, so the list holds only
	// words that are on a screen someone is reading.
	for _, gone := range []string{
		"org.object.club.field.name.help",
		"org.object.club.field.name.option.any.label",
		"org.object.club.field.tier.option.retired.label",
	} {
		if all[gone] != "" {
			t.Errorf("word %s = %q", gone, all[gone])
		}
	}
	// A rule switched off is not a word: it is not a question anyone is
	// being asked.
	if _, err := a.DB.Write.Exec(`UPDATE object_definitions SET schema = $1 WHERE api_name = 'club'`,
		`{"apiName":"club","label":"Club","labelPlural":"Clubs","nameField":"name","fields":[{"apiName":"name","label":"Name","type":"text"}],
         "validationRules":[{"apiName":"noFuture","label":"Off","condition":"joined > NOW()","errorMessage":"Nope","active":false}]}`); err != nil {
		t.Fatal(err)
	}
	all, err = a.translationWords(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if all["org.object.club.rule.noFuture.label"] != "" {
		t.Errorf("an inactive rule was listed")
	}
}
