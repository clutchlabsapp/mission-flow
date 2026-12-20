package meta

import (
	"fmt"
	"math"
	"time"
)

// FilterOperator is how a filter compares a field with its value.
type FilterOperator string

const (
	OpEq         FilterOperator = "eq"
	OpNe         FilterOperator = "ne"
	OpLt         FilterOperator = "lt"
	OpLte        FilterOperator = "lte"
	OpGt         FilterOperator = "gt"
	OpGte        FilterOperator = "gte"
	OpContains   FilterOperator = "contains"
	OpStartsWith FilterOperator = "startsWith"
	// OpIncludes matches any of the given values, for picklists.
	OpIncludes FilterOperator = "includes"
	OpIsNull   FilterOperator = "isNull"
	OpNotNull  FilterOperator = "notNull"

	// Date operators compare with today, so a view keeps up by itself.
	// lastDays and nextDays take a number of days as their value.
	OpToday       FilterOperator = "today"
	OpLastDays    FilterOperator = "lastDays"
	OpNextDays    FilterOperator = "nextDays"
	OpThisWeek    FilterOperator = "thisWeek"
	OpThisMonth   FilterOperator = "thisMonth"
	OpThisYear    FilterOperator = "thisYear"
	OpBeforeToday FilterOperator = "beforeToday"
	OpAfterToday  FilterOperator = "afterToday"
)

// MaximumRelativeDays is the most days lastDays and nextDays reach: ten
// years.
const MaximumRelativeDays = 3660

func (o *FilterOperator) UnmarshalJSON(data []byte) error {
	return decodeEnum(data, o, OpEq, OpNe, OpLt, OpLte, OpGt, OpGte,
		OpContains, OpStartsWith, OpIncludes, OpIsNull, OpNotNull,
		OpToday, OpLastDays, OpNextDays, OpThisWeek, OpThisMonth, OpThisYear, OpBeforeToday, OpAfterToday)
}

// IsRelativeDate is true for the operators that compare with today.
func (o FilterOperator) IsRelativeDate() bool {
	switch o {
	case OpToday, OpLastDays, OpNextDays, OpThisWeek, OpThisMonth, OpThisYear, OpBeforeToday, OpAfterToday:
		return true
	}
	return false
}

// DateRange is the days a relative date filter matches, as now's UTC date
// sees them, the same today a formula's TODAY() gives: From is the first
// day and To the day after the last, either blank when the range is open
// on that side. Both are YYYY-MM-DD, so a date or a moment compares with
// them as text. The week starts on Monday. Last and next N days both
// include today.
func (f ViewFilter) DateRange(now time.Time) (from, to string, err error) {
	today := time.Date(now.UTC().Year(), now.UTC().Month(), now.UTC().Day(), 0, 0, 0, 0, time.UTC)
	day := func(t time.Time) string { return t.Format(DateLayout) }
	days := func() (int, error) {
		n, ok := DoubleValue(f.Value)
		if !ok || n != math.Trunc(n) || n < 0 || n > MaximumRelativeDays {
			return 0, fmt.Errorf("'%s' needs a whole number of days from 0 to %d", f.Op, MaximumRelativeDays)
		}
		return int(n), nil
	}
	switch f.Op {
	case OpToday:
		return day(today), day(today.AddDate(0, 0, 1)), nil
	case OpLastDays:
		n, err := days()
		return day(today.AddDate(0, 0, -n)), day(today.AddDate(0, 0, 1)), err
	case OpNextDays:
		n, err := days()
		return day(today), day(today.AddDate(0, 0, n+1)), err
	case OpThisWeek:
		monday := today.AddDate(0, 0, -((int(today.Weekday()) + 6) % 7))
		return day(monday), day(monday.AddDate(0, 0, 7)), nil
	case OpThisMonth:
		first := today.AddDate(0, 0, 1-today.Day())
		return day(first), day(first.AddDate(0, 1, 0)), nil
	case OpThisYear:
		first := time.Date(today.Year(), 1, 1, 0, 0, 0, 0, time.UTC)
		return day(first), day(first.AddDate(1, 0, 0)), nil
	case OpBeforeToday:
		return "", day(today), nil
	case OpAfterToday:
		return day(today.AddDate(0, 0, 1)), "", nil
	}
	return "", "", fmt.Errorf("'%s' does not compare with today", f.Op)
}

// ViewFilter narrows a view to records whose field passes the comparison.
type ViewFilter struct {
	Field string         `json:"field"`
	Op    FilterOperator `json:"op"`
	Value any            `json:"value,omitempty"`
}

func (f *ViewFilter) UnmarshalJSON(data []byte) error {
	type plain ViewFilter
	value := plain{}
	if err := decodeWith(data, &value, "field", "op"); err != nil {
		return err
	}
	*f = ViewFilter(value)
	return nil
}

// SortDirection is ascending or descending.
type SortDirection string

const (
	Asc  SortDirection = "asc"
	Desc SortDirection = "desc"
)

func (d *SortDirection) UnmarshalJSON(data []byte) error {
	return decodeEnum(data, d, Asc, Desc)
}

// ViewSort orders a view by one field.
type ViewSort struct {
	Field     string        `json:"field"`
	Direction SortDirection `json:"direction"`
}

func (s *ViewSort) UnmarshalJSON(data []byte) error {
	type plain ViewSort
	value := plain{Direction: Asc}
	if err := decodeWith(data, &value, "field"); err != nil {
		return err
	}
	*s = ViewSort(value)
	return nil
}

// AggregateFunction is what a summarized view or a roll-up works out. Count
// needs no field; sum, avg, min and max need a number. First and last,
// for roll-ups only, take any field from the record with the earliest or
// latest date.
type AggregateFunction string

const (
	AggCount AggregateFunction = "count"
	AggSum   AggregateFunction = "sum"
	AggAvg   AggregateFunction = "avg"
	AggMin   AggregateFunction = "min"
	AggMax   AggregateFunction = "max"
	AggFirst AggregateFunction = "first"
	AggLast  AggregateFunction = "last"
)

func (a *AggregateFunction) UnmarshalJSON(data []byte) error {
	return decodeEnum(data, a, AggCount, AggSum, AggAvg, AggMin, AggMax, AggFirst, AggLast)
}

// ViewAggregate is one figure a summarized view works out.
type ViewAggregate struct {
	Function AggregateFunction `json:"function"`
	// Field is absent for count, which counts records rather than values.
	Field *string `json:"field,omitempty"`
}

func (a *ViewAggregate) UnmarshalJSON(data []byte) error {
	type plain ViewAggregate
	value := plain{}
	if err := decodeWith(data, &value, "function"); err != nil {
		return err
	}
	if value.Function == AggFirst || value.Function == AggLast {
		return fmt.Errorf("%s is for roll-ups, not views", value.Function)
	}
	*a = ViewAggregate(value)
	return nil
}

// Key is what the aggregate's value is returned under: "sum:amount", or
// "count" alone.
func (a ViewAggregate) Key() string {
	if a.Field == nil {
		return string(a.Function)
	}
	return string(a.Function) + ":" + *a.Field
}

// MaximumGroupings is how many levels a view may summarize by.
const MaximumGroupings = 2

// ViewForm makes a view one of a form's entries instead of an object's
// records.
type ViewForm struct {
	ID string `json:"id"`
	// Rows, when set, is a repeating question: the view has a line per row,
	// with the row's fields as rows.field beside its entry's answers.
	Rows string `json:"rows,omitempty"`
}

// ViewDef is one saved question about one object, or about one form's
// entries: which records, which columns, in what order, and — when
// summarized — grouped by what.
//
// Filters combine with AND unless FilterLogic gives an expression over
// 1-based filter numbers, such as "1 AND (2 OR 3)".
type ViewDef struct {
	// ObjectAPIName is blank for a view of a form's entries.
	ObjectAPIName string `json:"objectApiName"`
	// Form, when set, is the form whose entries the view reads.
	Form        *ViewForm    `json:"form,omitempty"`
	Columns     []string     `json:"columns"`
	Filters     []ViewFilter `json:"filters"`
	FilterLogic *string      `json:"filterLogic,omitempty"`
	Sorts       []ViewSort   `json:"sorts"`
	RowLimit    int          `json:"rowLimit"`
	// SummarizeBy groups by up to two fields. Empty means a plain list.
	SummarizeBy []string `json:"summarizeBy"`
	// Aggregates are worked out for each group and for the whole table.
	// A plain list may have them too, for a totals row.
	Aggregates []ViewAggregate `json:"aggregates"`
	// ShowRows keeps the records on screen under their group headings, or
	// collapses a summarized view to one row per group.
	ShowRows bool `json:"showRows"`
}

func (v *ViewDef) UnmarshalJSON(data []byte) error {
	type plain ViewDef
	value := plain{RowLimit: 500, ShowRows: true}
	if err := decodeWith(data, &value, "objectApiName", "columns"); err != nil {
		return err
	}
	*v = ViewDef(value)
	v.normalize()
	return nil
}

// NewViewDef is a view with the defaults: 500 rows, rows shown.
func NewViewDef(object string, columns []string) ViewDef {
	view := ViewDef{ObjectAPIName: object, Columns: columns, RowLimit: 500, ShowRows: true}
	view.normalize()
	return view
}

// normalize turns absent lists into empty ones, so they encode as [], which
// the web app expects.
func (v *ViewDef) normalize() {
	if v.Columns == nil {
		v.Columns = []string{}
	}
	if v.Filters == nil {
		v.Filters = []ViewFilter{}
	}
	if v.Sorts == nil {
		v.Sorts = []ViewSort{}
	}
	if v.SummarizeBy == nil {
		v.SummarizeBy = []string{}
	}
	if v.Aggregates == nil {
		v.Aggregates = []ViewAggregate{}
	}
}

// IsSummarized is true when the view groups its records.
func (v ViewDef) IsSummarized() bool { return len(v.SummarizeBy) > 0 }

// HasTotals is true when the view works out totals: by group when it is
// summarized, and over the whole table either way.
func (v ViewDef) HasTotals() bool { return v.IsSummarized() || len(v.Aggregates) > 0 }
