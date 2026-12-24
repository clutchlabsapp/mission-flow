package document

import (
	"math"
	"strings"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
)

// Shown writes a field's value as a person reads it: choices by their
// labels, money with its symbol, dates spelled out, and a lookup by the
// name of the record it points at, from labels (by id).
func Shown(field meta.FieldDef, value any, labels map[string]string) string {
	if meta.IsBlank(value) {
		return ""
	}
	kind := field.ValueType()
	if field.Type == meta.TypeFormula && field.FormulaReturnType == nil {
		kind = ""
	}
	switch kind {
	case meta.TypeCheckbox:
		if on, _ := value.(bool); on {
			return "Yes"
		}
		return "No"
	case meta.TypeCurrency:
		if n, ok := value.(float64); ok {
			return money(n)
		}
	case meta.TypePercent:
		if n, ok := value.(float64); ok {
			return meta.FormatNumber(n) + "%"
		}
	case meta.TypeNumber:
		if n, ok := value.(float64); ok {
			return grouped(meta.FormatNumber(n))
		}
	case meta.TypePicklist:
		if s, ok := value.(string); ok {
			return choice(field, s)
		}
	case meta.TypeMultipicklist:
		var parts []string
		switch v := value.(type) {
		case []any:
			for _, item := range v {
				parts = append(parts, choice(field, meta.DisplayString(item)))
			}
		case string:
			for _, item := range strings.Split(v, ";") {
				parts = append(parts, choice(field, item))
			}
		}
		return strings.Join(parts, ", ")
	case meta.TypeDate:
		if s, ok := value.(string); ok {
			if t, err := time.Parse(time.DateOnly, s); err == nil {
				return t.Format("2 January 2006")
			}
		}
	case meta.TypeDatetime:
		if s, ok := value.(string); ok {
			if t, err := time.Parse(time.RFC3339Nano, s); err == nil {
				return t.In(meta.Zone()).Format("2 January 2006, 15:04 MST")
			}
		}
	case meta.TypeReference:
		if s, ok := value.(string); ok {
			if label := labels[s]; label != "" {
				return label
			}
			return s
		}
	}
	return meta.DisplayString(value)
}

func choice(field meta.FieldDef, value string) string {
	for _, p := range field.PicklistValues {
		if p.Value == value {
			return p.Label
		}
	}
	return value
}

// money is US dollars with two decimals, as the app shows currency.
func money(n float64) string {
	sign := ""
	if n < 0 {
		sign, n = "-", -n
	}
	whole := math.Floor(n)
	cents := int(math.Round((n - whole) * 100))
	if cents == 100 {
		whole, cents = whole+1, 0
	}
	return sign + "$" + grouped(meta.FormatNumber(whole)) + "." + string(rune('0'+cents/10)) + string(rune('0'+cents%10))
}

// grouped puts commas between thousands in a plain decimal number.
func grouped(number string) string {
	sign := ""
	if strings.HasPrefix(number, "-") {
		sign, number = "-", number[1:]
	}
	whole, fraction, dot := strings.Cut(number, ".")
	if strings.ContainsAny(whole, "e") || len(whole) <= 3 {
		return sign + number
	}
	var b strings.Builder
	for i, c := range whole {
		if i > 0 && (len(whole)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(c)
	}
	if dot {
		return sign + b.String() + "." + fraction
	}
	return sign + b.String()
}
