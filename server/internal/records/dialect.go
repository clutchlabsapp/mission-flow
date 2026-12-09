// Package records reads and writes the records of metadata-defined objects,
// which share one table and keep their values in a JSON column.
package records

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/sqlq"
)

// Dialect is the SQL that differs between Postgres and SQLite. JSON access
// is where they differ most, so anything touching data goes through here.
// Each expression exists once, as text, so an index and the query it serves
// cannot drift apart.
type Dialect struct{ Flavor db.Flavor }

// ValidKey checks a field name before it is written into SQL. A JSON key
// must be a literal, not a bound value, or an expression index built on it
// would never match; so it is limited to letters, digits and underscores.
func ValidKey(key string) error {
	if key == "" {
		return invalidKey(key)
	}
	for _, c := range key {
		if !(c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z') {
			return invalidKey(key)
		}
	}
	return nil
}

func invalidKey(key string) error {
	return api.Fail(http.StatusBadRequest, fmt.Sprintf("Invalid field name '%s'", key))
}

// TextSQL is the field as text. SQLite returns numbers and booleans typed,
// so it is cast to compare against bound strings.
func (d Dialect) TextSQL(key string) (string, error) {
	if err := ValidKey(key); err != nil {
		return "", err
	}
	if d.Flavor == db.Postgres {
		return "data ->> '" + key + "'", nil
	}
	return "CAST(json_extract(data, '$." + key + "') AS TEXT)", nil
}

// NumberSQL is the field as a number. Blank text reads as null on both
// engines; SQLite on its own would make it 0.
func (d Dialect) NumberSQL(key string) (string, error) {
	if err := ValidKey(key); err != nil {
		return "", err
	}
	if d.Flavor == db.Postgres {
		return "(NULLIF(data ->> '" + key + "', ''))::numeric", nil
	}
	return "CAST(NULLIF(json_extract(data, '$." + key + "'), '') AS REAL)", nil
}

// BooleanSQL is the field as 1 or 0. Postgres renders JSON true as the text
// true and SQLite as 1, so both are brought to an integer.
func (d Dialect) BooleanSQL(key string) (string, error) {
	if err := ValidKey(key); err != nil {
		return "", err
	}
	if d.Flavor == db.Postgres {
		return "CASE WHEN (data ->> '" + key + "') = 'true' THEN 1 ELSE 0 END", nil
	}
	return "CASE WHEN json_extract(data, '$." + key + "') IN (1, 'true') THEN 1 ELSE 0 END", nil
}

// Text, Number and Boolean are the same expressions as query fragments.
func (d Dialect) Text(key string) (sqlq.Frag, error)    { return frag(d.TextSQL(key)) }
func (d Dialect) Number(key string) (sqlq.Frag, error)  { return frag(d.NumberSQL(key)) }
func (d Dialect) Boolean(key string) (sqlq.Frag, error) { return frag(d.BooleanSQL(key)) }

func frag(sql string, err error) (sqlq.Frag, error) { return sqlq.Text(sql), err }

// ArrayContains is true when a multi-select field's list holds value.
func (d Dialect) ArrayContains(key, value string) (sqlq.Frag, error) {
	if err := ValidKey(key); err != nil {
		return sqlq.Frag{}, err
	}
	if d.Flavor == db.Postgres {
		encoded, _ := jsonMarshal([]string{value})
		return sqlq.Text("(data -> '"+key+"') @> ?::jsonb", string(encoded)), nil
	}
	return sqlq.Text("EXISTS (SELECT 1 FROM json_each(records.data, '$."+key+"') WHERE json_each.value = ?)", value), nil
}

// WithoutKey is the data with one key taken out, for clearing a lookup.
func (d Dialect) WithoutKey(key string) (sqlq.Frag, error) {
	if err := ValidKey(key); err != nil {
		return sqlq.Frag{}, err
	}
	if d.Flavor == db.Postgres {
		return sqlq.Text("data - '" + key + "'"), nil
	}
	return sqlq.Text("json_remove(data, '$." + key + "')"), nil
}

// Like is case-insensitive matching of lhs against a pattern, with
// backslash named as the escape on both engines: SQLite needs it named, and
// Postgres has it by default. SQLite's LIKE already ignores ASCII case.
func (d Dialect) Like(lhs sqlq.Frag, pattern string) sqlq.Frag {
	op := "LIKE"
	if d.Flavor == db.Postgres {
		op = "ILIKE"
	}
	return sqlq.Q("(", lhs, ") "+op+" ", sqlq.Arg(pattern), ` ESCAPE '\'`)
}

// EscapeLike makes % and _ in typed text match themselves rather than any
// run of characters, so a search or filter for "50%" means what it says and
// a bare "%" does not match everything.
func EscapeLike(text string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(text)
}
