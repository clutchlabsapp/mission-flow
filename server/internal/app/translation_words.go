package app

// The words an administrator can rewrite. Plugin text and object text are
// written by the app or by a schema, so they are not in the web app's catalog
// and could not be translated from the browser. This walks what is installed
// and what the schemas hold, and names every word that can be edited, so the
// admin screen can list them and a person's screens can be answered in their
// language. Keys come from api names, never from the English, so renaming a
// label never moves a translation.

import (
	"context"
	"net/http"
	"sort"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// translationWord is one word that can be rewritten: its key and the English
// the app currently shows for it.
type translationWord struct {
	Key  string `json:"key"`
	Text string `json:"text"`
}

// translationInventory is every plugin and object word that can be edited,
// sorted by key so the same list comes back in the same order.
func (a *App) translationInventory(ctx context.Context) ([]translationWord, error) {
	all, err := a.translationWords(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]translationWord, 0, len(all))
	for key, text := range all {
		out = append(out, translationWord{Key: key, Text: text})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out, nil
}

// translationWords lists every plugin and object word that can be edited,
// with the English the app currently shows for it. A language's saved edits
// are matched against this list, which is how an edit can be recognised as
// belonging to a word that has since gone away.
func (a *App) translationWords(ctx context.Context) (map[string]string, error) {
	words := map[string]string{}
	add := func(key, text string) {
		key = strings.TrimSpace(key)
		text = strings.TrimSpace(text)
		if key == "" || text == "" {
			return
		}
		words[key] = text
	}
	installed, err := a.pluginInstaller().List(ctx)
	if err != nil {
		return nil, err
	}
	for _, plugin := range installed {
		addPluginWords(add, plugin.Manifest)
	}
	schemas, err := store.Schemas(ctx, a.DB)
	if err != nil {
		return nil, err
	}
	for _, schema := range schemas {
		addObjectWords(add, schema)
	}
	return words, nil
}

// addPluginWords is one plugin's text: what it says it does, the services
// it reaches, the settings those services need, and the pages it draws.
func addPluginWords(add func(key, text string), m plugins.Manifest) {
	root := pluginRoot(m.ID)
	add(root+".description", m.Description)
	for _, screen := range m.Screens {
		add(screenKey(root, screen.ID), screen.Title)
	}
	for _, connection := range m.Connections {
		connectionKey := root + ".connection." + connection.ID
		add(connectionKey+".label", connection.Label)
		for _, field := range connection.Fields {
			// A plugin's setting is keyed by the key the plugin is written
			// against, so an administrator can rename what people read
			// without changing what the plugin is asked for.
			settingKey := connectionKey + ".field." + field.Key
			add(settingKey+".label", field.Label)
			add(settingKey+".help", field.Help)
			// A choice's key is the value the plugin is given, so the
			// wording an administrator sees can change without changing
			// what the plugin is asked for.
			for _, option := range field.Options {
				add(choiceKey(settingKey, option), option)
			}
		}
	}
}

// addObjectWords is one object's text: how it is called, the columns people
// see, the choices a picklist offers, a lookup's other half, and what a
// validation rule says when it stops a save.
func addObjectWords(add func(key, text string), schema meta.ObjectSchema) {
	root := objectRoot(schema.APIName)
	add(root+".label", schema.Label)
	add(root+".labelPlural", schema.LabelPlural)
	if schema.Description != nil {
		add(root+".description", *schema.Description)
	}
	for _, field := range schema.Fields {
		addFieldWords(add, fieldKey(root, field.APIName), field)
	}
	for _, rule := range schema.ValidationRules {
		// A rule switched off stops nothing, so what it says when it
		// stops a save is not a word anyone is reading.
		if !rule.Active {
			continue
		}
		key := ruleKey(root, rule.APIName)
		add(key+".label", rule.Label)
		add(key+".error", rule.ErrorMessage)
	}
}

// addFieldWords is one field's text, and a repeating section's columns under
// the field they sit on.
func addFieldWords(add func(key, text string), key string, field meta.FieldDef) {
	add(key+".label", field.Label)
	if field.HelpText != nil {
		add(key+".help", *field.HelpText)
	}
	if field.RelationshipName != nil {
		add(key+".relationship", *field.RelationshipName)
	}
	for _, choice := range field.PicklistValues {
		// A retired choice is no longer offered, so its label is not on a
		// screen anyone is reading.
		if !choice.Active {
			continue
		}
		add(choiceKey(key, choice.Value), choice.Label)
	}
	// A repeating section's own fields sit under the section, so two sections
	// with a column called Name are two different words.
	for _, column := range field.Fields {
		addFieldWords(add, fieldKey(key, column.APIName), column)
	}
}

// A word's key is built here, so the list an administrator edits and the
// answers a person reads name the same word.
func pluginRoot(id string) string {
	return "plugin." + id
}

func objectRoot(apiName string) string {
	return "object." + apiName
}

func screenKey(root, id string) string {
	return root + ".screen." + id + ".title"
}

func fieldKey(root, apiName string) string {
	return root + ".field." + apiName
}

func choiceKey(key, value string) string {
	return key + ".option." + value + ".label"
}

func ruleKey(root, apiName string) string {
	return root + ".rule." + apiName
}

// A layout's sections are deliberately not here. An administrator names them
// themselves on the layout screen, and each profile has its own layout, so a
// section's place in one layout is not its place in another: a key built from
// a place would point at the wrong words.

// wordsFor is the saved edits for the language this request asked for, as a
// plain key -> text map. A request that names no language, or names English,
// gets an empty map, which leaves every word the app's own: the person has
// not said which language they are reading, so nothing is known to change.
func (a *App) wordsFor(r *http.Request) (map[string]string, error) {
	code := requestedLanguage(r)
	if code == "" {
		return map[string]string{}, nil
	}
	return store.TranslationWords(r.Context(), a.DB, code)
}

// say is one word in the language the person is reading: the text an
// administrator saved for it, else the app's own. A language that has only
// reached some of the words still reads as one language, because the words
// it has not reached come from English, which is the language the app is
// written in.
func say(words map[string]string, key, english string) string {
	text := words[key]
	if text == "" {
		return english
	}
	return text
}

// translateSchema is an object's definition in the language the person is
// reading: only the text an administrator can rewrite -- labels, help,
// choices, a lookup's other half, validation messages. Api names, types,
// formulas and everything else travel as they are, so the app still knows
// what it is looking at. New lists are built rather than the ones read from
// the store being written on, because those are shared with the next request.
func translateSchema(words map[string]string, schema meta.ObjectSchema) meta.ObjectSchema {
	out := schema
	root := objectRoot(schema.APIName)
	out.Label = say(words, root+".label", schema.Label)
	out.LabelPlural = say(words, root+".labelPlural", schema.LabelPlural)
	if schema.Description != nil {
		description := say(words, root+".description", *schema.Description)
		out.Description = &description
	}
	out.Fields = translateFields(words, root, schema.Fields)
	out.ValidationRules = translateRules(words, root, schema.ValidationRules)
	return out
}

// translateFields is one list of fields, and a repeating section's columns
// under the field they sit on.
func translateFields(words map[string]string, root string, fields []meta.FieldDef) []meta.FieldDef {
	if fields == nil {
		return nil
	}
	out := make([]meta.FieldDef, len(fields))
	for i, field := range fields {
		out[i] = translateField(words, fieldKey(root, field.APIName), field)
	}
	return out
}

// translateField is one field's text.
func translateField(words map[string]string, key string, field meta.FieldDef) meta.FieldDef {
	out := field
	out.Label = say(words, key+".label", field.Label)
	if field.HelpText != nil {
		help := say(words, key+".help", *field.HelpText)
		out.HelpText = &help
	}
	if field.RelationshipName != nil {
		relationship := say(words, key+".relationship", *field.RelationshipName)
		out.RelationshipName = &relationship
	}
	if field.PicklistValues != nil {
		choices := make([]meta.PicklistValue, len(field.PicklistValues))
		for i, choice := range field.PicklistValues {
			// A retired choice keeps its label as it is: nobody is being
			// offered it, so no one is reading it in any language.
			if choice.Active {
				choice.Label = say(words, choiceKey(key, choice.Value), choice.Label)
			}
			choices[i] = choice
		}
		out.PicklistValues = choices
	}
	out.Fields = translateFields(words, key, field.Fields)
	return out
}

// translateRules is an object's validation messages: what the rule is called
// and what it says when it stops a save.
func translateRules(words map[string]string, root string, rules []meta.ValidationRule) []meta.ValidationRule {
	if rules == nil {
		return nil
	}
	out := make([]meta.ValidationRule, len(rules))
	for i, rule := range rules {
		key := ruleKey(root, rule.APIName)
		out[i] = rule
		out[i].Label = say(words, key+".label", rule.Label)
		out[i].ErrorMessage = say(words, key+".error", rule.ErrorMessage)
	}
	return out
}
