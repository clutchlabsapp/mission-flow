package plugins

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/must"
)

// DeletePermission lets a plugin delete records in objects that are not its
// own. It names none: an administrator selects them, when installing it and
// at any time after.
const DeletePermission = "records.delete"

// deletableKey is the plugin_state key that keeps the selected objects, by
// their ids: an object deleted and made again under the same name is not
// selected. Plugin code cannot reach it: its keys all start kv. or viewer.
const deletableKey = "delete.objects"

// DeletableObject is an object an administrator may let a plugin delete
// records in, and whether they have.
type DeletableObject struct {
	APIName  string `json:"apiName"`
	Label    string `json:"label"`
	Selected bool   `json:"selected"`
	id       string
}

// AsksToDelete is whether the plugin wants to delete records beyond its own
// objects.
func (m Manifest) AsksToDelete() bool { return slices.Contains(m.Permissions, DeletePermission) }

// Deletable is every object in use but the plugin's own, by label, with the
// ones it may delete records in selected.
func (i Installer) Deletable(ctx context.Context, m Manifest) ([]DeletableObject, error) {
	selected, err := i.selections(ctx)
	if err != nil {
		return nil, err
	}
	all, err := i.objectsInUse(ctx)
	if err != nil {
		return nil, err
	}
	all = slices.DeleteFunc(all, func(o DeletableObject) bool { return m.owns(o.APIName) })
	for n := range all {
		all[n].Selected = slices.Contains(selected[m.ID], all[n].id)
	}
	slices.SortFunc(all, func(a, b DeletableObject) int {
		return strings.Compare(strings.ToLower(a.Label), strings.ToLower(b.Label))
	})
	return all, nil
}

// SetDeletable changes which objects an installed plugin may delete records
// in to the ones named, and returns the list as it now is.
func (i Installer) SetDeletable(ctx context.Context, pluginID string, names []string) (list []DeletableObject, err error) {
	err = i.together(ctx, func(i Installer) error {
		p, err := i.Find(ctx, pluginID)
		if err != nil {
			return err
		}
		if p == nil || !p.IsActive {
			return api.Fail(http.StatusNotFound, fmt.Sprintf("No plugin '%s' is installed", pluginID))
		}
		if !p.Manifest.AsksToDelete() {
			return api.BadRequest("%s doesn't ask to delete records", p.Name)
		}
		if err := i.saveDeletable(ctx, p.Manifest, names); err != nil {
			return err
		}
		list, err = i.Deletable(ctx, p.Manifest)
		return err
	})
	return list, err
}

// saveDeletable replaces the selection. With no names nothing is kept.
func (i Installer) saveDeletable(ctx context.Context, m Manifest, names []string) error {
	ids := []string{}
	if len(names) > 0 {
		all, err := i.Deletable(ctx, m)
		if err != nil {
			return err
		}
		for _, name := range names {
			n := slices.IndexFunc(all, func(o DeletableObject) bool { return o.APIName == name })
			if n < 0 {
				return api.BadRequest("There is no object '%s' to let the plugin delete records in", name)
			}
			ids = append(ids, all[n].id)
		}
	}
	if err := i.clearDeletable(ctx, m.ID); err != nil || len(ids) == 0 {
		return err
	}
	_, err := i.DB.Write.ExecContext(ctx, `INSERT INTO plugin_state (id, plugin_id, key, value, updated_at) VALUES ($1, $2, $3, $4, $5)`,
		i.DB.ID(db.NewID()), m.ID, deletableKey, string(must.Get(json.Marshal(ids))), i.DB.Time(time.Now()))
	return err
}

func (i Installer) clearDeletable(ctx context.Context, pluginID string) error {
	_, err := i.DB.Write.ExecContext(ctx, `DELETE FROM plugin_state WHERE plugin_id = $1 AND key = $2`, pluginID, deletableKey)
	return err
}

// selections are the ids of the objects selected for each plugin.
func (i Installer) selections(ctx context.Context) (map[string][]string, error) {
	type selection struct {
		plugin string
		ids    []string
	}
	rows, err := db.List(ctx, i.DB.Read, func(scan db.Scan) (s selection, err error) {
		var raw []byte
		if err := scan(&s.plugin, &raw); err != nil {
			return s, err
		}
		return s, json.Unmarshal(raw, &s.ids)
	}, `SELECT plugin_id, value FROM plugin_state WHERE key = $1`, deletableKey)
	selected := map[string][]string{}
	for _, row := range rows {
		selected[row.plugin] = row.ids
	}
	return selected, err
}

func (i Installer) objectsInUse(ctx context.Context) ([]DeletableObject, error) {
	return db.List(ctx, i.DB.Read, func(scan db.Scan) (o DeletableObject, err error) {
		var id db.NullID
		var raw []byte
		if err := scan(&id, &o.APIName, &raw); err != nil {
			return o, err
		}
		var schema struct {
			Label string `json:"label"`
		}
		o.id = id.ID
		err = json.Unmarshal(raw, &schema)
		o.Label = schema.Label
		return o, err
	}, `SELECT id, api_name, schema FROM object_definitions WHERE is_active = $1`, true)
}

// withDeletable adds to loaded plugins the objects each may delete in.
func (i Installer) withDeletable(ctx context.Context, all []*Loaded) error {
	for _, l := range all {
		if !l.Manifest.AsksToDelete() {
			continue
		}
		list, err := i.Deletable(ctx, l.Manifest)
		if err != nil {
			return err
		}
		for _, o := range list {
			if o.Selected {
				l.Deletable = append(l.Deletable, o.APIName)
			}
		}
	}
	return nil
}
