package records

import (
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/sqlq"
)

// systemColumns are the fields every record has, which live on the table
// rather than in data.
var systemColumns = map[string]struct {
	column string
	kind   systemKind
}{
	"id":        {"id", systemID},
	"ownerId":   {"owner_id", systemID},
	"createdBy": {"created_by", systemID},
	"updatedBy": {"updated_by", systemID},
	"createdAt": {"created_at", systemTime},
	"updatedAt": {"updated_at", systemTime},
}

type systemKind int

const (
	systemID systemKind = iota
	systemTime
)

// IsSystemField is true for the fields every record has.
func IsSystemField(name string) bool {
	_, ok := systemColumns[name]
	return ok
}

// Query turns an object's filters, sorts and search into SQL over the data
// column. Engine differences stay in Dialect.
type Query struct {
	Schema  meta.ObjectSchema
	Dialect Dialect
	// Now is the moment date filters count from; zero means the real time.
	Now time.Time
}

func (q Query) now() time.Time {
	if q.Now.IsZero() {
		return time.Now()
	}
	return q.Now
}

func (q Query) unknownField(name string) error {
	return api.BadRequest("Unknown field '%s' on %s", name, q.Schema.APIName)
}

// Expression is the field's value, cast so it compares and sorts by type.
// Text, dates and picklists all compare as text: ISO dates order correctly
// that way, and a text cast can be indexed where a date cast cannot.
func (q Query) Expression(name string) (sqlq.Frag, error) {
	if system, ok := systemColumns[name]; ok {
		return sqlq.Text(system.column), nil
	}
	field, ok := q.Schema.Field(name)
	if !ok {
		return sqlq.Frag{}, q.unknownField(name)
	}
	switch field.ValueType() {
	case meta.TypeNumber, meta.TypeCurrency, meta.TypePercent:
		return q.Dialect.Number(name)
	case meta.TypeCheckbox:
		return q.Dialect.Boolean(name)
	default:
		return q.Dialect.Text(name)
	}
}

// textExpression is the field as text, for the operators that always are.
// Postgres will not LIKE a uuid or a timestamp, so those are cast.
func (q Query) textExpression(name string) (sqlq.Frag, error) {
	if system, ok := systemColumns[name]; ok {
		if q.Dialect.Flavor == db.Postgres {
			return sqlq.Text(system.column + "::text"), nil
		}
		return sqlq.Text(system.column), nil
	}
	if _, ok := q.Schema.Field(name); !ok {
		return sqlq.Frag{}, q.unknownField(name)
	}
	return q.Dialect.Text(name)
}

// Clause is one filter as a condition.
func (q Query) Clause(filter meta.ViewFilter) (sqlq.Frag, error) {
	field, isField := q.Schema.Field(filter.Field)
	// Compared as stored, a filter on an encrypted field or a repeating
	// section would quietly match nothing. Saying so is better than an empty
	// list.
	if why := field.Incomparable(); isField && why != "" {
		return sqlq.Frag{}, api.Fail(http.StatusBadRequest,
			fmt.Sprintf("'%s' is %s, so it cannot be filtered on", field.Label, why))
	}
	if filter.Op.IsRelativeDate() {
		return q.dateRange(filter)
	}
	multi := isField && field.Type == meta.TypeMultipicklist
	text := meta.DisplayString(filter.Value)

	switch filter.Op {
	case meta.OpIsNull, meta.OpNotNull:
		// Blankness is a question about the text: a number cast cannot be
		// compared with '', and a checkbox cast is never null.
		lhs, err := q.textExpression(filter.Field)
		if err != nil {
			return lhs, err
		}
		// An empty multi-select reads as "[]" on both engines, and formulas
		// already count it as blank.
		if filter.Op == meta.OpIsNull {
			clause := sqlq.Q("(", lhs, ") IS NULL OR (", lhs, ") = ''")
			if multi {
				clause = sqlq.Q(clause, " OR (", lhs, ") = '[]'")
			}
			return clause, nil
		}
		clause := sqlq.Q("(", lhs, ") IS NOT NULL AND (", lhs, ") <> ''")
		if multi {
			clause = sqlq.Q(clause, " AND (", lhs, ") <> '[]'")
		}
		return clause, nil

	case meta.OpContains, meta.OpStartsWith:
		lhs, err := q.textExpression(filter.Field)
		if err != nil {
			return lhs, err
		}
		pattern := EscapeLike(text) + "%"
		if filter.Op == meta.OpContains {
			pattern = "%" + pattern
		}
		return q.Dialect.Like(lhs, pattern), nil

	case meta.OpIncludes:
		values := []string{text}
		if list, ok := filter.Value.([]any); ok {
			values = make([]string, len(list))
			for i, item := range list {
				values[i] = meta.DisplayString(item)
			}
		}
		// Multi-selects hold lists and match by containment; everything else
		// matches by equality. Mixing both in one OR would stop either index
		// being usable.
		parts := []sqlq.Frag{sqlq.Text("FALSE")}
		for _, candidate := range values {
			var part sqlq.Frag
			var err error
			switch {
			case multi:
				part, err = q.Dialect.ArrayContains(filter.Field, candidate)
			case IsSystemField(filter.Field):
				var arg sqlq.Frag
				if arg, err = q.systemArg(filter.Field, candidate); err == nil {
					part = sqlq.Q(systemColumns[filter.Field].column, " = ", arg)
				}
			default:
				if part, err = q.Dialect.Text(filter.Field); err == nil {
					part = sqlq.Q("(", part, ") = ", sqlq.Arg(candidate))
				}
			}
			if err != nil {
				return sqlq.Frag{}, err
			}
			parts = append(parts, part)
		}
		return sqlq.Join(" OR ", parts), nil
	}

	comparisons := map[meta.FilterOperator]string{
		meta.OpEq: "=", meta.OpNe: "<>", meta.OpLt: "<", meta.OpLte: "<=", meta.OpGt: ">", meta.OpGte: ">=",
	}
	op, ok := comparisons[filter.Op]
	if !ok {
		return sqlq.Frag{}, api.BadRequest("Unknown filter operator '%s'", filter.Op)
	}
	lhs, err := q.Expression(filter.Field)
	if err != nil {
		return lhs, err
	}
	rhs, err := q.typedArg(filter.Field, filter.Value)
	return sqlq.Q("(", lhs, ") "+op+" ", rhs), err
}

// dateRange is a filter that compares with today, as a range of days. Dates
// and moments are stored as ISO text, so a day compares with either as
// text: a moment on the last day sorts before the day after it.
func (q Query) dateRange(filter meta.ViewFilter) (sqlq.Frag, error) {
	field, _ := q.Schema.Field(filter.Field)
	if err := CheckDateFilter(filter, field, IsSystemField(filter.Field)); err != nil {
		return sqlq.Frag{}, err
	}
	from, to, _ := filter.DateRange(q.now())
	if system, ok := systemColumns[filter.Field]; ok {
		parts := []sqlq.Frag{}
		for _, bound := range []struct{ day, op string }{{from, " >= "}, {to, " < "}} {
			if bound.day != "" {
				t, _ := meta.DayStart(bound.day)
				parts = append(parts, sqlq.Q(system.column+bound.op, sqlq.Arg(q.Dialect.Flavor.Time(t))))
			}
		}
		return sqlq.Join(" AND ", parts), nil
	}
	lhs, err := q.textExpression(filter.Field)
	if err != nil {
		return lhs, err
	}
	// A moment falls on a day of the organization's time zone, which
	// starts at some moment in UTC.
	if field.ValueType() == meta.TypeDatetime {
		from, to = meta.MomentBound(from), meta.MomentBound(to)
	}
	parts := []sqlq.Frag{sqlq.Q("(", lhs, ") IS NOT NULL"), sqlq.Q("(", lhs, ") <> ''")}
	if from != "" {
		parts = append(parts, sqlq.Q("(", lhs, ") >= ", sqlq.Arg(from)))
	}
	if to != "" {
		parts = append(parts, sqlq.Q("(", lhs, ") < ", sqlq.Arg(to)))
	}
	return sqlq.Join(" AND ", parts), nil
}

// CheckDateFilter refuses a filter that compares with today on a field
// that holds no date, or with a number of days that is not one.
func CheckDateFilter(filter meta.ViewFilter, field meta.FieldDef, system bool) error {
	if system {
		if systemColumns[filter.Field].kind != systemTime {
			return api.BadRequest("'%s' is not a date, so it cannot be compared with today", filter.Field)
		}
	} else if t := field.ValueType(); t != meta.TypeDate && t != meta.TypeDatetime {
		return api.BadRequest("'%s' is not a date, so it cannot be compared with today", field.Label)
	}
	if _, _, err := filter.DateRange(time.Now()); err != nil {
		return api.Fail(http.StatusBadRequest, err.Error())
	}
	return nil
}

// typedArg binds the value to match the cast in Expression.
func (q Query) typedArg(name string, value any) (sqlq.Frag, error) {
	if IsSystemField(name) {
		return q.systemArg(name, value)
	}
	field, _ := q.Schema.Field(name)
	switch field.ValueType() {
	case meta.TypeNumber, meta.TypeCurrency, meta.TypePercent:
		n, _ := meta.DoubleValue(value)
		return sqlq.Arg(n), nil
	case meta.TypeCheckbox:
		if yes, _ := meta.BoolValue(value); yes {
			return sqlq.Arg(1), nil
		}
		return sqlq.Arg(0), nil
	case meta.TypeDatetime:
		// Stored as text in UTC, so it is compared as that.
		text := meta.DisplayString(value)
		if t, ok := meta.ParseMoment(text); ok {
			text = t.Format(meta.DateTimeLayout)
		}
		return sqlq.Arg(text), nil
	default:
		return sqlq.Arg(meta.DisplayString(value)), nil
	}
}

// systemArg binds a value compared with a table column: an id as the
// engine stores ids, a moment as the engine stores moments. Postgres
// refuses a malformed id outright, so it is a 400 on both engines.
func (q Query) systemArg(name string, value any) (sqlq.Frag, error) {
	text := meta.DisplayString(value)
	if systemColumns[name].kind == systemTime {
		t, ok := meta.ParseMoment(text)
		if !ok {
			return sqlq.Frag{}, api.BadRequest("'%s' is not a date", text)
		}
		return sqlq.Arg(q.Dialect.Flavor.Time(t)), nil
	}
	id, err := uuid.Parse(text)
	if err != nil {
		return sqlq.Frag{}, api.BadRequest("'%s' is not a record id", text)
	}
	return sqlq.Arg(q.Dialect.Flavor.ID(id.String())), nil
}

// Search matches the term against the object's searchable fields. SQLite
// goes through its FTS5 table; Postgres uses ILIKE, served by trigram
// indexes. Terms too short for trigrams scan on both.
func (q Query) Search(term string) sqlq.Frag {
	return q.SearchIn(term, nil)
}

// SearchIn is Search over only the fields given, for a caller who cannot see
// every searchable field: matching a hidden one would reveal its contents.
// Nil means all of them. A subset cannot use the search index, which holds
// every searchable field run together, so it scans.
func (q Query) SearchIn(term string, fields []meta.FieldDef) sqlq.Frag {
	searchable := fields
	if fields == nil {
		searchable = q.Schema.SearchableFields()
	}
	// Nothing to look in matches nothing: a search is never ignored.
	if len(searchable) == 0 {
		return sqlq.Text("FALSE")
	}
	if fields == nil && q.Dialect.Flavor == db.SQLite && CanUseIndex(term) {
		return sqlq.Text("id IN (SELECT record_id FROM "+SearchTable+
			" WHERE object_api_name = ? AND body MATCH ?)", q.Schema.APIName, MatchExpression(term))
	}
	parts := []sqlq.Frag{sqlq.Text("FALSE")}
	for _, field := range searchable {
		lhs, err := q.Dialect.Text(field.APIName)
		if err != nil {
			continue
		}
		parts = append(parts, q.Dialect.Like(lhs, "%"+EscapeLike(term)+"%"))
	}
	return sqlq.Join(" OR ", parts)
}

// OrderBy sorts by each field in turn, blanks last. Formula fields have no
// column, so a list sorted by one is sorted after reading, see workedOut;
// encrypted ones have no order, so they are skipped rather than failing
// the list. Nothing sortable gives an empty fragment.
func (q Query) OrderBy(sorts []meta.ViewSort) (sqlq.Frag, error) {
	var parts []sqlq.Frag
	for _, sort := range sorts {
		if !IsSystemField(sort.Field) {
			field, ok := q.Schema.Field(sort.Field)
			if !ok || field.IsComputed() || field.Incomparable() != "" {
				continue
			}
		}
		expr, err := q.Expression(sort.Field)
		if err != nil {
			return sqlq.Frag{}, err
		}
		direction := " ASC NULLS LAST"
		if sort.Direction == meta.Desc {
			direction = " DESC NULLS LAST"
		}
		parts = append(parts, sqlq.Q(expr, direction))
	}
	return sqlq.Join(", ", parts), nil
}
