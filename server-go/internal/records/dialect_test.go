package records

import (
	"context"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server-go/internal/db"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/dbtest"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/sqlq"
)

func TestValidKeyRefusesAnythingButNameCharacters(t *testing.T) {
	for _, key := range []string{"amount", "Due_Date2"} {
		if err := ValidKey(key); err != nil {
			t.Errorf("%q refused: %v", key, err)
		}
	}
	for _, key := range []string{"", "a'b", "a.b", "a b", "a-b", "é"} {
		if ValidKey(key) == nil {
			t.Errorf("%q accepted", key)
		}
	}
}

// Each expression is run against a real engine, since SQL text that only
// looks right is the failure this guards against.
func TestDialectExpressionsReadJSONOnBothEngines(t *testing.T) {
	d := dbtest.Empty(t)
	ctx := context.Background()
	jsonType := "TEXT"
	if d.Flavor == db.Postgres {
		jsonType = "JSONB"
	}
	if _, err := d.Write.ExecContext(ctx, "CREATE TABLE records (data "+jsonType+")"); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Write.ExecContext(ctx, `INSERT INTO records (data) VALUES ($1)`,
		`{"name":"Ada","n":2.5,"yes":true,"tags":["a","b"],"blank":""}`); err != nil {
		t.Fatal(err)
	}
	dialect := Dialect{Flavor: d.Flavor}
	one := func(expr sqlq.Frag) any {
		t.Helper()
		sql, args := sqlq.Q("SELECT ", expr, " FROM records").Build()
		var out any
		if err := d.Read.QueryRowContext(ctx, sql, args...).Scan(&out); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
		return out
	}
	must := func(f sqlq.Frag, err error) sqlq.Frag {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return f
	}
	asString := func(v any) string {
		if b, ok := v.([]byte); ok {
			return string(b)
		}
		s, _ := v.(string)
		return s
	}
	if got := asString(one(must(dialect.Text("name")))); got != "Ada" {
		t.Errorf("text = %v", got)
	}
	numberIs := func(expr sqlq.Frag, want float64) {
		t.Helper()
		sql, args := sqlq.Q("SELECT ", expr, " = ", sqlq.Arg(want), " FROM records").Build()
		var ok bool
		if err := d.Read.QueryRowContext(ctx, sql, args...).Scan(&ok); err != nil || !ok {
			t.Errorf("%s: %v %v", sql, ok, err)
		}
	}
	numberIs(must(dialect.Number("n")), 2.5)
	numberIs(must(dialect.Boolean("yes")), 1)
	numberIs(must(dialect.Boolean("missing")), 0)
	if one(must(dialect.Number("blank"))) != nil {
		t.Error("blank number should be null")
	}
	contains := func(value string) bool {
		t.Helper()
		expr := must(dialect.ArrayContains("tags", value))
		sql, args := sqlq.Q("SELECT COUNT(*) FROM records WHERE ", expr).Build()
		var n int
		if err := d.Read.QueryRowContext(ctx, sql, args...).Scan(&n); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
		return n == 1
	}
	if !contains("b") || contains("c") {
		t.Error("array containment is wrong")
	}
	sql, _ := sqlq.Q("SELECT ", must(dialect.WithoutKey("name")), " FROM records").Build()
	var raw any
	if err := d.Read.QueryRowContext(ctx, sql).Scan(&raw); err != nil {
		t.Fatal(err)
	}
	if s := asString(raw); s == "" || strings.Contains(s, "Ada") {
		t.Errorf("without key = %s", s)
	}
}
