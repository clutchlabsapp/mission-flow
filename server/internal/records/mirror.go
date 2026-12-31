package records

import (
	"context"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/sqlq"
)

// A relationship between two people is saved as a pair of records, one from
// each side: "Ben is Ana's child" on Ana and "Ana is Ben's parent" on Ben.
// Saving either side saves the other in the same transaction, so a pair is
// never half there. Each record's Mirror lookup is its pair, which cascades,
// so deleting one side deletes the other, and the recycle bin brings both
// back together.

type mirroringKey struct{}

// mirroring marks a write the server makes to keep a pair in step, so that
// write doesn't start another.
func mirroring(ctx context.Context) bool { return ctx.Value(mirroringKey{}) != nil }

func asMirror(ctx context.Context) context.Context {
	return context.WithValue(ctx, mirroringKey{}, true)
}

// isRelationship is whether schema keeps pairs: it has a list of
// relationships, which validation keeps beside the lookups pairs need.
func isRelationship(schema meta.ObjectSchema) (meta.FieldDef, bool) {
	return schema.RelationshipType()
}

// checkRelationship refuses a relationship from someone to themselves, and
// a second record of the same relationship between the same two people.
func (s *Service) checkRelationship(ctx context.Context, q sqlq.Querier, schema meta.ObjectSchema, id string, values meta.Data) error {
	kind, ok := isRelationship(schema)
	if !ok || mirroring(ctx) {
		return nil
	}
	person, related := idText(values[meta.RelationshipPerson]), idText(values[meta.RelationshipRelated])
	if person != "" && person == related {
		field := meta.RelationshipRelated
		return api.ValidationFailure{Errors: []api.FieldError{{Field: &field, Message: "A person cannot be related to themselves"}}}
	}
	if person == "" || related == "" {
		return nil
	}
	rows, err := s.relationships(ctx, q, schema, kind, person, related, idText(values[kind.APIName]))
	if err != nil {
		return err
	}
	for _, row := range rows {
		if !strings.EqualFold(row.ID, id) {
			field := kind.APIName
			return api.ValidationFailure{Errors: []api.FieldError{{Field: &field, Message: "These two people already have this relationship"}}}
		}
	}
	return nil
}

// relationships are the live records from person to related of one type.
func (s *Service) relationships(ctx context.Context, q sqlq.Querier, schema meta.ObjectSchema, kind meta.FieldDef, person, related, value string) ([]Stored, error) {
	d := s.dialect()
	personSQL, err := d.Text(meta.RelationshipPerson)
	if err != nil {
		return nil, err
	}
	relatedSQL, err := d.Text(meta.RelationshipRelated)
	if err != nil {
		return nil, err
	}
	kindSQL, err := d.Text(kind.APIName)
	if err != nil {
		return nil, err
	}
	where := sqlq.Q("object_api_name = ", sqlq.Arg(schema.APIName), " AND deleted_at IS NULL AND UPPER(", personSQL, ") = ", sqlq.Arg(person),
		" AND UPPER(", relatedSQL, ") = ", sqlq.Arg(related), " AND ", kindSQL, " = ", sqlq.Arg(value))
	return queryStored(ctx, q, sqlq.Q("SELECT "+storedColumns+" FROM records WHERE ", where, " ORDER BY id"))
}

// mirrorSaved brings the other side of a relationship in step with the
// record just saved: changed are the keys that changed, or nil for a new
// record. With no other side yet, or one that is gone, it pairs the record.
func (s *Service) mirrorSaved(ctx context.Context, q sqlq.Querier, schema meta.ObjectSchema, id string, values meta.Data, changed []string) error {
	kind, ok := isRelationship(schema)
	if !ok || mirroring(ctx) {
		return nil
	}
	if other := idText(values[meta.RelationshipMirror]); other != "" {
		if _, err := s.load(ctx, q, schema, other); err == nil {
			update := mirrored(schema, kind, values, changed)
			if len(update) == 0 {
				return nil
			}
			return s.UpdateIn(asMirror(ctx), q, schema, other, update, nil)
		} else if !api.IsNotFound(err) {
			return err
		}
	}
	return s.pair(ctx, q, schema, kind, id, values)
}

// pair gives a record its other side: an unpaired record already saying the
// reverse, such as one half of an imported pair, or else a new one.
func (s *Service) pair(ctx context.Context, q sqlq.Querier, schema meta.ObjectSchema, kind meta.FieldDef, id string, values meta.Data) error {
	person, related := idText(values[meta.RelationshipPerson]), idText(values[meta.RelationshipRelated])
	if person == "" || related == "" {
		return nil
	}
	ctx = asMirror(ctx)
	reverse := kind.Reverse(idText(values[kind.APIName]))
	rows, err := s.relationships(ctx, q, schema, kind, related, person, reverse)
	if err != nil {
		return err
	}
	other := ""
	for _, row := range rows {
		data := s.Cipher.OpenRecord(row.Data, schema)
		if mine := idText(data[meta.RelationshipMirror]); mine == "" || strings.EqualFold(mine, id) {
			other = row.ID
			if err := s.UpdateIn(ctx, q, schema, other, meta.Data{meta.RelationshipMirror: id}, nil); err != nil {
				return err
			}
			break
		}
	}
	if other == "" {
		data := mirrored(schema, kind, values, nil)
		data[meta.RelationshipMirror] = id
		if other, err = s.CreateIn(ctx, q, schema, data, nil); err != nil {
			return err
		}
	}
	return s.UpdateIn(ctx, q, schema, id, meta.Data{meta.RelationshipMirror: other}, nil)
}

// mirrored is what the other side holds of values: the two people swapped,
// the type reversed, and every other field the same. With changed, only
// those keys.
func mirrored(schema meta.ObjectSchema, kind meta.FieldDef, values meta.Data, changed []string) meta.Data {
	out := meta.Data{}
	keys := changed
	if keys == nil {
		for _, f := range schema.Fields {
			keys = append(keys, f.APIName)
		}
	}
	for _, key := range keys {
		field, ok := schema.Field(key)
		if !ok || field.IsComputed() || field.Type == meta.TypeAutoNumber || field.Type == meta.TypeRollup {
			continue
		}
		value, has := values[key]
		switch key {
		case meta.RelationshipMirror:
			continue
		case meta.RelationshipPerson:
			out[meta.RelationshipRelated] = value
		case meta.RelationshipRelated:
			out[meta.RelationshipPerson] = value
		case kind.APIName:
			out[key] = kind.Reverse(idText(value))
		default:
			if has {
				out[key] = value
			} else if changed != nil {
				out[key] = nil // cleared on this side
			}
		}
	}
	return out
}

// idText is a lookup or picklist value as text, upper-cased when it is an id.
func idText(value any) string {
	text, _ := value.(string)
	if validID(text) {
		return strings.ToUpper(text)
	}
	return text
}

// SameRelationship is the id of the live record already saying what values
// say, the same two people and type, or "" when there is none or schema
// keeps no pairs. An import uses it to merge a file's second half of a pair
// into the other side its first half made.
func (s *Service) SameRelationship(ctx context.Context, q sqlq.Querier, schema meta.ObjectSchema, values meta.Data) (string, error) {
	kind, ok := isRelationship(schema)
	if !ok {
		return "", nil
	}
	person, related := idText(values[meta.RelationshipPerson]), idText(values[meta.RelationshipRelated])
	if person == "" || related == "" {
		return "", nil
	}
	rows, err := s.relationships(ctx, q, schema, kind, person, related, idText(values[kind.APIName]))
	if err != nil || len(rows) == 0 {
		return "", err
	}
	return rows[0].ID, nil
}
