package objects

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"reflect"
	"sort"
	"strings"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/cipher"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/must"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
	"github.com/clutchlabsapp/mission-flow/server/internal/startup"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// Admin defines objects. Saving a definition is what creating an object
// means: no table is made, the definition simply changes.
type Admin struct {
	DB     *db.DB
	Cipher *cipher.Cipher
	Log    *slog.Logger
}

// Summary is one object on the admin list.
type Summary struct {
	APIName     string `json:"apiName"`
	Label       string `json:"label"`
	LabelPlural string `json:"labelPlural"`
	FieldCount  int    `json:"fieldCount"`
	RecordCount int    `json:"recordCount"`
	IsActive    bool   `json:"isActive"`
}

// Definition is a saved object, active or not.
type Definition struct {
	Schema   meta.ObjectSchema
	IsActive bool
}

// List is every object, inactive ones too, with its live record count.
func (a Admin) List(ctx context.Context) ([]Summary, error) {
	rows, err := a.DB.Read.QueryContext(ctx, `SELECT o.schema, o.is_active,
		(SELECT COUNT(*) FROM records r WHERE r.object_api_name = o.api_name AND r.deleted_at IS NULL)
		FROM object_definitions o ORDER BY o.api_name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []Summary{}
	for rows.Next() {
		var raw []byte
		var row Summary
		var schema meta.ObjectSchema
		if err := rows.Scan(&raw, &row.IsActive, &row.RecordCount); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(raw, &schema); err != nil {
			return nil, err
		}
		row.APIName, row.Label, row.LabelPlural, row.FieldCount = schema.APIName, schema.Label, schema.LabelPlural, len(schema.Fields)
		list = append(list, row)
	}
	return list, rows.Err()
}

// Find is an object's definition, or a 404.
func (a Admin) Find(ctx context.Context, apiName string) (Definition, error) {
	var raw []byte
	var found Definition
	err := a.DB.Read.QueryRowContext(ctx, `SELECT schema, is_active FROM object_definitions WHERE api_name = $1`, apiName).
		Scan(&raw, &found.IsActive)
	if errors.Is(err, sql.ErrNoRows) {
		return Definition{}, api.Fail(http.StatusNotFound, fmt.Sprintf("Unknown object '%s'", apiName))
	}
	if err != nil {
		return Definition{}, err
	}
	return found, json.Unmarshal(raw, &found.Schema)
}

// others are the active objects other than this one.
func (a Admin) others(ctx context.Context, apiName string) ([]meta.ObjectSchema, error) {
	all, err := store.Schemas(ctx, a.DB)
	if err != nil {
		return nil, err
	}
	var others []meta.ObjectSchema
	for _, schema := range all {
		if schema.APIName != apiName {
			others = append(others, schema)
		}
	}
	return others, nil
}

// Create saves a new object, with its indexes, search entries and default
// view.
func (a Admin) Create(ctx context.Context, schema meta.ObjectSchema) error {
	return a.together(ctx, func(a Admin) error { return a.create(ctx, schema) })
}

// together runs an action's saves as one, all kept or none.
func (a Admin) together(ctx context.Context, action func(a Admin) error) error {
	return a.DB.InTx(ctx, func(d *db.DB) error {
		return action(Admin{DB: d, Cipher: a.Cipher, Log: a.Log})
	})
}

func (a Admin) create(ctx context.Context, schema meta.ObjectSchema) error {
	others, err := a.others(ctx, schema.APIName)
	if err != nil {
		return err
	}
	schema = FillRollupTypes(schema, others)
	if err := Validate(schema, nil, others); err != nil {
		return err
	}
	if err := a.checkAccessGroups(ctx, &schema); err != nil {
		return err
	}
	if err := a.requireKey(ctx, schema); err != nil {
		return err
	}
	if _, err := a.Find(ctx, schema.APIName); err == nil {
		return api.Fail(http.StatusConflict, fmt.Sprintf("An object named '%s' already exists", schema.APIName))
	} else if !api.IsNotFound(err) {
		return err
	}
	encoded := must.Get(json.Marshal(schema))
	now := a.DB.Time(time.Now())
	if _, err := a.DB.Write.ExecContext(ctx, `INSERT INTO object_definitions (id, api_name, schema, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $5)`, a.DB.ID(db.NewID()), schema.APIName, string(encoded), true, now); err != nil {
		return err
	}
	if err := a.listOnParents(ctx, nil, schema); err != nil {
		return err
	}
	if err := records.QueueRecount(ctx, a.DB, schema.APIName, ChangedRollups(nil, schema)); err != nil {
		return err
	}
	return a.afterSave(ctx, schema)
}

// Update saves a changed object. A field left out is deleted: its values go
// from every record, and it is refused while anything still uses the field.
// A field switched to encrypted, or back, has its stored values converted.
// Both happen in the same transaction as the schema, so the two never
// disagree about what is stored. It returns what changed, for the audit log.
func (a Admin) Update(ctx context.Context, schema meta.ObjectSchema) (changed map[string]any, err error) {
	err = a.together(ctx, func(a Admin) error {
		changed, err = a.update(ctx, schema, false)
		return err
	})
	return changed, err
}

// UpdateFromPlugin saves an object as a plugin's new release defines it,
// also converting fields whose type changed. What uses its fields is for
// the plugin's update to check first, with all its objects in view.
func (a Admin) UpdateFromPlugin(ctx context.Context, schema meta.ObjectSchema) (changed map[string]any, err error) {
	err = a.together(ctx, func(a Admin) error {
		changed, err = a.update(ctx, schema, true)
		return err
	})
	return changed, err
}

func (a Admin) update(ctx context.Context, schema meta.ObjectSchema, fromPlugin bool) (map[string]any, error) {
	found, err := a.Find(ctx, schema.APIName)
	if err != nil {
		return nil, err
	}
	previous := found.Schema
	others, err := a.others(ctx, schema.APIName)
	if err != nil {
		return nil, err
	}
	schema = FillRollupTypes(schema, others)
	was := previous
	if fromPlugin {
		was = Converted(previous, schema)
	}
	if err := Validate(schema, &was, others); err != nil {
		return nil, err
	}
	deleted := DeletedFields(previous, schema)
	if !fromPlugin {
		graph := graphWith(others, nil, schema)
		for _, field := range deleted {
			if err := a.refuseIfUsed(ctx, previous, field, graph); err != nil {
				return nil, err
			}
		}
	}
	if err := a.checkAccessGroups(ctx, &schema); err != nil {
		return nil, err
	}
	if err := a.requireKey(ctx, schema); err != nil {
		return nil, err
	}
	wasEncrypted, isEncrypted := encryptedNames(previous), encryptedNames(schema)
	var toEncrypt, toDecrypt []string
	for name := range isEncrypted {
		if !wasEncrypted[name] {
			toEncrypt = append(toEncrypt, name)
		}
	}
	for name := range wasEncrypted {
		if _, kept := schema.Field(name); kept && !isEncrypted[name] {
			toDecrypt = append(toDecrypt, name)
		}
	}
	sort.Strings(toEncrypt)
	sort.Strings(toDecrypt)
	if err := a.refuseIfViewsUse(ctx, schema, toEncrypt); err != nil {
		return nil, err
	}
	encoded := must.Get(json.Marshal(schema))
	tx, err := a.DB.Write.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `UPDATE object_definitions SET schema = $1, updated_at = $2 WHERE api_name = $3`,
		string(encoded), a.DB.Time(time.Now()), schema.APIName); err != nil {
		return nil, err
	}
	engine := Encryption{DB: tx, Flavor: a.DB.Flavor, Cipher: a.Cipher}
	rows, err := engine.reshape(ctx, schema.APIName, a.changesTo(engine, previous, schema, toEncrypt, toDecrypt, fromPlugin))
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	if rows > 0 {
		a.Log.Info("stored values changed", "object", schema.APIName, "encrypted", toEncrypt, "decrypted", toDecrypt,
			"deleted", len(deleted), "rows", rows)
	}
	before := graphWith(others, nil, previous)
	for _, field := range deleted {
		if err := a.follow(ctx, schema.APIName, field.APIName, "", before); err != nil {
			return nil, err
		}
		if err := a.moveCounter(ctx, schema.APIName, field.APIName, ""); err != nil {
			return nil, err
		}
		if field.Type == meta.TypeRollup {
			if err := records.MoveRollup(ctx, a.DB, schema.APIName, field.APIName, ""); err != nil {
				return nil, err
			}
		}
	}
	if err := a.listOnParents(ctx, &previous, schema); err != nil {
		return nil, err
	}
	if err := records.QueueRecount(ctx, a.DB, schema.APIName, ChangedRollups(&previous, schema)); err != nil {
		return nil, err
	}
	return Diff(previous, schema), a.afterSave(ctx, schema)
}

// changesTo is what saving a new definition does to the values stored under
// the old one.
func (a Admin) changesTo(engine Encryption, previous, schema meta.ObjectSchema, toEncrypt, toDecrypt []string, fromPlugin bool) map[string]fieldChange {
	object := schema.APIName
	changes := map[string]fieldChange{}
	for _, name := range toEncrypt {
		changes[name] = fieldChange{to: name, value: func(_ place, value any) (any, error) { return a.Cipher.Seal(value, object, name) }}
	}
	// A value that will not open is left sealed rather than lost.
	for _, name := range toDecrypt {
		changes[name] = fieldChange{to: name, value: func(_ place, value any) (any, error) { return a.Cipher.Open(value, object, name), nil }}
	}
	for _, field := range DeletedFields(previous, schema) {
		changes[field.APIName] = fieldChange{}
	}
	for _, field := range schema.Fields {
		before, existed := previous.Field(field.APIName)
		switch {
		case !existed && fromPlugin:
			// Values an older version left behind under the name aren't its.
			changes[field.APIName] = fieldChange{}
		case !existed:
		case before.Type != field.Type:
			changes[field.APIName] = engine.converting(object, before, field)
		case field.Type == meta.TypeRepeat:
			if strip := lostColumns(before, field); strip != nil {
				changes[field.APIName] = fieldChange{to: field.APIName, value: strip}
			}
		}
	}
	return changes
}

// Converted is previous as if the fields a plugin's release changes the
// type of already had it, where MissionFlow can convert them.
func Converted(previous, schema meta.ObjectSchema) meta.ObjectSchema {
	previous.Fields = append([]meta.FieldDef{}, previous.Fields...)
	for i := range previous.Fields {
		if next, ok := schema.Field(previous.Fields[i].APIName); ok && Convertible(previous.Fields[i].Type, next.Type) {
			previous.Fields[i].Type = next.Type
		}
	}
	return previous
}

// listOnParents adds a related list to each parent's saved layout for
// every lookup the object gains, so a new child shows on its parent's page
// without a trip to the layout builder. A parent with no saved layout
// already lists every child that looks it up; one that lists this child
// through this lookup is left alone, as is a list an admin later removes.
func (a Admin) listOnParents(ctx context.Context, previous *meta.ObjectSchema, schema meta.ObjectSchema) error {
	for _, via := range schema.Fields {
		if via.Type != meta.TypeReference || via.ReferenceTo == nil {
			continue
		}
		if previous != nil {
			if before, ok := previous.Field(via.APIName); ok && before.Type == meta.TypeReference {
				continue
			}
		}
		parent := *via.ReferenceTo
		layout, err := store.DefaultLayout(ctx, a.DB, parent)
		if err != nil {
			return err
		}
		if layout == nil {
			continue
		}
		listed := false
		for _, list := range layout.RelatedLists {
			listed = listed || (list.ChildObject == schema.APIName && list.ViaField == via.APIName)
		}
		if listed {
			continue
		}
		label := meta.RelatedListLabel(schema, via, len(meta.LookupsTo(schema, parent)))
		layout.RelatedLists = append(layout.RelatedLists, meta.RelatedListFor(schema, via, label))
		if err := store.SaveLayout(ctx, a.DB, parent, parent+" Layout", *layout); err != nil {
			return err
		}
	}
	return nil
}

// syncIndexes brings an object's indexes in line once its save is
// committed: Postgres can't build them inside a transaction. Indexes only
// make searches faster, and Reindex builds any that are missing, so failing
// to is logged and does not undo the save.
func (a Admin) syncIndexes(ctx context.Context, schema meta.ObjectSchema, active bool) {
	a.DB.AfterCommit(func(d *db.DB) {
		if _, err := SyncIndexes(ctx, d, schema, active, a.Log); err != nil {
			a.Log.Warn("could not check an object's indexes", "object", schema.APIName, "error", err)
		}
	})
}

// afterSave brings indexes and search in line with the schema, and makes
// sure the object has a list view to open on.
func (a Admin) afterSave(ctx context.Context, schema meta.ObjectSchema) error {
	a.syncIndexes(ctx, schema, true)
	if err := (records.SearchIndex{Flavor: a.DB.Flavor}).Rebuild(ctx, a.DB.Write, schema); err != nil {
		return err
	}
	return store.EnsureDefaultView(ctx, a.DB, schema)
}

// Deactivate hides an object rather than dropping it, so its records stay
// recoverable. An object other objects look up cannot go.
func (a Admin) Deactivate(ctx context.Context, apiName string) error {
	return a.together(ctx, func(a Admin) error { return a.deactivate(ctx, apiName) })
}

func (a Admin) deactivate(ctx context.Context, apiName string) error {
	found, err := a.Find(ctx, apiName)
	if err != nil {
		return err
	}
	others, err := a.others(ctx, apiName)
	if err != nil {
		return err
	}
	var dependents []string
	for _, other := range others {
		for _, field := range other.ReferenceFields() {
			if field.ReferenceTo != nil && *field.ReferenceTo == apiName {
				dependents = append(dependents, other.Label)
				break
			}
		}
	}
	if len(dependents) > 0 {
		return api.Fail(http.StatusConflict, strings.Join(dependents, ", ")+" still reference this object")
	}
	if counting := RollupsCounting(apiName, others); len(counting) > 0 {
		return api.Fail(http.StatusConflict, strings.Join(counting, ", ")+" still count these records")
	}
	if _, err := a.DB.Write.ExecContext(ctx, `UPDATE object_definitions SET is_active = $1, updated_at = $2 WHERE api_name = $3`,
		false, a.DB.Time(time.Now()), apiName); err != nil {
		return err
	}
	// Nothing queries an inactive object, so its indexes are dead weight.
	a.syncIndexes(ctx, found.Schema, false)
	return nil
}

// Erase deletes an object for good: its definition, layouts, list views
// (and the dashboard tiles drawn from them), counters and indexes, and every
// record with what hangs off it. Nothing can bring it back. An object
// another object looks up, active or not, cannot be erased. It returns how
// many records went.
func (a Admin) Erase(ctx context.Context, apiName string) (erased int, err error) {
	err = a.together(ctx, func(a Admin) error {
		erased, err = a.erase(ctx, apiName)
		return err
	})
	if err != nil {
		return 0, err
	}
	return erased, nil
}

func (a Admin) erase(ctx context.Context, apiName string) (int, error) {
	found, err := a.Find(ctx, apiName)
	if err != nil {
		return 0, err
	}
	rows, err := a.DB.Read.QueryContext(ctx, `SELECT schema FROM object_definitions WHERE api_name <> $1`, apiName)
	if err != nil {
		return 0, err
	}
	var dependents []string
	var others []meta.ObjectSchema
	for rows.Next() {
		var raw []byte
		var other meta.ObjectSchema
		if err := rows.Scan(&raw); err != nil {
			rows.Close()
			return 0, err
		}
		if err := json.Unmarshal(raw, &other); err != nil {
			rows.Close()
			return 0, err
		}
		others = append(others, other)
		for _, field := range other.ReferenceFields() {
			if field.ReferenceTo != nil && *field.ReferenceTo == apiName {
				dependents = append(dependents, other.Label)
				break
			}
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}
	if len(dependents) > 0 {
		return 0, api.Fail(http.StatusConflict, strings.Join(dependents, ", ")+" still reference this object")
	}
	if counting := RollupsCounting(apiName, others); len(counting) > 0 {
		return 0, api.Fail(http.StatusConflict, strings.Join(counting, ", ")+" still count these records")
	}
	a.syncIndexes(ctx, found.Schema, false)
	views, err := store.Views(ctx, a.DB, apiName)
	if err != nil {
		return 0, err
	}
	gone := map[string]bool{}
	for _, v := range views {
		gone[strings.ToUpper(v.ID)] = true
	}
	tx, err := a.DB.Write.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	erased, err := records.EraseObject(ctx, tx, a.DB.Flavor, apiName)
	if err != nil {
		return 0, err
	}
	for _, table := range []string{"views", "page_layouts", "record_counters"} {
		if _, err := tx.ExecContext(ctx, `DELETE FROM `+table+` WHERE object_api_name = $1`, apiName); err != nil {
			return 0, err
		}
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM object_definitions WHERE api_name = $1`, apiName); err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return erased, a.dropTiles(ctx, gone)
}

// dropTiles takes tiles drawn from views that are gone off every dashboard.
func (a Admin) dropTiles(ctx context.Context, gone map[string]bool) error {
	if len(gone) == 0 {
		return nil
	}
	dashboards, err := store.Dashboards(ctx, a.DB)
	if err != nil {
		return err
	}
	for i := range dashboards {
		b := &dashboards[i]
		kept := make([]store.Tile, 0, len(b.Tiles))
		for _, tile := range b.Tiles {
			if !gone[strings.ToUpper(tile.ViewID)] {
				kept = append(kept, tile)
			}
		}
		if len(kept) == len(b.Tiles) {
			continue
		}
		b.Tiles = kept
		if err := store.SaveDashboard(ctx, a.DB, b); err != nil {
			return err
		}
	}
	return nil
}

// Restore brings back an inactive object with the definition given, and its
// records with it. If the definition cannot be saved, it stays inactive.
func (a Admin) Restore(ctx context.Context, schema meta.ObjectSchema) (changed map[string]any, err error) {
	err = a.together(ctx, func(a Admin) error {
		changed, err = a.restore(ctx, schema, false)
		return err
	})
	return changed, err
}

// RestoreFromPlugin brings back an object of a plugin installed again, as
// UpdateFromPlugin saves one.
func (a Admin) RestoreFromPlugin(ctx context.Context, schema meta.ObjectSchema) (changed map[string]any, err error) {
	err = a.together(ctx, func(a Admin) error {
		changed, err = a.restore(ctx, schema, true)
		return err
	})
	return changed, err
}

func (a Admin) restore(ctx context.Context, schema meta.ObjectSchema, fromPlugin bool) (map[string]any, error) {
	found, err := a.Find(ctx, schema.APIName)
	if err != nil {
		return nil, err
	}
	if found.IsActive {
		return nil, api.Fail(http.StatusConflict, fmt.Sprintf("'%s' is already active", schema.APIName))
	}
	if _, err := a.DB.Write.ExecContext(ctx, `UPDATE object_definitions SET is_active = $1, updated_at = $2 WHERE api_name = $3`,
		true, a.DB.Time(time.Now()), schema.APIName); err != nil {
		return nil, err
	}
	detail, err := a.update(ctx, schema, fromPlugin)
	if err != nil {
		return nil, err
	}
	// Its roll-ups missed whatever changed while it was out of use.
	return detail, records.QueueRecount(ctx, a.DB, schema.APIName, ChangedRollups(nil, schema))
}

// Reindex rebuilds an object's indexes, after a restore or a failed build.
func (a Admin) Reindex(ctx context.Context, apiName string) (IndexReport, error) {
	found, err := a.Find(ctx, apiName)
	if err != nil {
		return IndexReport{}, err
	}
	return SyncIndexes(ctx, a.DB, found.Schema, found.IsActive, a.Log)
}

func (a Admin) requireKey(ctx context.Context, schema meta.ObjectSchema) error {
	return RequireKey(ctx, a.DB, a.Cipher, schema)
}

// RequireKey: encrypted fields need a key, and the first to be encrypted
// writes the check that startup verifies the key against from then on.
// Forms use it too, describing their encrypted fields as a schema.
func RequireKey(ctx context.Context, d *db.DB, c *cipher.Cipher, schema meta.ObjectSchema) error {
	if len(schema.EncryptedFields()) == 0 {
		return nil
	}
	if !c.IsConfigured() {
		return api.Fail(http.StatusBadRequest, fmt.Sprintf("Encrypting a field needs a key on the server. "+
			"Set ENCRYPTION_KEY to a secret of at least %d characters and restart, then try again. "+
			"Keep a copy: without it the encrypted values cannot be read.", cipher.MinimumKeyLength))
	}
	err := c.Verify(ctx, d, []meta.ObjectSchema{schema})
	var wrongKey startup.Error
	if errors.As(err, &wrongKey) {
		return api.Fail(http.StatusConflict, wrongKey.Error())
	}
	return err
}

// refuseIfViewsUse: a view that filters, sorts, groups or totals on a field
// stops working once it is encrypted, so it has to let go first.
func (a Admin) refuseIfViewsUse(ctx context.Context, schema meta.ObjectSchema, fields []string) error {
	if len(fields) == 0 {
		return nil
	}
	wanted := map[string]bool{}
	for _, field := range fields {
		wanted[field] = true
	}
	views, err := store.Views(ctx, a.DB, schema.APIName)
	if err != nil {
		return err
	}
	var problems []string
	for _, view := range views {
		def := view.Definition
		used := append([]string{}, def.SummarizeBy...)
		for _, f := range def.Filters {
			used = append(used, f.Field)
		}
		for _, s := range def.Sorts {
			used = append(used, s.Field)
		}
		for _, agg := range def.Aggregates {
			if agg.Field != nil {
				used = append(used, *agg.Field)
			}
		}
		clash := map[string]bool{}
		for _, name := range used {
			if wanted[name] {
				clash[name] = true
			}
		}
		if len(clash) == 0 {
			continue
		}
		var labels []string
		for _, name := range sortedKeys(clash) {
			if field, ok := schema.Field(name); ok {
				labels = append(labels, field.Label)
			} else {
				labels = append(labels, name)
			}
		}
		problems = append(problems, fmt.Sprintf("%q (%s)", view.Name, strings.Join(labels, ", ")))
	}
	if len(problems) > 0 {
		return api.Fail(http.StatusConflict, "These views filter, sort, group or total on the field, which an encrypted "+
			"field cannot do: "+strings.Join(problems, "; ")+". Change them first, then encrypt it.")
	}
	return nil
}

func encryptedNames(schema meta.ObjectSchema) map[string]bool {
	names := map[string]bool{}
	for _, field := range schema.EncryptedFields() {
		names[field.APIName] = true
	}
	return names
}

// Diff is what an update changed, for the audit log.
func Diff(previous, updated meta.ObjectSchema) map[string]any {
	before, after := map[string]meta.FieldDef{}, map[string]meta.FieldDef{}
	for _, f := range previous.Fields {
		before[f.APIName] = f
	}
	for _, f := range updated.Fields {
		after[f.APIName] = f
	}
	var added, removed, changed []string
	for name, field := range after {
		old, ok := before[name]
		switch {
		case !ok:
			added = append(added, name)
		case !reflect.DeepEqual(old, field):
			changed = append(changed, name)
		}
	}
	for name := range before {
		if _, ok := after[name]; !ok {
			removed = append(removed, name)
		}
	}
	detail := map[string]any{}
	for key, list := range map[string][]string{"fieldsAdded": added, "fieldsRemoved": removed, "fieldsChanged": changed} {
		if len(list) > 0 {
			sort.Strings(list)
			detail[key] = list
		}
	}
	oldRules, newRules := map[string]bool{}, map[string]bool{}
	for _, r := range previous.ValidationRules {
		oldRules[r.APIName] = true
	}
	for _, r := range updated.ValidationRules {
		newRules[r.APIName] = true
	}
	if !reflect.DeepEqual(oldRules, newRules) {
		var gained, lost []string
		for name := range newRules {
			if !oldRules[name] {
				gained = append(gained, name)
			}
		}
		for name := range oldRules {
			if !newRules[name] {
				lost = append(lost, name)
			}
		}
		sort.Strings(gained)
		sort.Strings(lost)
		detail["rulesAdded"], detail["rulesRemoved"] = append([]string{}, gained...), append([]string{}, lost...)
	}
	if !reflect.DeepEqual(previous.AccessRules, updated.AccessRules) {
		detail["accessRulesChanged"] = true
	}
	if previous.SharingModel != updated.SharingModel {
		detail["sharingModel"] = updated.SharingModel
	}
	if previous.Label != updated.Label {
		detail["label"] = updated.Label
	}
	return detail
}
