package seed

import (
	"context"
	"errors"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/objects"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// countryAliases are other ways an address names a country, for the values
// typed before Country became a list.
var countryAliases = map[string]string{
	"usa": "US", "u.s.": "US", "u.s.a.": "US", "united states of america": "US", "america": "US",
	"uk": "GB", "u.k.": "GB", "great britain": "GB", "britain": "GB",
}

// countryList moves an install from before the country list onto it: Group's
// Country becomes the picklist of country codes, with each typed country it
// can name rewritten as its code, and State / Region offers that country's
// states. A value it can't name is kept as typed, which the picklist allows.
// A field an admin has made into something else is left as it is.
func (s Seeder) countryList(ctx context.Context) error {
	schema, err := store.Schema(ctx, s.DB, "group")
	if err != nil || schema == nil {
		return err
	}
	var starter meta.ObjectSchema
	for _, o := range Objects() {
		if o.APIName == "group" {
			starter = o
		}
	}
	list, _ := starter.Field("country")
	at := -1
	for i, f := range schema.Fields {
		if f.APIName == "country" && f.Type == meta.TypeText && !f.Encrypted {
			at = i
		}
	}
	if at < 0 {
		return nil
	}
	// The admin's own label, help and rules stay; the list is the starter's.
	country := schema.Fields[at]
	country.Type, country.MaxLength = meta.TypePicklist, nil
	country.PicklistValues, country.RestrictedPicklist, country.ValueList = list.PicklistValues, list.RestrictedPicklist, list.ValueList
	if country.HelpText == nil {
		country.HelpText = list.HelpText
	}
	schema.Fields[at] = country
	for i, f := range schema.Fields {
		if f.APIName == "state" && f.Type == meta.TypeText && f.ValueList == nil && !f.Encrypted {
			schema.Fields[i].ValueList = new(meta.ValueListSubdivisions)
		}
	}
	codes := map[string]string{}
	for _, choice := range list.PicklistValues {
		codes[strings.ToLower(choice.Value)] = choice.Value
		codes[strings.ToLower(choice.Label)] = choice.Value
	}
	for alias, code := range countryAliases {
		codes[alias] = code
	}
	admin := objects.Admin{DB: s.DB, Cipher: s.Cipher, Log: s.Log}
	err = s.DB.InTx(ctx, func(d *db.DB) error {
		admin.DB = d
		// Converting, as a plugin's new release would: every typed value fits
		// a picklist that isn't limited to its list.
		if _, err := admin.UpdateFromPlugin(ctx, *schema); err != nil {
			return err
		}
		changed, err := admin.RewriteValues(ctx, "group", "country", func(value any) any {
			if text, ok := value.(string); ok {
				if code, ok := codes[strings.ToLower(strings.TrimSpace(text))]; ok {
					return code
				}
			}
			return value
		})
		if err == nil {
			s.Log.Info("moved Group's Country onto the list of countries", "records", changed)
		}
		return err
	})
	// Something else of the admin's stands in the way, such as a formula
	// that reads Country as text. Their fields stay as they were.
	var refused api.Abort
	if errors.As(err, &refused) {
		s.Log.Warn("left Group's Country and State as typed text", "reason", refused.Reason)
		return nil
	}
	return err
}
