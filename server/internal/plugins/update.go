package plugins

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"slices"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/must"
	"github.com/clutchlabsapp/mission-flow/server/internal/objects"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// Updating a plugin replaces what its last release defined with what the
// new one does. What the administrators added to its objects stays: their
// own fields and rules, who can see the records, and the page layouts. The
// plan says what would change, and what stops it.

// Kinds of problem, which the page offers a way out of.
const (
	// ProblemName is a custom field with the name of a new plugin field.
	ProblemName = "name"
	// ProblemInUse is a field or object that would go, or change type,
	// while something of the administrators' uses it.
	ProblemInUse = "inUse"
	// ProblemType is a change of type MissionFlow can't make.
	ProblemType = "type"
	// ProblemValues is records whose values don't fit a field's new type.
	ProblemValues = "values"
	// ProblemOther is anything else, said in its message.
	ProblemOther = "other"
)

// Problem stops an update until someone deals with it.
type Problem struct {
	Kind        string `json:"kind"`
	Object      string `json:"object,omitempty"`
	ObjectLabel string `json:"objectLabel,omitempty"`
	Field       string `json:"field,omitempty"`
	FieldLabel  string `json:"fieldLabel,omitempty"`
	// Message says it in full, for a caller other than the page.
	Message string `json:"message"`
	// From and To are a field's types, when the change of type is it.
	From meta.FieldType `json:"from,omitempty"`
	To   meta.FieldType `json:"to,omitempty"`
	// Uses are what needs the field, and Records those that don't fit, the
	// first of Count.
	Uses    []objects.Use    `json:"uses,omitempty"`
	Records []objects.Misfit `json:"records,omitempty"`
	Count   int              `json:"count,omitempty"`
}

// Kinds of change to what is already here.
const (
	ChangeObjectAdded   = "objectAdded"
	ChangeObjectRemoved = "objectRemoved"
	ChangeFieldAdded    = "fieldAdded"
	ChangeFieldRemoved  = "fieldRemoved"
	ChangeType          = "typeChanged"
	// ChangeRequired, Stricter and Rule could stop an older record saving
	// until it is brought up to date.
	ChangeRequired   = "required"
	ChangeStricter   = "stricter"
	ChangeRule       = "rule"
	ChangePermission = "permission"
	// ChangeKeys is a connection whose keys have to be entered.
	ChangeKeys = "keys"
	// ChangeSignIn is a new or different provider people sign in with.
	ChangeSignIn = "signIn"
)

// Change is one thing an update does.
type Change struct {
	Kind        string `json:"kind"`
	ObjectLabel string `json:"objectLabel,omitempty"`
	// Label is the field, rule or connection, or the permission's name.
	Label string `json:"label,omitempty"`
	// From and To are a field's types.
	From meta.FieldType `json:"from,omitempty"`
	To   meta.FieldType `json:"to,omitempty"`
	// Records is how many go with an object.
	Records int `json:"records,omitempty"`
}

// shippedAs is an object as the installed release defined it, or nil when
// that isn't known.
func (p Installed) shippedAs(object string) *meta.ObjectSchema {
	for n := range p.shipped {
		if p.shipped[n].APIName == object {
			return &p.shipped[n]
		}
	}
	return nil
}

func hasRule(s meta.ObjectSchema, name string) bool {
	return slices.ContainsFunc(s.ValidationRules, func(r meta.ValidationRule) bool { return r.APIName == name })
}

// merge is an object as the release defines it, keeping what administrators
// added to the one here. Without knowing what the last release had, a field
// the new one lacks is taken as theirs, so nothing of theirs is lost.
func merge(current meta.ObjectSchema, before *meta.ObjectSchema, release meta.ObjectSchema) (merged meta.ObjectSchema, clashes []meta.FieldDef, rules []meta.ValidationRule) {
	merged = release
	merged.SharingModel, merged.AccessRules = current.SharingModel, current.AccessRules
	merged.ShowInNavigation, merged.DisplayOrder = current.ShowInNavigation, current.DisplayOrder
	merged.Fields = slices.Clone(release.Fields)
	merged.ValidationRules = slices.Clone(release.ValidationRules)
	for _, field := range current.Fields {
		_, wanted := release.Field(field.APIName)
		if before != nil {
			if _, theirs := before.Field(field.APIName); theirs {
				continue
			}
			if wanted {
				clashes = append(clashes, field)
			}
		}
		if !wanted {
			merged.Fields = append(merged.Fields, field)
		}
	}
	for _, rule := range current.ValidationRules {
		wanted := hasRule(release, rule.APIName)
		if before != nil {
			if hasRule(*before, rule.APIName) {
				continue
			}
			if wanted {
				rules = append(rules, rule)
			}
		}
		if !wanted {
			merged.ValidationRules = append(merged.ValidationRules, rule)
		}
	}
	return merged, clashes, rules
}

// planUpdate checks a release of a plugin that has been here before, still
// installed or removed, against what it left here.
func (i Installer) planUpdate(ctx context.Context, plan Plan, previous Installed) (Plan, error) {
	release := plan.Release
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
	graph := map[string]meta.ObjectSchema{}
	for _, s := range active {
		graph[s.APIName] = s
	}
	problem := func(p Problem, why error) {
		p.Message = why.Error()
		plan.Problems = append(plan.Problems, p)
	}
	currents := map[string]meta.ObjectSchema{}
	for _, schema := range wanted {
		planned := PlannedObject{APIName: schema.APIName, Label: schema.Label, FieldCount: len(schema.Fields), schema: schema, shipped: schema}
		if saved[schema.APIName] {
			if !slices.Contains(previous.Objects, schema.APIName) {
				return plan, conflict("An object named '%s' already exists", schema.APIName)
			}
			found, err := i.Objects.Find(ctx, schema.APIName)
			if err != nil {
				return plan, err
			}
			var clashes []meta.FieldDef
			var rules []meta.ValidationRule
			planned.schema, clashes, rules = merge(found.Schema, previous.shippedAs(schema.APIName), schema)
			planned.Restored, planned.Updated = !found.IsActive, found.IsActive
			currents[schema.APIName] = found.Schema
			for _, field := range clashes {
				problem(Problem{Kind: ProblemName, Object: schema.APIName, ObjectLabel: schema.LabelPlural, Field: field.APIName, FieldLabel: field.Label},
					fmt.Errorf("The new release adds a field named '%s' to %s, which already has a custom field of that name. Rename or delete the custom field first",
						field.APIName, schema.LabelPlural))
			}
			for _, rule := range rules {
				problem(Problem{Kind: ProblemOther, Object: schema.APIName, ObjectLabel: schema.LabelPlural},
					fmt.Errorf("The new release adds a validation rule named '%s' to %s, which already has a custom rule of that name. Remove the custom rule first",
						rule.APIName, schema.LabelPlural))
			}
		} else {
			plan.Changes = append(plan.Changes, Change{Kind: ChangeObjectAdded, ObjectLabel: schema.LabelPlural})
		}
		graph[schema.APIName] = planned.schema
		plan.Objects = append(plan.Objects, planned)
	}
	for _, name := range previous.Objects {
		if _, kept := indexOf(wanted, name); !kept && saved[name] {
			plan.dropped = append(plan.dropped, name)
			delete(graph, name)
		}
	}
	for _, planned := range plan.Objects {
		if current, ok := currents[planned.APIName]; ok {
			if err := i.planObject(ctx, &plan, current, previous.shippedAs(planned.APIName), planned, graph); err != nil {
				return plan, err
			}
		}
	}
	for _, name := range plan.dropped {
		found, err := i.Objects.Find(ctx, name)
		if err != nil {
			return plan, err
		}
		uses, err := i.Objects.UsesOfObject(ctx, name, graph)
		if err != nil {
			return plan, err
		}
		if len(uses) > 0 {
			problem(Problem{Kind: ProblemInUse, Object: name, ObjectLabel: found.Schema.LabelPlural, Uses: uses},
				fmt.Errorf("The new release no longer has %s, which these use: %s", found.Schema.LabelPlural, listed(uses)))
		}
		records, err := db.Count(ctx, i.DB.Read, `SELECT COUNT(*) FROM records WHERE object_api_name = $1`, name)
		if err != nil {
			return plan, err
		}
		plan.Changes = append(plan.Changes, Change{Kind: ChangeObjectRemoved, ObjectLabel: found.Schema.LabelPlural, Records: records})
	}
	i.planAccess(&plan, previous)
	if len(plan.Problems) > 0 {
		return plan, nil // what they are says more than what follows from them
	}
	// Each object is checked against those saved before it, as they are when
	// the update is carried out.
	state := map[string]meta.ObjectSchema{}
	for _, s := range active {
		state[s.APIName] = s
	}
	for _, planned := range plan.Objects {
		others := []meta.ObjectSchema{}
		for name, s := range state {
			if name != planned.APIName {
				others = append(others, s)
			}
		}
		var before *meta.ObjectSchema
		if current, ok := currents[planned.APIName]; ok {
			as := objects.Converted(current, planned.schema)
			before = &as
		}
		filled := objects.FillRollupTypes(planned.schema, others)
		if err := objects.Validate(filled, before, others); err != nil {
			problem(Problem{Kind: ProblemOther, Object: planned.APIName, ObjectLabel: planned.schema.LabelPlural}, fmt.Errorf("The new release's %s can't be saved: %s", planned.schema.LabelPlural, reason(err)))
			return plan, nil
		}
		state[planned.APIName] = filled
	}
	return plan, nil
}

func indexOf(all []meta.ObjectSchema, name string) (int, bool) {
	n := slices.IndexFunc(all, func(s meta.ObjectSchema) bool { return s.APIName == name })
	return n, n >= 0
}

func listed(uses []objects.Use) string {
	names := make([]string, len(uses))
	for n, u := range uses {
		names[n] = u.String()
	}
	return strings.Join(names, "; ")
}

// planObject compares one object with the release's.
func (i Installer) planObject(ctx context.Context, plan *Plan, current meta.ObjectSchema, before *meta.ObjectSchema, planned PlannedObject, graph map[string]meta.ObjectSchema) error {
	label := planned.schema.LabelPlural
	change := func(c Change) {
		c.ObjectLabel = label
		plan.Changes = append(plan.Changes, c)
	}
	problem := func(kind string, field meta.FieldDef, p Problem, why error) {
		p.Kind, p.Object, p.ObjectLabel, p.Field, p.FieldLabel = kind, planned.APIName, label, field.APIName, field.Label
		p.Message = why.Error()
		plan.Problems = append(plan.Problems, p)
	}
	// What the administrators made that uses the field; the plugin's own
	// parts come with the release.
	theirs := func(field string) ([]objects.Use, error) {
		all, err := i.Objects.UsesOf(ctx, planned.APIName, field, graph)
		return slices.DeleteFunc(all, func(u objects.Use) bool {
			return slices.ContainsFunc(plan.Objects, func(p PlannedObject) bool { return u.PartOf(p.shipped) })
		}), err
	}
	for _, field := range objects.DeletedFields(current, planned.schema) {
		change(Change{Kind: ChangeFieldRemoved, Label: field.Label})
		uses, err := theirs(field.APIName)
		if err != nil {
			return err
		}
		if len(uses) > 0 {
			problem(ProblemInUse, field, Problem{Uses: uses}, fmt.Errorf("The new release no longer has '%s' on %s, which these use: %s", field.Label, label, listed(uses)))
		}
	}
	for _, field := range planned.shipped.Fields {
		was, existed := current.Field(field.APIName)
		if existed && before != nil {
			_, existed = before.Field(field.APIName) // a clash is not the plugin's field
		}
		if !existed {
			change(Change{Kind: ChangeFieldAdded, Label: field.Label})
			if field.Required {
				change(Change{Kind: ChangeRequired, Label: field.Label})
			}
			continue
		}
		if field.Required && !was.Required {
			change(Change{Kind: ChangeRequired, Label: field.Label})
		}
		if was.Type == field.Type {
			if stricter(was, field) {
				change(Change{Kind: ChangeStricter, Label: field.Label})
			}
			continue
		}
		if !objects.Convertible(was.Type, field.Type) {
			problem(ProblemType, field, Problem{From: was.Type, To: field.Type}, fmt.Errorf("The new release changes '%s' on %s from %s to %s, which MissionFlow can't convert", field.Label, label, was.Type, field.Type))
			continue
		}
		change(Change{Kind: ChangeType, Label: field.Label, From: was.Type, To: field.Type})
		if field.Type != meta.TypeTextarea || was.Type != meta.TypeText {
			uses, err := theirs(field.APIName)
			if err != nil {
				return err
			}
			if len(uses) > 0 {
				problem(ProblemInUse, field, Problem{Uses: uses}, fmt.Errorf("The new release changes the type of '%s' on %s, which these use: %s", field.Label, label, listed(uses)))
			}
		}
		misfits, count, err := i.Objects.Misfits(ctx, current, was, field)
		if err != nil {
			return err
		}
		if count > 0 {
			problem(ProblemValues, field, Problem{Records: misfits, Count: count, From: was.Type, To: field.Type},
				fmt.Errorf("'%s' on %s becomes a %s field, and %d records hold values that don't fit. Change those first", field.Label, label, field.Type, count))
		}
	}
	for _, rule := range planned.shipped.ValidationRules {
		same := slices.ContainsFunc(current.ValidationRules, func(r meta.ValidationRule) bool {
			return r.APIName == rule.APIName && r.Condition == rule.Condition && r.Active == rule.Active
		})
		if rule.Active && !same {
			change(Change{Kind: ChangeRule, Label: rule.Label})
		}
	}
	return nil
}

// stricter is a field that now takes less than it did.
func stricter(was, now meta.FieldDef) bool {
	if now.Unique && !was.Unique {
		return true
	}
	if now.MaxLength != nil && (was.MaxLength == nil || *now.MaxLength < *was.MaxLength) ||
		now.MaxValue != nil && (was.MaxValue == nil || *now.MaxValue < *was.MaxValue) ||
		now.MinValue != nil && (was.MinValue == nil || *now.MinValue > *was.MinValue) {
		return true
	}
	limited := func(f meta.FieldDef) bool { return f.RestrictedPicklist == nil || *f.RestrictedPicklist }
	if now.Type != meta.TypePicklist && now.Type != meta.TypeMultipicklist || !limited(now) {
		return false
	}
	return !limited(was) || slices.ContainsFunc(was.PicklistValues, func(old meta.PicklistValue) bool {
		return old.Active && !slices.ContainsFunc(now.PicklistValues, func(p meta.PicklistValue) bool { return p.Active && p.Value == old.Value })
	})
}

// planAccess lists what the plugin would newly be allowed to do, and the
// keys someone has to enter.
func (i Installer) planAccess(plan *Plan, previous Installed) {
	if !plan.Update {
		return // installing it shows all of them
	}
	for _, permission := range plan.Release.Manifest.Permissions {
		if !slices.Contains(previous.Manifest.Permissions, permission) {
			plan.Changes = append(plan.Changes, Change{Kind: ChangePermission, Label: permission})
		}
	}
	for _, c := range plan.Release.Manifest.Connections {
		n := slices.IndexFunc(previous.Manifest.Connections, func(old Connection) bool { return old.ID == c.ID })
		if n < 0 || !reflect.DeepEqual(previous.Manifest.Connections[n].Fields, c.Fields) {
			plan.Changes = append(plan.Changes, Change{Kind: ChangeKeys, Label: c.Label})
		}
	}
	if s := plan.Release.Manifest.SignIn; s != nil && !reflect.DeepEqual(previous.Manifest.SignIn, s) {
		plan.Changes = append(plan.Changes, Change{Kind: ChangeSignIn, Label: s.Label})
	}
}

// Owner is the plugin an object came with, and which of its parts did too.
// Those only an update can change.
type Owner struct {
	PluginID string `json:"pluginId"`
	Name     string `json:"name"`
	// Known is false for a plugin installed before MissionFlow kept what
	// each release had: everything there now is taken as the plugin's until
	// a check for updates reads its release.
	Known  bool     `json:"known"`
	Fields []string `json:"fields"`
	Rules  []string `json:"rules"`
	// active is whether the plugin is installed now.
	active bool
}

// Owner is the plugin that added an object, or nil when none did.
func (i Installer) Owner(ctx context.Context, object string) (*Owner, error) {
	if !strings.Contains(object, "__") {
		return nil, nil
	}
	all, err := i.List(ctx)
	if err != nil {
		return nil, err
	}
	for _, p := range all {
		if !slices.Contains(p.Objects, object) {
			continue
		}
		owner := &Owner{PluginID: p.PluginID, Name: p.Name, Known: p.shipped != nil, active: p.IsActive, Fields: []string{}, Rules: []string{}}
		from := p.shippedAs(object)
		if from == nil {
			found, err := i.Objects.Find(ctx, object)
			if err != nil {
				return nil, err
			}
			from = &found.Schema
		}
		for _, f := range from.Fields {
			owner.Fields = append(owner.Fields, f.APIName)
		}
		for _, r := range from.ValidationRules {
			owner.Rules = append(owner.Rules, r.APIName)
		}
		return owner, nil
	}
	return nil, nil
}

// CheckDeactivate refuses to take away an installed plugin's object: its
// screens and logic need it.
func (o *Owner) CheckDeactivate() error {
	if o != nil && o.active {
		return api.Fail(http.StatusConflict, fmt.Sprintf("This object came with the plugin %s. To take it away, remove the plugin", o.Name))
	}
	return nil
}

// CheckField refuses a change to a field that came with the plugin.
func (o *Owner) CheckField(field string) error {
	if o != nil && slices.Contains(o.Fields, field) {
		return api.Fail(http.StatusConflict, fmt.Sprintf("The field '%s' came with the plugin %s, so only an update of the plugin can change it", field, o.Name))
	}
	return nil
}

// CheckChange refuses a new definition that changes what came with the
// plugin: its fields, its rules, and what the object is called. Who can see
// the records, where it shows, and what administrators add are theirs.
func (o *Owner) CheckChange(current, next meta.ObjectSchema) error {
	if o == nil {
		return nil
	}
	if next.Label != current.Label || next.LabelPlural != current.LabelPlural || next.NameField != current.NameField ||
		!reflect.DeepEqual(next.Description, current.Description) {
		return api.Fail(http.StatusConflict, fmt.Sprintf("This object came with the plugin %s, so only an update of the plugin can change its names", o.Name))
	}
	for _, name := range o.Fields {
		was, here := current.Field(name)
		now, kept := next.Field(name)
		if here && (!kept || !same(was, now)) {
			return o.CheckField(name)
		}
	}
	rule := func(s meta.ObjectSchema, name string) (r meta.ValidationRule, ok bool) {
		n := slices.IndexFunc(s.ValidationRules, func(r meta.ValidationRule) bool { return r.APIName == name })
		if n < 0 {
			return r, false
		}
		return s.ValidationRules[n], true
	}
	for _, name := range o.Rules {
		was, here := rule(current, name)
		now, kept := rule(next, name)
		if here && (!kept || !same(was, now)) {
			return api.Fail(http.StatusConflict, fmt.Sprintf("The validation rule '%s' came with the plugin %s, so only an update of the plugin can change it", name, o.Name))
		}
	}
	return nil
}

// same compares definitions as they are stored, so a blank sent as nothing
// is no change.
func same(a, b any) bool {
	plain := func(v any) (out map[string]any) {
		json.Unmarshal(must.Get(json.Marshal(v)), &out)
		for key, value := range out {
			if value == nil || value == false || value == "" {
				delete(out, key)
			} else if list, ok := value.([]any); ok && len(list) == 0 {
				delete(out, key)
			}
		}
		return out
	}
	return reflect.DeepEqual(plain(a), plain(b))
}

// NeedsShipped is whether what the installed release had isn't known yet.
func (p Installed) NeedsShipped() bool { return p.IsActive && !p.BuiltIn && p.shipped == nil }

// LearnShipped keeps what the installed release had, read from it again. A
// release whose tag has moved since is not what is installed, and tells
// nothing.
func (i Installer) LearnShipped(ctx context.Context, p Installed, release Release) error {
	if release.Commit != p.Commit {
		return conflict("The release %s of %s is no longer the code that was installed", p.Tag, p.Name)
	}
	shipped, err := parseObjects(release)
	if err != nil {
		return err
	}
	if shipped == nil {
		shipped = []meta.ObjectSchema{}
	}
	_, err = i.DB.Write.ExecContext(ctx, `UPDATE plugins SET shipped = $1 WHERE plugin_id = $2 AND commit_hash = $3`,
		string(must.Get(json.Marshal(shipped))), p.PluginID, p.Commit)
	return err
}
