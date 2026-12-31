package seed

import (
	"context"

	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/objects"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// pronounsList moves an install from before the list of pronouns onto it:
// Person's Pronouns picklist is marked as the list people who sign in choose
// from. Its choices stay the admin's. A field an admin has made into
// something else is left as it is.
func (s Seeder) pronounsList(ctx context.Context) error {
	schema, err := store.Schema(ctx, s.DB, "person")
	if err != nil || schema == nil {
		return err
	}
	for i, f := range schema.Fields {
		if f.APIName == "pronouns" && f.Type == meta.TypePicklist && f.ValueList == nil {
			schema.Fields[i].ValueList = new(meta.ValueListPronouns)
			_, err := (objects.Admin{DB: s.DB, Cipher: s.Cipher, Log: s.Log}).Update(ctx, *schema)
			return err
		}
	}
	return nil
}
