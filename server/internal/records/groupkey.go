package records

import (
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
)

// A group's key is worked out the same way for both halves of a summary:
// the counts come from SQL, where a checkbox is true on one engine and 1 on
// the other and a number may be 500 or 500.0, and the rows come from Go.
// Both go through here, so a row lands under the heading that describes it.

// groupKeyFromSQL is the key as the database returned it. field is nil for
// a system column.
func groupKeyFromSQL(value any, field *meta.FieldDef, system bool) *string {
	var text string
	switch v := value.(type) {
	case nil:
		return nil
	case []byte:
		text = string(v)
	case string:
		text = v
	case int64:
		text = strconv.FormatInt(v, 10)
	case float64:
		if system {
			if t, err := db.ScanTime(v); err == nil {
				text = t.Format(meta.DateTimeLayout)
				break
			}
		}
		text = meta.FormatNumber(v)
	case bool:
		text = strconv.FormatBool(v)
	case time.Time:
		text = v.UTC().Format(meta.DateTimeLayout)
	default:
		return nil
	}
	if text == "" {
		return nil
	}
	if field != nil {
		switch field.ValueType() {
		case meta.TypeCheckbox:
			yes := map[string]bool{"true": true, "1": true, "t": true, "yes": true}[strings.ToLower(text)]
			text = strconv.FormatBool(yes)
		case meta.TypeNumber, meta.TypeCurrency, meta.TypePercent:
			if n, err := strconv.ParseFloat(text, 64); err == nil {
				text = groupNumber(n)
			}
		}
	}
	return &text
}

// groupKeyFromValue is the key as the record carries it.
func groupKeyFromValue(value any) *string {
	var text string
	switch v := value.(type) {
	case bool:
		text = strconv.FormatBool(v)
	case float64:
		text = groupNumber(v)
	case string:
		text = v
	default:
		// Nothing, or a list or object, which has no single value to group by.
		return nil
	}
	if text == "" {
		return nil
	}
	return &text
}

// groupNumber writes a number without a trailing .0, so 500 and 500.0 are
// one group.
func groupNumber(n float64) string {
	if n == math.Trunc(n) && math.Abs(n) < 1e15 {
		return strconv.FormatInt(int64(n), 10)
	}
	return strconv.FormatFloat(n, 'f', -1, 64)
}

// GroupKey is the group a value falls in, as a summary files a record
// under it: nil for blank, numbers without a trailing .0.
func GroupKey(value any) *string { return groupKeyFromValue(value) }
