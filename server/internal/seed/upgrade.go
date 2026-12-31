package seed

import (
	"context"
	"slices"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/objects"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// An upgrade adds starter fields that came after an install was seeded.
// Each runs once: a setting records that it ran, so a field an admin
// deletes afterwards stays deleted.
type upgrade struct {
	setting string
	object  string
	fields  []string
	// after is the layout field the new fields go after, if it is there.
	after string
	// run, when set, is the upgrade instead of adding fields.
	run func(s Seeder, ctx context.Context) error
}

var upgrades = []upgrade{
	{setting: "starter.pronouns", object: "person", fields: []string{"pronouns", "namePronunciation"}, after: "lastName"},
	{setting: "starter.preferredNames", object: "person", fields: []string{"preferredFirstName", "preferredLastName"}, after: "lastName"},
	{setting: "starter.birthday", object: "person", fields: []string{"birthday"}, after: "namePronunciation"},
	{setting: "starter.countryList", run: Seeder.countryList},
	{setting: "starter.alternateEmail", object: "person", fields: []string{"alternateEmail"}, after: "email"},
	{setting: "starter.pronounsList", run: Seeder.pronounsList},
	{setting: "starter.demographics", object: "person", fields: []string{"gender", "raceEthnicity"}, after: "birthday"},
	{setting: "starter.relationships", run: Seeder.relationships},
	{setting: "starter.birthdayRule", run: Seeder.birthdayRule},
}

// Upgrade adds to existing installs the starter fields they don't have yet.
// All of them or none: an install is never left with some added and the
// rest waiting on a start that may not come.
func (s Seeder) Upgrade(ctx context.Context) error {
	return s.DB.InTx(ctx, func(d *db.DB) error {
		s.DB = d
		for _, u := range upgrades {
			if err := s.upgrade(ctx, u); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s Seeder) upgrade(ctx context.Context, u upgrade) error {
	var done bool
	if _, _, found, err := store.Setting(ctx, s.DB, u.setting, &done); err != nil || found {
		return err
	}
	// Together: were the fields saved without the layout, the next start
	// would find the fields there and never add them to it.
	return s.DB.InTx(ctx, func(d *db.DB) error {
		s.DB = d
		work := s.addFields
		if u.run != nil {
			work = func(ctx context.Context, _ upgrade) error { return u.run(s, ctx) }
		}
		if err := work(ctx, u); err != nil {
			return err
		}
		return store.SaveSetting(ctx, d.Write, d, u.setting, true, nil, time.Now())
	})
}

func (s Seeder) addFields(ctx context.Context, u upgrade) error {
	schema, err := store.Schema(ctx, s.DB, u.object)
	if err != nil || schema == nil {
		return err
	}
	var starter meta.ObjectSchema
	for _, o := range Objects() {
		if o.APIName == u.object {
			starter = o
		}
	}
	var added []string
	for _, name := range u.fields {
		field, ok := starter.Field(name)
		if _, has := schema.Field(name); !ok || has {
			continue
		}
		schema.Fields = append(schema.Fields, field)
		added = append(added, name)
	}
	if len(added) == 0 {
		return nil
	}
	if _, err := (objects.Admin{DB: s.DB, Cipher: s.Cipher, Log: s.Log}).Update(ctx, *schema); err != nil {
		return err
	}
	s.Log.Info("added starter fields", "object", u.object, "fields", added)
	layout, err := store.DefaultLayout(ctx, s.DB, u.object)
	if err != nil || layout == nil || len(layout.Sections) == 0 {
		return err
	}
	refs := make([]meta.LayoutFieldRef, len(added))
	for i, name := range added {
		refs[i] = meta.LayoutFieldRef{FieldAPIName: name}
	}
	section, at := 0, len(layout.Sections[0].Fields)
	for i, sec := range layout.Sections {
		if j := slices.IndexFunc(sec.Fields, func(f meta.LayoutFieldRef) bool { return f.FieldAPIName == u.after }); j >= 0 {
			section, at = i, j+1
			break
		}
	}
	fields := layout.Sections[section].Fields
	layout.Sections[section].Fields = slices.Insert(fields, at, refs...)
	return store.SaveLayout(ctx, s.DB, u.object, u.object+" Layout", *layout)
}

// birthdayRule adds the starter rule that refuses a birthday in the future,
// when Person still has its Birthday field and no rule of that name.
func (s Seeder) birthdayRule(ctx context.Context) error {
	schema, err := store.Schema(ctx, s.DB, "person")
	if err != nil || schema == nil {
		return err
	}
	if _, ok := schema.Field("birthday"); !ok || slices.ContainsFunc(schema.ValidationRules, func(r meta.ValidationRule) bool { return r.APIName == "birthdayNotFuture" }) {
		return nil
	}
	for _, o := range Objects() {
		if o.APIName != "person" {
			continue
		}
		for _, rule := range o.ValidationRules {
			if rule.APIName == "birthdayNotFuture" {
				schema.ValidationRules = append(schema.ValidationRules, rule)
			}
		}
	}
	_, err = (objects.Admin{DB: s.DB, Cipher: s.Cipher, Log: s.Log}).Update(ctx, *schema)
	return err
}
