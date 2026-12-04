package migrate

import (
	"testing"

	"github.com/clutchlabsapp/mission-flow/server-go/internal/db"
)

// The SQLite text is compared with what the Swift server stored in
// sqlite_master, character for character.
func TestTablesAreWrittenAsFluentWroteThem(t *testing.T) {
	users := Table{
		Name: "users",
		Columns: []Column{
			IDColumn,
			{Name: "email", Type: Text, Required: true},
			{Name: "is_admin", Type: Bool, Required: true, Default: "FALSE"},
			{Name: "profile_id", Type: UUID, References: "profiles", OnDelete: "SET NULL"},
			{Name: "created_at", Type: DateTime},
		},
		Unique: [][]string{{"email"}},
	}
	want := `CREATE TABLE "users" ("id" UUID PRIMARY KEY, "email" TEXT NOT NULL, "is_admin" INTEGER NOT NULL DEFAULT FALSE, ` +
		`"profile_id" UUID REFERENCES "profiles" ("id") ON DELETE SET NULL ON UPDATE NO ACTION, "created_at" REAL, ` +
		`CONSTRAINT "uq:users.email" UNIQUE ("email"))`
	if got := users.CreateSQL(db.SQLite); got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}

	counters := Table{Name: "record_counters", Unique: [][]string{{"object_api_name", "field_api_name"}},
		Columns: []Column{{Name: "object_api_name", Type: Text, Required: true}, {Name: "field_api_name", Type: Text, Required: true}}}
	want = `CREATE TABLE "record_counters" ("object_api_name" TEXT NOT NULL, "field_api_name" TEXT NOT NULL, ` +
		`CONSTRAINT "uq:record_counters.object_api_name+record_counters.field_api_name" UNIQUE ("object_api_name", "field_api_name"))`
	if got := counters.CreateSQL(db.SQLite); got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

func TestPostgresTypes(t *testing.T) {
	for columnType, want := range map[ColumnType]string{
		JSON: "JSONB", DateTime: "TIMESTAMPTZ", Bool: "BOOLEAN", Int: "BIGINT", Bytes: "BYTEA", UUIDList: "UUID[]",
	} {
		if got := columnType.sql(db.Postgres); got != want {
			t.Errorf("got %s want %s", got, want)
		}
	}
	if got := Descending("id", db.Postgres); got != "id DESC NULLS LAST" {
		t.Error(got)
	}
}
