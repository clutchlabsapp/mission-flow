package plugins

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/must"
	"github.com/clutchlabsapp/mission-flow/server/internal/objects"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// Installed is a plugin as this organization installed it.
type Installed struct {
	ID            string   `json:"id"`
	PluginID      string   `json:"pluginId"`
	Name          string   `json:"name"`
	Version       string   `json:"version"`
	RepositoryURL string   `json:"repositoryUrl"`
	Tag           string   `json:"tag"`
	Commit        string   `json:"commit"`
	Manifest      Manifest `json:"manifest"`
	Objects       []string `json:"objects"`
	IsActive      bool     `json:"isActive"`
	// Enabled is turned on: its hooks, screens and payments run. An
	// installed plugin that is off keeps its records and saved keys.
	Enabled bool `json:"enabled"`
	// BuiltIn comes with MissionFlow: it can be turned off, not removed.
	BuiltIn     bool       `json:"builtIn"`
	InstalledBy *string    `json:"installedBy,omitempty"`
	CreatedAt   *time.Time `json:"createdAt,omitempty"`
	UpdatedAt   *time.Time `json:"updatedAt,omitempty"`
	// shipped is its objects as its release defined them; nil when it was
	// installed before that was kept.
	shipped []meta.ObjectSchema
}

// PlannedObject is one object a plugin would add.
type PlannedObject struct {
	APIName    string `json:"apiName"`
	Label      string `json:"label"`
	FieldCount int    `json:"fieldCount"`
	// Restored is an object a removed copy of the plugin left behind, which
	// comes back with its records.
	Restored bool `json:"restored"`
	// Updated is an object already here, from the release before.
	Updated bool `json:"updated"`
	// schema is the object as it will be saved, with what the
	// administrators added to it; shipped is as the release has it.
	schema, shipped meta.ObjectSchema
}

// Plan is what installing a release would do, checked in full before
// anything changes.
type Plan struct {
	Release Release
	Objects []PlannedObject
	// Reinstall is a plugin that was installed before and removed.
	Reinstall bool
	// Update is a newer release of a plugin that is installed, From the
	// release before.
	Update bool
	From   string
	// Enabled installs it turned on. An update leaves that as it was.
	Enabled bool
	// Changes are what it does to objects already here, and Problems what
	// stops it until someone deals with them.
	Changes  []Change
	Problems []Problem
	// AsksToDelete is a release that newly asks to delete records, so the
	// administrator selects the objects it may; DeleteIn are the ones they
	// did.
	AsksToDelete bool
	DeleteIn     []string
	// dropped are the objects the release no longer has.
	dropped []string
}

// Installer installs and removes plugins.
type Installer struct {
	DB      *db.DB
	Objects objects.Admin
}

const pluginColumns = `id, plugin_id, name, version, repository_url, tag, commit_hash, manifest, objects, is_active,
	is_enabled, installed_by, created_at, updated_at, shipped`

func (i Installer) scan(scan db.Scan) (Installed, error) {
	var (
		p                 Installed
		id, installedBy   db.NullID
		manifest, objects []byte
		shipped           []byte
		created, updated  db.NullTime
	)
	err := scan(&id, &p.PluginID, &p.Name, &p.Version, &p.RepositoryURL, &p.Tag, &p.Commit, &manifest, &objects,
		&p.IsActive, &p.Enabled, &installedBy, &created, &updated, &shipped)
	if err != nil {
		return p, err
	}
	p.ID, p.InstalledBy, p.CreatedAt, p.UpdatedAt = id.ID, installedBy.Ptr(), created.Ptr(), updated.Ptr()
	p.BuiltIn = strings.HasPrefix(p.RepositoryURL, BuiltinScheme)
	if err := json.Unmarshal(manifest, &p.Manifest); err != nil {
		return p, err
	}
	if err := json.Unmarshal(objects, &p.Objects); err != nil {
		return p, err
	}
	if shipped != nil {
		if err := json.Unmarshal(shipped, &p.shipped); err != nil {
			return p, err
		}
	}
	if p.Objects == nil { // a plugin with none was saved as null
		p.Objects = []string{}
	}
	return p, nil
}

// List is every plugin installed, removed ones too, by name.
func (i Installer) List(ctx context.Context) ([]Installed, error) {
	return db.List(ctx, i.DB.Read, i.scan, `SELECT `+pluginColumns+` FROM plugins ORDER BY name`)
}

// Find is an installed plugin by its id, or nil.
func (i Installer) Find(ctx context.Context, pluginID string) (*Installed, error) {
	return db.One(ctx, i.DB.Read, i.scan, `SELECT `+pluginColumns+` FROM plugins WHERE plugin_id = $1`, pluginID)
}

// Plan checks a release against this organization: its objects must be
// well formed, carry the plugin's prefix, and not clash with objects that
// are already here.
func (i Installer) Plan(ctx context.Context, release Release) (Plan, error) {
	// Not nil, which would reach the page as null: a plugin may add no objects.
	plan := Plan{Release: release, Objects: []PlannedObject{}, Changes: []Change{}, Problems: []Problem{}}
	m := release.Manifest
	previous, err := i.Find(ctx, m.ID)
	if err != nil {
		return plan, err
	}
	plan.AsksToDelete = m.AsksToDelete() && (previous == nil || !previous.IsActive || !previous.Manifest.AsksToDelete())
	if previous != nil {
		if previous.IsActive {
			if previous.RepositoryURL != release.URL || !Newer(release.Tag, previous.Tag) {
				return plan, conflict("%s is already installed", previous.Name)
			}
			plan.Update, plan.From, plan.Enabled = true, previous.Tag, previous.Enabled
			return i.planUpdate(ctx, plan, *previous)
		}
		if previous.RepositoryURL != release.URL {
			return plan, conflict("A plugin with the id '%s' was installed before from %s. Only that repository can install it again",
				m.ID, previous.RepositoryURL)
		}
		plan.Reinstall = true
		return i.planUpdate(ctx, plan, *previous)
	}
	wanted, err := parseObjects(release)
	if err != nil {
		return plan, err
	}
	saved, err := i.savedNames(ctx)
	if err != nil {
		return plan, err
	}
	active, err := store.Schemas(ctx, i.DB)
	if err != nil {
		return plan, err
	}
	for _, schema := range wanted {
		planned := PlannedObject{APIName: schema.APIName, Label: schema.Label, FieldCount: len(schema.Fields), schema: schema, shipped: schema}
		if saved[schema.APIName] {
			return plan, conflict("An object named '%s' already exists", schema.APIName)
		}
		// It may look up objects already here and the plugin's own objects
		// planned before it.
		others := slices.Clone(active)
		for _, p := range plan.Objects {
			others = append(others, p.schema)
		}
		if err := objects.Validate(schema, nil, others); err != nil {
			return plan, api.BadRequest("%s: %s", schema.APIName, reason(err))
		}
		plan.Objects = append(plan.Objects, planned)
	}
	return plan, nil
}

// savedNames is every object here, in use or not.
func (i Installer) savedNames(ctx context.Context) (map[string]bool, error) {
	saved, err := i.Objects.List(ctx)
	if err != nil {
		return nil, err
	}
	names := map[string]bool{}
	for _, s := range saved {
		names[s.APIName] = true
	}
	return names, nil
}

// parseObjects reads a release's object files, in an order where each
// object comes after the plugin's objects it looks up.
func parseObjects(release Release) ([]meta.ObjectSchema, error) {
	m := release.Manifest
	var parsed []meta.ObjectSchema
	for _, file := range m.Setup.Objects {
		var schema meta.ObjectSchema
		if err := json.Unmarshal(release.Files[file], &schema); err != nil {
			return nil, api.BadRequest("%s is not a valid object: %v", file, err)
		}
		if err := m.CheckObject(schema); err != nil {
			return nil, err
		}
		if slices.ContainsFunc(parsed, func(s meta.ObjectSchema) bool { return s.APIName == schema.APIName }) {
			return nil, api.BadRequest("The object '%s' is defined twice", schema.APIName)
		}
		parsed = append(parsed, schema)
	}
	var ordered []meta.ObjectSchema
	placed := map[string]bool{}
	for len(ordered) < len(parsed) {
		progress := false
		for _, schema := range parsed {
			if placed[schema.APIName] || !lookupsPlaced(schema, m.Prefix(), placed) {
				continue
			}
			ordered, placed[schema.APIName], progress = append(ordered, schema), true, true
		}
		if !progress {
			return nil, api.BadRequest("The plugin's objects look each other up in a circle")
		}
	}
	return ordered, nil
}

// lookupsPlaced: every other plugin object the schema looks up is placed.
func lookupsPlaced(schema meta.ObjectSchema, prefix string, placed map[string]bool) bool {
	for _, field := range schema.ReferenceFields() {
		if field.ReferenceTo == nil {
			continue
		}
		target := *field.ReferenceTo
		if target != schema.APIName && len(target) > len(prefix) && target[:len(prefix)] == prefix && !placed[target] {
			return false
		}
	}
	return true
}

// together runs an action's saves as one, all kept or none.
func (i Installer) together(ctx context.Context, action func(i Installer) error) error {
	return i.DB.InTx(ctx, func(d *db.DB) error {
		inside := i
		inside.DB, inside.Objects.DB = d, d
		return action(inside)
	})
}

// Install carries out a plan. If any part fails, nothing is added.
func (i Installer) Install(ctx context.Context, plan Plan, installedBy *string) (p Installed, err error) {
	err = i.together(ctx, func(i Installer) error {
		if plan.Update || plan.Reinstall {
			// Checked again now nothing else can change: a record or a
			// custom field may be new since the plan was shown.
			enabled, deleteIn := plan.Enabled, plan.DeleteIn
			if plan, err = i.Plan(ctx, plan.Release); err != nil {
				return err
			}
			plan.DeleteIn = deleteIn
			if !plan.Update {
				plan.Enabled = enabled
			}
			if len(plan.Problems) > 0 {
				return api.Fail(http.StatusConflict, fmt.Sprintf("%s can't be installed yet: %s", plan.Release.Manifest.Name, plan.Problems[0].Message))
			}
		}
		p, err = i.install(ctx, plan, installedBy)
		return err
	})
	return p, err
}

func (i Installer) install(ctx context.Context, plan Plan, installedBy *string) (Installed, error) {
	done, shipped := []string{}, []meta.ObjectSchema{}
	for _, planned := range plan.Objects {
		var err error
		switch {
		case planned.Restored:
			_, err = i.Objects.RestoreFromPlugin(ctx, planned.schema)
		case planned.Updated:
			_, err = i.Objects.UpdateFromPlugin(ctx, planned.schema)
		default:
			err = i.Objects.Create(ctx, planned.schema)
		}
		if err != nil {
			return Installed{}, fmt.Errorf("%s: %w", planned.APIName, err)
		}
		done, shipped = append(done, planned.APIName), append(shipped, planned.shipped)
	}
	for _, name := range slices.Backward(plan.dropped) {
		if _, err := i.Objects.Erase(ctx, name); err != nil && !api.IsNotFound(err) {
			return Installed{}, fmt.Errorf("%s: %w", name, err)
		}
	}
	r := plan.Release
	p := Installed{PluginID: r.Manifest.ID, Name: r.Manifest.Name, Version: r.Manifest.Version, RepositoryURL: r.URL,
		Tag: r.Tag, Commit: r.Commit, Manifest: r.Manifest, Objects: done, IsActive: true, Enabled: plan.Enabled, InstalledBy: installedBy, shipped: shipped}
	manifest := must.Get(json.Marshal(p.Manifest))
	names := must.Get(json.Marshal(p.Objects))
	asShipped := string(must.Get(json.Marshal(shipped)))
	now := time.Now()
	p.UpdatedAt = &now
	previous, err := i.Find(ctx, p.PluginID)
	if err != nil {
		return p, err
	}
	if previous != nil {
		if p.ID, p.CreatedAt = previous.ID, previous.CreatedAt; plan.Update {
			installedBy, p.InstalledBy = previous.InstalledBy, previous.InstalledBy
		}
		_, err = i.DB.Write.ExecContext(ctx, `UPDATE plugins SET name = $2, version = $3, tag = $4, commit_hash = $5,
			manifest = $6, objects = $7, is_active = $8, is_enabled = $9, installed_by = $10, updated_at = $11, shipped = $12 WHERE plugin_id = $1`,
			p.PluginID, p.Name, p.Version, p.Tag, p.Commit, string(manifest), string(names), true, p.Enabled,
			i.DB.OptionalID(installedBy), i.DB.Time(now), asShipped)
	} else {
		p.ID, p.CreatedAt = db.NewID(), &now
		_, err = i.DB.Write.ExecContext(ctx, `INSERT INTO plugins (`+pluginColumns+`)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $13, $14)`,
			i.DB.ID(p.ID), p.PluginID, p.Name, p.Version, p.RepositoryURL, p.Tag, p.Commit, string(manifest), string(names),
			true, p.Enabled, i.DB.OptionalID(installedBy), i.DB.Time(now), asShipped)
	}
	if err != nil {
		return p, err
	}
	// An update that could delete before keeps the objects selected then.
	if plan.AsksToDelete {
		err = i.saveDeletable(ctx, r.Manifest, plan.DeleteIn)
	} else if len(plan.DeleteIn) > 0 {
		err = api.BadRequest("%s doesn't newly ask to delete records, so no objects can be selected for it here", p.Name)
	}
	if err != nil {
		return p, err
	}
	return p, i.saveCode(ctx, r.Manifest, r.Code, plan.Update)
}

// SetEnabled turns an installed plugin on or off.
func (i Installer) SetEnabled(ctx context.Context, pluginID string, on bool) (Installed, error) {
	p, err := i.Find(ctx, pluginID)
	if err != nil {
		return Installed{}, err
	}
	if p == nil || !p.IsActive {
		return Installed{}, api.Fail(http.StatusNotFound, fmt.Sprintf("No plugin '%s' is installed", pluginID))
	}
	now := time.Now()
	tx, err := i.DB.Write.BeginTx(ctx, nil)
	if err != nil {
		return *p, err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `UPDATE plugins SET is_enabled = $1, updated_at = $2 WHERE plugin_id = $3`,
		on, i.DB.Time(now), pluginID); err != nil {
		return *p, err
	}
	// Turned on, it hears of changes from now: not those while it was off.
	if on && !p.Enabled {
		if err := i.startEvents(ctx, tx, pluginID); err != nil {
			return *p, err
		}
	}
	if err := tx.Commit(); err != nil {
		return *p, err
	}
	p.Enabled, p.UpdatedAt = on, &now
	return *p, nil
}

// Remove takes a plugin away, in one of two ways. Hiding deactivates its
// objects and keeps their records, so installing it again brings them back.
// Erasing deletes its objects and every record in them for good, and forgets
// the plugin; a hidden plugin can be erased later. Either way, an object of
// the organization's own that looks up one of the plugin's objects stops it.
// It returns how many records were erased.
func (i Installer) Remove(ctx context.Context, pluginID string, erase bool) (p Installed, erased int, err error) {
	err = i.together(ctx, func(i Installer) error {
		p, erased, err = i.remove(ctx, pluginID, erase)
		return err
	})
	if err != nil {
		return p, 0, err
	}
	return p, erased, nil
}

func (i Installer) remove(ctx context.Context, pluginID string, erase bool) (Installed, int, error) {
	p, err := i.Find(ctx, pluginID)
	if err != nil {
		return Installed{}, 0, err
	}
	if p == nil || (!p.IsActive && !erase) {
		return Installed{}, 0, api.Fail(http.StatusNotFound, fmt.Sprintf("No plugin '%s' is installed", pluginID))
	}
	if p.BuiltIn {
		return *p, 0, api.Fail(http.StatusConflict, p.Name+" comes with MissionFlow, so it can't be removed. Turn it off instead")
	}
	// Hiding only minds active objects; erasing minds hidden ones too.
	query := `SELECT schema FROM object_definitions WHERE is_active = $1`
	args := []any{true}
	if erase {
		query, args = `SELECT schema FROM object_definitions`, nil
	}
	others, err := db.List(ctx, i.DB.Read, db.ScanJSON[meta.ObjectSchema], query, args...)
	if err != nil {
		return *p, 0, err
	}
	for _, schema := range others {
		if slices.Contains(p.Objects, schema.APIName) {
			continue
		}
		for _, field := range schema.ReferenceFields() {
			if field.ReferenceTo != nil && slices.Contains(p.Objects, *field.ReferenceTo) {
				return *p, 0, conflict("%s looks up %s, which this plugin added. Remove that field first",
					schema.Label, *field.ReferenceTo)
			}
		}
	}
	// Its connections' keys go however it is removed: installing it again
	// means an administrator entering them again.
	if _, err := i.DB.Write.ExecContext(ctx, `DELETE FROM plugin_connections WHERE plugin_id = $1`, pluginID); err != nil {
		return *p, 0, err
	}
	if err := store.DeleteSignInSettings(ctx, i.DB, pluginID); err != nil {
		return *p, 0, err
	}
	// Its endpoints go back to off, so installing it again opens none.
	if _, err := i.DB.Write.ExecContext(ctx, `DELETE FROM plugin_state WHERE plugin_id = $1 AND SUBSTR(key, 1, $2) = $3`,
		pluginID, len(EndpointKeys), EndpointKeys); err != nil {
		return *p, 0, err
	}
	// Its pages close and give their addresses back.
	if err := i.dropPages(ctx, pluginID, nil); err != nil {
		return *p, 0, err
	}
	// Nor may it use anyone's objects until someone selects them again.
	if err := i.clearAccess(ctx, pluginID); err != nil {
		return *p, 0, err
	}
	if !erase {
		if err := i.deactivate(ctx, p.Objects); err != nil {
			return *p, 0, err
		}
		_, err = i.DB.Write.ExecContext(ctx, `UPDATE plugins SET is_active = $1, updated_at = $2 WHERE plugin_id = $3`,
			false, i.DB.Time(time.Now()), pluginID)
		p.IsActive = false
		return *p, 0, err
	}
	erased := 0
	for _, name := range slices.Backward(p.Objects) {
		if _, err := i.Objects.Find(ctx, name); api.IsNotFound(err) {
			continue // already gone
		} else if err != nil {
			return *p, erased, err
		}
		n, err := i.Objects.Erase(ctx, name)
		erased += n
		if err != nil {
			return *p, erased, err
		}
	}
	if err := i.forget(ctx, pluginID); err != nil {
		return *p, erased, err
	}
	_, err = i.DB.Write.ExecContext(ctx, `DELETE FROM plugins WHERE plugin_id = $1`, pluginID)
	p.IsActive = false
	return *p, erased, err
}

// deactivate takes objects away, the last added first, so an object goes
// before the objects it looks up. One already inactive is skipped.
func (i Installer) deactivate(ctx context.Context, names []string) error {
	for _, name := range slices.Backward(names) {
		found, err := i.Objects.Find(ctx, name)
		if api.IsNotFound(err) || (err == nil && !found.IsActive) {
			continue
		}
		if err != nil {
			return err
		}
		if err := i.Objects.Deactivate(ctx, name); err != nil {
			return err
		}
	}
	return nil
}

func conflict(format string, args ...any) error {
	return api.Fail(http.StatusConflict, fmt.Sprintf(format, args...))
}

// reason is an error's message without its status.
func reason(err error) string {
	var abort api.Abort
	if errors.As(err, &abort) {
		return abort.Reason
	}
	return err.Error()
}

// dropPages turns off the plugin's pages that aren't among those kept.
func (i Installer) dropPages(ctx context.Context, pluginID string, kept []Page) error {
	query, args := `DELETE FROM site_pages WHERE plugin_id = $1`, []any{pluginID}
	for _, page := range kept {
		args = append(args, page.ID)
		if len(args) == 2 {
			query += ` AND page_id NOT IN (`
		} else {
			query += `, `
		}
		query += fmt.Sprintf("$%d", len(args))
	}
	if len(kept) > 0 {
		query += `)`
	}
	_, err := i.DB.Write.ExecContext(ctx, query, args...)
	return err
}
