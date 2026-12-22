package objects

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/cipher"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
	"github.com/clutchlabsapp/mission-flow/server/internal/sqlq"
)

// A plugin update may change a field's type. MissionFlow converts the
// changes that can't lose anything: numbers and dates to text, text to long
// text, and text to a number, date or picklist when every record's value
// already reads as one. Nothing is ever rounded, cut short or guessed at.

// Convertible is whether values of one type can become another's.
func Convertible(from, to meta.FieldType) bool {
	switch from {
	case meta.TypeNumber, meta.TypeCurrency, meta.TypePercent, meta.TypeDate, meta.TypeDatetime:
		return to == meta.TypeText || to == meta.TypeTextarea
	case meta.TypeText:
		switch to {
		case meta.TypeTextarea, meta.TypeNumber, meta.TypeCurrency, meta.TypePercent, meta.TypeDate, meta.TypeDatetime, meta.TypePicklist:
			return true
		}
	}
	return false
}

// plainNumber is a number written so that nothing is lost by keeping its
// value: no leading zeros, which mark a code, no exponent, no commas.
var plainNumber = regexp.MustCompile(`^-?(0|[1-9][0-9]*)(\.[0-9]+)?$`)

// exactDigits is how many digits a stored number keeps exactly.
const exactDigits = 15

// convertValue is a value as the new field holds it, and whether it fits.
// Blank stays blank.
func convertValue(value any, to meta.FieldDef) (any, bool) {
	if meta.IsBlank(value) {
		return nil, true
	}
	switch value.(type) {
	case string, float64:
	default:
		return nil, false
	}
	text := meta.DisplayString(value)
	trimmed := strings.TrimSpace(text)
	switch to.Type {
	case meta.TypeText, meta.TypeTextarea:
		next, problem := records.Coerce(text, to)
		return next, problem == nil
	case meta.TypePicklist:
		if trimmed == "" {
			return nil, true
		}
		if to.RestrictedPicklist != nil && !*to.RestrictedPicklist {
			return text, true
		}
		// A choice no longer offered is still a value the field knows.
		for _, choice := range to.PicklistValues {
			if choice.Value == text {
				return text, true
			}
		}
		return nil, false
	}
	if trimmed == "" {
		return nil, true
	}
	switch to.Type {
	case meta.TypeNumber, meta.TypeCurrency, meta.TypePercent:
		digits := strings.Trim(strings.NewReplacer("-", "", ".", "").Replace(trimmed), "0")
		if !plainNumber.MatchString(trimmed) || len(digits) > exactDigits {
			return nil, false
		}
		exact, _ := meta.DoubleValue(trimmed)
		next, problem := records.Coerce(trimmed, to)
		if exact == 0 { // not -0
			return float64(0), problem == nil
		}
		return next, problem == nil && next == exact
	case meta.TypeDate:
		_, err := time.Parse(meta.DateLayout, trimmed)
		return trimmed, err == nil
	case meta.TypeDatetime:
		next, problem := records.Coerce(trimmed, to)
		return next, problem == nil
	}
	return nil, false
}

// Misfit is a record whose value stops a field being converted.
type Misfit struct {
	RecordID string `json:"recordId"`
	// Name and Value are left out for someone who may not see the record.
	Name  string `json:"name,omitempty"`
	Value string `json:"value,omitempty"`
	// Deleted is in the recycle bin: restore it to fix it, or delete it
	// for good.
	Deleted bool `json:"deleted"`
	// Repeated is a value another record would then hold too, in a field
	// that must be unique.
	Repeated bool `json:"repeated"`
}

// MisfitsShown is how many misfits are listed; the rest are only counted.
const MisfitsShown = 50

// misfits finds every record whose value doesn't fit a field's new form.
func (e Encryption) misfits(ctx context.Context, previous meta.ObjectSchema, from, to meta.FieldDef) (list []Misfit, count int, err error) {
	seen := map[string]bool{}
	add := func(m Misfit) {
		if count++; len(list) < MisfitsShown {
			list = append(list, m)
		}
	}
	_, err = e.each(ctx, sqlq.Text(`SELECT id, data, CASE WHEN deleted_at IS NULL THEN NULL ELSE '1' END
		FROM records WHERE object_api_name = ?`, previous.APIName), true, func(r storedRow) (sqlq.Frag, error) {
		value := e.Cipher.Open(r.a[from.APIName], previous.APIName, from.APIName)
		found := Misfit{RecordID: r.uuid, Deleted: len(r.b) > 0}
		describe := func() Misfit {
			found.Name = meta.DisplayString(r.a[previous.NameField])
			if !from.Encrypted {
				found.Value = meta.DisplayString(value)
			}
			return found
		}
		if cipher.KeyID(value) != "" {
			add(describe()) // sealed under a key that isn't here
			return sqlq.Frag{}, nil
		}
		next, fits := convertValue(value, to)
		if !fits {
			add(describe())
			return sqlq.Frag{}, nil
		}
		if to.Unique && next != nil && !found.Deleted {
			key := fmt.Sprintf("%T %v", next, next)
			if seen[key] {
				found.Repeated = true
				add(describe())
			}
			seen[key] = true
		}
		return sqlq.Frag{}, nil
	})
	return list, count, err
}

// converting changes a field's stored values to its new type. A record's
// must fit. A copy in its history or the change feed that doesn't is left
// as it was: it is what the field once said.
func (e Encryption) converting(object string, from, to meta.FieldDef) fieldChange {
	return fieldChange{to: to.APIName, value: func(at place, value any) (any, error) {
		opened := e.Cipher.Open(value, object, from.APIName)
		if cipher.KeyID(opened) != "" {
			if at.Record != "" {
				return nil, api.Fail(http.StatusConflict, fmt.Sprintf("'%s' holds a value sealed under a key this server doesn't have", from.Label))
			}
			return value, nil
		}
		next, fits := convertValue(opened, to)
		if !fits {
			if at.Record != "" {
				return nil, api.Fail(http.StatusConflict, fmt.Sprintf("'%s' holds values that don't fit its new type", from.Label))
			}
			next = opened
		}
		if to.Encrypted {
			return e.Cipher.Seal(next, object, to.APIName)
		}
		return next, nil
	}}
}

// graphWith is every active object by name, with some replaced and some
// taken away.
func graphWith(all []meta.ObjectSchema, gone []string, changed ...meta.ObjectSchema) map[string]meta.ObjectSchema {
	graph := map[string]meta.ObjectSchema{}
	for _, s := range all {
		graph[s.APIName] = s
	}
	for _, name := range gone {
		delete(graph, name)
	}
	for _, s := range changed {
		graph[s.APIName] = s
	}
	return graph
}

// allDefinitions is every object, in use or not, by name.
func (a Admin) allDefinitions(ctx context.Context) (map[string]meta.ObjectSchema, error) {
	rows, err := a.DB.Read.QueryContext(ctx, `SELECT schema FROM object_definitions`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	graph := map[string]meta.ObjectSchema{}
	for rows.Next() {
		var raw []byte
		var schema meta.ObjectSchema
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(raw, &schema); err != nil {
			return nil, err
		}
		graph[schema.APIName] = schema
	}
	return graph, rows.Err()
}

// Misfits finds the records whose values stop a field becoming to, the
// first few of them, and how many there are in all. It changes nothing.
func (a Admin) Misfits(ctx context.Context, previous meta.ObjectSchema, from, to meta.FieldDef) ([]Misfit, int, error) {
	return Encryption{DB: a.DB.Read, Flavor: a.DB.Flavor, Cipher: a.Cipher}.misfits(ctx, previous, from, to)
}
