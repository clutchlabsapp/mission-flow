package records

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/must"
	"github.com/clutchlabsapp/mission-flow/server/internal/sqlq"
)

// A roll-up is stored on the parent and worked out again, from the
// database, whenever a child it counts is created, changed, deleted or
// restored, in the same transaction as that change. Recounting rather than
// adding or taking away one means a value can't drift. The parent is saved
// like any edit: its rules and plugins' checks run and can stop the child's
// save, and the change reaches its history and the event feed as the
// system's.

// systemActor is who a roll-up's change is logged as.
var systemActor = auth.Actor{Kind: auth.ActorSystem}

// cascade is everything one save sets off: a parent's new totals can move
// the totals of its own parents, and so on.
//
// Objects can look each other up, so a cascade can come back to a record it
// has already saved. Two things make sure it ends. Every save in it is
// stamped with the same time, so a roll-up that picks the record changed
// last sees each record move once and then hold still, where a new time on
// every save would have two records overtake each other for ever. And one
// that keeps coming back to a record all the same, which takes a plugin
// that changes the record on every save, is refused.
type cascade struct {
	at time.Time
	// saved is how many times each record, by id, is on the way from the
	// first save to this one.
	saved map[string]int
}

// maxCascadeReturns is how many times a cascade may come back to a record.
// Roll-ups on their own settle long before.
const maxCascadeReturns = 50

type cascadeKey struct{}

// inCascade is the cascade ctx is part of, or a new one.
func inCascade(ctx context.Context) (context.Context, *cascade) {
	if c, ok := ctx.Value(cascadeKey{}).(*cascade); ok {
		return ctx, c
	}
	c := &cascade{at: time.Now(), saved: map[string]int{}}
	return context.WithValue(ctx, cascadeKey{}, c), c
}

// rollupLink is one roll-up on a parent object.
type rollupLink struct {
	parent meta.ObjectSchema
	field  meta.FieldDef
}

// rollupsCounting are the roll-ups, on any object, that count child's
// records.
func rollupsCounting(schemas map[string]meta.ObjectSchema, child string) []rollupLink {
	names := make([]string, 0, len(schemas))
	for name := range schemas {
		names = append(names, name)
	}
	sort.Strings(names)
	var links []rollupLink
	for _, name := range names {
		for _, field := range schemas[name].RollupFields() {
			if field.Rollup.Object == child {
				links = append(links, rollupLink{parent: schemas[name], field: field})
			}
		}
	}
	return links
}

// childChanged recounts the parents whose roll-ups a change to a child
// record can move. before is nil for a new or restored record, after nil
// for a deleted one. Both parents are recounted when the lookup moved.
func (s *Service) childChanged(ctx context.Context, tx sqlq.Querier, child meta.ObjectSchema, before, after meta.Data) error {
	schemas, err := s.Schemas(ctx)
	if err != nil {
		return err
	}
	type parentKey struct{ object, id string }
	seen := map[parentKey]bool{}
	var parents []parentKey
	for _, link := range rollupsCounting(schemas, child.APIName) {
		if !rollupMoved(*link.field.Rollup, before, after) {
			continue
		}
		for _, data := range []meta.Data{before, after} {
			id := meta.DisplayString(data[link.field.Rollup.Via])
			key := parentKey{link.parent.APIName, id}
			if id != "" && !seen[key] {
				seen[key] = true
				parents = append(parents, key)
			}
		}
	}
	for _, parent := range parents {
		if err := s.Recount(ctx, tx, schemas[parent.object], parent.id); err != nil {
			return err
		}
	}
	return nil
}

// rollupMoved is whether a change to a child can change the roll-up: any
// new or gone record can, and an edit only when it touches a field the
// roll-up reads. A filter on who owns a record, or when, can't be seen in
// the data, so those always count.
func rollupMoved(rollup meta.RollupDef, before, after meta.Data) bool {
	if before == nil || after == nil {
		return true
	}
	for _, name := range rollup.Reads() {
		if IsSystemField(name) || meta.DisplayString(before[name]) != meta.DisplayString(after[name]) {
			return true
		}
	}
	return false
}

// Recount works out every roll-up on one record and saves those that
// changed. A record that is gone, or in the recycle bin, is left alone.
func (s *Service) Recount(ctx context.Context, tx sqlq.Querier, schema meta.ObjectSchema, id string) error {
	return s.recount(ctx, tx, schema, id, nil)
}

// recount is Recount limited to the roll-ups only names, or all when nil.
func (s *Service) recount(ctx context.Context, tx sqlq.Querier, schema meta.ObjectSchema, id string, only map[string]bool) error {
	if !validID(id) {
		return nil
	}
	// Two saves adding children to one parent at once would each count
	// only their own, and the second would write a total one short. On
	// Postgres the parent's row is locked first, so the second waits and
	// counts both; SQLite already lets one transaction write at a time.
	if s.DB.Flavor == db.Postgres {
		if _, err := tx.ExecContext(ctx, `SELECT 1 FROM records WHERE id = $1 FOR UPDATE`, s.DB.Flavor.ID(id)); err != nil {
			return err
		}
	}
	row, err := s.load(ctx, tx, schema, id)
	if errors.Is(err, errNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	schemas, err := s.Schemas(ctx)
	if err != nil {
		return err
	}
	before := s.Cipher.OpenRecord(row.Data, schema)
	values := meta.Data{}
	for _, field := range schema.RollupFields() {
		if only != nil && !only[field.APIName] {
			continue
		}
		child, ok := schemas[field.Rollup.Object]
		if !ok {
			continue
		}
		value, err := s.rollupValue(ctx, tx, field, child, row.ID)
		if err != nil {
			return err
		}
		if meta.DisplayString(value) != meta.DisplayString(before[field.APIName]) {
			values[field.APIName] = value
		}
	}
	if len(values) == 0 {
		return nil
	}
	return s.saveRollups(ctx, tx, schema, row, before, values)
}

// rollupValue works out one roll-up for one parent: nothing to count is a
// count or total of 0, and a blank average, lowest or highest.
func (s *Service) rollupValue(ctx context.Context, q sqlq.Querier, field meta.FieldDef, child meta.ObjectSchema, parentID string) (any, error) {
	rollup := field.Rollup
	query := Query{Schema: child, Dialect: s.dialect(), Now: s.now()}
	via, err := s.dialect().Text(rollup.Via)
	if err != nil {
		return nil, err
	}
	where := []sqlq.Frag{sqlq.Q("object_api_name = ", sqlq.Arg(child.APIName), " AND deleted_at IS NULL AND (", via, ") = ",
		sqlq.Arg(parentID))}
	for _, filter := range rollup.Filters {
		clause, err := query.Clause(filter)
		if err != nil {
			return nil, fmt.Errorf("roll-up %s.%s: %w", rollup.Object, field.APIName, err)
		}
		where = append(where, sqlq.Q("(", clause, ")"))
	}
	if rollup.PicksOne() {
		return s.pickedValue(ctx, q, *rollup, query, where)
	}
	aggregate := sqlq.Text("COUNT(*)")
	if rollup.Function != meta.AggCount && rollup.Field != nil {
		expr, err := query.Expression(*rollup.Field)
		if err != nil {
			return nil, err
		}
		name := map[meta.AggregateFunction]string{meta.AggSum: "SUM", meta.AggAvg: "AVG", meta.AggMin: "MIN", meta.AggMax: "MAX"}[rollup.Function]
		aggregate = sqlq.Q(name+"(", expr, ")")
	}
	statement := sqlq.Q("SELECT ", aggregate, " FROM records WHERE ", sqlq.Join(" AND ", where))
	if kind := field.ValueType(); kind == meta.TypeDate || kind == meta.TypeDatetime {
		var text sql.NullString
		if err := statement.QueryRow(ctx, q).Scan(&text); err != nil {
			return nil, err
		}
		if !text.Valid || text.String == "" {
			return nil, nil
		}
		return text.String, nil
	}
	var number sql.NullFloat64
	if err := statement.QueryRow(ctx, q).Scan(&number); err != nil {
		return nil, err
	}
	if !number.Valid {
		if rollup.Function == meta.AggCount || rollup.Function == meta.AggSum {
			return 0.0, nil
		}
		return nil, nil
	}
	// Totals of decimals pick up binary noise: 0.1 + 0.2 is 0.30000000000000004.
	return math.Round(number.Float64*1e9) / 1e9, nil
}

// pickedValue is a first or last roll-up's value: the field it takes from
// the child with the earliest or latest date. Children with no date are
// passed over, and a tie goes to the one created first (or last).
func (s *Service) pickedValue(ctx context.Context, q sqlq.Querier, rollup meta.RollupDef, query Query, where []sqlq.Frag) (any, error) {
	if rollup.OrderBy == nil || rollup.Field == nil {
		return nil, nil
	}
	order, err := query.Expression(*rollup.OrderBy)
	if err != nil {
		return nil, err
	}
	if IsSystemField(*rollup.OrderBy) {
		where = append(where, sqlq.Q("(", order, ") IS NOT NULL"))
	} else {
		where = append(where, sqlq.Q("(", order, ") IS NOT NULL AND (", order, ") <> ''"))
	}
	direction := " ASC"
	if rollup.Function == meta.AggLast {
		direction = " DESC"
	}
	statement := sqlq.Q("SELECT "+storedColumns+" FROM records WHERE ", sqlq.Join(" AND ", where),
		" ORDER BY (", order, ")"+direction+", created_at"+direction+", id"+direction+" LIMIT 1")
	rows, err := queryStored(ctx, q, statement)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	value := rows[0].Data[*rollup.Field]
	if meta.IsBlank(value) {
		return nil, nil
	}
	return value, nil
}

// saveRollups saves new roll-up values on a parent as an edit would: its
// rules and plugins' checks run, and the change is logged and reaches the
// event feed. Who saved the child needn't be able to edit the parent; it
// is the system's change. A rule that stops it stops the child's save too,
// with a message saying which record it was.
func (s *Service) saveRollups(ctx context.Context, tx sqlq.Querier, schema meta.ObjectSchema, row Stored, before, values meta.Data) error {
	ctx, cascade := inCascade(ctx)
	if cascade.saved[row.ID] >= maxCascadeReturns {
		return api.ValidationFailure{Errors: []api.FieldError{{Message: fmt.Sprintf(
			"This change can't be saved: the totals on %s and the records they count keep changing each other. "+
				"Ask an administrator to check the roll-ups on %s, and any plugin that changes those records.",
			schema.LabelPlural, schema.LabelPlural)}}}
	}
	cascade.saved[row.ID]++
	defer func() { cascade.saved[row.ID]-- }()
	existing := meta.Data{}
	for key, value := range before {
		existing[key] = value
	}
	for key, value := range values {
		existing[key] = value
	}
	// It can only fail reading the objects, which recount already has.
	validator := must.Get(s.validator(ctx, tx, schema))
	after, err := validator.Validate(ctx, meta.Data{}, existing, row.ID, s.user())
	if err == nil {
		after, err = s.beforeSave(ctx, validator, schema, row.ID, before, after)
	}
	if err != nil {
		return s.parentRefused(schema, row, before, err)
	}
	change := NewUpdate(schema.APIName, row.ID, systemActor, row.OwnerID, row.OwnerID, before, after)
	if change == nil {
		return nil
	}
	sealed, err := s.Cipher.SealRecord(after, schema)
	if err != nil {
		return err
	}
	encoded := jsonMarshal(sealed)
	if _, err := tx.ExecContext(ctx, `UPDATE records SET data = $1, updated_at = $2 WHERE id = $3`,
		encoded, s.DB.Flavor.Time(cascade.at), s.DB.Flavor.ID(row.ID)); err != nil {
		return err
	}
	if err := (SearchIndex{Flavor: s.DB.Flavor}).Record(ctx, tx, row.ID, schema, after); err != nil {
		return err
	}
	if err := s.log(tx, schema).Record(ctx, change); err != nil {
		return err
	}
	// The parent may itself be counted by a roll-up further up.
	return s.childChanged(ctx, tx, schema, before, after)
}

// parentRefused explains a parent's rule stopping a save, naming the parent
// only to someone who may see it.
func (s *Service) parentRefused(schema meta.ObjectSchema, row Stored, before meta.Data, err error) error {
	var failure api.ValidationFailure
	if !errors.As(err, &failure) {
		return err
	}
	where := "a related " + schema.Label
	if s.Caller.Object(schema.APIName).Read && Visible(s.Caller, schema, row) {
		if name := meta.DisplayString(before[schema.NameField]); name != "" {
			where = fmt.Sprintf("%s '%s'", schema.Label, name)
		}
	}
	return api.ValidationFailure{Errors: []api.FieldError{{Message: fmt.Sprintf(
		"This would change the totals on %s, which its rules don't allow: %s", where, failure.Error())}}}
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}
