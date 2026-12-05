package records

import (
	"context"
	"net/http"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server-go/internal/api"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/formula"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/meta"
)

// A view column may read through lookups, as person.email does on a
// transaction. Such columns are display only: filters, sorts and groups
// run in SQL over the record's own values, where another record's value
// cannot take part.

// IsPath is true for a column that reads through a lookup.
func IsPath(column string) bool { return strings.Contains(column, ".") }

// ValidateColumn checks a related column can be shown, returning the field
// it lands on.
func ValidateColumn(path string, schema meta.ObjectSchema, schemas map[string]meta.ObjectSchema) (meta.FieldDef, error) {
	field, err := formula.Resolve(path, schema, schemas)
	if err != nil {
		return field, api.Fail(http.StatusBadRequest, err.Error())
	}
	// The other record's lookups carry no label at this depth, so the column
	// would show a bare id.
	if field.Type == meta.TypeReference {
		return field, api.Fail(http.StatusBadRequest, "'"+path+"' ends on a lookup; pick a field on the record it points at instead")
	}
	return field, nil
}

// ColumnFields is a view's columns as fields, in order, without those the
// caller may not see. A related column is the field it lands on, named by
// its path and labelled with the lookups that lead to it: "Person › Email".
func ColumnFields(columns []string, schema meta.ObjectSchema, schemas map[string]meta.ObjectSchema, caller *auth.Context) []meta.FieldDef {
	fields := []meta.FieldDef{}
	for _, column := range columns {
		if !IsPath(column) {
			if field, ok := schema.Field(column); ok && caller.FieldAccess(schema.APIName, column) != meta.FieldHidden {
				fields = append(fields, field)
			}
			continue
		}
		if field, ok := relatedField(column, schema, schemas, caller); ok {
			fields = append(fields, field)
		}
	}
	return fields
}

func relatedField(path string, schema meta.ObjectSchema, schemas map[string]meta.ObjectSchema, caller *auth.Context) (meta.FieldDef, bool) {
	segments := strings.Split(path, ".")
	current := schema
	var labels []string
	for _, segment := range segments[:len(segments)-1] {
		lookup, ok := current.Field(segment)
		if !ok || lookup.Type != meta.TypeReference || lookup.ReferenceTo == nil ||
			caller.FieldAccess(current.APIName, segment) == meta.FieldHidden {
			return meta.FieldDef{}, false
		}
		next, ok := schemas[*lookup.ReferenceTo]
		if !ok || !caller.Object(next.APIName).Read {
			return meta.FieldDef{}, false
		}
		labels = append(labels, lookup.Label)
		current = next
	}
	last := segments[len(segments)-1]
	field, ok := current.Field(last)
	if !ok || field.IsComputed() || field.Type == meta.TypeReference || caller.FieldAccess(current.APIName, last) == meta.FieldHidden {
		return meta.FieldDef{}, false
	}
	field.APIName = path
	field.Label = strings.Join(append(labels, field.Label), " › ")
	// Required and unique describe the other object's records, not this one.
	field.Required = false
	field.Unique = false
	return field, true
}

// FillColumns writes each related column's value into the records' data
// under its path, where an own field's value sits. The resolver checks
// access at each hop, so what the caller may not see comes back blank.
func (s *Service) FillColumns(ctx context.Context, records []Record, columns []string, schema meta.ObjectSchema) error {
	var paths []string
	for _, column := range columns {
		if IsPath(column) {
			paths = append(paths, column)
		}
	}
	if len(paths) == 0 || len(records) == 0 {
		return nil
	}
	schemas, err := s.Schemas(ctx)
	if err != nil {
		return err
	}
	rows := make([]Stored, len(records))
	for i, record := range records {
		rows[i] = Stored{ID: record.ID, Data: record.Data}
	}
	resolver := Resolver{DB: s.DB.Read, Flavor: s.DB.Flavor, Cipher: s.Cipher, Caller: s.Caller, Schemas: schemas}
	found, err := resolver.Resolve(ctx, paths, schema, rows)
	if err != nil {
		return err
	}
	for _, record := range records {
		for _, path := range paths {
			record.Data[path] = found[record.ID][path]
		}
	}
	return nil
}
