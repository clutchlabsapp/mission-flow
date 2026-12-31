package store

import (
	"context"
	"slices"

	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
)

// DefaultPronouns are the choices when the Person object has no list of
// pronouns to take them from.
var DefaultPronouns = []string{"they/them", "she/her", "he/him", "she/they", "he/they"}

// Pronouns are the pronouns people can choose for themselves, and the one
// a new user starts with: the active choices and default of the Person
// picklist that uses the list of pronouns, which admins edit in Object
// Manager.
func Pronouns(ctx context.Context, d *db.DB) (choices []string, initial string, err error) {
	schema, err := Schema(ctx, d, "person")
	if err != nil {
		return nil, "", err
	}
	if schema != nil {
		at := slices.IndexFunc(schema.Fields, func(f meta.FieldDef) bool {
			return f.Type == meta.TypePicklist && f.ValueList != nil && *f.ValueList == meta.ValueListPronouns
		})
		if at >= 0 {
			field := schema.Fields[at]
			for _, v := range field.PicklistValues {
				if v.Active {
					choices = append(choices, v.Value)
				}
			}
			if len(choices) > 0 {
				if def, ok := field.DefaultValue.(string); ok && contains(choices, def) {
					initial = def
				}
				return choices, initial, nil
			}
		}
	}
	return DefaultPronouns, DefaultPronouns[0], nil
}
