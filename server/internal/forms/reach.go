package forms

import (
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
)

// A lookup can let the form's formulas read fields of the record picked in
// it, as lookup.field: product.price in a row, customer.discount anywhere.
// Only the fields its builder ticks are read, and only those are sent to
// the page, so a price list does not show the rest of a product.

// Records reads a record a lookup picked, by its object and id: its fields
// by name, or nil when there is no such record. The server reads it as the
// system; the page has what the lookup's replies sent.
type Records func(object, id string) map[string]any

// cached reads each record once.
func (r Records) cached() Records {
	if r == nil {
		return nil
	}
	seen := map[string]map[string]any{}
	return func(object, id string) map[string]any {
		key := object + "/" + id
		if record, ok := seen[key]; ok {
			return record
		}
		record := r(object, id)
		seen[key] = record
		return record
	}
}

// reaching is a lookup whose picked record the formulas read.
type reaching struct {
	name, object string
	fields       []string
}

func reachingOf(field meta.FieldDef, lookup *Lookup) (reaching, bool) {
	if field.Type != meta.TypeReference || field.ReferenceTo == nil || lookup == nil || len(lookup.Expose) == 0 {
		return reaching{}, false
	}
	return reaching{name: field.APIName, object: *field.ReferenceTo, fields: lookup.Expose}, true
}

// topReaching is the lookup questions formulas read through.
func topReaching(questions []Question) []reaching {
	var all []reaching
	for _, q := range questions {
		if r, ok := reachingOf(q.FieldDef, q.Lookup); ok {
			all = append(all, r)
		}
	}
	return all
}

// rowReaching is a repeating question's lookup row fields formulas read
// through.
func rowReaching(q Question) []reaching {
	var all []reaching
	for _, column := range q.Fields {
		if r, ok := reachingOf(column.FieldDef, column.Lookup); ok {
			all = append(all, r)
		}
	}
	return all
}

// reach adds to fields what each lookup lets formulas read of the record
// picked in it, as lookup.field; blank when none is picked.
func reach(fields map[string]any, lookups []reaching, read Records) {
	for _, l := range lookups {
		var record map[string]any
		if id, ok := fields[l.name].(string); ok && id != "" && read != nil {
			record = read(l.object, id)
		}
		for _, name := range l.fields {
			fields[l.name+"."+name] = record[name]
		}
	}
}

// unshadow drops what a form's lookup lets formulas read when a row field
// of the same name hides the lookup in that row.
func unshadow(fields map[string]any, name string) {
	for key := range fields {
		if strings.HasPrefix(key, name+".") {
			delete(fields, key)
		}
	}
}
