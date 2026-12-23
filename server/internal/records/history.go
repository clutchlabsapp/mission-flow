package records

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/sqlq"
)

// HistoryEntry is one line of a record's audit trail.
type HistoryEntry struct {
	ID         int64    `json:"id"`
	ChangedAt  api.Time `json:"changedAt"`
	ChangeType string   `json:"changeType"`
	// Field is empty on created, deleted and ownerChanged.
	Field      *string `json:"field,omitempty"`
	FieldLabel *string `json:"fieldLabel,omitempty"`
	OldValue   any     `json:"oldValue,omitempty"`
	NewValue   any     `json:"newValue,omitempty"`
	// OldLabel and NewLabel name the users an owner change moved between.
	OldLabel  *string `json:"oldLabel,omitempty"`
	NewLabel  *string `json:"newLabel,omitempty"`
	ActorKind string  `json:"actorKind"`
	ActorID   *string `json:"actorId,omitempty"`
	ActorName *string `json:"actorName,omitempty"`
	// ViaPlugin is the plugin whose screen the change was made through.
	ViaPlugin *string `json:"viaPlugin,omitempty"`
}

// HistoryPage is one page of a record's trail, newest first.
type HistoryPage struct {
	Entries  []HistoryEntry `json:"entries"`
	Total    int            `json:"total"`
	Page     int            `json:"page"`
	PageSize int            `json:"pageSize"`
}

// History is what changed on a record, when and by whom. Seeing it needs
// seeing the record, and hidden fields are left out in SQL so the total
// and the page agree.
func (s *Service) History(ctx context.Context, schema meta.ObjectSchema, id string, page, pageSize int) (HistoryPage, error) {
	record, err := s.Get(ctx, schema, id)
	if err != nil {
		return HistoryPage{}, err
	}
	page = max(page, 1)
	if pageSize == 0 {
		pageSize = 50
	}
	pageSize = min(max(pageSize, 1), 200)

	where := sqlq.Text("record_id = ? AND object_api_name = ?", s.DB.Flavor.ID(record.ID), schema.APIName)
	var hidden []sqlq.Frag
	for _, field := range schema.Fields {
		if s.Caller.FieldAccess(schema.APIName, field.APIName) == meta.FieldHidden {
			hidden = append(hidden, sqlq.Arg(field.APIName))
		}
	}
	if len(hidden) > 0 {
		where = sqlq.Q(where, " AND (field_api_name IS NULL OR field_api_name NOT IN (", sqlq.Join(", ", hidden), "))")
	}
	var total int
	if err := sqlq.Q("SELECT COUNT(*) FROM field_history WHERE ", where).QueryRow(ctx, s.DB.Read).Scan(&total); err != nil {
		return HistoryPage{}, err
	}
	rows, err := sqlq.Q(`SELECT id, changed_at, change_type, field_api_name, delta, actor_kind, actor_id, via_plugin
		FROM field_history WHERE `, where, " ORDER BY id DESC LIMIT ", sqlq.Arg(pageSize),
		" OFFSET ", sqlq.Arg((page-1)*pageSize)).Query(ctx, s.DB.Read)
	if err != nil {
		return HistoryPage{}, err
	}
	defer rows.Close()

	entries := []HistoryEntry{}
	deltas := []map[string]any{}
	people := map[string]bool{}
	for rows.Next() {
		var (
			e     HistoryEntry
			at    db.NullTime
			raw   []byte
			actor db.NullID
		)
		if err := rows.Scan(&e.ID, &at, &e.ChangeType, &e.Field, &raw, &e.ActorKind, &actor, &e.ViaPlugin); err != nil {
			return HistoryPage{}, err
		}
		e.ChangedAt, e.ActorID = api.Time{Time: at.Time}, actor.Ptr()
		var delta map[string]any
		if err := json.Unmarshal(raw, &delta); err != nil {
			return HistoryPage{}, err
		}
		if e.Field != nil {
			if field, ok := schema.Field(*e.Field); ok {
				e.FieldLabel = &field.Label
			}
		}
		if e.ActorID != nil {
			people[*e.ActorID] = true
		}
		if e.ChangeType == "ownerChanged" {
			for _, value := range []any{delta["old"], delta["new"]} {
				if id, ok := value.(string); ok {
					people[id] = true
				}
			}
		}
		entries = append(entries, e)
		deltas = append(deltas, delta)
	}
	if err := rows.Err(); err != nil {
		return HistoryPage{}, err
	}

	// Lookups are stored as record ids, and picklists as their choices'
	// values. History shows names and labels instead, so it reads "The Chen
	// Family" rather than an id, and "Volunteer" rather than "volunteer".
	wanted := map[string]map[string]bool{}
	want := func(field string, value any) {
		f, ok := schema.Field(field)
		id, isText := value.(string)
		if !ok || f.Type != meta.TypeReference || f.ReferenceTo == nil || !isText || !validID(id) {
			return
		}
		if wanted[*f.ReferenceTo] == nil {
			wanted[*f.ReferenceTo] = map[string]bool{}
		}
		wanted[*f.ReferenceTo][strings.ToUpper(id)] = true
	}
	for i, e := range entries {
		for _, value := range []any{deltas[i]["old"], deltas[i]["new"]} {
			if snapshot, ok := value.(map[string]any); ok {
				for field, v := range snapshot {
					want(field, v)
				}
			} else if e.Field != nil {
				want(*e.Field, value)
			}
		}
	}
	records, err := s.namesByID(ctx, wanted)
	if err != nil {
		return HistoryPage{}, err
	}
	for i, e := range entries {
		entries[i].OldValue = s.readableHistory(schema, deltas[i]["old"], e.Field, records)
		entries[i].NewValue = s.readableHistory(schema, deltas[i]["new"], e.Field, records)
		if e.Field != nil && e.ChangeType != "ownerChanged" {
			entries[i].OldLabel = recordName(schema, *e.Field, deltas[i]["old"], records)
			entries[i].NewLabel = recordName(schema, *e.Field, deltas[i]["new"], records)
		}
	}

	names, err := s.userNames(ctx, people)
	if err != nil {
		return HistoryPage{}, err
	}
	label := func(value any) *string {
		id, ok := value.(string)
		if !ok {
			return nil
		}
		name, found := names[id]
		if !found {
			name = "Unknown user"
		}
		return &name
	}
	for i, e := range entries {
		if e.ActorID != nil {
			if name, ok := names[*e.ActorID]; ok {
				entries[i].ActorName = &name
			}
		}
		if e.ChangeType == "ownerChanged" {
			entries[i].OldLabel, entries[i].NewLabel = label(e.OldValue), label(e.NewValue)
		}
	}
	return HistoryPage{Entries: entries, Total: total, Page: page, PageSize: pageSize}, nil
}

// readableHistory opens an encrypted value. A snapshot, from a create or a
// delete, loses its hidden fields and is keyed by label, since this is a
// screen people read; a field since removed keeps its API name. In a
// snapshot, a lookup shows the name of the record it points at, when the
// caller may see that record, and a picklist shows its choice's label.
func (s *Service) readableHistory(schema meta.ObjectSchema, value any, field *string, records map[string]string) any {
	snapshot, ok := value.(map[string]any)
	if !ok {
		if field == nil {
			return value
		}
		return s.Cipher.Open(value, schema.APIName, *field)
	}
	out := map[string]any{}
	for key, v := range snapshot {
		if s.Caller.FieldAccess(schema.APIName, key) == meta.FieldHidden {
			continue
		}
		name := key
		if f, ok := schema.Field(key); ok {
			name = f.Label
		}
		if label := recordName(schema, key, v, records); label != nil {
			out[name] = *label
			continue
		}
		out[name] = s.Cipher.Open(v, schema.APIName, key)
	}
	return out
}

// recordName is what a person reads for a stored lookup or picklist value:
// the name of the record a lookup points at, or a choice's label. It is nil
// for other fields, and when there is nothing better than the stored value
// to show: a record that is gone or hidden from the caller, as in a lookup
// column, or a choice since removed from the picklist.
func recordName(schema meta.ObjectSchema, field string, value any, records map[string]string) *string {
	f, ok := schema.Field(field)
	if !ok {
		return nil
	}
	switch f.Type {
	case meta.TypeReference:
		id, isText := value.(string)
		if !isText || !validID(id) {
			return nil
		}
		if name, found := records[strings.ToUpper(id)]; found {
			return &name
		}
	case meta.TypePicklist:
		if choice, isText := value.(string); isText {
			if label, found := choiceLabel(f, choice); found {
				return &label
			}
		}
	case meta.TypeMultipicklist:
		list, isList := value.([]any)
		if !isList || len(list) == 0 {
			return nil
		}
		labels := make([]string, len(list))
		for i, item := range list {
			choice := meta.DisplayString(item)
			labels[i] = choice
			if label, found := choiceLabel(f, choice); found {
				labels[i] = label
			}
		}
		joined := strings.Join(labels, "; ")
		return &joined
	}
	return nil
}

// choiceLabel is the label of one of a picklist's choices.
func choiceLabel(field meta.FieldDef, value string) (string, bool) {
	for _, choice := range field.PicklistValues {
		if choice.Value == value && choice.Label != "" {
			return choice.Label, true
		}
	}
	return "", false
}

// userNames names the users with these ids, in one query.
func (s *Service) userNames(ctx context.Context, ids map[string]bool) (map[string]string, error) {
	var args []sqlq.Frag
	for id := range ids {
		if validID(id) {
			args = append(args, sqlq.Arg(s.DB.Flavor.ID(id)))
		}
	}
	names := map[string]string{}
	if len(args) == 0 {
		return names, nil
	}
	err := sqlq.Each(ctx, s.DB.Read, func(scan db.Scan) error {
		var id db.NullID
		var name string
		err := scan(&id, &name)
		names[id.ID] = name
		return err
	}, sqlq.Q("SELECT id, name FROM users WHERE id IN (", sqlq.Join(", ", args), ")"))
	if err != nil {
		return nil, err
	}
	return names, nil
}

// nameUsers fills in the name of the user each item mentions, with one query
// for the whole list. user is where an item keeps the id and the name. An
// item with no user, or one that is gone, is left without a name.
func nameUsers[T any](ctx context.Context, s *Service, list []T, user func(item *T) (id *string, name **string)) error {
	ids := map[string]bool{}
	for i := range list {
		if id, _ := user(&list[i]); id != nil {
			ids[*id] = true
		}
	}
	names, err := s.userNames(ctx, ids)
	if err != nil {
		return err
	}
	for i := range list {
		if id, into := user(&list[i]); id != nil {
			if name, ok := names[*id]; ok {
				*into = &name
			}
		}
	}
	return nil
}
