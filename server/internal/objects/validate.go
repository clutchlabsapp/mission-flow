// Package objects is how administrators define objects: checking a schema
// before it is saved, and keeping the database's indexes in step with it.
package objects

import (
	"errors"
	"slices"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/formula"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
)

// ReservedNames are the record's own columns, which no field may shadow.
var ReservedNames = map[string]bool{
	"id": true, "ownerId": true, "createdAt": true, "updatedAt": true,
	"createdBy": true, "updatedBy": true, "objectApiName": true,
}

// MaxAPINameLength is in characters.
const MaxAPINameLength = 60

// sampleUser stands in for $User while a formula is checked.
var sampleUser = formula.UserVariables(formula.User{
	ID: "00000000-0000-0000-0000-000000000000", Name: "sample", Email: "sample@example.org",
})

// Validate guards a schema before it is saved: names, lookups, formulas,
// and changes that would strand stored data. Previous is the saved version,
// nil for a new object; others are every other object.
func Validate(schema meta.ObjectSchema, previous *meta.ObjectSchema, others []meta.ObjectSchema) error {
	if err := checkAPIName(schema.APIName, "Object"); err != nil {
		return err
	}
	if len(schema.Fields) == 0 {
		return api.BadRequest("An object needs at least one field")
	}
	switch schema.SharingModel {
	case meta.SharingPrivate, meta.SharingPublicRead, meta.SharingPublicReadWrite:
	default:
		return api.BadRequest("sharingModel must be private, publicRead or publicReadWrite")
	}
	graph := map[string]meta.ObjectSchema{}
	for _, other := range others {
		graph[other.APIName] = other
	}
	graph[schema.APIName] = schema
	// Loops first: a roll-up working on itself would otherwise fail on its
	// own unsettled type, which says less about what is wrong.
	if err := checkRollupLoops(graph); err != nil {
		return err
	}
	seen := map[string]bool{}
	for _, field := range schema.Fields {
		if err := checkAPIName(field.APIName, "Field"); err != nil {
			return err
		}
		if ReservedNames[field.APIName] {
			return api.BadRequest("'%s' is a reserved field name", field.APIName)
		}
		if seen[field.APIName] {
			return api.BadRequest("Duplicate field '%s'", field.APIName)
		}
		seen[field.APIName] = true
		if err := checkField(field, schema, graph); err != nil {
			return err
		}
	}
	if err := checkRollupsOn(schema, graph); err != nil {
		return err
	}
	name, ok := schema.Field(schema.NameField)
	if !ok {
		return api.BadRequest("nameField '%s' is not a field on this object", schema.NameField)
	}
	if name.Type == meta.TypeMultipicklist {
		return api.BadRequest("The name field cannot be a multi-select picklist")
	}
	if name.Type == meta.TypeRollup {
		return api.BadRequest("The name field cannot be a roll-up")
	}
	rules := map[string]bool{}
	for _, rule := range schema.ValidationRules {
		if err := checkAPIName(rule.APIName, "Validation rule"); err != nil {
			return err
		}
		if rules[rule.APIName] {
			return api.BadRequest("Duplicate validation rule '%s'", rule.APIName)
		}
		rules[rule.APIName] = true
		if _, err := formula.Check(rule.Condition, schema, graph, "", sampleUser); err != nil {
			return api.BadRequest("Validation rule '%s': %s", rule.Label, reason(err))
		}
		if rule.ErrorField != nil {
			if _, ok := schema.Field(*rule.ErrorField); !ok {
				return api.BadRequest("Validation rule '%s' targets unknown field '%s'", rule.Label, *rule.ErrorField)
			}
		}
	}
	if err := checkAccessRules(schema); err != nil {
		return err
	}
	if previous != nil {
		// A new type would reinterpret the values already stored.
		for _, old := range previous.Fields {
			field, ok := schema.Field(old.APIName)
			if !ok {
				continue
			}
			if field.Type != old.Type {
				return api.BadRequest("Field '%s' cannot change type from %s to %s; create a new field instead", old.APIName, old.Type, field.Type)
			}
			if old.Type == meta.TypeReference && !samePointer(field.ReferenceTo, old.ReferenceTo) {
				return api.BadRequest("Field '%s' cannot change what it references", old.APIName)
			}
			for _, oldColumn := range old.Fields {
				for _, column := range field.Fields {
					if column.APIName == oldColumn.APIName && column.Type != oldColumn.Type {
						return api.BadRequest("Field '%s.%s' cannot change type from %s to %s; create a new field instead",
							old.APIName, column.APIName, oldColumn.Type, column.Type)
					}
				}
			}
		}
	}
	return nil
}

func checkField(field meta.FieldDef, schema meta.ObjectSchema, graph map[string]meta.ObjectSchema) error {
	if field.Encrypted {
		if !meta.EncryptableTypes[field.Type] {
			return api.BadRequest("'%s' cannot be encrypted: only text, long text, email, phone and URL fields can be", field.Label)
		}
		// A fresh nonce per value means no two encrypted values are equal
		// in the database: nothing to index or compare.
		if field.Unique || field.Indexed {
			return api.BadRequest("'%s' cannot be both encrypted and unique or indexed", field.Label)
		}
		if field.APIName == schema.NameField {
			return api.BadRequest("'%s' names the record everywhere it appears, so it cannot be encrypted", field.Label)
		}
	}
	if err := checkDefault(field); err != nil {
		return err
	}
	if err := checkValueList(field, schema); err != nil {
		return err
	}
	switch field.Type {
	case meta.TypeRollup:
		return checkRollup(field, schema, graph)
	case meta.TypeRepeat:
		return checkRepeat(field, schema, graph)
	case meta.TypePicklist, meta.TypeMultipicklist:
		if len(field.PicklistValues) == 0 {
			return api.BadRequest("Picklist '%s' needs at least one value", field.Label)
		}
		seen := map[string]bool{}
		for _, value := range field.PicklistValues {
			if seen[value.Value] {
				return api.BadRequest("Picklist '%s' has duplicate value '%s'", field.Label, value.Value)
			}
			seen[value.Value] = true
		}
	case meta.TypeReference:
		if field.ReferenceTo == nil || *field.ReferenceTo == "" {
			return api.BadRequest("Lookup '%s' must name the object it references", field.Label)
		}
		if _, ok := graph[*field.ReferenceTo]; !ok {
			return api.BadRequest("Lookup '%s' references unknown object '%s'", field.Label, *field.ReferenceTo)
		}
	case meta.TypeFormula:
		if field.Formula == nil || *field.Formula == "" {
			return api.BadRequest("Formula field '%s' needs an expression", field.Label)
		}
		if _, err := formula.Check(*field.Formula, schema, graph, field.APIName, sampleUser); err != nil {
			return api.BadRequest("Formula field '%s': %s", field.Label, reason(err))
		}
		if field.Required || field.Unique {
			return api.BadRequest("Formula field '%s' cannot be required or unique", field.Label)
		}
	}
	return nil
}

// checkDefault checks a field's default is a value the field could hold.
// An auto-number keeps its format there instead, and a formula or a
// repeating section has nothing to default.
func checkDefault(field meta.FieldDef) error {
	if field.Type == meta.TypeAutoNumber || field.Type == meta.TypeRollup || meta.IsBlank(field.DefaultValue) {
		return nil // a roll-up's checks refuse one
	}
	if field.Type == meta.TypeFormula || field.Type == meta.TypeRepeat {
		return api.BadRequest("'%s' cannot have a default value", field.Label)
	}
	as := field
	as.Required = false
	if _, problem := records.Coerce(field.DefaultValue, as); problem != nil {
		return api.BadRequest("Default value for '%s': %s", field.Label, problem.Message)
	}
	return nil
}

// ValidateFields checks fields that stand alone rather than on an object,
// such as a form's questions: names, duplicates, picklists and repeating
// sections. With no object around them, nothing can be looked up or
// calculated, so lookups, formulas and auto-numbers are refused.
func ValidateFields(fields []meta.FieldDef) error {
	seen := map[string]bool{}
	for _, field := range fields {
		if err := checkAPIName(field.APIName, "Field"); err != nil {
			return err
		}
		if seen[field.APIName] {
			return api.BadRequest("Duplicate field '%s'", field.APIName)
		}
		seen[field.APIName] = true
		switch field.Type {
		case meta.TypeReference, meta.TypeFormula, meta.TypeAutoNumber, meta.TypeRollup:
			return api.BadRequest("'%s' cannot be a %s field here", field.Label, field.Type)
		}
		if err := checkField(field, meta.ObjectSchema{Fields: fields}, nil); err != nil {
			return err
		}
	}
	return nil
}

// checkRepeat checks a repeating section: no more than a list of plain
// values, and nothing that would need to compare one row with another.
func checkRepeat(field meta.FieldDef, schema meta.ObjectSchema, graph map[string]meta.ObjectSchema) error {
	if field.Unique || field.Indexed {
		return api.BadRequest("Repeating section '%s' cannot be unique or indexed", field.Label)
	}
	if field.APIName == schema.NameField {
		return api.BadRequest("Repeating section '%s' cannot name the record", field.Label)
	}
	if len(field.Fields) == 0 {
		return api.BadRequest("Repeating section '%s' needs at least one field", field.Label)
	}
	if field.MaxRows != nil && (*field.MaxRows < 1 || *field.MaxRows > meta.MaxRepeatRows) {
		return api.BadRequest("Repeating section '%s' can allow 1 to %d rows", field.Label, meta.MaxRepeatRows)
	}
	seen := map[string]bool{}
	for _, column := range field.Fields {
		if err := checkAPIName(column.APIName, "Field"); err != nil {
			return err
		}
		if seen[column.APIName] {
			return api.BadRequest("Repeating section '%s' has duplicate field '%s'", field.Label, column.APIName)
		}
		seen[column.APIName] = true
		if !meta.RepeatColumnTypes[column.Type] {
			return api.BadRequest("'%s' in repeating section '%s' cannot be a %s field", column.Label, field.Label, column.Type)
		}
		if column.Unique || column.Indexed || column.Encrypted {
			return api.BadRequest("'%s' in repeating section '%s' cannot be unique, indexed or encrypted", column.Label, field.Label)
		}
		if err := checkField(column, schema, graph); err != nil {
			return err
		}
	}
	return nil
}

// checkAPIName allows ASCII letters, digits and underscores, starting with
// a letter: the names go into SQL paths and URLs.
func checkAPIName(name, what string) error {
	if name == "" || len(name) > MaxAPINameLength {
		return api.BadRequest("%s API name must be 1-%d characters", what, MaxAPINameLength)
	}
	if c := name[0]; !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z') {
		return api.BadRequest("%s API name must start with a letter", what)
	}
	for _, c := range name {
		if !(c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z') {
			return api.BadRequest("%s API name may contain only letters, numbers and underscores", what)
		}
	}
	return nil
}

func reason(err error) string {
	var abort api.Abort
	if errors.As(err, &abort) {
		return abort.Reason
	}
	return err.Error()
}

func samePointer(a, b *string) bool {
	return (a == nil) == (b == nil) && (a == nil || *a == *b)
}

// ValidateLayout checks a layout against its object: every field it places
// exists, and every related list follows a lookup back to the object,
// shows columns its child has, and isn't shown twice.
func ValidateLayout(layout meta.LayoutDef, schema meta.ObjectSchema, schemas map[string]meta.ObjectSchema) error {
	for _, section := range layout.Sections {
		for _, ref := range section.Fields {
			if _, ok := schema.Field(ref.FieldAPIName); !ok {
				return api.BadRequest("Unknown field '%s' on %s", ref.FieldAPIName, schema.Label)
			}
		}
	}
	for _, column := range layout.ListViewColumns {
		if err := checkColumn(column, schema, schemas); err != nil {
			return api.BadRequest("List column '%s': %s", column, reason(err))
		}
	}
	shown := map[[2]string]string{}
	for _, list := range layout.RelatedLists {
		pair := [2]string{list.ChildObject, list.ViaField}
		if first, ok := shown[pair]; ok && first == list.Label {
			return api.BadRequest("Related list '%s' is on the page twice; remove one", first)
		} else if ok {
			return api.BadRequest("Related lists '%s' and '%s' show the same records; remove one", first, list.Label)
		}
		shown[pair] = list.Label
		child, ok := schemas[list.ChildObject]
		if !ok {
			return api.BadRequest("Related list '%s' shows unknown object '%s'", list.Label, list.ChildObject)
		}
		via, ok := child.Field(list.ViaField)
		if !ok || via.Type != meta.TypeReference || via.ReferenceTo == nil || *via.ReferenceTo != schema.APIName {
			return api.BadRequest("'%s' does not reference %s", list.ViaField, schema.Label)
		}
		for _, column := range list.Columns {
			if err := checkColumn(column, child, schemas); err != nil {
				return api.BadRequest("Related list '%s', column '%s': %s", list.Label, column, reason(err))
			}
		}
		if list.RowLimit < 1 || list.RowLimit > 200 {
			return api.BadRequest("Related list '%s' must show 1-200 rows", list.Label)
		}
	}
	return nil
}

// checkColumn: a column is a field of the object, or a path through its
// lookups to a field of another.
func checkColumn(column string, schema meta.ObjectSchema, schemas map[string]meta.ObjectSchema) error {
	if records.IsPath(column) {
		_, err := records.ValidateColumn(column, schema, schemas)
		return err
	}
	if _, ok := schema.Field(column); !ok && !records.IsSystemField(column) {
		return api.BadRequest("'%s' is not a field on %s", column, schema.Label)
	}
	return nil
}

// checkValueList keeps a built-in list on the type it is for: country codes
// pronouns and gender on a picklist, race / ethnicity on a multi-select
// picklist, states on a text field beside a country.
func checkValueList(field meta.FieldDef, schema meta.ObjectSchema) error {
	if field.ValueList == nil {
		return nil
	}
	switch *field.ValueList {
	case meta.ValueListCountries:
		if field.Type != meta.TypePicklist {
			return api.BadRequest("'%s' can use the list of countries only as a picklist", field.Label)
		}
	case meta.ValueListPronouns:
		if field.Type != meta.TypePicklist {
			return api.BadRequest("'%s' can use the list of pronouns only as a picklist", field.Label)
		}
	case meta.ValueListGenders:
		if field.Type != meta.TypePicklist {
			return api.BadRequest("'%s' can use the list of genders only as a picklist", field.Label)
		}
	case meta.ValueListRaceEthnicity:
		if field.Type != meta.TypeMultipicklist {
			return api.BadRequest("'%s' can use the list of races and ethnicities only as a multi-select picklist", field.Label)
		}
	case meta.ValueListRelationships:
		return checkRelationships(field, schema)
	case meta.ValueListSubdivisions:
		if field.Type != meta.TypeText {
			return api.BadRequest("'%s' can use the list of states only as a text field", field.Label)
		}
		if !slices.ContainsFunc(schema.Fields, func(f meta.FieldDef) bool {
			return f.ValueList != nil && *f.ValueList == meta.ValueListCountries
		}) {
			return api.BadRequest("'%s' offers the states of a country, so the object needs a country picklist", field.Label)
		}
	}
	return nil
}

// checkRelationships keeps a list of relationships workable: one per object,
// beside the lookups its pairs are kept through, and every choice naming a
// reverse in the same list, so the other side's record can always be made.
func checkRelationships(field meta.FieldDef, schema meta.ObjectSchema) error {
	if field.Type != meta.TypePicklist {
		return api.BadRequest("'%s' can use the list of relationships only as a picklist", field.Label)
	}
	if field.RestrictedPicklist != nil && !*field.RestrictedPicklist {
		return api.BadRequest("'%s' must be limited to its list, so every relationship has a reverse", field.Label)
	}
	if t, _ := schema.RelationshipType(); t.APIName != field.APIName {
		return api.BadRequest("An object can have only one list of relationships")
	}
	lookup := func(name string) *string {
		f, ok := schema.Field(name)
		if !ok || f.Type != meta.TypeReference || f.ReferenceTo == nil {
			return nil
		}
		return f.ReferenceTo
	}
	person, related, mirror := lookup(meta.RelationshipPerson), lookup(meta.RelationshipRelated), lookup(meta.RelationshipMirror)
	if person == nil || related == nil || *person != *related {
		return api.BadRequest("'%s' needs lookups named person and relatedPerson to the same object", field.Label)
	}
	if mirror == nil || *mirror != schema.APIName {
		return api.BadRequest("'%s' needs a lookup named mirror to %s itself", field.Label, schema.Label)
	}
	values := map[string]bool{}
	for _, v := range field.PicklistValues {
		values[v.Value] = true
	}
	for _, v := range field.PicklistValues {
		if v.Reverse == "" {
			return api.BadRequest("'%s' needs a reverse, such as child for parent", v.Label)
		}
		if !values[v.Reverse] {
			return api.BadRequest("The reverse of '%s' is '%s', which is not in the list", v.Label, v.Reverse)
		}
	}
	return nil
}
