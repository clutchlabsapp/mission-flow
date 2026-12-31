package meta

import "reflect"

// FieldType is what a field holds, and so how it is validated, stored,
// compared and shown.
type FieldType string

const (
	TypeText          FieldType = "text"
	TypeTextarea      FieldType = "textarea"
	TypeEmail         FieldType = "email"
	TypePhone         FieldType = "phone"
	TypeURL           FieldType = "url"
	TypeNumber        FieldType = "number"
	TypeCurrency      FieldType = "currency"
	TypePercent       FieldType = "percent"
	TypeCheckbox      FieldType = "checkbox"
	TypeDate          FieldType = "date"
	TypeDatetime      FieldType = "datetime"
	TypePicklist      FieldType = "picklist"
	TypeMultipicklist FieldType = "multipicklist"
	TypeReference     FieldType = "reference"
	TypeAutoNumber    FieldType = "autoNumber"
	TypeFormula       FieldType = "formula"
	// TypeRollup is stored like any value but set by the server: a count,
	// total, average, lowest or highest over the records that look this one
	// up, worked out again whenever one of them changes.
	TypeRollup FieldType = "rollup"
	// TypeRepeat is a repeating section: a list of rows kept inside the
	// record, each with a value for each of the section's own fields.
	TypeRepeat FieldType = "repeat"
)

// RepeatColumnTypes are the types a repeating section's fields may have:
// values that stand on their own, with nothing to look up or work out.
var RepeatColumnTypes = map[FieldType]bool{
	TypeText: true, TypeTextarea: true, TypeEmail: true, TypePhone: true, TypeURL: true,
	TypeNumber: true, TypeCurrency: true, TypePercent: true, TypeCheckbox: true,
	TypeDate: true, TypeDatetime: true, TypePicklist: true, TypeMultipicklist: true,
}

// MaxRepeatRows caps every repeating section, whatever its own limit.
const MaxRepeatRows = 200

// FieldTypes lists every type.
var FieldTypes = []FieldType{
	TypeText, TypeTextarea, TypeEmail, TypePhone, TypeURL,
	TypeNumber, TypeCurrency, TypePercent, TypeCheckbox, TypeDate, TypeDatetime,
	TypePicklist, TypeMultipicklist, TypeReference, TypeAutoNumber, TypeFormula, TypeRollup, TypeRepeat,
}

func (t *FieldType) UnmarshalJSON(data []byte) error {
	return decodeEnum(data, t, FieldTypes...)
}

// PicklistValue is one choice: what is stored, what is shown, and whether it
// can still be picked. Reverse, on a list of relationships, is the value the
// other person's side takes: child for parent, spouse for spouse.
type PicklistValue struct {
	Value   string `json:"value"`
	Label   string `json:"label"`
	Active  bool   `json:"active"`
	Reverse string `json:"reverse,omitempty"`
}

func (p *PicklistValue) UnmarshalJSON(data []byte) error {
	type plain PicklistValue
	// All three keys are required; active has no default.
	value := plain{}
	if err := decodeWith(data, &value, "value", "label", "active"); err != nil {
		return err
	}
	*p = PicklistValue(value)
	return nil
}

// ValueList is a built-in list of choices a field takes from.
type ValueList string

const (
	ValueListCountries     ValueList = "countries"
	ValueListSubdivisions  ValueList = "subdivisions"
	ValueListPronouns      ValueList = "pronouns"
	ValueListGenders       ValueList = "genders"
	ValueListRaceEthnicity ValueList = "raceEthnicity"
	ValueListRelationships ValueList = "relationships"
)

func (v *ValueList) UnmarshalJSON(data []byte) error {
	return decodeEnum(data, v, ValueListCountries, ValueListSubdivisions, ValueListPronouns, ValueListGenders, ValueListRaceEthnicity, ValueListRelationships)
}

// DeleteConstraint is what happens to child records when the parent a lookup
// points at is deleted.
type DeleteConstraint string

const (
	// DeleteCascade deletes the children too, master-detail style.
	DeleteCascade DeleteConstraint = "cascade"
	// DeleteRestrict blocks the parent's delete.
	DeleteRestrict DeleteConstraint = "restrict"
	// DeleteSetNull clears the lookup; the default.
	DeleteSetNull DeleteConstraint = "setNull"
)

func (d *DeleteConstraint) UnmarshalJSON(data []byte) error {
	return decodeEnum(data, d, DeleteCascade, DeleteRestrict, DeleteSetNull)
}

// FieldDef is one field of an object. Optional settings are pointers or
// omitted when empty, so they stay out of the JSON.
type FieldDef struct {
	APIName  string    `json:"apiName"`
	Label    string    `json:"label"`
	Type     FieldType `json:"type"`
	Required bool      `json:"required"`
	Unique   bool      `json:"unique"`
	// Indexed gives the field its own database index, so filters and sorts
	// on it stop scanning every record of the object.
	Indexed      bool    `json:"indexed"`
	HelpText     *string `json:"helpText,omitempty"`
	DefaultValue any     `json:"defaultValue,omitempty"`
	// TrackHistory keeps the field's changes in the permanent audit trail.
	// Absent means yes: history is opt-out, because a field nobody thought
	// to tick is exactly the one an auditor asks about later.
	TrackHistory *bool `json:"trackHistory,omitempty"`
	// Encrypted stores the value sealed with ENCRYPTION_KEY. It can be read
	// and edited like any other, but not searched, filtered, sorted, grouped,
	// totalled, indexed or kept unique. Text-like types only.
	Encrypted bool `json:"encrypted"`

	// text
	MaxLength *int `json:"maxLength,omitempty"`
	// number, currency, percent
	Precision *int     `json:"precision,omitempty"`
	Scale     *int     `json:"scale,omitempty"`
	MinValue  *float64 `json:"minValue,omitempty"`
	MaxValue  *float64 `json:"maxValue,omitempty"`
	// picklist
	PicklistValues     []PicklistValue `json:"picklistValues,omitempty"`
	RestrictedPicklist *bool           `json:"restrictedPicklist,omitempty"`
	// ValueList names a built-in list the screen offers: ValueListCountries
	// on a picklist of country codes shows each country's name in the
	// reader's language; ValueListSubdivisions on a text field offers the
	// states or provinces of the record's country, where the app knows them;
	// ValueListPronouns marks the picklist of pronouns that people who sign
	// in choose theirs from; ValueListGenders and ValueListRaceEthnicity mark
	// the standard demographic picklists, whose choices admins can change;
	// ValueListRelationships marks the type of a relationship between two
	// records of one object, each choice naming its reverse, and the server
	// keeps a mirror record for the other side (see RelationshipFields).
	ValueList *ValueList `json:"valueList,omitempty"`
	// reference
	ReferenceTo      *string           `json:"referenceTo,omitempty"`
	RelationshipName *string           `json:"relationshipName,omitempty"`
	DeleteConstraint *DeleteConstraint `json:"deleteConstraint,omitempty"`
	// formula
	Formula           *string    `json:"formula,omitempty"`
	FormulaReturnType *FieldType `json:"formulaReturnType,omitempty"`

	// rollup
	Rollup *RollupDef `json:"rollup,omitempty"`

	// Fields are a repeating section's own fields: the columns of each row.
	Fields []FieldDef `json:"fields,omitempty"`
	// MaxRows caps a repeating section's rows below MaxRepeatRows.
	MaxRows *int `json:"maxRows,omitempty"`
}

func (f *FieldDef) UnmarshalJSON(data []byte) error {
	type plain FieldDef
	value := plain{}
	if err := decodeWith(data, &value, "apiName", "label", "type"); err != nil {
		return err
	}
	*f = FieldDef(value)
	return nil
}

// IsComputed is true for formula fields, which are worked out on read and
// never stored.
func (f FieldDef) IsComputed() bool { return f.Type == TypeFormula }

// SetBySystem is true for fields that are stored but never taken from what
// someone types: auto-numbers, given once when the record is created, and
// roll-ups, worked out from the records that look this one up.
func (f FieldDef) SetBySystem() bool { return f.Type == TypeAutoNumber || f.Type == TypeRollup }

// ValueType is the kind of value the field holds: a formula's says what it
// gives, or stays formula when it does not say.
func (f FieldDef) ValueType() FieldType {
	if f.IsComputed() && f.FormulaReturnType != nil {
		return *f.FormulaReturnType
	}
	if f.Type == TypeRollup && f.Rollup != nil && f.Rollup.ResultType != "" {
		return f.Rollup.ResultType
	}
	return f.Type
}

// Incomparable says why a field's stored values cannot be filtered, sorted,
// grouped or matched on, or "" when they can. An encrypted value is sealed
// afresh each time, and a repeating section is a list of rows.
func (f FieldDef) Incomparable() string {
	switch {
	case f.Encrypted:
		return "encrypted"
	case f.Type == TypeRepeat:
		return "a repeating section"
	}
	return ""
}

// TracksHistory says whether changes are recorded. A formula has no stored
// value to have changed, so it never is, whatever the flag says.
func (f FieldDef) TracksHistory() bool {
	return !f.IsComputed() && (f.TrackHistory == nil || *f.TrackHistory)
}

// NeedsIndex is true when the field gets a database index. Lookups back
// related lists, unique fields are checked on every save, and auto-numbers
// need their high-water mark, so all three are indexed whether or not an
// admin ticked the box.
func (f FieldDef) NeedsIndex() bool {
	if f.IsComputed() {
		return false
	}
	return f.Indexed || f.Unique || f.Type == TypeReference || f.Type == TypeAutoNumber
}

// EncryptableTypes are the text-like types: their value is something to
// keep secret and to read, never something to count, total or sort by.
var EncryptableTypes = map[FieldType]bool{
	TypeText: true, TypeTextarea: true, TypeEmail: true, TypePhone: true, TypeURL: true,
}

// RollupDef is what a roll-up field works out: Function over the Object
// records whose Via lookup points at this record, counting only those that
// pass every filter.
type RollupDef struct {
	// Object is the child object, whose records are counted or totalled.
	Object string `json:"object"`
	// Via is the lookup on Object that points at this object.
	Via      string            `json:"via"`
	Function AggregateFunction `json:"function"`
	// Field is the child field totalled, averaged or compared; absent for
	// count.
	Field *string `json:"field,omitempty"`
	// OrderBy is the child's date or date-time field that picks the record
	// first and last take Field from: the earliest or the latest.
	OrderBy *string      `json:"orderBy,omitempty"`
	Filters []ViewFilter `json:"filters,omitempty"`
	// ResultType is the kind of value worked out: number for a count, and
	// otherwise the type of Field. The server sets it when the field is
	// saved.
	ResultType FieldType `json:"resultType,omitempty"`
	// ResultPicklistValues and ResultReferenceTo describe a first or last
	// value taken from a picklist or a lookup, so it can show as one. The
	// server fills them in from Field whenever the schema is read.
	ResultPicklistValues []PicklistValue `json:"resultPicklistValues,omitempty"`
	ResultReferenceTo    *string         `json:"resultReferenceTo,omitempty"`
}

// PicksOne is true for first and last, which take one record's value
// rather than working something out from them all.
func (r RollupDef) PicksOne() bool { return r.Function == AggFirst || r.Function == AggLast }

func (r *RollupDef) UnmarshalJSON(data []byte) error {
	type plain RollupDef
	value := plain{}
	if err := decodeWith(data, &value, "object", "via", "function"); err != nil {
		return err
	}
	*r = RollupDef(value)
	return nil
}

// Dated is true when a filter compares with today, so the value can change
// overnight with no record changing.
func (r RollupDef) Dated() bool {
	for _, filter := range r.Filters {
		if filter.Op.IsRelativeDate() {
			return true
		}
	}
	return false
}

// Reads is every child field the roll-up looks at: the one it works on and
// the ones its filters compare.
func (r RollupDef) Reads() []string {
	names := []string{r.Via}
	if r.Field != nil {
		names = append(names, *r.Field)
	}
	if r.OrderBy != nil {
		names = append(names, *r.OrderBy)
	}
	for _, filter := range r.Filters {
		names = append(names, filter.Field)
	}
	return names
}

// LinkRollups fills in, on each first or last roll-up, the picklist values
// or lookup target of the field it takes, so the value shows as that field
// would. Read from the field each time, they follow its changes.
func LinkRollups(schemas []ObjectSchema) {
	byName := map[string]ObjectSchema{}
	for _, schema := range schemas {
		byName[schema.APIName] = schema
	}
	// A roll-up may take another first or last roll-up, so go round until
	// nothing changes; each round reaches one step further.
	for range len(schemas) + 1 {
		changed := false
		for i, schema := range schemas {
			for j, field := range schema.Fields {
				if field.Type != TypeRollup || field.Rollup == nil || !field.Rollup.PicksOne() || field.Rollup.Field == nil {
					continue
				}
				source, ok := byName[field.Rollup.Object].Field(*field.Rollup.Field)
				if !ok {
					continue
				}
				values, target := source.PicklistValues, source.ReferenceTo
				if source.Type == TypeRollup && source.Rollup != nil {
					values, target = source.Rollup.ResultPicklistValues, source.Rollup.ResultReferenceTo
				}
				rollup := *field.Rollup
				if reflect.DeepEqual(rollup.ResultPicklistValues, values) && reflect.DeepEqual(rollup.ResultReferenceTo, target) {
					continue
				}
				rollup.ResultPicklistValues, rollup.ResultReferenceTo = values, target
				fields := append([]FieldDef(nil), schema.Fields...)
				fields[j].Rollup = &rollup
				schemas[i].Fields = fields
				schema = schemas[i]
				byName[schema.APIName] = schema
				changed = true
			}
		}
		if !changed {
			return
		}
	}
}

// SharedBy is the active access rules that apply: none unless the object
// is private.
func (o ObjectSchema) SharedBy() []AccessRule {
	if o.SharingModel != SharingPrivate {
		return nil
	}
	var rules []AccessRule
	for _, rule := range o.AccessRules {
		if rule.Active {
			rules = append(rules, rule)
		}
	}
	return rules
}

// RollupFields are the object's roll-ups.
func (o ObjectSchema) RollupFields() []FieldDef {
	return o.fieldsWhere(func(f FieldDef) bool { return f.Type == TypeRollup && f.Rollup != nil })
}

// ValidationRule blocks a save when its condition is true.
type ValidationRule struct {
	APIName      string `json:"apiName"`
	Label        string `json:"label"`
	Condition    string `json:"condition"`
	ErrorMessage string `json:"errorMessage"`
	// ErrorField attaches the error to this field instead of the whole record.
	ErrorField *string `json:"errorField,omitempty"`
	Active     bool    `json:"active"`
}

func (r *ValidationRule) UnmarshalJSON(data []byte) error {
	type plain ValidationRule
	value := plain{Active: true}
	if err := decodeWith(data, &value, "apiName", "label", "condition", "errorMessage"); err != nil {
		return err
	}
	*r = ValidationRule(value)
	return nil
}

// AccessLevel is what an access rule lets its groups do.
type AccessLevel string

const (
	// AccessRead lets the groups see the records.
	AccessRead AccessLevel = "read"
	// AccessEdit lets them see and change the records, as far as their
	// profile lets them edit the object at all.
	AccessEdit AccessLevel = "edit"
)

func (a *AccessLevel) UnmarshalJSON(data []byte) error {
	return decodeEnum(data, a, AccessRead, AccessEdit)
}

// AccessRule shares a private object's records with groups of people:
// every record whose stored fields pass all the filters, or every record
// when there are none.
type AccessRule struct {
	APIName string `json:"apiName"`
	Label   string `json:"label"`
	// Groups are the ids of the groups the records are shared with.
	Groups  []string     `json:"groups"`
	Access  AccessLevel  `json:"access"`
	Filters []ViewFilter `json:"filters,omitempty"`
	Active  bool         `json:"active"`
}

func (r *AccessRule) UnmarshalJSON(data []byte) error {
	type plain AccessRule
	value := plain{Active: true}
	if err := decodeWith(data, &value, "apiName", "label", "groups", "access"); err != nil {
		return err
	}
	*r = AccessRule(value)
	return nil
}

// SharingModel is who sees an object's records by default.
type SharingModel string

const (
	// SharingPrivate shows records only to their owner and viewAll holders.
	SharingPrivate         SharingModel = "private"
	SharingPublicRead      SharingModel = "publicRead"
	SharingPublicReadWrite SharingModel = "publicReadWrite"
)

func (s *SharingModel) UnmarshalJSON(data []byte) error {
	return decodeEnum(data, s, SharingPrivate, SharingPublicRead, SharingPublicReadWrite)
}

// ObjectSchema defines one kind of record: its fields, rules and sharing.
type ObjectSchema struct {
	APIName     string  `json:"apiName"`
	Label       string  `json:"label"`
	LabelPlural string  `json:"labelPlural"`
	Description *string `json:"description,omitempty"`
	// NameField titles the record in lists, lookups and page headers.
	NameField    string       `json:"nameField"`
	SharingModel SharingModel `json:"sharingModel"`
	// ShowInNavigation is false for junction objects, which are reached
	// through related lists instead.
	ShowInNavigation bool `json:"showInNavigation"`
	// DisplayOrder sorts the navigation: lower first, unset last.
	DisplayOrder    *int             `json:"displayOrder,omitempty"`
	Fields          []FieldDef       `json:"fields"`
	ValidationRules []ValidationRule `json:"validationRules"`
	// AccessRules share a private object's records with groups. Other
	// sharing models ignore them.
	AccessRules []AccessRule `json:"accessRules"`
}

func (o *ObjectSchema) UnmarshalJSON(data []byte) error {
	type plain ObjectSchema
	value := plain{SharingModel: SharingPublicRead, ShowInNavigation: true}
	if err := decodeWith(data, &value, "apiName", "label", "labelPlural", "nameField", "fields"); err != nil {
		return err
	}
	if value.ValidationRules == nil {
		value.ValidationRules = []ValidationRule{}
	}
	if value.AccessRules == nil {
		value.AccessRules = []AccessRule{}
	}
	*o = ObjectSchema(value)
	return nil
}

// Field finds a field by API name.
func (o ObjectSchema) Field(apiName string) (FieldDef, bool) {
	for _, field := range o.Fields {
		if field.APIName == apiName {
			return field, true
		}
	}
	return FieldDef{}, false
}

// ReferenceFields are the object's lookups.
func (o ObjectSchema) ReferenceFields() []FieldDef {
	return o.fieldsWhere(func(f FieldDef) bool { return f.Type == TypeReference })
}

// TrackedFields are the fields whose changes go into history.
func (o ObjectSchema) TrackedFields() []FieldDef {
	return o.fieldsWhere(FieldDef.TracksHistory)
}

// EncryptedFields are the fields stored sealed.
func (o ObjectSchema) EncryptedFields() []FieldDef {
	return o.fieldsWhere(func(f FieldDef) bool { return f.Encrypted })
}

// SearchableFields are what list-view search covers: the name field when
// it is stored, or every stored text-like field when the name is worked
// out. One definition, used by the search query and both engines' search
// indexes, so they cannot disagree about what "searchable" means.
func (o ObjectSchema) SearchableFields() []FieldDef {
	if name, ok := o.Field(o.NameField); ok && !name.IsComputed() && !name.Encrypted {
		return []FieldDef{name}
	}
	return o.fieldsWhere(FieldDef.Searchable)
}

// searchableTypes are the types stored as text a search term can match.
var searchableTypes = map[FieldType]bool{
	TypeText: true, TypeTextarea: true, TypeEmail: true, TypePhone: true,
	TypeURL: true, TypePicklist: true, TypeAutoNumber: true,
}

// Searchable is whether a search term can be matched against the field as
// stored. An encrypted value is different every time it is stored, so there
// is nothing in the database to match.
func (f FieldDef) Searchable() bool {
	return !f.IsComputed() && !f.Encrypted && searchableTypes[f.Type]
}

func (o ObjectSchema) fieldsWhere(keep func(FieldDef) bool) []FieldDef {
	kept := []FieldDef{}
	for _, field := range o.Fields {
		if keep(field) {
			kept = append(kept, field)
		}
	}
	return kept
}

// The fields an object with a list of relationships links its two sides
// and their pair through: Person and Related Person are lookups to the same
// object, and Mirror, a lookup to the object itself, is the other side's
// record, which the server keeps in step.
const (
	RelationshipPerson  = "person"
	RelationshipRelated = "relatedPerson"
	RelationshipMirror  = "mirror"
)

// RelationshipType is the picklist of an object's list of relationships,
// if it has one.
func (o ObjectSchema) RelationshipType() (FieldDef, bool) {
	for _, f := range o.Fields {
		if f.Type == TypePicklist && f.ValueList != nil && *f.ValueList == ValueListRelationships {
			return f, true
		}
	}
	return FieldDef{}, false
}

// Reverse is the value a relationship type takes on the other side, or ""
// when the list doesn't name one.
func (f FieldDef) Reverse(value string) string {
	for _, p := range f.PicklistValues {
		if p.Value == value {
			return p.Reverse
		}
	}
	return ""
}
