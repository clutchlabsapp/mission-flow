package objects

import (
	"fmt"
	"reflect"
	"sort"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
)

// rollupNumberTypes can be totalled, averaged and compared.
var rollupNumberTypes = map[meta.FieldType]bool{meta.TypeNumber: true, meta.TypeCurrency: true, meta.TypePercent: true}

// rollupDateTypes can be compared by smallest and largest, and can pick
// which record is first or last.
var rollupDateTypes = map[meta.FieldType]bool{meta.TypeDate: true, meta.TypeDatetime: true}

// RollupResultType is the kind of value a roll-up works out: a number for a
// count, and otherwise the type of the field it works on. It is "" when the
// roll-up names something that isn't there.
func RollupResultType(rollup meta.RollupDef, graph map[string]meta.ObjectSchema) meta.FieldType {
	if rollup.Function == meta.AggCount {
		return meta.TypeNumber
	}
	child, ok := graph[rollup.Object]
	if !ok || rollup.Field == nil {
		return ""
	}
	field, ok := child.Field(*rollup.Field)
	if !ok {
		return ""
	}
	return field.ValueType()
}

// FillRollupTypes sets each roll-up's result type from the field it works
// on, which the server decides rather than trusting what was sent.
//
// A roll-up on an object that looks itself up may work on another of the
// object's own roll-ups, so the types are filled again until they settle.
func FillRollupTypes(schema meta.ObjectSchema, others []meta.ObjectSchema) meta.ObjectSchema {
	for range len(schema.Fields) + 1 {
		graph := graphOf(schema, others)
		fields := make([]meta.FieldDef, len(schema.Fields))
		changed := false
		for i, field := range schema.Fields {
			if field.Type == meta.TypeRollup && field.Rollup != nil {
				rollup := *field.Rollup
				rollup.ResultType = RollupResultType(rollup, graph)
				changed = changed || rollup.ResultType != field.Rollup.ResultType
				field.Rollup = &rollup
			}
			fields[i] = field
		}
		schema.Fields = fields
		if !changed {
			break
		}
	}
	// First and last show as the field they take.
	all := append([]meta.ObjectSchema{schema}, others...)
	meta.LinkRollups(all)
	return all[0]
}

func graphOf(schema meta.ObjectSchema, others []meta.ObjectSchema) map[string]meta.ObjectSchema {
	graph := map[string]meta.ObjectSchema{}
	for _, other := range others {
		graph[other.APIName] = other
	}
	graph[schema.APIName] = schema
	return graph
}

// checkRollup checks a roll-up names a lookup to this object, a function
// that suits the field it works on, and filters that can be run.
func checkRollup(field meta.FieldDef, schema meta.ObjectSchema, graph map[string]meta.ObjectSchema) error {
	rollup := field.Rollup
	if rollup == nil {
		return api.BadRequest("Roll-up '%s' needs to say what it counts", field.Label)
	}
	if field.Required || field.Unique || field.Encrypted {
		return api.BadRequest("Roll-up '%s' cannot be required, unique or encrypted", field.Label)
	}
	if !meta.IsBlank(field.DefaultValue) {
		return api.BadRequest("Roll-up '%s' cannot have a default value", field.Label)
	}
	child, ok := graph[rollup.Object]
	if !ok {
		return api.BadRequest("Roll-up '%s' counts unknown object '%s'", field.Label, rollup.Object)
	}
	via, ok := child.Field(rollup.Via)
	if !ok || via.Type != meta.TypeReference || via.ReferenceTo == nil || *via.ReferenceTo != schema.APIName {
		return api.BadRequest("Roll-up '%s': '%s' is not a lookup from %s to %s", field.Label, rollup.Via, child.LabelPlural, schema.LabelPlural)
	}
	if err := checkRollupFunction(field.Label, *rollup, child); err != nil {
		return err
	}
	query := records.Query{Schema: child, Dialect: records.Dialect{Flavor: db.SQLite}}
	for _, filter := range rollup.Filters {
		target, ok := child.Field(filter.Field)
		if !ok && !records.IsSystemField(filter.Field) {
			return api.BadRequest("Roll-up '%s' filters on unknown field '%s'", field.Label, filter.Field)
		}
		if ok && target.IsComputed() {
			return api.BadRequest("Roll-up '%s' cannot filter on '%s': a formula is worked out when read, so it can't be counted on", field.Label, target.Label)
		}
		if _, err := query.Clause(filter); err != nil {
			return api.BadRequest("Roll-up '%s': %s", field.Label, reason(err))
		}
	}
	if want := RollupResultType(*rollup, graph); rollup.ResultType != want {
		return api.BadRequest("Roll-up '%s' gives %s, not %s", field.Label, want, rollup.ResultType)
	}
	return nil
}

func checkRollupFunction(label string, rollup meta.RollupDef, child meta.ObjectSchema) error {
	switch rollup.Function {
	case meta.AggCount:
		if rollup.Field != nil {
			return api.BadRequest("Roll-up '%s' counts records, so it takes no field", label)
		}
	case meta.AggSum, meta.AggAvg, meta.AggMin, meta.AggMax, meta.AggFirst, meta.AggLast:
		if rollup.Field == nil {
			return api.BadRequest("Roll-up '%s' needs a field to %s", label, rollup.Function)
		}
	default:
		return api.BadRequest("Roll-up '%s' needs a function: count, sum, avg, min, max, first or last", label)
	}
	if !rollup.PicksOne() && rollup.OrderBy != nil {
		return api.BadRequest("Roll-up '%s' takes a date to order by only for first or last", label)
	}
	if rollup.Field == nil {
		return nil
	}
	target, ok := child.Field(*rollup.Field)
	if !ok {
		return api.BadRequest("Roll-up '%s' works on unknown field '%s'", label, *rollup.Field)
	}
	if target.IsComputed() {
		return api.BadRequest("Roll-up '%s' cannot use '%s': a formula is worked out when read, so a roll-up can't use it", label, target.Label)
	}
	if rollup.PicksOne() {
		if why := target.Incomparable(); why != "" {
			return api.BadRequest("Roll-up '%s' cannot take '%s': it is %s", label, target.Label, why)
		}
		return checkRollupOrder(label, rollup, child)
	}
	kind := target.ValueType()
	if rollupNumberTypes[kind] {
		return nil
	}
	if rollup.Function == meta.AggMin || rollup.Function == meta.AggMax {
		if rollupDateTypes[kind] {
			return nil
		}
		return api.BadRequest("Roll-up '%s' needs a number, currency, percent, date or date-time field, not %s", label, kind)
	}
	return api.BadRequest("Roll-up '%s' needs a number, currency or percent field to %s, not %s", label, rollup.Function, kind)
}

// checkRollupOrder checks first and last name a date that says which
// record comes first: one of the child's dates, or when it was created or
// last changed.
func checkRollupOrder(label string, rollup meta.RollupDef, child meta.ObjectSchema) error {
	if rollup.OrderBy == nil {
		return api.BadRequest("Roll-up '%s' needs a date field to say which record is %s", label, rollup.Function)
	}
	name := *rollup.OrderBy
	if name == "createdAt" || name == "updatedAt" {
		return nil
	}
	order, ok := child.Field(name)
	if !ok {
		return api.BadRequest("Roll-up '%s' orders by unknown field '%s'", label, name)
	}
	if order.IsComputed() || order.Encrypted || !rollupDateTypes[order.ValueType()] {
		return api.BadRequest("Roll-up '%s' needs a date or date-time field to order by, and '%s' is not one", label, order.Label)
	}
	return nil
}

// checkRollupsOn re-checks the roll-ups on other objects that count this
// one's records, so removing a field one uses, or the lookup it follows,
// is refused rather than leaving it counting nothing.
func checkRollupsOn(schema meta.ObjectSchema, graph map[string]meta.ObjectSchema) error {
	for _, name := range sortedNames(graph) {
		parent := graph[name]
		if parent.APIName == schema.APIName {
			continue
		}
		for _, field := range parent.RollupFields() {
			if field.Rollup.Object != schema.APIName {
				continue
			}
			if err := checkRollup(field, parent, graph); err != nil {
				return api.BadRequest("'%s' on %s counts %s, so this change would break it: %s",
					field.Label, parent.LabelPlural, schema.LabelPlural, reason(err))
			}
		}
	}
	return nil
}

// checkRollupLoops refuses a roll-up that, through other roll-ups, works on
// itself: it could never settle.
func checkRollupLoops(graph map[string]meta.ObjectSchema) error {
	reads := map[string][]string{}
	labels := map[string]string{}
	for _, name := range sortedNames(graph) {
		parent := graph[name]
		for _, field := range parent.RollupFields() {
			node := parent.APIName + "." + field.APIName
			labels[node] = fmt.Sprintf("'%s' on %s", field.Label, parent.LabelPlural)
			child := graph[field.Rollup.Object]
			for _, read := range field.Rollup.Reads() {
				if target, ok := child.Field(read); ok && target.Type == meta.TypeRollup {
					reads[node] = append(reads[node], child.APIName+"."+read)
				}
			}
		}
	}
	const (
		unseen = iota
		open
		done
	)
	state := map[string]int{}
	var path []string
	var visit func(node string) error
	visit = func(node string) error {
		switch state[node] {
		case open:
			start := 0
			for i, step := range path {
				if step == node {
					start = i
				}
			}
			loop := make([]string, 0, len(path)-start+1)
			for _, step := range append(path[start:], node) {
				loop = append(loop, labels[step])
			}
			return api.BadRequest("Roll-ups can't work on themselves: %s", strings.Join(loop, " uses "))
		case done:
			return nil
		}
		state[node] = open
		path = append(path, node)
		for _, next := range reads[node] {
			if err := visit(next); err != nil {
				return err
			}
		}
		path = path[:len(path)-1]
		state[node] = done
		return nil
	}
	nodes := make([]string, 0, len(labels))
	for node := range labels {
		nodes = append(nodes, node)
	}
	sort.Strings(nodes)
	for _, node := range nodes {
		if err := visit(node); err != nil {
			return err
		}
	}
	return nil
}

func sortedNames(graph map[string]meta.ObjectSchema) []string {
	names := make([]string, 0, len(graph))
	for name := range graph {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// RollupsCounting lists the roll-ups on other objects that count records of
// object, as "Label on Objects".
func RollupsCounting(object string, others []meta.ObjectSchema) []string {
	var found []string
	for _, parent := range others {
		for _, field := range parent.RollupFields() {
			if field.Rollup.Object == object {
				found = append(found, fmt.Sprintf("'%s' on %s", field.Label, parent.LabelPlural))
			}
		}
	}
	return found
}

// ChangedRollups are the roll-ups new in schema, or set up differently from
// previous (nil for a new object): each has to be worked out again for
// every record.
func ChangedRollups(previous *meta.ObjectSchema, schema meta.ObjectSchema) []string {
	var changed []string
	for _, field := range schema.RollupFields() {
		if previous != nil {
			if old, ok := previous.Field(field.APIName); ok && old.Rollup != nil && reflect.DeepEqual(*old.Rollup, *field.Rollup) {
				continue
			}
		}
		changed = append(changed, field.APIName)
	}
	return changed
}
