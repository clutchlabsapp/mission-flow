package seed

import (
	"context"
	"slices"

	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/objects"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// relationships adds the Relationship object to an install from before it:
// the object and its layout, a Relationships list on Person's page, and the
// starter profiles' access to it, as a fresh install has them. An install
// without Person, or that already has an object named relationship, is left
// as it is.
func (s Seeder) relationships(ctx context.Context) error {
	person, err := store.Schema(ctx, s.DB, "person")
	if err != nil || person == nil {
		return err
	}
	if existing, err := store.Schema(ctx, s.DB, "relationship"); err != nil || existing != nil {
		return err
	}
	var schema meta.ObjectSchema
	for _, o := range Objects() {
		if o.APIName == "relationship" {
			schema = o
		}
	}
	layouts := Layouts()
	if err := store.SaveLayout(ctx, s.DB, "relationship", "relationship Layout", layouts["relationship"]); err != nil {
		return err
	}
	if err := (objects.Admin{DB: s.DB, Cipher: s.Cipher, Log: s.Log}).Create(ctx, schema); err != nil {
		return err
	}
	s.Log.Info("added starter object", "object", "relationship")
	if layout, err := store.DefaultLayout(ctx, s.DB, "person"); err != nil {
		return err
	} else if layout != nil {
		starter := layouts["person"].RelatedLists
		at := slices.IndexFunc(starter, func(r meta.RelatedList) bool { return r.ChildObject == "relationship" })
		layout.RelatedLists = slices.Insert(layout.RelatedLists, min(at, len(layout.RelatedLists)), starter[at])
		if err := store.SaveLayout(ctx, s.DB, "person", "person Layout", *layout); err != nil {
			return err
		}
	}
	profiles, err := store.Profiles(ctx, s.DB)
	if err != nil {
		return err
	}
	for _, starter := range Profiles() {
		for _, p := range profiles {
			if p.Name != starter.Name || p.Builtin != "" {
				continue
			}
			if _, has := p.Permissions.Objects["relationship"]; has {
				continue
			}
			if p.Permissions.Objects == nil {
				p.Permissions.Objects = map[string]meta.ObjectPermission{}
			}
			p.Permissions.Objects["relationship"] = starter.Permissions.Objects["relationship"]
			if err := store.SaveProfile(ctx, s.DB, &p); err != nil {
				return err
			}
		}
	}
	return nil
}
