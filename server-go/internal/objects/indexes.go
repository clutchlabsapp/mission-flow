package objects

import (
	"context"
	"database/sql"
	"fmt"
	"hash/fnv"
	"log/slog"
	"sort"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server-go/internal/db"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/records"
)

// IndexPrefix starts the name of every index this package owns.
const IndexPrefix = "mfidx_"

// Every record shares one table, so a field's index is both partial (this
// object, live records) and on an expression (this key of the data):
//
//	CREATE INDEX ... ON records ((data ->> 'stage'))
//	WHERE object_api_name = 'deal' AND deleted_at IS NULL
//
// Names come from the object, field and full definition, so what the
// database holds can be compared with what the schema wants without any
// bookkeeping, and a changed definition is a new index.

// IndexName fits Postgres's 63-character limit: the readable parts are
// cut short and a hash keeps the name unique.
func IndexName(object, field, definition string) string {
	h := fnv.New32a()
	h.Write([]byte(object + "." + field + "." + definition))
	return fmt.Sprintf("%s%s_%s_%08x", IndexPrefix, cut(sanitize(object), 20), cut(sanitize(field), 20), h.Sum32())
}

func sanitize(value string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			return r
		}
		return '_'
	}, strings.ToLower(value))
}

func cut(value string, n int) string {
	if len(value) > n {
		return value[:n]
	}
	return value
}

// expression is the field as queries compare it; anything else and the
// planner will not use the index. Multi-select lists are matched by
// containment, which needs Postgres's GIN; SQLite has no such index, and
// those fields go without.
func expression(field meta.FieldDef, d records.Dialect) (sql, method string, ok bool) {
	var err error
	switch field.Type {
	case meta.TypeMultipicklist:
		if d.Flavor != db.Postgres || records.ValidKey(field.APIName) != nil {
			return "", "", false
		}
		return "(data -> '" + field.APIName + "') jsonb_path_ops", "USING GIN ", true
	case meta.TypeNumber, meta.TypeCurrency, meta.TypePercent:
		sql, err = d.NumberSQL(field.APIName)
	case meta.TypeCheckbox:
		sql, err = d.BooleanSQL(field.APIName)
	default:
		sql, err = d.TextSQL(field.APIName)
	}
	return sql, "", err == nil
}

func createIndex(flavor db.Flavor, object, field, expr, method string) (string, string) {
	predicate := "object_api_name = '" + object + "' AND deleted_at IS NULL"
	name := IndexName(object, field, expr+" WHERE "+predicate)
	// An expression needs its own parentheses in the column list, unless it
	// carries an operator class, which must stay outside them.
	column := expr
	if method == "" {
		column = "(" + expr + ")"
	}
	if flavor == db.Postgres {
		return name, fmt.Sprintf(`CREATE INDEX CONCURRENTLY IF NOT EXISTS "%s" ON records %s(%s) WHERE %s`, name, method, column, predicate)
	}
	return name, fmt.Sprintf(`CREATE INDEX IF NOT EXISTS "%s" ON records (%s) WHERE %s`, name, column, predicate)
}

// WantedIndexes are the indexes an object's schema calls for, by name. With
// trigram, Postgres also indexes the searchable fields for substring search;
// SQLite has its FTS5 table instead.
func WantedIndexes(schema meta.ObjectSchema, flavor db.Flavor, trigram bool) map[string]string {
	d := records.Dialect{Flavor: flavor}
	wanted := map[string]string{}
	for _, field := range schema.Fields {
		if !field.NeedsIndex() {
			continue
		}
		if expr, method, ok := expression(field, d); ok {
			name, statement := createIndex(flavor, schema.APIName, field.APIName, expr, method)
			wanted[name] = statement
		}
	}
	if trigram && flavor == db.Postgres {
		for _, field := range schema.SearchableFields() {
			if records.ValidKey(field.APIName) == nil {
				name, statement := createIndex(flavor, schema.APIName, field.APIName,
					"(data ->> '"+field.APIName+"') gin_trgm_ops", "USING GIN ")
				wanted[name] = statement
			}
		}
	}
	return wanted
}

// IndexReport is what a sync did, by index name.
type IndexReport struct {
	Created   []string `json:"created"`
	Dropped   []string `json:"dropped"`
	Failed    []string `json:"failed"`
	Unchanged []string `json:"unchanged"`
}

// SyncIndexes brings the database in line with one object's schema: it
// creates what is missing, drops what is no longer wanted, and rebuilds an
// index Postgres left invalid. Safe to re-run. A failed index is logged and
// reported, never returned as an error: the schema is still right, only
// slower until the next sync. Active false drops all of the object's.
func SyncIndexes(ctx context.Context, d *db.DB, schema meta.ObjectSchema, active bool, log *slog.Logger) (IndexReport, error) {
	report := IndexReport{Created: []string{}, Dropped: []string{}, Failed: []string{}, Unchanged: []string{}}
	wanted := map[string]string{}
	if active {
		wanted = WantedIndexes(schema, d.Flavor, trigramAvailable(ctx, d))
	}
	existing, err := existingIndexes(ctx, d, schema.APIName)
	if err != nil {
		return report, err
	}
	for _, name := range sortedKeys(existing) {
		if _, keep := wanted[name]; keep && existing[name] {
			continue
		}
		if _, err := d.Write.ExecContext(ctx, dropIndex(d.Flavor, name)); err != nil {
			log.Warn("could not drop index", "index", name, "error", err)
			report.Failed = append(report.Failed, name)
			continue
		}
		report.Dropped = append(report.Dropped, name)
	}
	for _, name := range sortedKeys(wanted) {
		if existing[name] {
			report.Unchanged = append(report.Unchanged, name)
			continue
		}
		if _, err := d.Write.ExecContext(ctx, wanted[name]); err != nil {
			log.Warn("could not create index", "index", name, "error", err)
			report.Failed = append(report.Failed, name)
			continue
		}
		report.Created = append(report.Created, name)
	}
	if len(report.Created)+len(report.Dropped) > 0 {
		log.Info("indexes synced", "object", schema.APIName, "created", len(report.Created), "dropped", len(report.Dropped))
	}
	return report, nil
}

func dropIndex(flavor db.Flavor, name string) string {
	if flavor == db.Postgres {
		return `DROP INDEX CONCURRENTLY IF EXISTS "` + name + `"`
	}
	return `DROP INDEX IF EXISTS "` + name + `"`
}

// trigramAvailable is whether Postgres has pg_trgm. Without it, search
// scans instead of failing.
func trigramAvailable(ctx context.Context, d *db.DB) bool {
	if d.Flavor != db.Postgres {
		return false
	}
	var one int
	return d.Read.QueryRowContext(ctx, "SELECT 1 FROM pg_extension WHERE extname = 'pg_trgm'").Scan(&one) == nil
}

// existingIndexes are this package's indexes for one object, and whether
// each is valid. The object is read from the index's own predicate, not its
// cut-short name, so one object can never drop another's.
func existingIndexes(ctx context.Context, d *db.DB, object string) (map[string]bool, error) {
	query := `SELECT name, sql, 1 FROM sqlite_master WHERE type = 'index' AND tbl_name = 'records' AND name LIKE $1`
	if d.Flavor == db.Postgres {
		query = `SELECT c.relname, pg_get_indexdef(i.indexrelid), CASE WHEN i.indisvalid THEN 1 ELSE 0 END
			FROM pg_index i JOIN pg_class c ON c.oid = i.indexrelid JOIN pg_class t ON t.oid = i.indrelid
			WHERE t.relname = 'records' AND c.relname LIKE $1`
	}
	rows, err := d.Read.QueryContext(ctx, query, IndexPrefix+"%")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	found := map[string]bool{}
	for rows.Next() {
		var name string
		var definition sql.NullString
		var valid int
		if err := rows.Scan(&name, &definition, &valid); err != nil {
			return nil, err
		}
		if strings.Contains(definition.String, "object_api_name = '"+object+"'") {
			found[name] = valid == 1
		}
	}
	return found, rows.Err()
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
