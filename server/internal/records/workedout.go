package records

import (
	"context"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/must"
	"github.com/clutchlabsapp/mission-flow/server/internal/sqlq"
)

// MaxWorkedOut is how many records a view reads to work out the formula
// fields it filters, sorts, groups or totals on. Past it, the view answers
// from the first MaxWorkedOut in its order, or the most recently changed
// when it sorts by a formula, and says so.
const MaxWorkedOut = 20000

// workedOutLimit is MaxWorkedOut, lowered by tests.
var workedOutLimit = MaxWorkedOut

// NeedsWorkingOut is whether the database cannot answer the query alone: a
// formula's value is worked out when a record is read and never stored, so
// a filter or sort on one, or a summary that groups or totals one, has to
// be answered over records already read.
func NeedsWorkingOut(schema meta.ObjectSchema, query ListQuery, definition meta.ViewDef) bool {
	names := []string{}
	for _, filter := range query.Filters {
		names = append(names, filter.Field)
	}
	for _, sort := range query.sorts() {
		names = append(names, sort.Field)
	}
	if definition.HasTotals() {
		names = append(names, definition.SummarizeBy...)
		for _, aggregate := range definition.Aggregates {
			if aggregate.Field != nil {
				names = append(names, *aggregate.Field)
			}
		}
	}
	for _, name := range names {
		if isFormula(schema, name) {
			return true
		}
	}
	return false
}

func isFormula(schema meta.ObjectSchema, name string) bool {
	field, ok := schema.Field(name)
	return ok && field.IsComputed()
}

// workedOut answers a query the database cannot answer alone. The database
// narrows and orders what it can (planWork); the rest is worked out here
// over at most MaxWorkedOut records (matching), and only the page shown is
// presented.
func (s *Service) workedOut(ctx context.Context, schema meta.ObjectSchema, query ListQuery, definition meta.ViewDef, withRows bool) (Page, *Summary, error) {
	if err := s.requireRead(schema); err != nil {
		return Page{}, nil, err
	}
	if definition.HasTotals() {
		if err := s.Summarizer(schema).Validate(definition); err != nil {
			return Page{}, nil, err
		}
	}
	plan, err := s.planWork(schema, query)
	if err != nil {
		return Page{}, nil, err
	}
	stored, passed, err := plan.read(ctx, s)
	if err != nil {
		return Page{}, nil, err
	}
	checkedOnly := 0
	if len(stored) > workedOutLimit {
		stored, checkedOnly = stored[:workedOutLimit], workedOutLimit
	}
	data, err := s.computed(ctx, schema, stored)
	if err != nil {
		return Page{}, nil, err
	}
	fields := withSystemFields(schema)
	lines := plan.matching(stored, passed, data)
	if plan.sortHere {
		SortLines(lines, plan.sorts, fields)
	}

	page, size := max(query.Page, 1), pageSize(query.PageSize)
	out := Page{Records: []Record{}, Total: len(lines), Page: page, PageSize: size, CheckedOnly: checkedOnly}
	if withRows {
		byID := make(map[string]Stored, len(stored))
		for _, row := range stored {
			byID[row.ID] = row
		}
		start := min((page-1)*size, len(lines))
		shown := make([]Stored, 0, size)
		for _, line := range lines[start:min(start+size, len(lines))] {
			shown = append(shown, byID[line.ID])
		}
		if out.Records, err = s.present(ctx, schema, shown); err != nil {
			return Page{}, nil, err
		}
	}
	if !definition.HasTotals() {
		return out, nil, nil
	}
	summary := Summarize(lines, definition, fields)
	if definition.IsSummarized() && definition.ShowRows {
		summary.Groups = Bucket(out.Records, summary.Groups, definition, schema)
	}
	return out, &summary, nil
}

// workPlan is a query split between the database and here. The database
// always applies sharing and the search. Joined by plain AND, it applies the
// filters on stored fields too; under other logic each stored filter's
// result is read beside its record instead, as a flag. It orders the records
// unless a sort is on a formula.
type workPlan struct {
	schema  meta.ObjectSchema
	filters []meta.ViewFilter
	logic   string
	// where and order are the database's part. flags are the columns giving
	// the stored filters' results, in the filters' order.
	where, order sqlq.Frag
	flags        []sqlq.Frag
	// sorts leaves out fields with no order. sortHere is whether they are
	// done here, not by the database.
	sorts    []meta.ViewSort
	sortHere bool
}

// planWork checks a query and splits it.
func (s *Service) planWork(schema meta.ObjectSchema, query ListQuery) (workPlan, error) {
	plan := workPlan{schema: schema, filters: query.Filters, logic: strings.TrimSpace(query.FilterLogic)}
	q := Query{Schema: schema, Dialect: s.dialect()}
	if plan.logic != "" {
		if err := CheckLogic(len(query.Filters), plan.logic); err != nil {
			return plan, err
		}
	}
	narrowed := ListQuery{Search: query.Search, SearchFields: query.SearchFields}
	for _, filter := range query.Filters {
		if err := s.requireVisible(schema, filter.Field, "filter on"); err != nil {
			return plan, err
		}
		switch {
		case isFormula(schema, filter.Field):
			if filter.Op.IsRelativeDate() {
				field, _ := schema.Field(filter.Field)
				if err := CheckDateFilter(filter, field, false); err != nil {
					return plan, err
				}
			}
		case plan.logic == "":
			narrowed.Filters = append(narrowed.Filters, filter)
		default:
			clause, err := q.Clause(filter)
			if err != nil {
				return plan, err
			}
			plan.flags = append(plan.flags, sqlq.Q(", CASE WHEN (", clause, ") THEN 1 ELSE 0 END"))
		}
	}
	var err error
	if plan.where, err = s.Where(schema, narrowed); err != nil {
		return plan, err
	}
	for _, sort := range query.sorts() {
		if err := s.requireVisible(schema, sort.Field, "sort by"); err != nil {
			return plan, err
		}
		// An encrypted field has no order, here as in SQL.
		if field, ok := schema.Field(sort.Field); ok && field.Incomparable() != "" {
			continue
		}
		plan.sorts = append(plan.sorts, sort)
		plan.sortHere = plan.sortHere || isFormula(schema, sort.Field)
	}
	plan.order = sqlq.Text("updated_at DESC")
	if !plan.sortHere {
		byField, err := q.OrderBy(plan.sorts)
		if err != nil {
			return plan, err
		}
		if !byField.IsEmpty() {
			plan.order = byField
		}
	}
	return plan, nil
}

// read is the records the database's part finds, one past the limit so the
// caller can tell there were more, and each one's flags.
func (p workPlan) read(ctx context.Context, s *Service) (stored []Stored, passed [][]int64, err error) {
	err = sqlq.Each(ctx, s.DB.Read, func(scan db.Scan) error {
		flags := make([]int64, len(p.flags))
		row, err := scanStored(func(targets ...any) error {
			for i := range flags {
				targets = append(targets, &flags[i])
			}
			return scan(targets...)
		})
		stored, passed = append(stored, row), append(passed, flags)
		return err
	}, sqlq.Q("SELECT "+storedColumns, sqlq.Join("", p.flags), " FROM records WHERE ", p.where,
		" ORDER BY ", p.order, ", id LIMIT ", sqlq.Arg(workedOutLimit+1)))
	return stored, passed, err
}

// matching is the records that pass every filter, the formulas' now worked
// out in data.
func (p workPlan) matching(stored []Stored, passed [][]int64, data []meta.Data) []Record {
	var lines []Record
	for i, row := range stored {
		values := withSystemValues(data[i], row)
		results := make([]bool, len(p.filters))
		flag := 0
		for j, filter := range p.filters {
			switch {
			case isFormula(p.schema, filter.Field):
				field, _ := p.schema.Field(filter.Field)
				results[j] = must.Get(MatchFilter(filter, values[filter.Field], field)) // planWork checked its date
			case p.logic == "":
				results[j] = true // the database applied it
			default:
				results[j] = passed[i][flag] == 1
				flag++
			}
		}
		if must.Get(MatchFilters(results, p.logic)) { // planWork checked the logic
			lines = append(lines, Record{ID: row.ID, Data: values})
		}
	}
	return lines
}

// withSystemFields is the object's fields and the table columns every
// record has, for sorting and grouping over records already read.
func withSystemFields(schema meta.ObjectSchema) meta.ObjectSchema {
	out := schema
	out.Fields = append(append([]meta.FieldDef{}, schema.Fields...),
		meta.FieldDef{APIName: "id", Label: "Id", Type: meta.TypeText},
		meta.FieldDef{APIName: "ownerId", Label: "Owner", Type: meta.TypeText},
		meta.FieldDef{APIName: "createdAt", Label: "Created", Type: meta.TypeDatetime},
		meta.FieldDef{APIName: "updatedAt", Label: "Updated", Type: meta.TypeDatetime})
	return out
}

// withSystemValues is a record's values beside its table columns.
func withSystemValues(data meta.Data, row Stored) meta.Data {
	values := make(meta.Data, len(data)+4)
	for name, value := range data {
		values[name] = value
	}
	values["id"] = row.ID
	if row.OwnerID != nil {
		values["ownerId"] = *row.OwnerID
	}
	if row.CreatedAt != nil {
		values["createdAt"] = row.CreatedAt.UTC().Format(meta.DateTimeLayout)
	}
	if row.UpdatedAt != nil {
		values["updatedAt"] = row.UpdatedAt.UTC().Format(meta.DateTimeLayout)
	}
	return values
}
