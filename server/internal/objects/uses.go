package objects

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/formula"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/must"
	"github.com/clutchlabsapp/mission-flow/server/internal/sqlq"
)

// Fields are named all over: in formulas, rules, roll-ups, views, layouts,
// forms and profiles. A mention is one of those places. Renaming a field
// follows every mention; deleting one is refused while anything still works
// something out from it, and clears it from places that only show it.

// UseKind is what sort of thing uses a field.
type UseKind string

const (
	UseName       UseKind = "nameField"
	UseFormula    UseKind = "formula"
	UseRule       UseKind = "validationRule"
	UseRollup     UseKind = "rollup"
	UseAccessRule UseKind = "accessRule"
	UseView       UseKind = "view"
	UseForm       UseKind = "form"
	UseLookup     UseKind = "lookup"
)

// Use is one thing that would stop working without a field.
type Use struct {
	Kind UseKind `json:"kind"`
	// Label is what people call it, and On the object it belongs to.
	Label string `json:"label"`
	On    string `json:"on,omitempty"`
	// object and element are its API names.
	object, element string
}

// String describes it in a message.
func (u Use) String() string {
	kinds := map[UseKind]string{UseName: "name field", UseFormula: "formula", UseRule: "validation rule", UseRollup: "roll-up",
		UseAccessRule: "access rule", UseView: "view", UseForm: "form", UseLookup: "lookup"}
	text := fmt.Sprintf("%s '%s'", kinds[u.Kind], u.Label)
	if u.On != "" {
		text += " on " + u.On
	}
	return text
}

// mentions follows one field through everything that names it.
type mentions struct {
	object, field string
	// to is its new name; blank finds uses, and drops it where it only shows.
	to string
	// graph is every object by name, as defined before the change.
	graph map[string]meta.ObjectSchema
	uses  []Use
	seen  map[Use]bool
	// hit is whether the last definition walked names the field.
	hit bool
}

func (m *mentions) use(u Use) {
	m.hit = true
	if m.to != "" || m.seen[u] {
		return
	}
	if m.seen == nil {
		m.seen = map[Use]bool{}
	}
	m.seen[u] = true
	m.uses = append(m.uses, u)
}

// name is one field of an object, used by u.
func (m *mentions) name(object, field string, u Use) string {
	if object != m.object || field != m.field {
		return field
	}
	m.use(u)
	if m.to == "" {
		return field
	}
	return m.to
}

// path is a field, or a path through lookups to a field of another object,
// starting from fields. Within a repeating section, the rest of the path is
// one of its columns.
func (m *mentions) path(object string, fields []meta.FieldDef, path string) (string, bool) {
	segments := strings.Split(path, ".")
	found := false
	for i, segment := range segments {
		at := -1
		for n, f := range fields {
			if f.APIName == segment {
				at = n
			}
		}
		if object == m.object && segment == m.field {
			found = true
			if m.to != "" {
				segments[i] = m.to
			}
		}
		if at < 0 {
			break
		}
		switch f := fields[at]; {
		case f.Type == meta.TypeReference && f.ReferenceTo != nil:
			object, fields = *f.ReferenceTo, m.graph[*f.ReferenceTo].Fields
		case f.Type == meta.TypeRepeat:
			object, fields = "", f.Fields
		default:
			fields = nil
			object = ""
		}
	}
	return strings.Join(segments, "."), found
}

func (m *mentions) formula(object string, fields []meta.FieldDef, source string, u Use) string {
	return formula.Rename(source, func(name string) string {
		if strings.HasPrefix(name, "$") {
			return name
		}
		next, found := m.path(object, fields, name)
		if found {
			m.use(u)
		}
		return next
	})
}

// shown is a list of columns: the field is renamed there, or dropped.
func (m *mentions) shown(object string, columns []string) []string {
	out := []string{}
	for _, column := range columns {
		next, found := m.path(object, m.graph[object].Fields, column)
		m.hit = m.hit || found
		if !found || m.to != "" {
			out = append(out, next)
		}
	}
	return out
}

func (m *mentions) filters(object string, filters []meta.ViewFilter, u Use) []meta.ViewFilter {
	out := make([]meta.ViewFilter, len(filters))
	for i, f := range filters {
		f.Field = m.name(object, f.Field, u)
		out[i] = f
	}
	return out
}

// schema walks an object's own definition, returning it with the field
// renamed. The field itself is left to the caller.
func (m *mentions) schema(s meta.ObjectSchema) meta.ObjectSchema {
	use := func(kind UseKind, element, label string) Use {
		return Use{Kind: kind, Label: label, On: s.LabelPlural, object: s.APIName, element: element}
	}
	fields := m.graph[s.APIName].Fields
	s.NameField = m.name(s.APIName, s.NameField, use(UseName, "", s.Label))
	s.Fields = append([]meta.FieldDef{}, s.Fields...)
	for i := range s.Fields {
		f := &s.Fields[i]
		if f.Type == meta.TypeFormula && f.Formula != nil {
			source := m.formula(s.APIName, fields, *f.Formula, use(UseFormula, f.APIName, f.Label))
			f.Formula = &source
		}
		if f.Type == meta.TypeRollup && f.Rollup != nil {
			u, r := use(UseRollup, f.APIName, f.Label), *f.Rollup
			r.Via = m.name(r.Object, r.Via, u)
			if r.Field != nil {
				name := m.name(r.Object, *r.Field, u)
				r.Field = &name
			}
			if r.OrderBy != nil {
				name := m.name(r.Object, *r.OrderBy, u)
				r.OrderBy = &name
			}
			r.Filters = m.filters(r.Object, r.Filters, u)
			f.Rollup = &r
		}
	}
	s.ValidationRules = append([]meta.ValidationRule{}, s.ValidationRules...)
	for i := range s.ValidationRules {
		r := &s.ValidationRules[i]
		u := use(UseRule, r.APIName, r.Label)
		r.Condition = m.formula(s.APIName, fields, r.Condition, u)
		if r.ErrorField != nil {
			name := m.name(s.APIName, *r.ErrorField, u)
			r.ErrorField = &name
		}
	}
	s.AccessRules = append([]meta.AccessRule{}, s.AccessRules...)
	for i := range s.AccessRules {
		r := &s.AccessRules[i]
		r.Filters = m.filters(s.APIName, r.Filters, use(UseAccessRule, r.APIName, r.Label))
	}
	return s
}

// view walks a saved view of records.
func (m *mentions) view(v *meta.ViewDef, name string) {
	object := v.ObjectAPIName
	u := Use{Kind: UseView, Label: name, On: m.graph[object].LabelPlural, object: object}
	v.Columns = m.shown(object, v.Columns)
	if len(v.Columns) == 0 { // a view shows something
		v.Columns = []string{m.graph[object].NameField}
	}
	v.Filters = m.filters(object, v.Filters, u)
	for i := range v.Sorts {
		v.Sorts[i].Field = m.name(object, v.Sorts[i].Field, u)
	}
	for i := range v.SummarizeBy {
		v.SummarizeBy[i] = m.name(object, v.SummarizeBy[i], u)
	}
	for i := range v.Aggregates {
		if f := v.Aggregates[i].Field; f != nil {
			name := m.name(object, *f, u)
			v.Aggregates[i].Field = &name
		}
	}
	if v.LayoutField != "" {
		v.LayoutField = m.name(object, v.LayoutField, u)
	}
	if v.EndField != "" {
		v.EndField = m.name(object, v.EndField, u)
	}
}

// layout walks a page layout: it only shows fields, so nothing here stops
// one being deleted.
func (m *mentions) layout(object string, l *meta.LayoutDef) {
	for i := range l.Sections {
		refs := []meta.LayoutFieldRef{}
		for _, ref := range l.Sections[i].Fields {
			if names := m.shown(object, []string{ref.FieldAPIName}); len(names) == 1 {
				ref.FieldAPIName = names[0]
				refs = append(refs, ref)
			}
		}
		l.Sections[i].Fields = refs
	}
	l.ListViewColumns = m.shown(object, l.ListViewColumns)
	lists := []meta.RelatedList{}
	for _, list := range l.RelatedLists {
		via := m.shown(list.ChildObject, []string{list.ViaField})
		if len(via) == 0 {
			continue // the lookup it follows is gone
		}
		list.ViaField = via[0]
		list.Columns = m.shown(list.ChildObject, list.Columns)
		lists = append(lists, list)
	}
	l.RelatedLists = lists
}

// form walks a form's definition as stored: its lookups pick records and
// read their fields, and its formulas may read through them.
func (m *mentions) form(definition map[string]any, name string) {
	u := Use{Kind: UseForm, Label: name}
	list := func(from map[string]any, key string) []map[string]any {
		var out []map[string]any
		items, _ := from[key].([]any)
		for _, item := range items {
			if one, ok := item.(map[string]any); ok {
				out = append(out, one)
			}
		}
		return out
	}
	text := func(from map[string]any, key string) string { s, _ := from[key].(string); return s }
	var asField func(q map[string]any) meta.FieldDef
	asField = func(q map[string]any) meta.FieldDef {
		f := meta.FieldDef{APIName: text(q, "apiName"), Type: meta.FieldType(text(q, "type"))}
		if to := text(q, "referenceTo"); to != "" {
			f.ReferenceTo = &to
		}
		for _, column := range list(q, "fields") {
			f.Fields = append(f.Fields, asField(column))
		}
		return f
	}
	var questions []map[string]any
	var asked []meta.FieldDef
	for _, section := range list(definition, "sections") {
		for _, q := range list(section, "fields") {
			questions = append(questions, q)
			asked = append(asked, asField(q))
		}
	}
	walk := func(q map[string]any, scope []meta.FieldDef) {
		for _, key := range []string{"formula", "hiddenWhen", "requiredWhen", "defaultFormula"} {
			if source := text(q, key); source != "" {
				q[key] = m.formula("", scope, source, u)
			}
		}
		lookup, _ := q["lookup"].(map[string]any)
		if lookup == nil {
			return
		}
		object := text(q, "referenceTo")
		for _, filter := range list(lookup, "filters") {
			filter["field"] = m.name(object, text(filter, "field"), u)
		}
		for _, key := range []string{"show", "expose"} {
			names, _ := lookup[key].([]any)
			for i := range names {
				if name, ok := names[i].(string); ok {
					names[i] = m.name(object, name, u)
				}
			}
		}
	}
	for i, q := range questions {
		walk(q, asked)
		// A row's own answers hide the form's of the same name.
		for _, column := range list(q, "fields") {
			walk(column, append(append([]meta.FieldDef{}, asked...), asked[i].Fields...))
		}
	}
}

// storedJSON is a definition kept as JSON, with the object and name beside it.
type storedJSON struct {
	id           any
	object, name string
	raw          []byte
}

func (a Admin) storedJSON(ctx context.Context, query string, args ...any) ([]storedJSON, error) {
	return db.List(ctx, a.DB.Read, func(scan db.Scan) (storedJSON, error) {
		var row storedJSON
		var id db.NullID
		err := scan(&id, &row.object, &row.name, &row.raw)
		row.id = a.DB.ID(id.ID)
		return row, err
	}, query, args...)
}

const (
	viewDefinitions = `SELECT id, object_api_name, name, definition FROM views WHERE object_api_name <> '' ORDER BY name, id`
	formDefinitions = `SELECT id, '', name, definition FROM forms ORDER BY name, id`
)

// usesOf is what would stop working if a field were gone, or held another
// kind of value: everything but the places that only show it. The graph is
// the objects as they would then be.
func (a Admin) usesOf(ctx context.Context, object, field string, graph map[string]meta.ObjectSchema) ([]Use, error) {
	m := &mentions{object: object, field: field, graph: graph}
	for _, name := range slices.Sorted(maps.Keys(graph)) {
		m.schema(graph[name])
	}
	views, err := a.storedJSON(ctx, viewDefinitions)
	if err != nil {
		return nil, err
	}
	for _, row := range views {
		var definition meta.ViewDef
		if err := json.Unmarshal(row.raw, &definition); err != nil {
			return nil, err
		}
		if definition.Form == nil {
			m.view(&definition, row.name)
		}
	}
	forms, err := a.storedJSON(ctx, formDefinitions)
	if err != nil {
		return nil, err
	}
	for _, row := range forms {
		var definition map[string]any
		if err := json.Unmarshal(row.raw, &definition); err != nil {
			return nil, err
		}
		m.form(definition, row.name)
	}
	return m.uses, nil
}

// refuseIfUsed stops a field being deleted while something works from it.
func (a Admin) refuseIfUsed(ctx context.Context, schema meta.ObjectSchema, field meta.FieldDef, graph map[string]meta.ObjectSchema) error {
	uses, err := a.usesOf(ctx, schema.APIName, field.APIName, graph)
	if err != nil || len(uses) == 0 {
		return err
	}
	names := make([]string, len(uses))
	for i, u := range uses {
		names[i] = u.String()
	}
	return api.Fail(http.StatusConflict, fmt.Sprintf("'%s' can't be deleted while these use it: %s. Change them first",
		field.Label, strings.Join(names, "; ")))
}

// follow rewrites everything outside object definitions that names a field:
// under its new name, or without it when to is blank. The graph is the
// objects as they were while it had its old name.
func (a Admin) follow(ctx context.Context, object, field, to string, graph map[string]meta.ObjectSchema) error {
	m := &mentions{object: object, field: field, to: to, graph: graph}
	views, err := a.storedJSON(ctx, viewDefinitions)
	if err != nil {
		return err
	}
	for _, row := range views {
		var definition meta.ViewDef
		if err := json.Unmarshal(row.raw, &definition); err != nil {
			return err
		}
		if m.hit = false; definition.Form == nil {
			m.view(&definition, row.name)
		}
		if err := a.keep(ctx, "views", "definition", row.id, definition, m.hit); err != nil {
			return err
		}
	}
	layouts, err := a.storedJSON(ctx, `SELECT id, object_api_name, name, definition FROM page_layouts ORDER BY id`)
	if err != nil {
		return err
	}
	for _, row := range layouts {
		var definition meta.LayoutDef
		if err := json.Unmarshal(row.raw, &definition); err != nil {
			return err
		}
		m.hit = false
		m.layout(row.object, &definition)
		if err := a.keep(ctx, "page_layouts", "definition", row.id, definition, m.hit); err != nil {
			return err
		}
	}
	forms, err := a.storedJSON(ctx, formDefinitions)
	if err != nil {
		return err
	}
	for _, row := range forms {
		var definition map[string]any
		if err := json.Unmarshal(row.raw, &definition); err != nil {
			return err
		}
		m.hit = false
		m.form(definition, row.name)
		if err := a.keep(ctx, "forms", "definition", row.id, definition, m.hit && to != ""); err != nil {
			return err
		}
	}
	if err := a.followTiles(ctx, views, object, field, to); err != nil {
		return err
	}
	return a.followAccess(ctx, object, field, to)
}

// followTiles renames the figure a dashboard tile draws from a view.
func (a Admin) followTiles(ctx context.Context, views []storedJSON, object, field, to string) error {
	if to == "" {
		return nil // a view that totals the field stops it being deleted
	}
	ours := map[string]bool{}
	for _, v := range views {
		ours[strings.ToUpper(fmt.Sprint(v.id))] = v.object == object
	}
	boards, err := a.storedJSON(ctx, `SELECT id, '', name, tiles FROM dashboards ORDER BY id`)
	if err != nil {
		return err
	}
	for _, row := range boards {
		var tiles []map[string]any
		if err := json.Unmarshal(row.raw, &tiles); err != nil {
			return err
		}
		hit := false
		for _, tile := range tiles {
			view, _ := tile["viewId"].(string)
			measure, _ := tile["measure"].(string)
			function, of, _ := strings.Cut(measure, ":")
			if ours[strings.ToUpper(view)] && of == field {
				tile["measure"], hit = function+":"+to, true
			}
		}
		if err := a.keep(ctx, "dashboards", "tiles", row.id, tiles, hit); err != nil {
			return err
		}
	}
	return nil
}

// followAccess moves what profiles may do with the field.
func (a Admin) followAccess(ctx context.Context, object, field, to string) error {
	profiles, err := a.storedJSON(ctx, `SELECT id, '', name, permissions FROM profiles ORDER BY id`)
	if err != nil {
		return err
	}
	for _, row := range profiles {
		var permissions map[string]any
		if err := json.Unmarshal(row.raw, &permissions); err != nil {
			return err
		}
		fields, _ := permissions["fields"].(map[string]any)
		access, hit := fields[object+"."+field]
		if hit {
			delete(fields, object+"."+field)
			if to != "" {
				fields[object+"."+to] = access
			}
		}
		if err := a.keep(ctx, "profiles", "permissions", row.id, permissions, hit); err != nil {
			return err
		}
	}
	return nil
}

// keep saves a definition that changed.
func (a Admin) keep(ctx context.Context, table, column string, id, value any, changed bool) error {
	if !changed {
		return nil
	}
	_, err := sqlq.Text("UPDATE "+table+" SET "+column+" = ? WHERE id = ?", string(must.Get(json.Marshal(value))), id).Exec(ctx, a.DB.Write)
	return err
}

// PartOf is whether what uses the field is defined by s itself, as a
// plugin's object is by its release.
func (u Use) PartOf(s meta.ObjectSchema) bool {
	if u.object != s.APIName {
		return false
	}
	switch u.Kind {
	case UseName:
		return true
	case UseFormula, UseRollup, UseLookup:
		_, ok := s.Field(u.element)
		return ok
	case UseRule:
		for _, rule := range s.ValidationRules {
			if rule.APIName == u.element {
				return true
			}
		}
	}
	return false
}

// UsesOf is everything that works something out from a field, given the
// objects as they would be after a change.
func (a Admin) UsesOf(ctx context.Context, object, field string, graph map[string]meta.ObjectSchema) ([]Use, error) {
	return a.usesOf(ctx, object, field, graph)
}

// UsesOfObject is everything that needs an object: lookups to it and
// roll-ups of it on the objects that would be left, forms that pick from
// it, and list views people made of it.
func (a Admin) UsesOfObject(ctx context.Context, object string, graph map[string]meta.ObjectSchema) ([]Use, error) {
	var uses []Use
	for _, name := range slices.Sorted(maps.Keys(graph)) {
		s := graph[name]
		if name == object {
			continue
		}
		for _, f := range s.ReferenceFields() {
			if f.ReferenceTo != nil && *f.ReferenceTo == object {
				uses = append(uses, Use{Kind: UseLookup, Label: f.Label, On: s.LabelPlural, object: name, element: f.APIName})
			}
		}
		for _, f := range s.RollupFields() {
			if f.Rollup.Object == object {
				uses = append(uses, Use{Kind: UseRollup, Label: f.Label, On: s.LabelPlural, object: name, element: f.APIName})
			}
		}
	}
	views, err := a.storedJSON(ctx, `SELECT id, object_api_name, name, definition FROM views WHERE object_api_name = $1 AND is_default = $2 ORDER BY name, id`, object, false)
	if err != nil {
		return nil, err
	}
	for _, v := range views {
		uses = append(uses, Use{Kind: UseView, Label: v.name})
	}
	forms, err := a.storedJSON(ctx, formDefinitions)
	if err != nil {
		return nil, err
	}
	for _, row := range forms {
		var definition any
		if err := json.Unmarshal(row.raw, &definition); err != nil {
			return nil, err
		}
		if looksUp(definition, object) {
			uses = append(uses, Use{Kind: UseForm, Label: row.name})
		}
	}
	return uses, nil
}

// looksUp is whether a question anywhere in a form picks from the object.
func looksUp(part any, object string) bool {
	switch v := part.(type) {
	case []any:
		for _, item := range v {
			if looksUp(item, object) {
				return true
			}
		}
	case map[string]any:
		if v["referenceTo"] == object {
			return true
		}
		for _, item := range v {
			if looksUp(item, object) {
				return true
			}
		}
	}
	return false
}
