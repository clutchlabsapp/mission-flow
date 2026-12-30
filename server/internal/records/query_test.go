package records

import (
	"context"
	"encoding/json"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/sqlq"
	"github.com/clutchlabsapp/mission-flow/server/internal/testdb"
)

var deals = meta.ObjectSchema{
	APIName: "deal", NameField: "name",
	Fields: []meta.FieldDef{
		{APIName: "name", Label: "Name", Type: meta.TypeText},
		{APIName: "amount", Label: "Amount", Type: meta.TypeCurrency},
		{APIName: "won", Label: "Won", Type: meta.TypeCheckbox},
		{APIName: "close", Label: "Close", Type: meta.TypeDate},
		{APIName: "stage", Label: "Stage", Type: meta.TypePicklist},
		{APIName: "tags", Label: "Tags", Type: meta.TypeMultipicklist},
		{APIName: "secret", Label: "Secret", Type: meta.TypeText, Encrypted: true},
		{APIName: "score", Label: "Score", Type: meta.TypeFormula},
	},
}

// seedDeals stores deals A to E, returning A's id, and indexes them for
// search on SQLite.
func seedDeals(t *testing.T, d *db.DB) string {
	t.Helper()
	rows := []meta.Data{
		{"name": "Alpha", "amount": 100.0, "won": true, "close": "2026-01-05", "stage": "new", "tags": []any{"x", "y"}},
		{"name": "Bravo", "amount": 250.5, "won": false, "close": "2026-02-01", "stage": "won", "tags": []any{"y"}},
		{"name": "Charlie", "amount": 5.0, "close": "2025-12-31", "stage": "lost", "tags": []any{}},
		{"name": "Delta", "stage": ""},
		{"name": "Echo alphabet", "amount": 1000.0, "won": true, "stage": "new"},
	}
	var first string
	index := SearchIndex{Flavor: d.Flavor}
	for i, data := range rows {
		id := db.NewID()
		if i == 0 {
			first = id
		}
		encoded, _ := json.Marshal(data)
		created := time.Date(2026, 3, 1+i, 0, 0, 0, 0, time.UTC)
		exec(t, d, `INSERT INTO records (id, object_api_name, data, created_at, updated_at) VALUES ($1, 'deal', $2, $3, $3)`,
			id, string(encoded), d.Time(created))
		if err := index.Record(context.Background(), d.Write, id, deals, data); err != nil {
			t.Fatal(err)
		}
	}
	return first
}

// names runs a condition and order over the deals and returns the names.
func names(t *testing.T, d *db.DB, where, order sqlq.Frag) []string {
	t.Helper()
	if order.IsEmpty() {
		order = sqlq.Text("1")
	}
	rows, err := sqlq.Q("SELECT "+mustText(t, d, "name")+" FROM records WHERE object_api_name = 'deal' AND (", where,
		") ORDER BY ", order).Query(context.Background(), d.Read)
	if err != nil {
		sql, _ := where.Build()
		t.Fatalf("%s: %v", sql, err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatal(err)
		}
		out = append(out, name)
	}
	return out
}

func mustText(t *testing.T, d *db.DB, key string) string {
	sql, err := Dialect{Flavor: d.Flavor}.TextSQL(key)
	if err != nil {
		t.Fatal(err)
	}
	return sql
}

func TestFiltersMatchOnBothEngines(t *testing.T) {
	d := testdb.Migrated(t)
	alpha := seedDeals(t, d)
	q := Query{Schema: deals, Dialect: Dialect{Flavor: d.Flavor}}
	cases := []struct {
		filter meta.ViewFilter
		want   string
	}{
		{meta.ViewFilter{Field: "amount", Op: meta.OpGt, Value: 100.0}, "Bravo,Echo alphabet"},
		{meta.ViewFilter{Field: "amount", Op: meta.OpLte, Value: "100"}, "Alpha,Charlie"},
		{meta.ViewFilter{Field: "won", Op: meta.OpEq, Value: true}, "Alpha,Echo alphabet"},
		{meta.ViewFilter{Field: "won", Op: meta.OpEq, Value: "false"}, "Bravo,Charlie,Delta"},
		{meta.ViewFilter{Field: "close", Op: meta.OpLt, Value: "2026-01-31"}, "Alpha,Charlie"},
		{meta.ViewFilter{Field: "stage", Op: meta.OpNe, Value: "new"}, "Bravo,Charlie,Delta"},
		{meta.ViewFilter{Field: "name", Op: meta.OpContains, Value: "ALPH"}, "Alpha,Echo alphabet"},
		{meta.ViewFilter{Field: "name", Op: meta.OpStartsWith, Value: "ch"}, "Charlie"},
		{meta.ViewFilter{Field: "stage", Op: meta.OpIncludes, Value: []any{"won", "lost"}}, "Bravo,Charlie"},
		{meta.ViewFilter{Field: "tags", Op: meta.OpIncludes, Value: []any{"x"}}, "Alpha"},
		{meta.ViewFilter{Field: "tags", Op: meta.OpIncludes, Value: "y"}, "Alpha,Bravo"},
		{meta.ViewFilter{Field: "stage", Op: meta.OpIsNull}, "Delta"},
		{meta.ViewFilter{Field: "tags", Op: meta.OpIsNull}, "Charlie,Delta,Echo alphabet"},
		{meta.ViewFilter{Field: "tags", Op: meta.OpNotNull}, "Alpha,Bravo"},
		{meta.ViewFilter{Field: "amount", Op: meta.OpIsNull}, "Delta"},
		{meta.ViewFilter{Field: "won", Op: meta.OpIsNull}, "Charlie,Delta"},
		{meta.ViewFilter{Field: "id", Op: meta.OpEq, Value: strings.ToLower(alpha)}, "Alpha"},
		{meta.ViewFilter{Field: "id", Op: meta.OpIncludes, Value: []any{alpha}}, "Alpha"},
		{meta.ViewFilter{Field: "createdAt", Op: meta.OpGte, Value: "2026-03-04"}, "Delta,Echo alphabet"},
	}
	for _, c := range cases {
		clause, err := q.Clause(c.filter)
		if err != nil {
			t.Errorf("%+v: %v", c.filter, err)
			continue
		}
		got := names(t, d, clause, sqlq.Frag{})
		sort.Strings(got)
		if strings.Join(got, ",") != c.want {
			t.Errorf("%+v = %v, want %s", c.filter, got, c.want)
		}
	}
}

func TestDateFiltersCountFromToday(t *testing.T) {
	d := testdb.Migrated(t)
	seedDeals(t, d)
	cases := []struct {
		now    time.Time
		filter meta.ViewFilter
		want   string
	}{
		{time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC), meta.ViewFilter{Field: "close", Op: meta.OpLastDays, Value: 7.0}, "Alpha"},
		{time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC), meta.ViewFilter{Field: "close", Op: meta.OpNextDays, Value: "30"}, "Bravo"},
		{time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC), meta.ViewFilter{Field: "close", Op: meta.OpThisMonth}, "Alpha"},
		{time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC), meta.ViewFilter{Field: "close", Op: meta.OpThisYear}, "Alpha,Bravo"},
		{time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC), meta.ViewFilter{Field: "close", Op: meta.OpBeforeToday}, "Alpha,Charlie"},
		{time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC), meta.ViewFilter{Field: "close", Op: meta.OpAfterToday}, "Bravo"},
		{time.Date(2026, 1, 5, 12, 0, 0, 0, time.UTC), meta.ViewFilter{Field: "close", Op: meta.OpToday}, "Alpha"},
		{time.Date(2026, 3, 3, 18, 0, 0, 0, time.UTC), meta.ViewFilter{Field: "createdAt", Op: meta.OpToday}, "Charlie"},
		{time.Date(2026, 3, 3, 18, 0, 0, 0, time.UTC), meta.ViewFilter{Field: "createdAt", Op: meta.OpLastDays, Value: 1.0}, "Bravo,Charlie"},
		{time.Date(2026, 3, 3, 18, 0, 0, 0, time.UTC), meta.ViewFilter{Field: "createdAt", Op: meta.OpAfterToday}, "Delta,Echo alphabet"},
	}
	for _, c := range cases {
		q := Query{Schema: deals, Dialect: Dialect{Flavor: d.Flavor}, Now: c.now}
		clause, err := q.Clause(c.filter)
		if err != nil {
			t.Errorf("%+v: %v", c.filter, err)
			continue
		}
		got := names(t, d, clause, sqlq.Frag{})
		sort.Strings(got)
		if strings.Join(got, ",") != c.want {
			t.Errorf("%+v on %s = %v, want %s", c.filter, c.now.Format(meta.DateLayout), got, c.want)
		}
	}
}

func TestFiltersRefuseWhatCannotBeCompared(t *testing.T) {
	q := Query{Schema: deals, Dialect: Dialect{Flavor: db.SQLite}}
	for filter, reason := range map[meta.ViewFilter]string{
		{Field: "secret", Op: meta.OpEq}:                       "'Secret' is encrypted, so it cannot be filtered on",
		{Field: "nope", Op: meta.OpEq}:                         "Unknown field 'nope' on deal",
		{Field: "ownerId", Op: meta.OpEq, Value: "not-an-id"}:  "'not-an-id' is not a record id",
		{Field: "createdAt", Op: meta.OpLt, Value: "tomorrow"}: "'tomorrow' is not a date",
		{Field: "name", Op: meta.OpThisWeek}:                   "'Name' is not a date, so it cannot be compared with today",
		{Field: "id", Op: meta.OpToday}:                        "'id' is not a date, so it cannot be compared with today",
		{Field: "close", Op: meta.OpNextDays, Value: "soon"}:   "'nextDays' needs a whole number of days from 0 to 3660",
	} {
		if _, err := q.Clause(filter); err == nil || err.Error() != reason {
			t.Errorf("%+v: %v, want %q", filter, err, reason)
		}
	}
}

func TestSearchMatchesOnBothEngines(t *testing.T) {
	d := testdb.Migrated(t)
	seedDeals(t, d)
	q := Query{Schema: deals, Dialect: Dialect{Flavor: d.Flavor}}
	for term, want := range map[string]string{"alph": "Alpha,Echo alphabet", "AL": "Alpha,Echo alphabet", "zzz": ""} {
		got := names(t, d, q.Search(term), sqlq.Text("1"))
		sort.Strings(got)
		if strings.Join(got, ",") != want {
			t.Errorf("search %q = %v", term, got)
		}
	}
}

func TestOrderBySortsByTypeWithBlanksLast(t *testing.T) {
	d := testdb.Migrated(t)
	seedDeals(t, d)
	q := Query{Schema: deals, Dialect: Dialect{Flavor: d.Flavor}}
	order, err := q.OrderBy([]meta.ViewSort{
		{Field: "score", Direction: meta.Asc},
		{Field: "secret", Direction: meta.Asc},
		{Field: "amount", Direction: meta.Desc},
	})
	if err != nil {
		t.Fatal(err)
	}
	got := strings.Join(names(t, d, sqlq.Text("TRUE"), order), ",")
	if got != "Echo alphabet,Bravo,Alpha,Charlie,Delta" {
		t.Errorf("order = %s", got)
	}
	if order, _ := q.OrderBy([]meta.ViewSort{{Field: "score"}}); !order.IsEmpty() {
		t.Error("a formula sort should be skipped")
	}
}
