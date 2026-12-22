package records

import (
	"context"
	"strings"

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
// still narrows what it can: the object, sharing, the search and, joined by
// plain AND, the filters on stored fields; under other logic each stored
// filter's result is read beside its record. It orders the records too,
// unless a sort is on a formula. The rest is worked out here over at most
// MaxWorkedOut records, and only the page shown is presented.
func (s *Service) workedOut(ctx context.Context, schema meta.ObjectSchema, query ListQuery, definition meta.ViewDef, withRows bool) (Page, *Summary, error) {
	if err := s.requireRead(schema); err != nil {
		return Page{}, nil, err
	}
	if definition.HasTotals() {
		if err := s.Summarizer(schema).Validate(definition); err != nil {
			return Page{}, nil, err
		}
	}
	q := Query{Schema: schema, Dialect: s.dialect()}
	logic := strings.TrimSpace(query.FilterLogic)
	if logic != "" {
		if err := CheckLogic(len(query.Filters), logic); err != nil {
			return Page{}, nil, err
		}
	}
	narrowed := ListQuery{Search: query.Search, SearchFields: query.SearchFields}
	var flags []sqlq.Frag
	for _, filter := range query.Filters {
		if err := s.requireVisible(schema, filter.Field, "filter on"); err != nil {
			return Page{}, nil, err
		}
		switch {
		case isFormula(schema, filter.Field):
			if filter.Op.IsRelativeDate() {
				field, _ := schema.Field(filter.Field)
				if err := CheckDateFilter(filter, field, false); err != nil {
					return Page{}, nil, err
				}
			}
		case logic == "":
			narrowed.Filters = append(narrowed.Filters, filter)
		default:
			clause, err := q.Clause(filter)
			if err != nil {
				return Page{}, nil, err
			}
			flags = append(flags, sqlq.Q(", CASE WHEN (", clause, ") THEN 1 ELSE 0 END"))
		}
	}
	where, err := s.Where(schema, narrowed)
	if err != nil {
		return Page{}, nil, err
	}
	// An encrypted field has no order, here as in SQL.
	var sorts []meta.ViewSort
	sortHere := false
	for _, sort := range query.sorts() {
		if err := s.requireVisible(schema, sort.Field, "sort by"); err != nil {
			return Page{}, nil, err
		}
		if field, ok := schema.Field(sort.Field); ok && field.Incomparable() != "" {
			continue
		}
		sorts = append(sorts, sort)
		sortHere = sortHere || isFormula(schema, sort.Field)
	}
	order := sqlq.Text("updated_at DESC")
	if !sortHere {
		if byField, err := q.OrderBy(sorts); err != nil {
			return Page{}, nil, err
		} else if !byField.IsEmpty() {
			order = byField
		}
	}

	statement := sqlq.Q("SELECT "+storedColumns, sqlq.Join("", flags), " FROM records WHERE ", where,
		" ORDER BY ", order, ", id LIMIT ", sqlq.Arg(workedOutLimit+1))
	rows, err := statement.Query(ctx, s.DB.Read)
	if err != nil {
		return Page{}, nil, err
	}
	var stored []Stored
	var passed [][]int64
	for rows.Next() {
		results := make([]int64, len(flags))
		row, err := scanStored(func(targets ...any) error {
			for i := range results {
				targets = append(targets, &results[i])
			}
			return rows.Scan(targets...)
		})
		if err != nil {
			rows.Close()
			return Page{}, nil, err
		}
		stored, passed = append(stored, row), append(passed, results)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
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
	var lines []Record
	byID := make(map[string]Stored, len(stored))
	for i, row := range stored {
		values := withSystemValues(data[i], row)
		results := make([]bool, len(query.Filters))
		flag := 0
		for j, filter := range query.Filters {
			switch {
			case isFormula(schema, filter.Field):
				field, _ := schema.Field(filter.Field)
				results[j] = must.Get(MatchFilter(filter, values[filter.Field], field)) // its date was checked above
			case logic == "":
				results[j] = true // the database applied it
			default:
				results[j] = passed[i][flag] == 1
				flag++
			}
		}
		if !must.Get(MatchFilters(results, logic)) { // CheckLogic passed it above
			continue
		}
		lines = append(lines, Record{ID: row.ID, Data: values})
		byID[row.ID] = row
	}
	if sortHere {
		SortLines(lines, sorts, fields)
	}

	page, size := max(query.Page, 1), pageSize(query.PageSize)
	out := Page{Records: []Record{}, Total: len(lines), Page: page, PageSize: size, CheckedOnly: checkedOnly}
	if withRows {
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
