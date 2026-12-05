package records

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/clutchlabsapp/mission-flow/server-go/internal/db"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/sqlq"
)

// SearchIndex keeps substring search fast. Postgres serves ILIKE '%term%'
// from trigram indexes on the records themselves and needs no upkeep here.
// SQLite has no such index, so it keeps an FTS5 table with a trigram
// tokenizer, written alongside every record change.
type SearchIndex struct{ Flavor db.Flavor }

// SearchTable is the SQLite search table.
const SearchTable = "record_search"

// MinimumTermLength is the shortest term trigrams can match; shorter terms
// fall back to scanning.
const MinimumTermLength = 3

// SearchBody is the text a record contributes to the index.
func SearchBody(schema meta.ObjectSchema, data meta.Data) string {
	var parts []string
	for _, field := range schema.SearchableFields() {
		if text := meta.DisplayString(data[field.APIName]); text != "" {
			parts = append(parts, text)
		}
	}
	return strings.Join(parts, " ")
}

// Record replaces one record's entry.
func (s SearchIndex) Record(ctx context.Context, q sqlq.Querier, id string, schema meta.ObjectSchema, data meta.Data) error {
	if s.Flavor != db.SQLite {
		return nil
	}
	if _, err := q.ExecContext(ctx, "DELETE FROM "+SearchTable+" WHERE record_id = $1", id); err != nil {
		return err
	}
	body := SearchBody(schema, data)
	if body == "" {
		return nil
	}
	_, err := q.ExecContext(ctx, "INSERT INTO "+SearchTable+" (record_id, object_api_name, body) VALUES ($1, $2, $3)",
		id, schema.APIName, body)
	return err
}

// Remove drops the entries of records that are gone.
func (s SearchIndex) Remove(ctx context.Context, q sqlq.Querier, ids ...string) error {
	if s.Flavor != db.SQLite {
		return nil
	}
	for _, id := range ids {
		if _, err := q.ExecContext(ctx, "DELETE FROM "+SearchTable+" WHERE record_id = $1", id); err != nil {
			return err
		}
	}
	return nil
}

// Rebuild rewrites one object's entries from its records, in SQL so no
// record is loaded into memory. For reindex, and when a schema change alters
// which fields are searchable.
func (s SearchIndex) Rebuild(ctx context.Context, q sqlq.Querier, schema meta.ObjectSchema) error {
	if s.Flavor != db.SQLite {
		return nil
	}
	if _, err := q.ExecContext(ctx, "DELETE FROM "+SearchTable+" WHERE object_api_name = $1", schema.APIName); err != nil {
		return err
	}
	dialect := Dialect{Flavor: s.Flavor}
	var pieces []string
	for _, field := range schema.SearchableFields() {
		expr, err := dialect.TextSQL(field.APIName)
		if err != nil {
			continue
		}
		pieces = append(pieces, "COALESCE("+expr+", '')")
	}
	if len(pieces) == 0 {
		return nil
	}
	_, err := q.ExecContext(ctx, "INSERT INTO "+SearchTable+" (record_id, object_api_name, body) "+
		"SELECT id, object_api_name, "+strings.Join(pieces, " || ' ' || ")+" FROM records "+
		"WHERE object_api_name = $1 AND deleted_at IS NULL", schema.APIName)
	return err
}

// MatchExpression quotes a term for FTS5, which reads bare punctuation as
// syntax.
func MatchExpression(term string) string {
	return `"` + strings.ReplaceAll(term, `"`, `""`) + `"`
}

// CanUseIndex is true when the term is long enough for trigram matching.
func CanUseIndex(term string) bool {
	return utf8.RuneCountInString(strings.TrimSpace(term)) >= MinimumTermLength
}
