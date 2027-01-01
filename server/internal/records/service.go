package records

import (
	"context"
	"fmt"
	"github.com/clutchlabsapp/mission-flow/server/internal/filestore"
	"log/slog"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/cipher"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/formula"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/sqlq"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// Ref is a lookup's target and its display label.
type Ref struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

// Record is one record as the caller may see it: hidden fields gone,
// formulas worked out, lookups labelled.
type Record struct {
	ID            string         `json:"id"`
	ObjectAPIName string         `json:"objectApiName"`
	Data          meta.Data      `json:"data"`
	References    map[string]Ref `json:"references"`
	OwnerID       *string        `json:"ownerId,omitempty"`
	OwnerName     *string        `json:"ownerName,omitempty"`
	CreatedAt     *api.Time      `json:"createdAt,omitempty"`
	UpdatedAt     *api.Stamp     `json:"updatedAt,omitempty"`
	CanEdit       bool           `json:"canEdit"`
	CanDelete     bool           `json:"canDelete"`
}

// Page is one page of a list, and how many records match in all.
type Page struct {
	Records  []Record `json:"records"`
	Total    int      `json:"total"`
	Page     int      `json:"page"`
	PageSize int      `json:"pageSize"`
	// CheckedOnly, when set, is how many records were read to work out
	// formula fields: more matched, so the answer leaves some out.
	CheckedOnly int `json:"checkedOnly,omitempty"`
}

// ListQuery narrows, sorts and pages a list.
type ListQuery struct {
	Page          int                `json:"page,omitempty"`
	PageSize      int                `json:"pageSize,omitempty"`
	Search        string             `json:"search,omitempty"`
	SortField     string             `json:"sortField,omitempty"`
	SortDirection meta.SortDirection `json:"sortDirection,omitempty"`
	// Sorts order by several fields; SortField, when given, wins.
	Sorts       []meta.ViewSort   `json:"sorts,omitempty"`
	Filters     []meta.ViewFilter `json:"filters,omitempty"`
	FilterLogic string            `json:"filterLogic,omitempty"`
	// SearchFields, when set, limits the search to these fields, for a
	// caller who may only see some of them, such as a public form's lookup.
	SearchFields []string `json:"-"`
}

// MaxPageSize is the most records one page returns.
const MaxPageSize = 500

// Service reads and writes records as one caller, enforcing their object,
// record and field access.
type Service struct {
	DB     *db.DB
	Cipher *cipher.Cipher
	Caller *auth.Context
	Log    *slog.Logger
	// Lag is the event feed's read delay; a write slower than this is
	// warned about, since its events may be stepped over.
	Lag time.Duration
	// BeforeSave, when set, sees each record about to be saved and may
	// change its values or stop the save. It is how plugins check records.
	BeforeSave BeforeSave
	// Now is the time roll-ups with date filters count from; nil means the
	// real time.
	Now func() time.Time
	// ShareAs, when set, keeps lists and reads of private objects to the
	// records this person may see, while the service reads as Caller. It is
	// how a form, reading as the system, offers a signed-in person only the
	// private records they own or an access rule shares with them.
	ShareAs *auth.Context
	// Files reads and keeps files' bytes, in the database or the store an
	// administrator chose. Nil keeps them in the database.
	Files *filestore.Files

	schemas map[string]meta.ObjectSchema
}

// Schemas is every active object, read once per service.
func (s *Service) Schemas(ctx context.Context) (map[string]meta.ObjectSchema, error) {
	if s.schemas != nil {
		return s.schemas, nil
	}
	list, err := store.Schemas(ctx, s.DB)
	if err != nil {
		return nil, err
	}
	s.schemas = make(map[string]meta.ObjectSchema, len(list))
	for _, schema := range list {
		s.schemas[schema.APIName] = schema
	}
	return s.schemas, nil
}

func (s *Service) dialect() Dialect { return Dialect{Flavor: s.DB.Flavor} }

func (s *Service) user() formula.User {
	return formula.User{ID: s.Caller.UserID, Name: s.Caller.Name, Email: s.Caller.Email, IsAdmin: s.Caller.IsAdmin}
}

func (s *Service) requireRead(schema meta.ObjectSchema) error {
	if !s.Caller.Object(schema.APIName).Read {
		return api.Fail(http.StatusForbidden, "You do not have access to "+schema.LabelPlural)
	}
	return nil
}

// sharing limits a query to the rows the caller may see, in SQL so paging
// stays right.
// sharedWith is whose access decides which private records show: ShareAs
// when set, else the caller.
func (s *Service) sharedWith() *auth.Context {
	if s.ShareAs != nil {
		return s.ShareAs
	}
	return s.Caller
}

// sharesRow is whether ShareAs, when set, may see the record. Like the
// sharing SQL, it asks them to read the object only when it is private.
func (s *Service) sharesRow(schema meta.ObjectSchema, row Stored) bool {
	if s.ShareAs == nil || schema.SharingModel != meta.SharingPrivate {
		return true
	}
	return s.ShareAs.Object(schema.APIName).Read && Visible(s.ShareAs, schema, row)
}

func (s *Service) sharing(schema meta.ObjectSchema) (sqlq.Frag, error) {
	who := s.sharedWith()
	perm := who.Object(schema.APIName)
	if who.IsAdmin || perm.ViewAll || perm.ModifyAll || schema.SharingModel != meta.SharingPrivate {
		return sqlq.Frag{}, nil
	}
	if !perm.Read {
		// Only reached through ShareAs: the caller's own read was checked.
		return sqlq.Text("1 = 0"), nil
	}
	options := []sqlq.Frag{sqlq.Text("owner_id = ?", s.DB.Flavor.ID(who.UserID))}
	q := Query{Schema: schema, Dialect: s.dialect()}
	for _, rule := range schema.SharedBy() {
		if !who.InAny(rule.Groups) {
			continue
		}
		if len(rule.Filters) == 0 {
			// The rule shares every record with one of the caller's groups.
			return sqlq.Frag{}, nil
		}
		parts := make([]sqlq.Frag, len(rule.Filters))
		for i, filter := range rule.Filters {
			clause, err := q.Clause(filter)
			if err != nil {
				return sqlq.Frag{}, fmt.Errorf("access rule %s.%s: %w", schema.APIName, rule.APIName, err)
			}
			parts[i] = sqlq.Q("(", clause, ")")
		}
		options = append(options, sqlq.Q("(", sqlq.Join(" AND ", parts), ")"))
	}
	return sqlq.Q("(", sqlq.Join(" OR ", options), ")"), nil
}

// requireVisible refuses a field hidden from the caller. Leaving its column
// out is not enough: filtering or sorting on it would still tell them its
// values, through how many rows match and in what order they come back.
func (s *Service) requireVisible(schema meta.ObjectSchema, name, verb string) error {
	if IsSystemField(name) || s.Caller.FieldAccess(schema.APIName, name) != meta.FieldHidden {
		return nil
	}
	label := name
	if field, ok := schema.Field(name); ok {
		label = field.Label
	}
	return api.Fail(http.StatusForbidden, "You cannot "+verb+" '"+label+"'")
}

// searchable is what the caller's search may match: the object's searchable
// fields they can see, narrowed to only (when given), or nil when that is
// every searchable field, so the search index can still be used.
func (s *Service) searchable(schema meta.ObjectSchema, only []string) []meta.FieldDef {
	candidates := schema.SearchableFields()
	if only != nil {
		candidates = []meta.FieldDef{}
		for _, name := range only {
			if field, ok := schema.Field(name); ok && field.Searchable() {
				candidates = append(candidates, field)
			}
		}
	}
	visible := make([]meta.FieldDef, 0, len(candidates))
	for _, field := range candidates {
		if s.Caller.FieldAccess(schema.APIName, field.APIName) != meta.FieldHidden {
			visible = append(visible, field)
		}
	}
	if only == nil && len(visible) == len(candidates) {
		return nil
	}
	return visible
}

// Where is everything that narrows a list: the object, the recycle bin,
// sharing, the filters and the search. Rows and summaries share it.
func (s *Service) Where(schema meta.ObjectSchema, query ListQuery) (sqlq.Frag, error) {
	q := Query{Schema: schema, Dialect: s.dialect()}
	conditions := []sqlq.Frag{sqlq.Text("object_api_name = ? AND deleted_at IS NULL", schema.APIName)}
	sharing, err := s.sharing(schema)
	if err != nil {
		return sqlq.Frag{}, err
	}
	if !sharing.IsEmpty() {
		conditions = append(conditions, sharing)
	}
	clauses := make([]sqlq.Frag, len(query.Filters))
	for i, filter := range query.Filters {
		if err := s.requireVisible(schema, filter.Field, "filter on"); err != nil {
			return sqlq.Frag{}, err
		}
		clause, err := q.Clause(filter)
		if err != nil {
			return sqlq.Frag{}, err
		}
		clauses[i] = clause
	}
	combined, err := CombineFilters(clauses, query.FilterLogic)
	if err != nil {
		return sqlq.Frag{}, err
	}
	if !combined.IsEmpty() {
		conditions = append(conditions, combined)
	}
	if query.Search != "" {
		conditions = append(conditions, q.SearchIn(query.Search, s.searchable(schema, query.SearchFields)))
	}
	for i, c := range conditions {
		conditions[i] = sqlq.Q("(", c, ")")
	}
	return sqlq.Join(" AND ", conditions), nil
}

// List is one page of the object's records the caller may see.
func (s *Service) List(ctx context.Context, schema meta.ObjectSchema, query ListQuery) (Page, error) {
	if NeedsWorkingOut(schema, query, meta.ViewDef{}) {
		page, _, err := s.workedOut(ctx, schema, query, meta.ViewDef{}, true)
		return page, err
	}
	if err := s.requireRead(schema); err != nil {
		return Page{}, err
	}
	page, size := max(query.Page, 1), pageSize(query.PageSize)
	where, err := s.Where(schema, query)
	if err != nil {
		return Page{}, err
	}
	sorts := query.sorts()
	for _, sort := range sorts {
		if err := s.requireVisible(schema, sort.Field, "sort by"); err != nil {
			return Page{}, err
		}
	}
	order, err := Query{Schema: schema, Dialect: s.dialect()}.OrderBy(sorts)
	if err != nil {
		return Page{}, err
	}
	if order.IsEmpty() {
		order = sqlq.Text("updated_at DESC")
	}
	// The id breaks ties, so paging never shows a record twice or skips one.
	rows, err := queryStored(ctx, s.DB.Read, sqlq.Q("SELECT "+storedColumns+" FROM records WHERE ", where,
		" ORDER BY ", order, ", id LIMIT ", sqlq.Arg(size), " OFFSET ", sqlq.Arg((page-1)*size)))
	if err != nil {
		return Page{}, err
	}
	total, err := s.count(ctx, where)
	if err != nil {
		return Page{}, err
	}
	records, err := s.present(ctx, schema, rows)
	if err != nil {
		return Page{}, err
	}
	return Page{Records: records, Total: total, Page: page, PageSize: size}, nil
}

// pageSize is the page size asked for, 50 by default, within bounds.
func pageSize(size int) int {
	if size == 0 {
		size = 50
	}
	return min(max(size, 1), MaxPageSize)
}

// sorts is the order the query asks for, newest change first by default.
// A clicked column, SortField, wins over the view's own sorts.
func (query ListQuery) sorts() []meta.ViewSort {
	sorts := []meta.ViewSort{{Field: "updatedAt", Direction: meta.Desc}}
	if len(query.Sorts) > 0 {
		sorts = query.Sorts
	}
	if query.SortField != "" {
		direction := query.SortDirection
		if direction == "" {
			direction = meta.Asc
		}
		sorts = []meta.ViewSort{{Field: query.SortField, Direction: direction}}
	}
	return sorts
}

// Count is how many records match, without reading them.
func (s *Service) Count(ctx context.Context, schema meta.ObjectSchema, query ListQuery) (int, error) {
	if NeedsWorkingOut(schema, query, meta.ViewDef{}) {
		page, _, err := s.workedOut(ctx, schema, query, meta.ViewDef{}, false)
		return page.Total, err
	}
	if err := s.requireRead(schema); err != nil {
		return 0, err
	}
	where, err := s.Where(schema, query)
	if err != nil {
		return 0, err
	}
	return s.count(ctx, where)
}

func (s *Service) count(ctx context.Context, where sqlq.Frag) (int, error) {
	var total int
	err := sqlq.Q("SELECT COUNT(*) FROM records WHERE ", where).QueryRow(ctx, s.DB.Read).Scan(&total)
	return total, err
}

// Get is one record the caller may see.
func (s *Service) Get(ctx context.Context, schema meta.ObjectSchema, id string) (Record, error) {
	if err := s.requireRead(schema); err != nil {
		return Record{}, err
	}
	row, err := s.load(ctx, s.DB.Read, schema, id)
	if err != nil {
		return Record{}, err
	}
	if !Visible(s.Caller, schema, row) || !s.sharesRow(schema, row) {
		return Record{}, api.Fail(http.StatusForbidden, "You do not have access to this record")
	}
	records, err := s.present(ctx, schema, []Stored{row})
	if err != nil {
		return Record{}, err
	}
	return records[0], nil
}

var errNotFound = api.Fail(http.StatusNotFound, "Record not found")

// load reads a live record of the object, or 404s.
func (s *Service) load(ctx context.Context, q sqlq.Querier, schema meta.ObjectSchema, id string) (Stored, error) {
	if !validID(id) {
		return Stored{}, errNotFound
	}
	rows, err := liveByIDs(ctx, q, s.DB.Flavor, schema.APIName, []string{id})
	if err != nil {
		return Stored{}, err
	}
	if len(rows) == 0 {
		return Stored{}, errNotFound
	}
	return rows[0], nil
}

// present turns stored rows into what the caller sees: opened, with
// formulas worked out, hidden fields removed, owners named and lookups
// labelled. A page costs a handful of queries, not a few per record.
func (s *Service) present(ctx context.Context, schema meta.ObjectSchema, rows []Stored) ([]Record, error) {
	computed, err := s.computed(ctx, schema, rows)
	if err != nil {
		return nil, err
	}
	records := make([]Record, len(rows))
	for i, row := range rows {
		records[i] = Record{
			ID:            row.ID,
			ObjectAPIName: schema.APIName,
			Data:          s.visibleData(schema, computed[i]),
			References:    map[string]Ref{},
			OwnerID:       row.OwnerID,
			CreatedAt:     api.TimeOf(row.CreatedAt),
			UpdatedAt:     api.StampOf(row.UpdatedAt),
			CanEdit:       CanEdit(s.Caller, schema, row),
			CanDelete:     CanDelete(s.Caller, schema, row.OwnerID),
		}
	}
	if err := s.nameOwners(ctx, records); err != nil {
		return nil, err
	}
	if err := s.labelReferences(ctx, schema, records); err != nil {
		return nil, err
	}
	return records, nil
}

// computed is each row's values opened, with its formulas worked out
// through whatever lookups they read.
func (s *Service) computed(ctx context.Context, schema meta.ObjectSchema, rows []Stored) ([]meta.Data, error) {
	opened := make([]Stored, len(rows))
	for i, row := range rows {
		opened[i] = row
		opened[i].Data = s.Cipher.OpenRecord(row.Data, schema)
	}
	related := map[string]map[string]any{}
	if paths := formula.SchemaRelationshipPaths(schema); len(paths) > 0 {
		schemas, err := s.Schemas(ctx)
		if err != nil {
			return nil, err
		}
		resolver := Resolver{DB: s.DB.Read, Flavor: s.DB.Flavor, Cipher: s.Cipher, Caller: s.Caller, Schemas: schemas}
		if related, err = resolver.Resolve(ctx, paths, schema, opened); err != nil {
			return nil, err
		}
	}
	out := make([]meta.Data, len(rows))
	for i, row := range opened {
		out[i] = formula.Computed(schema, row.Data, s.user(), related[row.ID])
	}
	return out, nil
}

// visibleData is every field the caller may see, null where unset.
func (s *Service) visibleData(schema meta.ObjectSchema, data meta.Data) meta.Data {
	result := meta.Data{}
	for _, field := range schema.Fields {
		if s.Caller.FieldAccess(schema.APIName, field.APIName) != meta.FieldHidden {
			result[field.APIName] = data[field.APIName]
		}
	}
	return result
}

// nameOwners fills in owner names with one query for the page.
func (s *Service) nameOwners(ctx context.Context, records []Record) error {
	return nameUsers(ctx, s, records, func(r *Record) (*string, **string) { return r.OwnerID, &r.OwnerName })
}

// labelReferences gives each visible lookup its target's name: one query
// per referenced object for the page. A target that is gone, or that the
// caller may not see, is labelled with its id.
func (s *Service) labelReferences(ctx context.Context, schema meta.ObjectSchema, records []Record) error {
	type lookup struct{ name, target string }
	var lookups []lookup
	for _, field := range schema.Fields {
		target := field.ReferenceTo
		// A first or last roll-up that takes a lookup shows as one.
		if field.Type == meta.TypeRollup && field.Rollup != nil {
			target = field.Rollup.ResultReferenceTo
		} else if field.Type != meta.TypeReference {
			continue
		}
		if target != nil && s.Caller.FieldAccess(schema.APIName, field.APIName) != meta.FieldHidden {
			lookups = append(lookups, lookup{field.APIName, *target})
		}
	}
	if len(lookups) == 0 || len(records) == 0 {
		return nil
	}
	wanted := map[string]map[string]bool{}
	for _, field := range lookups {
		for _, r := range records {
			if id, ok := r.Data[field.name].(string); ok && validID(id) {
				if wanted[field.target] == nil {
					wanted[field.target] = map[string]bool{}
				}
				wanted[field.target][strings.ToUpper(id)] = true
			}
		}
	}
	labels, err := s.namesByID(ctx, wanted)
	if err != nil {
		return err
	}
	for i, r := range records {
		for _, field := range lookups {
			id, ok := r.Data[field.name].(string)
			if !ok || !validID(id) {
				continue
			}
			id = strings.ToUpper(id)
			label, found := labels[id]
			if !found {
				label = id
			}
			records[i].References[field.name] = Ref{ID: id, Label: label}
		}
	}
	return nil
}

// namesByID names records by id, given the ids wanted of each object: one
// query per object. A record that is gone, or that the caller may not see,
// is left out.
func (s *Service) namesByID(ctx context.Context, wanted map[string]map[string]bool) (map[string]string, error) {
	schemas, err := s.Schemas(ctx)
	if err != nil {
		return nil, err
	}
	labels := map[string]string{}
	for object, idSet := range wanted {
		target, ok := schemas[object]
		if !ok || !s.Caller.Object(object).Read {
			continue
		}
		ids := make([]string, 0, len(idSet))
		for id := range idSet {
			ids = append(ids, id)
		}
		sort.Strings(ids)
		rows, err := liveByIDs(ctx, s.DB.Read, s.DB.Flavor, object, ids)
		if err != nil {
			return nil, err
		}
		var visible []Stored
		for _, row := range rows {
			if Visible(s.Caller, target, row) {
				visible = append(visible, row)
			}
		}
		computed, err := s.computed(ctx, target, visible)
		if err != nil {
			return nil, err
		}
		for i, row := range visible {
			if s.Caller.FieldAccess(object, target.NameField) != meta.FieldHidden {
				labels[row.ID] = meta.DisplayString(computed[i][target.NameField])
			}
		}
	}
	return labels, nil
}

// GroupLabels names the records a summary's lookup groups point at, by
// group key, for the group headings. As in a lookup column, a record the
// caller may not see is left out, so its heading shows its id.
func (s *Service) GroupLabels(ctx context.Context, schema meta.ObjectSchema, groupedBy []string, summary *Summary) (map[string]string, error) {
	if summary == nil {
		return nil, nil
	}
	wanted := map[string]map[string]bool{}
	var keys []string
	owners := map[string]bool{}
	for level, name := range groupedBy {
		// A group by owner is headed by the user's name.
		if name == "ownerId" {
			for _, g := range summary.Groups {
				if level < len(g.Keys) && g.Keys[level] != nil && validID(*g.Keys[level]) {
					owners[*g.Keys[level]] = true
				}
			}
			continue
		}
		field, ok := schema.Field(name)
		target := field.ReferenceTo
		// A first or last roll-up that took a lookup groups as one.
		if ok && field.Type == meta.TypeRollup && field.Rollup != nil {
			target = field.Rollup.ResultReferenceTo
		} else if field.Type != meta.TypeReference {
			continue
		}
		if !ok || target == nil || s.Caller.FieldAccess(schema.APIName, name) == meta.FieldHidden {
			continue
		}
		for _, g := range summary.Groups {
			if level >= len(g.Keys) || g.Keys[level] == nil || !validID(*g.Keys[level]) {
				continue
			}
			if wanted[*target] == nil {
				wanted[*target] = map[string]bool{}
			}
			wanted[*target][strings.ToUpper(*g.Keys[level])] = true
			keys = append(keys, *g.Keys[level])
		}
	}
	if len(keys) == 0 && len(owners) == 0 {
		return nil, nil
	}
	names, err := s.namesByID(ctx, wanted)
	if err != nil {
		return nil, err
	}
	labels := map[string]string{}
	for _, key := range keys {
		if name, ok := names[strings.ToUpper(key)]; ok {
			labels[key] = name
		}
	}
	if len(owners) > 0 {
		users, err := s.userNames(ctx, owners)
		if err != nil {
			return nil, err
		}
		for id, name := range users {
			for key := range owners {
				if strings.EqualFold(key, id) {
					labels[key] = name
				}
			}
		}
	}
	return labels, nil
}

// validID is true for text that is a record id, in its usual 36-character
// form.
func validID(id string) bool {
	_, err := uuid.Parse(id)
	return err == nil && len(id) == 36
}
