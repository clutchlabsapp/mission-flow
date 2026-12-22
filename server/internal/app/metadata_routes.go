package app

import (
	"context"
	"net/http"
	"sort"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// Read-only metadata for the web app: which objects there are, their fields
// and their layouts, all cut down to what the caller's profile may see.
func (a *App) metadataRoutes(router *api.Router) {
	router.Handle("GET /api/metadata/objects", a.objects)
	router.Handle("GET /api/metadata/objects/{object}", a.object)
	router.Handle("GET /api/metadata/objects/{object}/layout", a.layout)
}

// schema is an active object's definition, or a 404.
func (a *App) schema(ctx context.Context, apiName string) (*meta.ObjectSchema, error) {
	schema, err := store.Schema(ctx, a.DB, apiName)
	if err == nil && schema == nil {
		err = api.Fail(http.StatusNotFound, "Unknown object '"+apiName+"'")
	}
	return schema, err
}

var errForbidden = api.Fail(http.StatusForbidden, "Forbidden")

type objectSummary struct {
	APIName          string                `json:"apiName"`
	Label            string                `json:"label"`
	LabelPlural      string                `json:"labelPlural"`
	ShowInNavigation bool                  `json:"showInNavigation"`
	DisplayOrder     *int                  `json:"displayOrder,omitempty"`
	Permission       meta.ObjectPermission `json:"permission"`
}

// objects lists the objects the caller may read, in navigation order: by
// display order, unset last, then by plural label.
func (a *App) objects(r *http.Request) (any, error) {
	caller, err := auth.Require(r)
	if err != nil {
		return nil, err
	}
	schemas, err := store.Schemas(r.Context(), a.DB)
	if err != nil {
		return nil, err
	}
	words, err := a.wordsFor(r)
	if err != nil {
		return nil, err
	}
	summaries := []objectSummary{}
	for _, schema := range schemas {
		permission := caller.Object(schema.APIName)
		if !permission.Read {
			continue
		}
		// The labels are words an administrator can rewrite; the api name
		// is what the app matches on, so it never travels translated.
		root := objectRoot(schema.APIName)
		summaries = append(summaries, objectSummary{
			APIName:          schema.APIName,
			Label:            say(words, root+".label", schema.Label),
			LabelPlural:      say(words, root+".labelPlural", schema.LabelPlural),
			ShowInNavigation: schema.ShowInNavigation, DisplayOrder: schema.DisplayOrder, Permission: permission,
		})
	}
	order := func(s objectSummary) int {
		if s.DisplayOrder == nil {
			return int(^uint(0) >> 1)
		}
		return *s.DisplayOrder
	}
	sort.SliceStable(summaries, func(i, j int) bool {
		if order(summaries[i]) != order(summaries[j]) {
			return order(summaries[i]) < order(summaries[j])
		}
		return summaries[i].LabelPlural < summaries[j].LabelPlural
	})
	return summaries, nil
}

type objectDetail struct {
	Schema      meta.ObjectSchema           `json:"schema"`
	Permission  meta.ObjectPermission       `json:"permission"`
	FieldAccess map[string]meta.FieldAccess `json:"fieldAccess"`
}

// object is one object's definition without the fields the caller may not
// see, and the access they have to each one left. Formulas are read-only.
func (a *App) object(r *http.Request) (any, error) {
	caller, err := auth.Require(r)
	if err != nil {
		return nil, err
	}
	apiName := r.PathValue("object")
	schema, err := a.schema(r.Context(), apiName)
	if err != nil {
		return nil, err
	}
	permission := caller.Object(apiName)
	if !permission.Read {
		return nil, errForbidden
	}
	words, err := a.wordsFor(r)
	if err != nil {
		return nil, err
	}
	access := map[string]meta.FieldAccess{}
	visible := []meta.FieldDef{}
	for _, field := range schema.Fields {
		fieldAccess := caller.FieldAccess(apiName, field.APIName)
		if fieldAccess == meta.FieldHidden {
			continue
		}
		if field.IsComputed() {
			fieldAccess = meta.FieldRead
		}
		access[field.APIName] = fieldAccess
		visible = append(visible, field)
	}
	filtered := *schema
	filtered.Fields = visible
	if !caller.Can(meta.AdminData) {
		// Formula sources and rule conditions name other objects and their
		// fields, and say exactly what blocks a save: the design of the
		// database, not anything a reader needs to read or edit a record.
		filtered.Fields = withoutFormulas(visible)
		filtered.ValidationRules = []meta.ValidationRule{}
	}
	// Labels, help, choices and validation messages are words an
	// administrator can rewrite, so they arrive in the language this person
	// asked for. Api names, types and formulas are not words, and stay as
	// they are.
	return objectDetail{Schema: translateSchema(words, filtered), Permission: permission, FieldAccess: access}, nil
}

// withoutFormulas is the fields with each formula's source left out, in
// repeating sections too. The type it works out to stays, for display.
func withoutFormulas(fields []meta.FieldDef) []meta.FieldDef {
	stripped := make([]meta.FieldDef, len(fields))
	for i, field := range fields {
		field.Formula = nil
		if field.Fields != nil {
			field.Fields = withoutFormulas(field.Fields)
		}
		stripped[i] = field
	}
	return stripped
}

// layout is the object's layout without hidden fields, sections left empty,
// or related lists of objects the caller cannot read.
func (a *App) layout(r *http.Request) (any, error) {
	caller, err := auth.Require(r)
	if err != nil {
		return nil, err
	}
	apiName := r.PathValue("object")
	schema, err := a.schema(r.Context(), apiName)
	if err != nil {
		return nil, err
	}
	if !caller.Object(apiName).Read {
		return nil, errForbidden
	}
	stored, err := store.DefaultLayout(r.Context(), a.DB, apiName)
	if err != nil {
		return nil, err
	}
	generated, err := a.generatedLayout(r.Context(), *schema)
	if err != nil {
		return nil, err
	}
	if stored == nil {
		stored = &generated
	}
	layout := meta.LayoutDef{Sections: []meta.LayoutSection{}, RelatedLists: []meta.RelatedList{}, ListViewColumns: stored.ListViewColumns}
	for _, section := range stored.Sections {
		fields := []meta.LayoutFieldRef{}
		for _, ref := range section.Fields {
			if caller.FieldAccess(apiName, ref.FieldAPIName) != meta.FieldHidden {
				fields = append(fields, ref)
			}
		}
		if len(fields) > 0 {
			section.Fields = fields
			layout.Sections = append(layout.Sections, section)
		}
	}
	for _, related := range stored.RelatedLists {
		if caller.Object(related.ChildObject).Read {
			layout.RelatedLists = append(layout.RelatedLists, related)
		}
	}
	if len(layout.ListViewColumns) == 0 {
		layout.ListViewColumns = generated.ListViewColumns
	}
	return layout, nil
}
