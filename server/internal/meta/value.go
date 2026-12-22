// Package meta holds the metadata that defines objects, layouts, views and
// permissions, and the dynamically typed values records carry.
package meta

import (
	"math"
	"strconv"
	"strings"
)

// A record value is whatever JSON decodes to in Go: nil, bool, float64,
// string, []any or map[string]any. Record data and metadata are stored as
// JSON, so their values are not known at compile time.

// Data is one record's values, keyed by field API name.
type Data = map[string]any

// IsBlank says whether validation treats a value as empty: nothing, text
// that is only whitespace, or an empty list.
func IsBlank(value any) bool {
	switch v := value.(type) {
	case nil:
		return true
	case string:
		return strings.TrimSpace(v) == ""
	case []any:
		return len(v) == 0
	default:
		return false
	}
}

// DoubleValue reads a number, or text that is one.
func DoubleValue(value any) (float64, bool) {
	switch v := value.(type) {
	case float64:
		return v, true
	case string:
		n, err := strconv.ParseFloat(v, 64)
		// The words "NaN" and "infinity" parse, but are no numbers here.
		return n, err == nil && !math.IsNaN(n) && !math.IsInf(n, 0)
	default:
		return 0, false
	}
}

// BoolValue reads a boolean, the words true/yes/1 and false/no/0 in any
// case, or a number (anything but zero is true).
func BoolValue(value any) (bool, bool) {
	switch v := value.(type) {
	case bool:
		return v, true
	case float64:
		return v != 0, true
	case string:
		switch strings.ToLower(v) {
		case "true", "yes", "1":
			return true, true
		case "false", "no", "0":
			return false, true
		}
	}
	return false, false
}

// DisplayString renders a value as text, for formulas and exports: whole
// numbers without a decimal point, lists joined with semicolons.
func DisplayString(value any) string {
	switch v := value.(type) {
	case nil:
		return ""
	case bool:
		if v {
			return "true"
		}
		return "false"
	case float64:
		return FormatNumber(v)
	case string:
		return v
	case []any:
		parts := make([]string, len(v))
		for i, item := range v {
			parts[i] = DisplayString(item)
		}
		return strings.Join(parts, ";")
	default:
		return "[object]"
	}
}

// FormatNumber writes a whole number as an integer and anything else in its
// shortest form: plain decimals from 0.0001 up to
// 2^53, exponent notation ("1e-05") outside that.
func FormatNumber(v float64) string {
	if math.Abs(v) < 9e18 && v == math.Trunc(v) {
		return strconv.FormatInt(int64(v), 10)
	}
	if abs := math.Abs(v); abs >= 1e-4 && abs < 1<<53 {
		return strconv.FormatFloat(v, 'f', -1, 64)
	}
	return strconv.FormatFloat(v, 'e', -1, 64)
}
