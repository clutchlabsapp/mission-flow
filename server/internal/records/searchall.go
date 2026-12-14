package records

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/sqlq"
)

// App-wide search limits.
const (
	// SearchAllMinimum is the shortest term searched: shorter ones cannot use
	// the search index, so they would read every record of every object.
	SearchAllMinimum = MinimumTermLength
	// SearchAllPerObject is the most matches shown for one object.
	SearchAllPerObject = 5
	// SearchAllMaximum is the most matches shown in all.
	SearchAllMaximum = 50
	// searchAllTermLength caps what is searched for; no name is longer.
	searchAllTermLength = 200
)

// Match is one record found by app-wide search.
type Match struct {
	ID            string `json:"id"`
	ObjectAPIName string `json:"objectApiName"`
	Label         string `json:"label"`
	// Rank is how closely the name matched: 0 exactly, 1 at its start,
	// 2 anywhere else in the record.
	Rank int `json:"rank"`
}

// MatchGroup is one object's matches.
type MatchGroup struct {
	ObjectAPIName string  `json:"objectApiName"`
	Label         string  `json:"label"`
	LabelPlural   string  `json:"labelPlural"`
	Matches       []Match `json:"matches"`
	// More is true when the object has matches beyond those shown.
	More bool `json:"more"`
}

// SearchResults is everything app-wide search found.
type SearchResults struct {
	Term   string       `json:"term"`
	Groups []MatchGroup `json:"groups"`
}

// SearchAll finds records matching the term in every object the caller may
// read. Each object is searched exactly as its list's search box would be,
// so the same rules apply: records shared with the caller only, fields
// hidden from them never matched, encrypted and formula fields never
// matched. Groups come best match first.
func (s *Service) SearchAll(ctx context.Context, term string) (SearchResults, error) {
	term = strings.TrimSpace(term)
	if validID(term) {
		return s.findByID(ctx, term)
	}
	if utf8.RuneCountInString(term) < SearchAllMinimum {
		return SearchResults{}, api.Fail(http.StatusBadRequest, "Type at least 3 characters to search")
	}
	if utf8.RuneCountInString(term) > searchAllTermLength {
		return SearchResults{}, api.Fail(http.StatusBadRequest, "The search is too long")
	}
	schemas, err := s.Schemas(ctx)
	if err != nil {
		return SearchResults{}, err
	}
	names := make([]string, 0, len(schemas))
	for name := range schemas {
		names = append(names, name)
	}
	sort.Strings(names)
	results := SearchResults{Term: term, Groups: []MatchGroup{}}
	found := 0
	for _, name := range names {
		schema := schemas[name]
		if !s.Caller.Object(name).Read || !s.canSearch(schema) {
			continue
		}
		group, err := s.searchObject(ctx, schema, term)
		if err != nil {
			if ctx.Err() != nil {
				return SearchResults{}, ctx.Err()
			}
			return SearchResults{}, err
		}
		if len(group.Matches) > 0 {
			results.Groups = append(results.Groups, group)
			found += len(group.Matches)
		}
	}
	sort.SliceStable(results.Groups, func(i, j int) bool {
		a, b := results.Groups[i], results.Groups[j]
		if a.Matches[0].Rank != b.Matches[0].Rank {
			return a.Matches[0].Rank < b.Matches[0].Rank
		}
		return strings.ToLower(a.LabelPlural) < strings.ToLower(b.LabelPlural)
	})
	// Trim the weakest groups' tails until the whole fits.
	for found > SearchAllMaximum {
		last := len(results.Groups) - 1
		group := &results.Groups[last]
		group.Matches = group.Matches[:len(group.Matches)-1]
		group.More = true
		found--
		if len(group.Matches) == 0 {
			results.Groups = results.Groups[:last]
		}
	}
	return results, nil
}

// canSearch is whether a search could match anything in the object for the
// caller. An object with nothing searchable would otherwise match every
// record, since an empty search narrows nothing.
func (s *Service) canSearch(schema meta.ObjectSchema) bool {
	if len(schema.SearchableFields()) == 0 {
		return false
	}
	visible := s.searchable(schema, nil)
	return visible == nil || len(visible) > 0
}

// searchObject is one object's best matches: names equal to the term first,
// then names starting with it, then the rest, newest first within each.
func (s *Service) searchObject(ctx context.Context, schema meta.ObjectSchema, term string) (MatchGroup, error) {
	group := MatchGroup{ObjectAPIName: schema.APIName, Label: schema.Label, LabelPlural: schema.LabelPlural}
	where, err := s.Where(schema, ListQuery{Search: term})
	if err != nil {
		return group, err
	}
	order := sqlq.Text("updated_at DESC, id")
	if rank := s.nameRank(schema, term); !rank.IsEmpty() {
		order = sqlq.Q(rank, ", ", order)
	}
	rows, err := queryStored(ctx, s.DB.Read, sqlq.Q("SELECT "+storedColumns+" FROM records WHERE ", where,
		" ORDER BY ", order, " LIMIT ", sqlq.Arg(SearchAllPerObject+1)))
	if err != nil {
		return group, err
	}
	if len(rows) > SearchAllPerObject {
		rows = rows[:SearchAllPerObject]
		group.More = true
	}
	computed, err := s.computed(ctx, schema, rows)
	if err != nil {
		return group, err
	}
	lowered := strings.ToLower(term)
	for i, row := range rows {
		label := s.matchLabel(schema, computed[i])
		group.Matches = append(group.Matches, Match{
			ID: row.ID, ObjectAPIName: schema.APIName, Label: label, Rank: labelRank(label, lowered),
		})
	}
	// Formula names are worked out after reading, so the database could not
	// rank them; rank them here. Stable, so the newest stay first.
	sort.SliceStable(group.Matches, func(i, j int) bool { return group.Matches[i].Rank < group.Matches[j].Rank })
	return group, nil
}

// nameRank orders rows by how well a stored name matches the term. A name
// that is worked out, encrypted or hidden from the caller has no column to
// compare: the fragment is empty and the newest come first.
func (s *Service) nameRank(schema meta.ObjectSchema, term string) sqlq.Frag {
	field, ok := schema.Field(schema.NameField)
	if !ok || field.IsComputed() || field.Encrypted ||
		s.Caller.FieldAccess(schema.APIName, field.APIName) == meta.FieldHidden {
		return sqlq.Frag{}
	}
	d := s.dialect()
	name, err := d.Text(field.APIName)
	if err != nil {
		return sqlq.Frag{}
	}
	escaped := EscapeLike(term)
	return sqlq.Q("CASE WHEN ", d.Like(name, escaped), " THEN 0 WHEN ", d.Like(name, escaped+"%"), " THEN 1 ELSE 2 END")
}

// matchLabel is what a match is called: its name, or when the name is
// hidden from the caller or blank, the first searchable value they can see.
func (s *Service) matchLabel(schema meta.ObjectSchema, data meta.Data) string {
	if s.Caller.FieldAccess(schema.APIName, schema.NameField) != meta.FieldHidden {
		if label := meta.DisplayString(data[schema.NameField]); label != "" {
			return label
		}
	}
	for _, field := range schema.Fields {
		if !field.Searchable() || s.Caller.FieldAccess(schema.APIName, field.APIName) == meta.FieldHidden {
			continue
		}
		if label := meta.DisplayString(data[field.APIName]); label != "" {
			return label
		}
	}
	return "Untitled " + strings.ToLower(schema.Label)
}

func labelRank(label, lowered string) int {
	label = strings.ToLower(label)
	switch {
	case label == lowered:
		return 0
	case strings.HasPrefix(label, lowered):
		return 1
	default:
		return 2
	}
}

// findByID is a pasted record id: the one record with it, when the caller
// may see it, or nothing. Whether a record exists that they may not see is
// not told.
func (s *Service) findByID(ctx context.Context, id string) (SearchResults, error) {
	results := SearchResults{Term: id, Groups: []MatchGroup{}}
	var object string
	err := sqlq.Q("SELECT object_api_name FROM records WHERE id = ", sqlq.Arg(s.DB.Flavor.ID(id)),
		" AND deleted_at IS NULL").QueryRow(ctx, s.DB.Read).Scan(&object)
	if errors.Is(err, sql.ErrNoRows) {
		return results, nil
	}
	if err != nil {
		return results, err
	}
	schemas, err := s.Schemas(ctx)
	if err != nil {
		return results, err
	}
	schema, ok := schemas[object]
	if !ok || !s.Caller.Object(object).Read {
		return results, nil
	}
	rows, err := liveByIDs(ctx, s.DB.Read, s.DB.Flavor, object, []string{id})
	if err != nil || len(rows) == 0 || !Visible(s.Caller, schema, rows[0].OwnerID) {
		return results, err
	}
	computed, err := s.computed(ctx, schema, rows)
	if err != nil {
		return results, err
	}
	results.Groups = append(results.Groups, MatchGroup{
		ObjectAPIName: object, Label: schema.Label, LabelPlural: schema.LabelPlural,
		Matches: []Match{{ID: rows[0].ID, ObjectAPIName: object, Label: s.matchLabel(schema, computed[0])}},
	})
	return results, nil
}
