package records

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/sqlq"
)

// Group is one group of a summarized view: the values it was grouped by,
// how many records fell into it, and each aggregate for it.
type Group struct {
	Keys   []*string           `json:"keys"`
	Count  int                 `json:"count"`
	Values map[string]*float64 `json:"values"`
	// Records are this group's rows on the page read, when the view keeps
	// its rows on screen. A group can count more than it shows.
	Records []Record `json:"records"`
}

// Summary is a summarized view's groups, and the same aggregates over
// every matching record for a totals row. A view with totals but no
// grouping has no groups.
type Summary struct {
	Groups []Group `json:"groups"`
	Total  Group   `json:"total"`
}

// Summarizer works out a view's groups and totals in SQL, so a summary over
// 300,000 records is one query rather than a read of each.
type Summarizer struct {
	Schema meta.ObjectSchema
	Caller *auth.Context
	Query  Query
}

// Validate refuses a definition that cannot be summarized. Grouping happens
// in SQL, so a field must be stored: formulas and encrypted values have
// nothing to group on. Hidden fields are refused, not dropped, so a summary
// never implies a value its reader cannot see.
func (s Summarizer) Validate(definition meta.ViewDef) error {
	if len(definition.SummarizeBy) > meta.MaximumGroupings {
		return api.Fail(http.StatusBadRequest, fmt.Sprintf("A view can be summarized by at most %d fields", meta.MaximumGroupings))
	}
	for _, name := range definition.SummarizeBy {
		field, err := s.storedField(name, "summarize by")
		if err != nil {
			return err
		}
		if field != nil && field.Type == meta.TypeMultipicklist {
			return api.Fail(http.StatusBadRequest, fmt.Sprintf("'%s' holds several values, so it cannot be used to summarize by", field.Label))
		}
	}
	for _, aggregate := range definition.Aggregates {
		name := strings.ToUpper(string(aggregate.Function))
		if aggregate.Field == nil {
			if aggregate.Function != meta.AggCount {
				return api.Fail(http.StatusBadRequest, name+" needs a field")
			}
			continue
		}
		field, err := s.storedField(*aggregate.Field, "total")
		if err != nil {
			return err
		}
		if aggregate.Function != meta.AggCount && (field == nil || !isNumberType(field.Type)) {
			return api.Fail(http.StatusBadRequest, fmt.Sprintf("%s needs a number field, and '%s' is not one", name, *aggregate.Field))
		}
	}
	return nil
}

func isNumberType(t meta.FieldType) bool {
	return t == meta.TypeNumber || t == meta.TypeCurrency || t == meta.TypePercent
}

// storedField is the field a summary uses, or nil for a system column.
func (s Summarizer) storedField(name, verb string) (*meta.FieldDef, error) {
	if IsSystemField(name) {
		return nil, nil
	}
	field, ok := s.Schema.Field(name)
	if !ok {
		return nil, s.Query.unknownField(name)
	}
	if s.Caller.FieldAccess(s.Schema.APIName, name) == meta.FieldHidden {
		return nil, api.Fail(http.StatusForbidden, fmt.Sprintf("You cannot see '%s'", field.Label))
	}
	if field.IsComputed() {
		return nil, api.Fail(http.StatusBadRequest, fmt.Sprintf("'%s' is calculated, so it cannot be used to %s", field.Label, verb))
	}
	if why := field.Incomparable(); why != "" {
		return nil, api.Fail(http.StatusBadRequest, fmt.Sprintf("'%s' is %s, so it cannot be used to %s", field.Label, why, verb))
	}
	return &field, nil
}

// Run works out the groups and the totals over the records where matches.
func (s Summarizer) Run(ctx context.Context, q sqlq.Querier, definition meta.ViewDef, where sqlq.Frag) (Summary, error) {
	if err := s.Validate(definition); err != nil {
		return Summary{}, err
	}
	var groups, aggregates []sqlq.Frag
	for _, name := range definition.SummarizeBy {
		expr, err := s.Query.Expression(name)
		if err != nil {
			return Summary{}, err
		}
		groups = append(groups, expr)
	}
	for _, aggregate := range definition.Aggregates {
		expr, err := s.aggregate(aggregate)
		if err != nil {
			return Summary{}, err
		}
		aggregates = append(aggregates, expr)
	}

	// Ordinals rather than repeated expressions in GROUP BY: both engines
	// accept them, and an expression written twice can drift.
	columns := append(append([]sqlq.Frag{}, groups...), sqlq.Text("COUNT(*)"))
	columns = append(columns, aggregates...)
	statement := sqlq.Q("SELECT ", sqlq.Join(", ", columns), " FROM records WHERE ", where)
	if len(groups) > 0 {
		ordinals := make([]string, len(groups))
		for i := range groups {
			ordinals[i] = strconv.Itoa(i + 1)
		}
		list := strings.Join(ordinals, ", ")
		statement = sqlq.Q(statement, " GROUP BY "+list+" ORDER BY "+list)
	}
	found := []Group{}
	if len(groups) > 0 {
		var err error
		if found, err = s.read(ctx, q, statement, definition, len(groups)); err != nil {
			return Summary{}, err
		}
	}
	// The totals row is the same question without the grouping.
	totals, err := s.read(ctx, q, sqlq.Q("SELECT ", sqlq.Join(", ", append([]sqlq.Frag{sqlq.Text("COUNT(*)")}, aggregates...)),
		" FROM records WHERE ", where), definition, 0)
	if err != nil {
		return Summary{}, err
	}
	total := Group{Keys: []*string{}, Values: map[string]*float64{}, Records: []Record{}}
	if len(totals) > 0 {
		total = totals[0]
	}
	return Summary{Groups: found, Total: total}, nil
}

func (s Summarizer) aggregate(aggregate meta.ViewAggregate) (sqlq.Frag, error) {
	if aggregate.Field == nil {
		return sqlq.Text("COUNT(*)"), nil
	}
	expr, err := s.Query.Expression(*aggregate.Field)
	if err != nil {
		return expr, err
	}
	// Counting a field counts the records that have a value in it.
	name := map[meta.AggregateFunction]string{meta.AggCount: "COUNT", meta.AggSum: "SUM",
		meta.AggAvg: "AVG", meta.AggMin: "MIN", meta.AggMax: "MAX"}[aggregate.Function]
	return sqlq.Q(name+"(", expr, ")"), nil
}

// read runs a summary statement whose columns are the group keys, the
// count, then the aggregates. The engines hand back numbers as integers,
// floats or decimal text, which NullFloat64 takes in any form.
func (s Summarizer) read(ctx context.Context, q sqlq.Querier, statement sqlq.Frag, definition meta.ViewDef, groupCount int) ([]Group, error) {
	rows, err := statement.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	groups := []Group{}
	for rows.Next() {
		keys := make([]any, groupCount)
		var count sql.NullFloat64
		values := make([]sql.NullFloat64, len(definition.Aggregates))
		targets := make([]any, 0, groupCount+1+len(values))
		for i := range keys {
			targets = append(targets, &keys[i])
		}
		targets = append(targets, &count)
		for i := range values {
			targets = append(targets, &values[i])
		}
		if err := rows.Scan(targets...); err != nil {
			return nil, err
		}
		group := Group{Keys: make([]*string, groupCount), Count: int(count.Float64), Values: map[string]*float64{}, Records: []Record{}}
		for i, key := range keys {
			name := definition.SummarizeBy[i]
			var field *meta.FieldDef
			if f, ok := s.Schema.Field(name); ok {
				field = &f
			}
			group.Keys[i] = groupKeyFromSQL(key, field, IsSystemField(name))
		}
		for i, aggregate := range definition.Aggregates {
			if values[i].Valid {
				value := values[i].Float64
				group.Values[aggregate.Key()] = &value
			} else {
				group.Values[aggregate.Key()] = nil
			}
		}
		groups = append(groups, group)
	}
	return groups, rows.Err()
}

// Bucket files each record under the group its own values put it in. A
// blank checkbox reads as false in SQL, so it is filed under false.
func Bucket(records []Record, groups []Group, definition meta.ViewDef, schema meta.ObjectSchema) []Group {
	identity := func(keys []*string) string {
		parts := make([]string, len(keys))
		for i, key := range keys {
			if key == nil {
				parts[i] = "\x00null"
			} else {
				parts[i] = *key
			}
		}
		return strings.Join(parts, "\x00")
	}
	byKey := map[string][]Record{}
	for _, record := range records {
		keys := make([]*string, len(definition.SummarizeBy))
		for i, name := range definition.SummarizeBy {
			value := record.Data[name]
			if field, ok := schema.Field(name); ok && field.Type == meta.TypeCheckbox && value == nil {
				value = false
			}
			keys[i] = groupKeyFromValue(value)
		}
		id := identity(keys)
		byKey[id] = append(byKey[id], record)
	}
	out := make([]Group, len(groups))
	for i, group := range groups {
		out[i] = group
		if found := byKey[identity(group.Keys)]; found != nil {
			out[i].Records = found
		}
	}
	return out
}
