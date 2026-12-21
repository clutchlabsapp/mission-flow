package app

import (
	"context"
	"strconv"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// The words an administrator can put into another language that did not come
// from the app's own wording: a plugin's description, an object's label, a
// field's help, a picklist choice. They are listed here, from the setup that
// is installed right now, so a plugin installed last week or a field added
// yesterday shows up on the translations screen without a new build.
//
// Keys are built from api names, never from the English: renaming a field
// keeps the translations people wrote for it, and a field renamed and renamed
// back lands on the same words again. The words the app carries in itself are
// keyed by the web app, which knows them, and joined to this list on the
// screen that edits them.

// translationWord is one word the app can show in another language: the key
// it is asked with, and the English that is there now, which is what a
// translation is made from and what the screen shows beside it.
type translationWord struct {
	Key  string `json:"key"`
	Text string `json:"text"`
}

// translationWords is every such word, from the plugins installed and the
// objects set up. A word that is blank is left out: there is nothing to
// translate, and an empty description is not a hole in the language.
func (a *App) translationWords(ctx context.Context) (map[string]string, error) {
	out := map[string]string{}
	add := func(key, text string) {
		key = strings.TrimSpace(key)
		text = strings.TrimSpace(text)
		if key != "" && text != "" {
			out[key] = text
		}
	}
	installed, err := a.pluginInstaller().List(ctx)
	if err != nil {
		return out, err
	}
	for _, one := range installed {
		// A plugin someone removed keeps its records, not its words: its
		// screens and connections are gone from the app, so translating them
		// would be work nobody can see the result of.
		if !one.IsActive {
			continue
		}
		addPluginWords(add, one.Manifest)
	}
	schemas, err := store.Schemas(ctx, a.DB)
	if err != nil {
		return out, err
	}
	for _, schema := range schemas {
		addObjectWords(add, ctx, a.DB, schema)
	}
	return out, nil
}

// addPluginWords is one plugin's text: what it says it does, the services
// it reaches, the settings those services need, and the pages it draws.
func addPluginWords(add func(key, text string), m plugins.Manifest) {
	root := "plugin." + m.ID
	add(root+".description", m.Description)
	for _, screen := range m.Screens {
		add(root+".screen."+screen.ID+".title", screen.Title)
	}
	for _, connection := range m.Connections {
		connectionKey := root + ".connection." + connection.ID
		add(connectionKey+".label", connection.Label)
		for _, field := range connection.Fields {
			fieldKey := connectionKey + ".field." + field.Key
			add(fieldKey+".label", field.Label)
			add(fieldKey+".help", field.Help)
			// A choice's key is the value the plugin is given, so the
			// wording an administrator sees can change without changing
			// what the plugin is asked for.
			for _, option := range field.Options {
				add(fieldKey+".option."+option+".label", option)
			}
		}
	}
}

// addObjectWords is one object's text: how it is called, singular and plural,
// what it is for, and every field's label, help and choices.
func addObjectWords(add func(key, text string), ctx context.Context, d *db.DB, schema meta.ObjectSchema) {
	root := "object." + schema.APIName
	add(root+".label", schema.Label)
	add(root+".labelPlural", schema.LabelPlural)
	if schema.Description != nil {
		add(root+".description", *schema.Description)
	}
	for _, field := range schema.Fields {
		addFieldWords(add, root+".field."+field.APIName, field)
	}
	for _, rule := range schema.ValidationRules {
		// An inactive rule is not stopping anyone, so its message is not
		// something people read.
		if !rule.Active {
			continue
		}
		ruleKey := root + ".rule." + rule.APIName
		add(ruleKey+".label", rule.Label)
		add(ruleKey+".error", rule.ErrorMessage)
	}
	addLayoutWords(add, ctx, d, root, schema.APIName)
}

// addFieldWords is one field's text, and a repeating section's columns.
func addFieldWords(add func(key, text string), key string, field meta.FieldDef) {
	add(key+".label", field.Label)
	if field.HelpText != nil {
		add(key+".help", *field.HelpText)
	}
	// A lookup's other half is a word people read in a delete warning, so
	// it belongs to the field it sits on.
	if field.RelationshipName != nil {
		add(key+".relationship", *field.RelationshipName)
	}
	for _, choice := range field.PicklistValues {
		// A retired choice is no longer offered, so its label is not on a
		// screen anyone is reading.
		if !choice.Active {
			continue
		}
		add(key+".option."+choice.Value+".label", choice.Label)
	}
	// A repeating section's own fields sit under the section, so two sections
	// with a column called Name are two different words.
	for _, column := range field.Fields {
		addFieldWords(add, key+".field."+column.APIName, column)
	}
}

// addLayoutWords is the text of the layout people get when they open or
// edit this object: its section headings and its related lists. A section
// has no api name, so its place in the layout is its name: moving a heading
// down the page moves the translation written for it with it, which is the
// honest answer for a heading an administrator typed themselves.
func addLayoutWords(add func(key, text string), ctx context.Context, d *db.DB, root, objectAPIName string) {
	layout, err := store.DefaultLayout(ctx, d, objectAPIName)
	if err != nil || layout == nil {
		return
	}
	for i, section := range layout.Sections {
		add(root+".layout.section."+strconv.Itoa(i+1)+".label", section.Label)
	}
	for _, list := range layout.RelatedLists {
		add(root+".layout.related."+list.ChildObject+"."+list.ViaField+".label", list.Label)
	}
}
