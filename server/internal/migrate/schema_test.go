package migrate

import (
	"context"
	"slices"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/dbtest"
)

// The schema builds on SQLite, and on Postgres when TEST_DATABASE_URL is set,
// and a second run finds nothing to do.
func TestTheSchemaBuildsOnEitherEngine(t *testing.T) {
	ctx := context.Background()
	d := dbtest.Empty(t)
	if names, err := Run(ctx, d, All()); err != nil || len(names) != len(All()) {
		t.Fatalf("%v %v", names, err)
	}
	if names, err := Run(ctx, d, All()); err != nil || len(names) != 0 {
		t.Fatalf("ran again: %v %v", names, err)
	}
	for _, table := range append(tableNames(), "record_search") {
		if table == "record_search" && d.Flavor != "sqlite" {
			continue
		}
		if _, err := d.Read.Exec("SELECT 1 FROM " + table + " WHERE 1 = 0"); err != nil {
			t.Errorf("%s: %v", table, err)
		}
	}
}

func tableNames() []string {
	var names []string
	for _, table := range slices.Concat(tables, formTables, helpTables, emailTables, pluginTables, pluginCodeTables) {
		names = append(names, table.Name)
	}
	return names
}
