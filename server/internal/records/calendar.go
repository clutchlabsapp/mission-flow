package records

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
)

// CalendarRange narrows a calendar view's query to the records it shows
// between from and to, the first moment shown and the one after the last:
// those that start before to, and that start on or after from or, with an
// end field, end on or after it. A date field takes days (YYYY-MM-DD), a
// date and time field moments. The view's own filters still apply, with
// its filter logic, if it has some, kept in brackets. A calendar shows as
// many records as one page holds.
func CalendarRange(definition meta.ViewDef, schema meta.ObjectSchema, query ListQuery, from, to string) (ListQuery, error) {
	field, ok := schema.Field(definition.LayoutField)
	if definition.Layout != meta.LayoutCalendar || !ok {
		return query, api.BadRequest("Only a calendar view shows a range of dates")
	}
	for _, bound := range []string{from, to} {
		if !inRange(field, bound) && field.ValueType() == meta.TypeDate {
			return query, api.BadRequest("'%s' is not a date (YYYY-MM-DD)", bound)
		} else if !inRange(field, bound) {
			return query, api.BadRequest("'%s' is not a date and time", bound)
		}
	}
	n := len(query.Filters)
	filters := append(append([]meta.ViewFilter{}, query.Filters...),
		meta.ViewFilter{Field: field.APIName, Op: meta.OpLt, Value: to},
		meta.ViewFilter{Field: field.APIName, Op: meta.OpGte, Value: from})
	starts := strconv.Itoa(n + 2)
	if definition.EndField != "" {
		filters = append(filters, meta.ViewFilter{Field: definition.EndField, Op: meta.OpGte, Value: from})
		starts = fmt.Sprintf("(%d OR %d)", n+2, n+3)
	}
	logic := fmt.Sprintf("%d AND %s", n+1, starts)
	if n > 0 {
		own := query.FilterLogic
		if strings.TrimSpace(own) == "" {
			numbers := make([]string, n)
			for i := range numbers {
				numbers[i] = strconv.Itoa(i + 1)
			}
			own = strings.Join(numbers, " AND ")
		}
		logic = fmt.Sprintf("(%s) AND %s", own, logic)
	}
	query.Filters, query.FilterLogic = filters, logic
	query.Page, query.PageSize = 1, MaxPageSize
	return query, nil
}

func inRange(field meta.FieldDef, bound string) bool {
	if field.ValueType() == meta.TypeDate {
		_, err := time.Parse(meta.DateLayout, bound)
		return err == nil
	}
	_, ok := meta.ParseMoment(bound)
	return ok
}
