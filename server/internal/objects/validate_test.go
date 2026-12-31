package objects

import (
	"slices"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
)

func ptr[T any](v T) *T { return &v }

func account() meta.ObjectSchema {
	return meta.ObjectSchema{APIName: "account", Label: "Account", NameField: "name", SharingModel: meta.SharingPrivate, Fields: []meta.FieldDef{
		{APIName: "name", Label: "Name", Type: meta.TypeText},
		{APIName: "revenue", Label: "Revenue", Type: meta.TypeCurrency},
	}}
}

func repeat(columns ...meta.FieldDef) meta.FieldDef {
	return meta.FieldDef{APIName: "kids", Label: "Kids", Type: meta.TypeRepeat, Fields: columns}
}

func TestValidateAcceptsAGoodSchema(t *testing.T) {
	s := account()
	s.Fields = append(s.Fields,
		meta.FieldDef{APIName: "parent", Label: "Parent", Type: meta.TypeReference, ReferenceTo: ptr("account")},
		meta.FieldDef{APIName: "parentName", Label: "Parent name", Type: meta.TypeFormula, Formula: ptr("parent.name & '!'")},
		meta.FieldDef{APIName: "pin", Label: "PIN", Type: meta.TypeText, Encrypted: true, DefaultValue: "0000"},
		meta.FieldDef{APIName: "size", Label: "Size", Type: meta.TypeNumber, DefaultValue: 3.0},
		repeat(meta.FieldDef{APIName: "name", Label: "Name", Type: meta.TypeText},
			meta.FieldDef{APIName: "kind", Label: "Kind", Type: meta.TypePicklist, PicklistValues: []meta.PicklistValue{{Value: "a", Active: true}}}),
	)
	s.ValidationRules = []meta.ValidationRule{{APIName: "positive", Label: "Positive", Condition: "revenue < 0", ErrorField: ptr("revenue")}}
	if err := Validate(s, nil, nil); err != nil {
		t.Fatal(err)
	}
}

func TestValidateRefusesBadSchemas(t *testing.T) {
	cases := map[string]struct {
		change func(*meta.ObjectSchema)
		want   string
	}{
		"bad object name":    {func(s *meta.ObjectSchema) { s.APIName = "1st" }, "must start with a letter"},
		"long name":          {func(s *meta.ObjectSchema) { s.APIName = strings.Repeat("a", 61) }, "1-60 characters"},
		"non-ascii name":     {func(s *meta.ObjectSchema) { s.Fields[1].APIName = "café" }, "only letters, numbers"},
		"dotted field":       {func(s *meta.ObjectSchema) { s.Fields[1].APIName = "a.b" }, "only letters, numbers"},
		"no fields":          {func(s *meta.ObjectSchema) { s.Fields = nil }, "at least one field"},
		"no sharing":         {func(s *meta.ObjectSchema) { s.SharingModel = "" }, "sharingModel"},
		"reserved":           {func(s *meta.ObjectSchema) { s.Fields[1].APIName = "ownerId" }, "reserved"},
		"duplicate":          {func(s *meta.ObjectSchema) { s.Fields[1].APIName = "name" }, "Duplicate field"},
		"missing name field": {func(s *meta.ObjectSchema) { s.NameField = "title" }, "not a field"},
		"multipicklist name": {func(s *meta.ObjectSchema) {
			s.Fields[0] = meta.FieldDef{APIName: "name", Label: "Name", Type: meta.TypeMultipicklist,
				PicklistValues: []meta.PicklistValue{{Value: "a", Label: "A", Active: true}}}
		}, "multi-select"},
		"encrypted number":     {func(s *meta.ObjectSchema) { s.Fields[1].Encrypted = true }, "cannot be encrypted"},
		"default not a number": {func(s *meta.ObjectSchema) { s.Fields[1].DefaultValue = "lots" }, "Default value for 'Revenue': Revenue must be a number"},
		"default off the list": {func(s *meta.ObjectSchema) {
			s.Fields = append(s.Fields, meta.FieldDef{APIName: "kind", Label: "Kind", Type: meta.TypePicklist, DefaultValue: "z",
				PicklistValues: []meta.PicklistValue{{Value: "a", Label: "A", Active: true}}})
		}, "Default value for 'Kind'"},
		"default on a formula": {func(s *meta.ObjectSchema) {
			s.Fields = append(s.Fields, meta.FieldDef{APIName: "f", Label: "F", Type: meta.TypeFormula, Formula: ptr("1"), DefaultValue: 2.0})
		}, "'F' cannot have a default value"},
		"encrypted unique": {func(s *meta.ObjectSchema) {
			s.Fields = append(s.Fields, meta.FieldDef{APIName: "pin", Label: "PIN", Type: meta.TypeText, Encrypted: true, Unique: true})
		}, "encrypted and unique"},
		"encrypted name": {func(s *meta.ObjectSchema) { s.Fields[0].Encrypted = true }, "names the record"},
		"empty picklist": {func(s *meta.ObjectSchema) {
			s.Fields[1] = meta.FieldDef{APIName: "p", Label: "P", Type: meta.TypePicklist}
		}, "at least one value"},
		"duplicate choice": {func(s *meta.ObjectSchema) {
			s.Fields[1] = meta.FieldDef{APIName: "p", Label: "P", Type: meta.TypePicklist,
				PicklistValues: []meta.PicklistValue{{Value: "a"}, {Value: "a"}}}
		}, "duplicate value 'a'"},
		"lookup to nothing": {func(s *meta.ObjectSchema) {
			s.Fields[1] = meta.FieldDef{APIName: "x", Label: "X", Type: meta.TypeReference, ReferenceTo: ptr("nothing")}
		}, "unknown object"},
		"lookup without target": {func(s *meta.ObjectSchema) {
			s.Fields[1] = meta.FieldDef{APIName: "x", Label: "X", Type: meta.TypeReference}
		}, "must name the object"},
		"empty formula": {func(s *meta.ObjectSchema) {
			s.Fields[1] = meta.FieldDef{APIName: "f", Label: "F", Type: meta.TypeFormula}
		}, "needs an expression"},
		"formula reads itself": {func(s *meta.ObjectSchema) {
			s.Fields[1] = meta.FieldDef{APIName: "f", Label: "F", Type: meta.TypeFormula, Formula: ptr("f + 1")}
		}, "Formula field 'F'"},
		"required formula": {func(s *meta.ObjectSchema) {
			s.Fields[1] = meta.FieldDef{APIName: "f", Label: "F", Type: meta.TypeFormula, Formula: ptr("1"), Required: true}
		}, "cannot be required"},
		"rule through a field that is not a lookup": {func(s *meta.ObjectSchema) {
			s.ValidationRules = []meta.ValidationRule{{APIName: "r", Label: "R", Condition: "name.name = ''"}}
		}, "is not a lookup"},
		"rule syntax": {func(s *meta.ObjectSchema) {
			s.ValidationRules = []meta.ValidationRule{{APIName: "r", Label: "R", Condition: "revenue <"}}
		}, "Validation rule 'R'"},
		"rule error field": {func(s *meta.ObjectSchema) {
			s.ValidationRules = []meta.ValidationRule{{APIName: "r", Label: "R", Condition: "false", ErrorField: ptr("nope")}}
		}, "unknown field 'nope'"},
		"empty repeat":     {func(s *meta.ObjectSchema) { s.Fields[1] = repeat() }, "needs at least one field"},
		"repeat names":     {func(s *meta.ObjectSchema) { s.Fields[0] = repeat(s.Fields[0]); s.Fields[0].APIName = "name" }, "cannot name the record"},
		"unique repeat":    {func(s *meta.ObjectSchema) { s.Fields[1] = repeat(s.Fields[0]); s.Fields[1].Unique = true }, "cannot be unique or indexed"},
		"repeat rows":      {func(s *meta.ObjectSchema) { s.Fields[1] = repeat(s.Fields[0]); s.Fields[1].MaxRows = ptr(0) }, "1 to 200 rows"},
		"repeat in repeat": {func(s *meta.ObjectSchema) { s.Fields[1] = repeat(repeat(s.Fields[0])) }, "cannot be a repeat field"},
		"lookup in repeat": {func(s *meta.ObjectSchema) {
			s.Fields[1] = repeat(meta.FieldDef{APIName: "a", Label: "A", Type: meta.TypeReference, ReferenceTo: ptr("account")})
		}, "cannot be a reference field"},
		"duplicate column": {func(s *meta.ObjectSchema) { s.Fields[1] = repeat(s.Fields[0], s.Fields[0]) }, "duplicate field 'name'"},
		"bad column name": {func(s *meta.ObjectSchema) {
			s.Fields[1] = repeat(meta.FieldDef{APIName: "a.b", Label: "A", Type: meta.TypeText})
		}, "only letters"},
		"indexed column": {func(s *meta.ObjectSchema) {
			s.Fields[1] = repeat(meta.FieldDef{APIName: "a", Label: "A", Type: meta.TypeText, Indexed: true})
		}, "cannot be unique, indexed or encrypted"},
		"column picklist": {func(s *meta.ObjectSchema) {
			s.Fields[1] = repeat(meta.FieldDef{APIName: "p", Label: "P", Type: meta.TypePicklist})
		}, "needs at least one value"},
		"duplicate rule": {func(s *meta.ObjectSchema) {
			s.ValidationRules = []meta.ValidationRule{{APIName: "r", Label: "R", Condition: "false"}, {APIName: "r", Label: "R", Condition: "false"}}
		}, "Duplicate validation rule"},
	}
	for name, c := range cases {
		s := account()
		c.change(&s)
		err := Validate(s, nil, nil)
		if abort, ok := err.(api.Abort); !ok || abort.Status != 400 || !strings.Contains(abort.Reason, c.want) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestValidateProtectsStoredValues(t *testing.T) {
	previous := account()
	previous.Fields = append(previous.Fields, meta.FieldDef{APIName: "parent", Label: "Parent", Type: meta.TypeReference, ReferenceTo: ptr("account")})
	contact := meta.ObjectSchema{APIName: "contact", NameField: "name", Fields: []meta.FieldDef{{APIName: "name", Type: meta.TypeText}}}

	retyped := account()
	retyped.Fields[1].Type = meta.TypeNumber
	if err := Validate(retyped, &previous, nil); err == nil || !strings.Contains(err.Error(), "cannot change type") {
		t.Errorf("retyped: %v", err)
	}
	repointed := account()
	repointed.Fields = append(repointed.Fields, meta.FieldDef{APIName: "parent", Label: "Parent", Type: meta.TypeReference, ReferenceTo: ptr("contact")})
	if err := Validate(repointed, &previous, []meta.ObjectSchema{contact}); err == nil || !strings.Contains(err.Error(), "what it references") {
		t.Errorf("repointed: %v", err)
	}
	if err := Validate(account(), &previous, nil); err != nil {
		t.Errorf("removing a field: %v", err)
	}
	withKids, retypedKids := account(), account()
	withKids.Fields = append(withKids.Fields, repeat(meta.FieldDef{APIName: "age", Label: "Age", Type: meta.TypeNumber}))
	retypedKids.Fields = append(retypedKids.Fields, repeat(meta.FieldDef{APIName: "age", Label: "Age", Type: meta.TypeText}))
	if err := Validate(retypedKids, &withKids, nil); err == nil || !strings.Contains(err.Error(), "'kids.age' cannot change type") {
		t.Errorf("retyped column: %v", err)
	}
}

func TestValidateLayout(t *testing.T) {
	contact := meta.ObjectSchema{APIName: "contact", Label: "Contact", NameField: "name", Fields: []meta.FieldDef{
		{APIName: "name", Label: "Name", Type: meta.TypeText},
		{APIName: "account", Label: "Account", Type: meta.TypeReference, ReferenceTo: ptr("account")},
		{APIName: "billedTo", Label: "Billed to", Type: meta.TypeReference, ReferenceTo: ptr("account")},
	}}
	schemas := map[string]meta.ObjectSchema{"account": account(), "contact": contact}
	good := meta.LayoutDef{
		Sections:        []meta.LayoutSection{{Label: "Main", Fields: []meta.LayoutFieldRef{{FieldAPIName: "name"}}}},
		ListViewColumns: []string{"name", "updatedAt"},
		RelatedLists: []meta.RelatedList{{Label: "Contacts", ChildObject: "contact", ViaField: "account",
			Columns: []string{"name", "account", "account.revenue"}, RowLimit: 10},
			// The same child through a different lookup is a different list.
			{Label: "Billed contacts", ChildObject: "contact", ViaField: "billedTo", Columns: []string{"name"}, RowLimit: 10}},
	}
	if err := ValidateLayout(good, account(), schemas); err != nil {
		t.Fatal(err)
	}
	cases := map[string]func(*meta.LayoutDef){
		"unknown field":  func(l *meta.LayoutDef) { l.Sections[0].Fields[0].FieldAPIName = "nope" },
		"unknown column": func(l *meta.LayoutDef) { l.ListViewColumns = []string{"nope"} },
		"unknown child":  func(l *meta.LayoutDef) { l.RelatedLists[0].ChildObject = "nothing" },
		"wrong lookup":   func(l *meta.LayoutDef) { l.RelatedLists[0].ViaField = "name" },
		"bad path":       func(l *meta.LayoutDef) { l.RelatedLists[0].Columns = []string{"account.nope"} },
		"too many rows":  func(l *meta.LayoutDef) { l.RelatedLists[0].RowLimit = 0 },
		"same list twice": func(l *meta.LayoutDef) {
			l.RelatedLists = append(l.RelatedLists, meta.RelatedList{Label: "Contacts again", ChildObject: "contact", ViaField: "account", RowLimit: 5})
		},
	}
	for name, change := range cases {
		layout := good
		layout.Sections = []meta.LayoutSection{{Label: "Main", Fields: []meta.LayoutFieldRef{{FieldAPIName: "name"}}}}
		layout.RelatedLists = append([]meta.RelatedList{}, good.RelatedLists...)
		change(&layout)
		if err := ValidateLayout(layout, account(), schemas); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestValidateFieldsChecksStandaloneFields(t *testing.T) {
	good := []meta.FieldDef{
		{APIName: "name", Label: "Name", Type: meta.TypeText},
		{APIName: "size", Label: "Size", Type: meta.TypePicklist, PicklistValues: []meta.PicklistValue{{Value: "s", Label: "S", Active: true}}},
	}
	if err := ValidateFields(good); err != nil {
		t.Fatal(err)
	}
	for want, fields := range map[string][]meta.FieldDef{
		"Duplicate field 'name'":      {good[0], good[0]},
		"cannot be a reference field": {{APIName: "a", Label: "A", Type: meta.TypeReference}},
		"needs at least one value":    {{APIName: "p", Label: "P", Type: meta.TypePicklist}},
		"must start with a letter":    {{APIName: "1a", Label: "A", Type: meta.TypeText}},
		"needs at least one field":    {{APIName: "kids", Label: "Kids", Type: meta.TypeRepeat}},
	} {
		if err := ValidateFields(fields); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", want, err)
		}
	}
}

func TestValidateKeepsValueListsOnTheirTypes(t *testing.T) {
	countries, states := ptr(meta.ValueListCountries), ptr(meta.ValueListSubdivisions)
	country := meta.FieldDef{APIName: "country", Label: "Country", Type: meta.TypePicklist, ValueList: countries,
		PicklistValues: []meta.PicklistValue{{Value: "US", Label: "United States", Active: true}}}
	state := meta.FieldDef{APIName: "state", Label: "State", Type: meta.TypeText, ValueList: states}

	good := account()
	good.Fields = append(good.Fields, country, state)
	if err := Validate(good, nil, nil); err != nil {
		t.Fatal(err)
	}
	for name, c := range map[string]struct {
		fields []meta.FieldDef
		want   string
	}{
		"countries on text":        {[]meta.FieldDef{{APIName: "country", Label: "Country", Type: meta.TypeText, ValueList: countries}}, "only as a picklist"},
		"states on a picklist":     {[]meta.FieldDef{country, {APIName: "state", Label: "State", Type: meta.TypePicklist, ValueList: states, PicklistValues: country.PicklistValues}}, "only as a text field"},
		"states without a country": {[]meta.FieldDef{state}, "needs a country picklist"},
		"pronouns on text":         {[]meta.FieldDef{{APIName: "pronouns", Label: "Pronouns", Type: meta.TypeText, ValueList: ptr(meta.ValueListPronouns)}}, "list of pronouns only as a picklist"},
		"genders on text":          {[]meta.FieldDef{{APIName: "gender", Label: "Gender", Type: meta.TypeText, ValueList: ptr(meta.ValueListGenders)}}, "list of genders only as a picklist"},
		"races on a picklist": {[]meta.FieldDef{{APIName: "race", Label: "Race", Type: meta.TypePicklist, ValueList: ptr(meta.ValueListRaceEthnicity),
			PicklistValues: []meta.PicklistValue{{Value: "asian", Label: "Asian", Active: true}}}}, "only as a multi-select picklist"},
	} {
		s := account()
		s.Fields = append(s.Fields, c.fields...)
		if err := Validate(s, nil, nil); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: err = %v, want %q", name, err, c.want)
		}
	}
}

func TestValidateKeepsRelationshipsWorkable(t *testing.T) {
	kind := func(values ...meta.PicklistValue) meta.FieldDef {
		return meta.FieldDef{APIName: "type", Label: "Type", Type: meta.TypePicklist, ValueList: ptr(meta.ValueListRelationships), PicklistValues: values}
	}
	lookup := func(name string) meta.FieldDef {
		return meta.FieldDef{APIName: name, Label: name, Type: meta.TypeReference, ReferenceTo: ptr("account"), RelationshipName: ptr(name + "s")}
	}
	parent := meta.PicklistValue{Value: "parent", Label: "Parent", Active: true, Reverse: "child"}
	child := meta.PicklistValue{Value: "child", Label: "Child", Active: true, Reverse: "parent"}
	sides := []meta.FieldDef{lookup("person"), lookup("relatedPerson"), lookup("mirror")}

	good := account()
	good.Fields = append(append(good.Fields, sides...), kind(parent, child))
	if err := Validate(good, nil, nil); err != nil {
		t.Fatal(err)
	}
	unlimited := kind(parent, child)
	unlimited.RestrictedPicklist = ptr(false)
	for name, c := range map[string]struct {
		fields []meta.FieldDef
		want   string
	}{
		"no reverse":       {append(slices.Clone(sides), kind(parent, meta.PicklistValue{Value: "child", Label: "Child", Active: true})), "'Child' needs a reverse"},
		"unknown reverse":  {append(slices.Clone(sides), kind(parent)), "which is not in the list"},
		"not limited":      {append(slices.Clone(sides), unlimited), "must be limited to its list"},
		"without a mirror": {[]meta.FieldDef{lookup("person"), lookup("relatedPerson"), kind(parent, child)}, "needs a lookup named mirror"},
		"without sides":    {[]meta.FieldDef{lookup("mirror"), kind(parent, child)}, "needs lookups named person and relatedPerson"},
	} {
		s := account()
		s.Fields = append(s.Fields, c.fields...)
		if err := Validate(s, nil, nil); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: err = %v, want %q", name, err, c.want)
		}
	}
}
