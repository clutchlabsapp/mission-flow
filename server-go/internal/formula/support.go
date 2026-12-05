package formula

import (
	"sort"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server-go/internal/meta"
)

// User is who a formula runs as, for the $User variables.
type User struct {
	ID      string
	Name    string
	Email   string
	IsAdmin bool
}

// UserVariables are $User.id, $User.name, $User.email and $User.isAdmin.
func UserVariables(user User) map[string]any {
	return map[string]any{
		"$User.id":      user.ID,
		"$User.name":    user.Name,
		"$User.email":   user.Email,
		"$User.isAdmin": user.IsAdmin,
	}
}

// FieldContext has every field of the object, null where the record has no
// value, so a formula sees blanks rather than unknown names.
func FieldContext(schema meta.ObjectSchema, values map[string]any) map[string]any {
	fields := make(map[string]any, len(schema.Fields))
	for _, field := range schema.Fields {
		fields[field.APIName] = values[field.APIName]
	}
	return fields
}

// SchemaRelationshipPaths is every path the object's formula fields read
// through lookups, sorted.
func SchemaRelationshipPaths(schema meta.ObjectSchema) []string {
	seen := map[string]bool{}
	for _, field := range schema.Fields {
		if field.IsComputed() && field.Formula != nil {
			for _, path := range SourceRelationshipPaths(*field.Formula) {
				seen[path] = true
			}
		}
	}
	paths := make([]string, 0, len(seen))
	for path := range seen {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	return paths
}

// Computed is the record's values with its formula fields worked out. A
// formula that fails shows as blank. related holds values read through
// lookups by path; paths the user may not see are absent, so read as blank.
func Computed(schema meta.ObjectSchema, values map[string]any, user User, related map[string]any) map[string]any {
	var formulas []meta.FieldDef
	for _, field := range schema.Fields {
		if field.IsComputed() && field.Formula != nil {
			formulas = append(formulas, field)
		}
	}
	if len(formulas) == 0 {
		return values
	}
	result := make(map[string]any, len(values)+len(formulas))
	for key, value := range values {
		result[key] = value
	}
	fields := FieldContext(schema, values)
	for _, path := range SchemaRelationshipPaths(schema) {
		fields[path] = related[path]
	}
	context := Context{Fields: fields, Variables: UserVariables(user)}
	for _, field := range formulas {
		value, err := Evaluate(*field.Formula, context)
		if err != nil {
			value = nil
		}
		result[field.APIName] = value
	}
	return result
}

// Check compiles a formula against an object, so saving a schema and the
// admin screen's syntax check give the same reasons, and returns its value
// on an empty record.
//
// Formula fields may read through lookups; validation rules may not, since
// a related value hidden from some users would quietly weaken the rule for
// them. A formula field never reads itself or another formula.
func Check(source string, schema meta.ObjectSchema, schemas map[string]meta.ObjectSchema,
	allowRelationships bool, excluding string, variables map[string]any) (any, error) {
	expr, err := Parse(source)
	if err != nil {
		return nil, err
	}
	fields := FieldContext(schema, nil)
	if excluding != "" {
		delete(fields, excluding)
	}
	// In name order, so the same formula always reports the same problem.
	names := make([]string, 0)
	for name := range Identifiers(expr) {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		switch {
		case strings.HasPrefix(name, "$"):
		case strings.Contains(name, "."):
			if !allowRelationships {
				return nil, &Error{"'" + name + "' reads a related record. Validation rules can only use fields on this record — add a formula field for it and test that instead"}
			}
			if _, err := Resolve(name, schema, schemas); err != nil {
				return nil, err
			}
			fields[name] = nil
		default:
			if local, ok := schema.Field(name); ok && local.IsComputed() && local.APIName != excluding {
				return nil, &Error{"'" + name + "' is a formula field. Formulas cannot read other formulas; reference the fields it is built from instead"}
			}
		}
	}
	return EvaluateExpr(expr, Context{Fields: fields, Variables: variables})
}

