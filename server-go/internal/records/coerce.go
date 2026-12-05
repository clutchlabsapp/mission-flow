package records

import (
	"fmt"
	"math"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/clutchlabsapp/mission-flow/server-go/internal/api"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/meta"
)

func fieldError(field meta.FieldDef, format string, args ...any) *api.FieldError {
	name := field.APIName
	return &api.FieldError{Field: &name, Message: fmt.Sprintf(format, args...)}
}

// Coerce turns an incoming value into what the field stores, or says why it
// cannot. Null stays null; formula and auto-number fields are never set
// from input.
func Coerce(value any, field meta.FieldDef) (any, *api.FieldError) {
	if value == nil {
		return nil, nil
	}
	text := meta.DisplayString(value)
	trimmed := strings.TrimSpace(text)

	switch field.Type {
	case meta.TypeText, meta.TypeTextarea, meta.TypePhone:
		if field.MaxLength != nil && utf8.RuneCountInString(text) > *field.MaxLength {
			return nil, fieldError(field, "%s must be %d characters or fewer", field.Label, *field.MaxLength)
		}
		return text, nil

	case meta.TypeEmail:
		if trimmed == "" {
			return nil, nil
		}
		local, domain, found := strings.Cut(trimmed, "@")
		if !found || local == "" || domain == "" || strings.Contains(domain, "@") {
			return nil, fieldError(field, "%s must be a valid email address", field.Label)
		}
		return strings.ToLower(trimmed), nil

	case meta.TypeURL:
		if trimmed == "" {
			return nil, nil
		}
		if _, err := url.Parse(trimmed); err != nil {
			return nil, fieldError(field, "%s must be a valid URL", field.Label)
		}
		if !IsSafeLink(trimmed) {
			return nil, fieldError(field, "%s must be a web address starting with http:// or https://", field.Label)
		}
		return trimmed, nil

	case meta.TypeNumber, meta.TypeCurrency, meta.TypePercent:
		n, ok := meta.DoubleValue(value)
		// NaN and infinity parse, but JSON cannot carry them.
		if !ok || math.IsNaN(n) || math.IsInf(n, 0) {
			return nil, fieldError(field, "%s must be a number", field.Label)
		}
		if field.MinValue != nil && n < *field.MinValue {
			return nil, fieldError(field, "%s must be at least %s", field.Label, meta.FormatNumber(*field.MinValue))
		}
		if field.MaxValue != nil && n > *field.MaxValue {
			return nil, fieldError(field, "%s must be at most %s", field.Label, meta.FormatNumber(*field.MaxValue))
		}
		if field.Scale != nil {
			factor := math.Pow(10, float64(*field.Scale))
			n = math.Round(n*factor) / factor
		}
		return n, nil

	case meta.TypeCheckbox:
		yes, _ := meta.BoolValue(value)
		return yes, nil

	case meta.TypeDate:
		day := text
		if utf8.RuneCountInString(day) > 10 {
			day = string([]rune(day)[:10])
		}
		if _, err := time.Parse(meta.DateLayout, day); err != nil {
			return nil, fieldError(field, "%s must be a date (YYYY-MM-DD)", field.Label)
		}
		return day, nil

	case meta.TypeDatetime:
		t, ok := meta.ParseDate(text)
		if !ok {
			return nil, fieldError(field, "%s must be a date and time", field.Label)
		}
		return t.Format(meta.DateTimeLayout), nil

	case meta.TypePicklist:
		if text == "" {
			return nil, nil
		}
		if restricted(field) && !allowedValues(field)[text] {
			return nil, fieldError(field, "%s is not a valid value for %s", text, field.Label)
		}
		return text, nil

	case meta.TypeMultipicklist:
		var selected []string
		if list, ok := value.([]any); ok {
			for _, item := range list {
				selected = append(selected, meta.DisplayString(item))
			}
		} else {
			for _, part := range strings.Split(text, ";") {
				if part != "" {
					selected = append(selected, part)
				}
			}
		}
		if restricted(field) {
			allowed := allowedValues(field)
			for _, choice := range selected {
				if !allowed[choice] {
					return nil, fieldError(field, "%s is not a valid value for %s", choice, field.Label)
				}
			}
		}
		stored := make([]any, len(selected))
		for i, choice := range selected {
			stored[i] = choice
		}
		return stored, nil

	case meta.TypeReference:
		if trimmed == "" {
			return nil, nil
		}
		id, err := uuid.Parse(trimmed)
		if err != nil {
			return nil, fieldError(field, "%s must reference a valid record", field.Label)
		}
		// One spelling, so stored references match ids as text.
		return strings.ToUpper(id.String()), nil
	}
	return nil, nil
}

// restricted is true when only the listed values may be picked: the
// default, unless the field has no list at all.
func restricted(field meta.FieldDef) bool {
	return field.PicklistValues != nil && (field.RestrictedPicklist == nil || *field.RestrictedPicklist)
}

func allowedValues(field meta.FieldDef) map[string]bool {
	allowed := map[string]bool{}
	for _, choice := range field.PicklistValues {
		if choice.Active {
			allowed[choice.Value] = true
		}
	}
	return allowed
}
