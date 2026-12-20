package records

import (
	"cmp"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
)

// Views whose values the database cannot see are worked out here instead,
// over records already read: a form's entries, and records whose formula
// fields a view filters, sorts, groups or totals on. The rules match the
// SQL ones, so a view reads the same either way.

// MatchFilter is one filter on one value, read as the database reads a record's:
// numbers as numbers, tick boxes as yes or no, the rest as text, and a
// blank value matching only is blank.
func MatchFilter(filter meta.ViewFilter, value any, field meta.FieldDef) (bool, error) {
	text := meta.DisplayString(filter.Value)
	list, isList := value.([]any)
	blank := meta.IsBlank(value) || (isList && len(list) == 0)
	if filter.Op.IsRelativeDate() {
		from, to, err := filter.DateRange(time.Now())
		if err != nil {
			return false, api.Fail(http.StatusBadRequest, err.Error())
		}
		if valueKind(field, value) == meta.TypeDatetime {
			from, to = meta.MomentBound(from), meta.MomentBound(to)
		}
		have := meta.DisplayString(value)
		return !blank && (from == "" || have >= from) && (to == "" || have < to), nil
	}
	switch filter.Op {
	case meta.OpIsNull:
		return blank, nil
	case meta.OpNotNull:
		return !blank, nil
	case meta.OpContains, meta.OpStartsWith:
		have := strings.ToLower(meta.DisplayString(value))
		want := strings.ToLower(text)
		if filter.Op == meta.OpContains {
			return !blank && strings.Contains(have, want), nil
		}
		return !blank && strings.HasPrefix(have, want), nil
	case meta.OpIncludes:
		candidates := []string{text}
		if values, ok := filter.Value.([]any); ok {
			candidates = make([]string, len(values))
			for i, v := range values {
				candidates[i] = meta.DisplayString(v)
			}
		}
		for _, candidate := range candidates {
			if isList && slices.ContainsFunc(list, func(v any) bool { return meta.DisplayString(v) == candidate }) {
				return true, nil
			}
			if !isList && !blank && meta.DisplayString(value) == candidate {
				return true, nil
			}
		}
		return false, nil
	}
	kind := valueKind(field, value)
	var c int
	switch {
	case kind == meta.TypeCheckbox:
		have, _ := meta.BoolValue(value)
		want, _ := meta.BoolValue(filter.Value)
		c = cmp.Compare(boolInt(have), boolInt(want))
	case blank:
		return false, nil
	case isNumberType(kind):
		have, ok := meta.DoubleValue(value)
		if !ok {
			return false, nil
		}
		want, _ := meta.DoubleValue(filter.Value)
		c = cmp.Compare(have, want)
	case kind == meta.TypeDatetime:
		want, ok := meta.ParseDate(text)
		if !ok {
			return false, api.Fail(http.StatusBadRequest, fmt.Sprintf("'%s' is not a date", text))
		}
		have, _ := time.Parse(meta.DateTimeLayout, meta.DisplayString(value))
		c = have.Compare(want)
	default:
		c = strings.Compare(meta.DisplayString(value), text)
	}
	switch filter.Op {
	case meta.OpEq:
		return c == 0, nil
	case meta.OpNe:
		return c != 0, nil
	case meta.OpLt:
		return c < 0, nil
	case meta.OpLte:
		return c <= 0, nil
	case meta.OpGt:
		return c > 0, nil
	case meta.OpGte:
		return c >= 0, nil
	}
	return false, api.Fail(http.StatusBadRequest, fmt.Sprintf("Unknown filter operator '%s'", filter.Op))
}

// valueKind is how a field's values compare: by the kind of value it
// holds, and for a formula that does not say, by the value it gave.
func valueKind(field meta.FieldDef, value any) meta.FieldType {
	kind := field.ValueType()
	if kind != meta.TypeFormula {
		return kind
	}
	switch value.(type) {
	case float64, int, int64:
		return meta.TypeNumber
	case bool:
		return meta.TypeCheckbox
	}
	return meta.TypeText
}

func boolInt(yes bool) int {
	if yes {
		return 1
	}
	return 0
}

// compareValues orders two values of a field: numbers as numbers, tick
// boxes no before yes, the rest as text. Blanks are left to the caller.
func compareValues(a, b any, field meta.FieldDef) int {
	kind := valueKind(field, a)
	switch {
	case isNumberType(kind):
		x, _ := meta.DoubleValue(a)
		y, _ := meta.DoubleValue(b)
		return cmp.Compare(x, y)
	case kind == meta.TypeCheckbox:
		x, _ := meta.BoolValue(a)
		y, _ := meta.BoolValue(b)
		return cmp.Compare(boolInt(x), boolInt(y))
	}
	return strings.Compare(meta.DisplayString(a), meta.DisplayString(b))
}

// SortLines sorts the lines by each sort in turn, blanks last, or newest first
// with no sort; lines otherwise keep their order, so an entry's rows stay
// together and in turn.
func SortLines(lines []Record, sorts []meta.ViewSort, schema meta.ObjectSchema) {
	slices.SortStableFunc(lines, func(x, y Record) int {
		for _, sort := range sorts {
			field, _ := schema.Field(sort.Field)
			a, b := x.Data[sort.Field], y.Data[sort.Field]
			if field.ValueType() == meta.TypeCheckbox {
				a, b = orFalse(a), orFalse(b)
			}
			blankA, blankB := meta.IsBlank(a), meta.IsBlank(b)
			var c int
			switch {
			case blankA && blankB:
				c = 0
			case blankA:
				return 1
			case blankB:
				return -1
			default:
				c = compareValues(a, b, field)
			}
			if sort.Direction == meta.Desc {
				c = -c
			}
			if c != 0 {
				return c
			}
		}
		return 0
	})
}

func orFalse(value any) any {
	if value == nil {
		return false
	}
	return value
}

// Summarize groups the lines by the view's fields, in order, with each
// aggregate per group and over them all.
func Summarize(lines []Record, view meta.ViewDef, schema meta.ObjectSchema) Summary {
	type bucket struct {
		keys   []*string
		values [][]any
		lines  []Record
	}
	var buckets []*bucket
	byKey := map[string]*bucket{}
	for _, line := range lines {
		keys := make([]*string, len(view.SummarizeBy))
		values := make([]any, len(view.SummarizeBy))
		parts := make([]string, len(keys))
		for i, name := range view.SummarizeBy {
			value := line.Data[name]
			if field, _ := schema.Field(name); field.ValueType() == meta.TypeCheckbox {
				value = orFalse(value)
			}
			keys[i], values[i] = GroupKey(value), value
			parts[i] = "\x00null"
			if keys[i] != nil {
				parts[i] = *keys[i]
			}
		}
		id := strings.Join(parts, "\x00")
		if byKey[id] == nil {
			byKey[id] = &bucket{keys: keys, values: [][]any{values}}
			buckets = append(buckets, byKey[id])
		}
		byKey[id].lines = append(byKey[id].lines, line)
	}
	slices.SortStableFunc(buckets, func(x, y *bucket) int {
		for i, name := range view.SummarizeBy {
			field, _ := schema.Field(name)
			a, b := x.values[0][i], y.values[0][i]
			switch {
			case x.keys[i] == nil && y.keys[i] == nil:
				continue
			case x.keys[i] == nil:
				return 1
			case y.keys[i] == nil:
				return -1
			}
			if c := compareValues(a, b, field); c != 0 {
				return c
			}
		}
		return 0
	})
	if !view.IsSummarized() {
		buckets = nil
	}
	groups := make([]Group, len(buckets))
	for i, b := range buckets {
		groups[i] = aggregate(b.keys, b.lines, view)
	}
	return Summary{Groups: groups, Total: aggregate([]*string{}, lines, view)}
}

// aggregate is one group: its count, and each aggregate over its lines,
// blank where no line has a value, as SQL gives it.
func aggregate(keys []*string, lines []Record, view meta.ViewDef) Group {
	group := Group{Keys: keys, Count: len(lines), Values: map[string]*float64{}, Records: []Record{}}
	for _, a := range view.Aggregates {
		if a.Field == nil {
			count := float64(len(lines))
			group.Values[a.Key()] = &count
			continue
		}
		var numbers []float64
		filled := 0
		for _, line := range lines {
			value := line.Data[*a.Field]
			if meta.IsBlank(value) {
				continue
			}
			filled++
			if n, ok := meta.DoubleValue(value); ok {
				numbers = append(numbers, n)
			}
		}
		var result *float64
		switch {
		case a.Function == meta.AggCount:
			count := float64(filled)
			result = &count
		case len(numbers) == 0:
		case a.Function == meta.AggSum, a.Function == meta.AggAvg:
			sum := 0.0
			for _, n := range numbers {
				sum += n
			}
			if a.Function == meta.AggAvg {
				sum /= float64(len(numbers))
			}
			result = &sum
		case a.Function == meta.AggMin:
			least := slices.Min(numbers)
			result = &least
		case a.Function == meta.AggMax:
			most := slices.Max(numbers)
			result = &most
		}
		group.Values[a.Key()] = result
	}
	return group
}
