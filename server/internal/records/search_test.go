package records

import (
	"context"
	"testing"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/testdb"
)

var contacts = meta.ObjectSchema{
	APIName: "contact", NameField: "name",
	Fields: []meta.FieldDef{
		{APIName: "name", Type: meta.TypeText},
		{APIName: "email", Type: meta.TypeEmail},
	},
}

func TestSearchBodyUsesTheSearchableFields(t *testing.T) {
	if got := SearchBody(contacts, meta.Data{"name": "Ada Lovelace", "email": "ada@example.org"}); got != "Ada Lovelace" {
		t.Errorf("body = %q", got)
	}
}

func TestMatchExpressionQuotesTheTerm(t *testing.T) {
	if got := MatchExpression(`say "hi" OR`); got != `"say ""hi"" OR"` {
		t.Errorf("match = %s", got)
	}
	if CanUseIndex(" ab ") || !CanUseIndex("abc") || !CanUseIndex("äöü") {
		t.Error("term length is counted wrongly")
	}
}

func TestSearchIndexFindsSubstringsOnSQLite(t *testing.T) {
	d := testdb.Migrated(t)
	if d.Flavor != db.SQLite {
		t.Skip("Postgres searches the records themselves")
	}
	ctx := context.Background()
	index := SearchIndex{Flavor: d.Flavor}
	matches := func(term string) int {
		t.Helper()
		var n int
		if err := d.Read.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+SearchTable+" WHERE body MATCH $1",
			MatchExpression(term)).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if err := index.Record(ctx, d.Write, "A", contacts, meta.Data{"name": "Ada Lovelace"}); err != nil {
		t.Fatal(err)
	}
	if err := index.Record(ctx, d.Write, "A", contacts, meta.Data{"name": "Grace Hopper"}); err != nil {
		t.Fatal(err)
	}
	if matches("love") != 0 || matches("OPP") != 1 {
		t.Error("record did not replace the earlier entry")
	}
	if err := index.Remove(ctx, d.Write, "A"); err != nil {
		t.Fatal(err)
	}
	if matches("opp") != 0 {
		t.Error("remove left the entry")
	}

	exec(t, d, `INSERT INTO records (id, object_api_name, data, created_at) VALUES ($1, 'contact', $2, $3)`,
		db.NewID(), `{"name":"Katherine Johnson"}`, d.Time(time.Now()))
	exec(t, d, `INSERT INTO records (id, object_api_name, data, deleted_at) VALUES ($1, 'contact', $2, $3)`,
		db.NewID(), `{"name":"Deleted Johnson"}`, d.Time(time.Now()))
	if err := index.Rebuild(ctx, d.Write, contacts); err != nil {
		t.Fatal(err)
	}
	if matches("johnson") != 1 {
		t.Error("rebuild should index live records only")
	}
}
