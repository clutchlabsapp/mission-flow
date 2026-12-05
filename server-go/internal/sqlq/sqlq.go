// Package sqlq builds SQL from pieces that each carry their own bound
// values, so a filter, a sort and a search can be written apart and joined
// without counting placeholders by hand.
package sqlq

import "strings"

// Frag is a piece of SQL. Its placeholders are written ?, and Build numbers
// them $1, $2... in order, which both Postgres and SQLite read.
type Frag struct {
	sql  string
	args []any
}

// Text is SQL with ? placeholders and their values, in order.
func Text(sql string, args ...any) Frag { return Frag{sql: sql, args: args} }

// Arg is one bound value.
func Arg(value any) Frag { return Frag{sql: "?", args: []any{value}} }

// Q joins raw text and fragments, in order: a string is SQL as written, a
// Frag brings its values along.
func Q(parts ...any) Frag {
	var out Frag
	var b strings.Builder
	for _, part := range parts {
		switch p := part.(type) {
		case string:
			b.WriteString(p)
		case Frag:
			b.WriteString(p.sql)
			out.args = append(out.args, p.args...)
		default:
			panic("sqlq.Q: part must be a string or a Frag")
		}
	}
	out.sql = b.String()
	return out
}

// Join puts sep between the fragments.
func Join(sep string, frags []Frag) Frag {
	parts := make([]any, 0, 2*len(frags))
	for i, f := range frags {
		if i > 0 {
			parts = append(parts, sep)
		}
		parts = append(parts, f)
	}
	return Q(parts...)
}

// IsEmpty is true for a fragment with no SQL.
func (f Frag) IsEmpty() bool { return f.sql == "" }

// Build numbers the placeholders and returns the SQL and its values. A ?
// inside a quoted literal or identifier is left alone.
func (f Frag) Build() (string, []any) {
	var b strings.Builder
	n := 0
	var quote byte
	for i := 0; i < len(f.sql); i++ {
		c := f.sql[i]
		switch {
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == '\'' || c == '"':
			quote = c
		case c == '?':
			n++
			b.WriteByte('$')
			b.WriteString(itoa(n))
			continue
		}
		b.WriteByte(c)
	}
	if n != len(f.args) {
		panic("sqlq: placeholder count does not match values")
	}
	return b.String(), f.args
}

func itoa(n int) string {
	if n < 10 {
		return string(rune('0' + n))
	}
	return itoa(n/10) + string(rune('0'+n%10))
}
