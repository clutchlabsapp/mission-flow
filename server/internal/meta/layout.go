package meta

// LayoutFieldRef places one field on a page layout.
type LayoutFieldRef struct {
	FieldAPIName string `json:"fieldApiName"`
	ReadOnly     bool   `json:"readOnly"`
	// Required makes the field required on this layout even when the field
	// itself is optional.
	Required bool `json:"required"`
}

func (r *LayoutFieldRef) UnmarshalJSON(data []byte) error {
	type plain LayoutFieldRef
	value := plain{}
	if err := decodeWith(data, &value, "fieldApiName"); err != nil {
		return err
	}
	*r = LayoutFieldRef(value)
	return nil
}

// LayoutSection is a titled group of fields on a page layout.
type LayoutSection struct {
	Label     string           `json:"label"`
	Columns   int              `json:"columns"`
	Collapsed bool             `json:"collapsed"`
	Fields    []LayoutFieldRef `json:"fields"`
}

func (s *LayoutSection) UnmarshalJSON(data []byte) error {
	type plain LayoutSection
	value := plain{Columns: 2}
	if err := decodeWith(data, &value, "label", "fields"); err != nil {
		return err
	}
	*s = LayoutSection(value)
	return nil
}

// RelatedList shows a parent's child records on its detail page.
type RelatedList struct {
	Label       string `json:"label"`
	ChildObject string `json:"childObject"`
	// ViaField is the lookup on the child pointing back at this record.
	ViaField string   `json:"viaField"`
	Columns  []string `json:"columns"`
	RowLimit int      `json:"rowLimit"`
}

func (r *RelatedList) UnmarshalJSON(data []byte) error {
	type plain RelatedList
	value := plain{RowLimit: 10}
	if err := decodeWith(data, &value, "label", "childObject", "viaField", "columns"); err != nil {
		return err
	}
	*r = RelatedList(value)
	return nil
}

// LayoutDef is how an object's records are shown and edited.
type LayoutDef struct {
	Sections     []LayoutSection `json:"sections"`
	RelatedLists []RelatedList   `json:"relatedLists"`
	// ListViewColumns seeds the columns of the object's default view.
	ListViewColumns []string `json:"listViewColumns"`
}

func (l *LayoutDef) UnmarshalJSON(data []byte) error {
	type plain LayoutDef
	value := plain{}
	if err := decodeWith(data, &value, "sections"); err != nil {
		return err
	}
	if value.RelatedLists == nil {
		value.RelatedLists = []RelatedList{}
	}
	if value.ListViewColumns == nil {
		value.ListViewColumns = []string{}
	}
	*l = LayoutDef(value)
	return nil
}

// GeneratedLayout is the layout an object has until an administrator saves
// one: every field in one section, and the first five as list columns.
func GeneratedLayout(schema ObjectSchema) LayoutDef {
	refs := make([]LayoutFieldRef, len(schema.Fields))
	columns := []string{}
	for i, field := range schema.Fields {
		refs[i] = LayoutFieldRef{FieldAPIName: field.APIName, ReadOnly: field.IsComputed() || field.Type == TypeAutoNumber}
		if i < 5 {
			columns = append(columns, field.APIName)
		}
	}
	return LayoutDef{
		Sections:        []LayoutSection{{Label: "Details", Columns: 2, Fields: refs}},
		RelatedLists:    []RelatedList{},
		ListViewColumns: columns,
	}
}

// RelatedListFor is the related list a parent gets for a lookup on child
// that points at it: the child's name and up to three more of its plain
// fields, ten rows.
func RelatedListFor(child ObjectSchema, via FieldDef, label string) RelatedList {
	columns := []string{}
	if _, ok := child.Field(child.NameField); ok {
		columns = append(columns, child.NameField)
	}
	for _, field := range child.Fields {
		if len(columns) >= 4 {
			break
		}
		if field.APIName == child.NameField || field.APIName == via.APIName || field.Encrypted ||
			field.Type == TypeRepeat || field.Type == TypeTextarea {
			continue
		}
		columns = append(columns, field.APIName)
	}
	return RelatedList{Label: label, ChildObject: child.APIName, ViaField: via.APIName, Columns: columns, RowLimit: 10}
}

// LookupsTo is child's own lookup fields that point at parent.
func LookupsTo(child ObjectSchema, parent string) []FieldDef {
	var lookups []FieldDef
	for _, field := range child.Fields {
		if field.Type == TypeReference && field.ReferenceTo != nil && *field.ReferenceTo == parent {
			lookups = append(lookups, field)
		}
	}
	return lookups
}

// RelatedListLabel names a related list by the child's plural label, and
// by the lookup too when the child has more than one pointing at the same
// parent.
func RelatedListLabel(child ObjectSchema, via FieldDef, lookups int) string {
	if lookups > 1 {
		return child.LabelPlural + " (" + via.Label + ")"
	}
	return child.LabelPlural
}

// RelatedListsTo is a related list for every lookup, on any of the given
// objects, that points at parent: what a parent with no saved layout shows.
func RelatedListsTo(parent string, schemas []ObjectSchema) []RelatedList {
	lists := []RelatedList{}
	for _, child := range schemas {
		lookups := LookupsTo(child, parent)
		for _, via := range lookups {
			lists = append(lists, RelatedListFor(child, via, RelatedListLabel(child, via, len(lookups))))
		}
	}
	return lists
}
