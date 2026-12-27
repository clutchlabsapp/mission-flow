package pluginrun

import (
	"context"
	"encoding/json"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins/jsvm"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// objectInfo is what schema.get tells a plugin about an object it may read.
type objectInfo struct {
	APIName     string      `json:"apiName"`
	Label       string      `json:"label"`
	LabelPlural string      `json:"labelPlural"`
	NameField   string      `json:"nameField"`
	Fields      []fieldInfo `json:"fields"`
}

// fieldInfo is one field the caller can see. Editable is whether the
// caller may set it: the object and field allow it, and nobody works it out.
// Unique is no two records sharing a value; Encrypted is the value being
// stored encrypted, so a plugin knows not to keep a copy of it.
type fieldInfo struct {
	APIName        string               `json:"apiName"`
	Label          string               `json:"label"`
	Type           meta.FieldType       `json:"type"`
	Required       bool                 `json:"required"`
	Unique         bool                 `json:"unique"`
	Encrypted      bool                 `json:"encrypted"`
	Editable       bool                 `json:"editable"`
	ReferenceTo    *string              `json:"referenceTo,omitempty"`
	PicklistValues []meta.PicklistValue `json:"picklistValues,omitempty"`
	Fields         []fieldInfo          `json:"fields,omitempty"`
}

// linkInfo is one lookup field, on any object, that points at the object
// asked about. Read and Edit say whether the caller may find and change
// the records it links, so a plugin can tell what it can't move.
type linkInfo struct {
	Object           string                `json:"object"`
	ObjectLabel      string                `json:"objectLabel"`
	Field            string                `json:"field"`
	FieldLabel       string                `json:"fieldLabel"`
	DeleteConstraint meta.DeleteConstraint `json:"deleteConstraint"`
	Read             bool                  `json:"read"`
	Edit             bool                  `json:"edit"`
}

// accessInfo is what the caller may do with one object.
type accessInfo struct {
	Object string `json:"object"`
	Label  string `json:"label"`
	Create bool   `json:"create"`
	Edit   bool   `json:"edit"`
	Delete bool   `json:"delete"`
}

// schemaHosts add schema.access, schema.get and schema.linksTo. The last
// two answer only about an object the caller may read.
func (r *Runner) schemaHosts(h map[string]jsvm.Host, caller *auth.Context) {
	h["schema.access"] = func(ctx context.Context, raw json.RawMessage) (any, error) {
		if err := args(raw); err != nil {
			return nil, err
		}
		all, err := store.Schemas(ctx, r.DB)
		if err != nil {
			return nil, err
		}
		out := []accessInfo{}
		for _, schema := range all {
			if may := caller.Object(schema.APIName); may.Read {
				out = append(out, accessInfo{Object: schema.APIName, Label: schema.Label,
					Create: may.Create, Edit: may.Edit, Delete: may.Delete})
			}
		}
		return out, nil
	}
	h["schema.get"] = func(ctx context.Context, raw json.RawMessage) (any, error) {
		var object string
		if err := args(raw, &object); err != nil {
			return nil, err
		}
		schema, err := r.schema(ctx, caller, object)
		if err != nil {
			return nil, err
		}
		edit := caller.Object(object).Edit
		return objectInfo{APIName: schema.APIName, Label: schema.Label, LabelPlural: schema.LabelPlural,
			NameField: schema.NameField, Fields: visibleFields(caller, object, schema.Fields, edit)}, nil
	}
	h["schema.linksTo"] = func(ctx context.Context, raw json.RawMessage) (any, error) {
		var object string
		if err := args(raw, &object); err != nil {
			return nil, err
		}
		if _, err := r.schema(ctx, caller, object); err != nil {
			return nil, err
		}
		all, err := store.Schemas(ctx, r.DB)
		if err != nil {
			return nil, err
		}
		return linksTo(caller, object, all), nil
	}
}

// visibleFields are the fields the caller can see, in order.
func visibleFields(caller *auth.Context, object string, fields []meta.FieldDef, edit bool) []fieldInfo {
	out := []fieldInfo{}
	for _, field := range fields {
		access := caller.FieldAccess(object, field.APIName)
		if access == meta.FieldHidden {
			continue
		}
		editable := edit && access == meta.FieldEdit && !field.IsComputed() && !field.SetBySystem()
		info := fieldInfo{APIName: field.APIName, Label: field.Label, Type: field.Type, Required: field.Required,
			Unique: field.Unique, Encrypted: field.Encrypted, Editable: editable, ReferenceTo: field.ReferenceTo, PicklistValues: field.PicklistValues}
		if field.Type == meta.TypeRepeat {
			// A section's columns follow the section's own access.
			for _, column := range field.Fields {
				info.Fields = append(info.Fields, fieldInfo{APIName: column.APIName, Label: column.Label, Type: column.Type,
					Required: column.Required, Editable: editable, PicklistValues: column.PicklistValues})
			}
		}
		out = append(out, info)
	}
	return out
}

// linksTo is every lookup to object, custom objects' included, whether or
// not the caller may read them: a plugin that moves links must know what
// it would leave behind.
func linksTo(caller *auth.Context, object string, all []meta.ObjectSchema) []linkInfo {
	out := []linkInfo{}
	for _, schema := range all {
		access := caller.Object(schema.APIName)
		for _, field := range schema.ReferenceFields() {
			if field.ReferenceTo == nil || *field.ReferenceTo != object {
				continue
			}
			fieldAccess := caller.FieldAccess(schema.APIName, field.APIName)
			rule := meta.DeleteSetNull
			if field.DeleteConstraint != nil {
				rule = *field.DeleteConstraint
			}
			read := access.Read && fieldAccess != meta.FieldHidden
			out = append(out, linkInfo{Object: schema.APIName, ObjectLabel: schema.Label, Field: field.APIName,
				FieldLabel: field.Label, DeleteConstraint: rule, Read: read,
				Edit: read && access.Edit && fieldAccess == meta.FieldEdit})
		}
	}
	return out
}
