package plugins

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
)

// The plugin_state keys that keep the objects an administrator lets a
// plugin read or change records in, by id, as deletableKey does for
// deleting. Plugin code cannot reach them.
const (
	readableKey = "read.objects"
	writableKey = "write.objects"
)

var accessKeys = []string{readableKey, writableKey, deletableKey}

// ObjectAccess is what an administrator lets a plugin do with one object
// that isn't its own. Asked is what its manifest asks for, which it has
// whatever is selected here. Write includes read, and delete both.
type ObjectAccess struct {
	APIName string      `json:"apiName"`
	Label   string      `json:"label"`
	Read    bool        `json:"read"`
	Write   bool        `json:"write"`
	Delete  bool        `json:"delete"`
	Asked   AskedAccess `json:"asked"`
	id      string
}

// AskedAccess is what the manifest asks for on an object.
type AskedAccess struct {
	Read  bool `json:"read"`
	Write bool `json:"write"`
}

// Access is every object in use but the plugin's own, by label, with what
// the plugin may do in each.
func (i Installer) Access(ctx context.Context, m Manifest) ([]ObjectAccess, error) {
	selected := map[string]map[string][]string{}
	for _, key := range accessKeys {
		ids, err := i.selections(ctx, key)
		if err != nil {
			return nil, err
		}
		selected[key] = ids
	}
	all, err := i.objectsInUse(ctx)
	if err != nil {
		return nil, err
	}
	all = slices.DeleteFunc(all, func(o DeletableObject) bool { return m.owns(o.APIName) })
	out := make([]ObjectAccess, 0, len(all))
	for _, o := range all {
		has := func(key string) bool { return slices.Contains(selected[key][m.ID], o.id) }
		write := slices.Contains(m.Permissions, "records.write:"+o.APIName)
		out = append(out, ObjectAccess{APIName: o.APIName, Label: o.Label, id: o.id,
			// Deleting was kept alone before reading and changing were.
			Read:   has(readableKey) || has(writableKey) || has(deletableKey),
			Write:  has(writableKey) || has(deletableKey),
			Delete: has(deletableKey),
			Asked:  AskedAccess{Read: write || slices.Contains(m.Permissions, "records.read:"+o.APIName), Write: write}})
	}
	slices.SortFunc(out, func(a, b ObjectAccess) int {
		return strings.Compare(strings.ToLower(a.Label), strings.ToLower(b.Label))
	})
	return out, nil
}

// SetAccess replaces what an installed plugin may do in others' objects
// with what is given, and returns the list as it now is. Objects left out
// lose what they had.
func (i Installer) SetAccess(ctx context.Context, pluginID string, given []ObjectAccess) (list []ObjectAccess, err error) {
	err = i.together(ctx, func(i Installer) error {
		p, err := i.Find(ctx, pluginID)
		if err != nil {
			return err
		}
		if p == nil || !p.IsActive {
			return api.Fail(http.StatusNotFound, fmt.Sprintf("No plugin '%s' is installed", pluginID))
		}
		all, err := i.Access(ctx, p.Manifest)
		if err != nil {
			return err
		}
		ids := map[string][]string{}
		for _, g := range given {
			n := slices.IndexFunc(all, func(o ObjectAccess) bool { return o.APIName == g.APIName })
			if n < 0 {
				return api.BadRequest("There is no object '%s' to give the plugin access to", g.APIName)
			}
			id := all[n].id
			if g.Read || g.Write || g.Delete {
				ids[readableKey] = append(ids[readableKey], id)
			}
			if g.Write || g.Delete {
				ids[writableKey] = append(ids[writableKey], id)
			}
			if g.Delete {
				ids[deletableKey] = append(ids[deletableKey], id)
			}
		}
		for _, key := range accessKeys {
			if err := i.saveSelection(ctx, p.PluginID, key, ids[key]); err != nil {
				return err
			}
		}
		list, err = i.Access(ctx, p.Manifest)
		return err
	})
	return list, err
}

// withAccess adds to loaded plugins the objects each may use beyond what
// its manifest asks for.
func (i Installer) withAccess(ctx context.Context, all []*Loaded) error {
	for _, l := range all {
		list, err := i.Access(ctx, l.Manifest)
		if err != nil {
			return err
		}
		for _, o := range list {
			if o.Read {
				l.Readable = append(l.Readable, o.APIName)
			}
			if o.Write {
				l.Writable = append(l.Writable, o.APIName)
			}
			if o.Delete {
				l.Deletable = append(l.Deletable, o.APIName)
			}
		}
	}
	return nil
}
