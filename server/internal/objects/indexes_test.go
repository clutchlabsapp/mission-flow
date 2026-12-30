package objects

import (
	"context"
	"io"
	"log/slog"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/dbtest"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/migrate"
)

var quiet = slog.New(slog.NewTextHandler(io.Discard, nil))

func TestIndexNamesFitPostgres(t *testing.T) {
	long := strings.Repeat("A", 60)
	name := IndexName(long, long, "x")
	if len(name) > 63 || !strings.HasPrefix(name, "mfidx_aaaa") || name == IndexName(long, long, "y") {
		t.Errorf("name = %s", name)
	}
}

func TestWantedIndexesFollowTheFields(t *testing.T) {
	schema := meta.ObjectSchema{APIName: "deal", NameField: "name", Fields: []meta.FieldDef{
		{APIName: "name", Type: meta.TypeText},
		{APIName: "amount", Type: meta.TypeCurrency, Indexed: true},
		{APIName: "won", Type: meta.TypeCheckbox, Indexed: true},
		{APIName: "tags", Type: meta.TypeMultipicklist, Indexed: true},
		{APIName: "account", Type: meta.TypeReference},
		{APIName: "total", Type: meta.TypeFormula, Indexed: true},
	}}
	sqlite := strings.Join(values(WantedIndexes(schema, db.SQLite, true)), "\n")
	if n := strings.Count(sqlite, "CREATE INDEX"); n != 3 || !strings.Contains(sqlite, "AS REAL") ||
		!strings.Contains(sqlite, "WHERE object_api_name = 'deal' AND deleted_at IS NULL") {
		t.Errorf("sqlite = %s", sqlite)
	}
	postgres := strings.Join(values(WantedIndexes(schema, db.Postgres, true)), "\n")
	if n := strings.Count(postgres, "CREATE INDEX CONCURRENTLY"); n != 5 ||
		!strings.Contains(postgres, "USING GIN ((data -> 'tags') jsonb_path_ops)") ||
		!strings.Contains(postgres, "USING GIN ((data ->> 'name') gin_trgm_ops)") {
		t.Errorf("postgres = %s", postgres)
	}
}

func values(m map[string]string) []string {
	var out []string
	for _, key := range slices.Sorted(maps.Keys(m)) {
		out = append(out, m[key])
	}
	return out
}

func TestSyncIndexesCreatesAndDrops(t *testing.T) {
	d := dbtest.Empty(t)
	ctx := context.Background()
	if _, err := migrate.Run(ctx, d, migrate.All()); err != nil {
		t.Fatal(err)
	}
	deal := meta.ObjectSchema{APIName: "deal", NameField: "name", Fields: []meta.FieldDef{
		{APIName: "name", Type: meta.TypeText},
		{APIName: "amount", Type: meta.TypeCurrency, Indexed: true},
	}}
	other := meta.ObjectSchema{APIName: "dealer", NameField: "name", Fields: []meta.FieldDef{
		{APIName: "name", Type: meta.TypeText, Unique: true},
	}}
	if _, err := SyncIndexes(ctx, d, other, true, quiet); err != nil {
		t.Fatal(err)
	}
	first, err := SyncIndexes(ctx, d, deal, true, quiet)
	if err != nil || len(first.Created) == 0 || len(first.Failed) != 0 {
		t.Fatalf("first = %+v, %v", first, err)
	}
	again, _ := SyncIndexes(ctx, d, deal, true, quiet)
	if len(again.Created)+len(again.Dropped) != 0 || len(again.Unchanged) != len(first.Created) {
		t.Errorf("again = %+v", again)
	}
	deal.Fields[1].Indexed = false
	dropped, _ := SyncIndexes(ctx, d, deal, true, quiet)
	if len(dropped.Dropped) != 1 || !strings.HasPrefix(dropped.Dropped[0], "mfidx_deal_amount_") {
		t.Errorf("dropped = %+v", dropped)
	}
	gone, _ := SyncIndexes(ctx, d, deal, false, quiet)
	if len(gone.Created) != 0 || len(gone.Unchanged) != 0 {
		t.Errorf("inactive = %+v", gone)
	}
	left, _ := existingIndexes(ctx, d, "dealer")
	mine, _ := existingIndexes(ctx, d, "deal")
	if len(left) == 0 || len(mine) != 0 {
		t.Errorf("left = %v, mine = %v", left, mine)
	}
}
