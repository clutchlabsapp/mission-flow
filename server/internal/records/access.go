package records

import (
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
)

// Visible is row-level sharing: whether the caller may see the record,
// given they may read the object at all. A private object shows a record
// to its owner, to viewAll holders, and to the groups an access rule
// shares it with.
func Visible(caller *auth.Context, schema meta.ObjectSchema, row Stored) bool {
	perm := caller.Object(schema.APIName)
	if caller.IsAdmin || perm.ViewAll || perm.ModifyAll {
		return true
	}
	if schema.SharingModel == meta.SharingPrivate {
		return owns(caller, row.OwnerID) || sharedWith(caller, schema, row, meta.AccessRead)
	}
	return true
}

// CanEdit is whether the caller may change the record: their own, any with
// modifyAll, any on a public read/write object, or one an access rule lets
// their groups edit.
func CanEdit(caller *auth.Context, schema meta.ObjectSchema, row Stored) bool {
	perm := caller.Object(schema.APIName)
	if !perm.Edit {
		return false
	}
	if perm.ModifyAll || owns(caller, row.OwnerID) {
		return true
	}
	if schema.SharingModel == meta.SharingPublicReadWrite {
		return true
	}
	return sharedWith(caller, schema, row, meta.AccessEdit)
}

// CanDelete is whether the caller may delete a record with this owner:
// their own, or any with modifyAll. Access rules never share deleting.
func CanDelete(caller *auth.Context, schema meta.ObjectSchema, ownerID *string) bool {
	perm := caller.Object(schema.APIName)
	return perm.Delete && (perm.ModifyAll || owns(caller, ownerID))
}

func owns(caller *auth.Context, ownerID *string) bool {
	return ownerID != nil && *ownerID == caller.UserID
}

// sharedWith is whether an access rule gives one of the caller's groups at
// least the access needed to the record. It matches what the sharing SQL
// lets through, so a record listed is a record that opens.
func sharedWith(caller *auth.Context, schema meta.ObjectSchema, row Stored, need meta.AccessLevel) bool {
	for _, rule := range schema.SharedBy() {
		if need == meta.AccessEdit && rule.Access != meta.AccessEdit {
			continue
		}
		if caller.InAny(rule.Groups) && RuleMatches(schema, rule, row) {
			return true
		}
	}
	return false
}

// RuleMatches is whether a record passes every one of a rule's filters.
func RuleMatches(schema meta.ObjectSchema, rule meta.AccessRule, row Stored) bool {
	for _, filter := range rule.Filters {
		value, field, ok := ruleValue(schema, filter.Field, row)
		if !ok {
			return false
		}
		if system, isSystem := systemColumns[filter.Field]; isSystem && system.kind == systemID {
			if text, isText := filter.Value.(string); isText {
				filter.Value = strings.ToUpper(text)
			}
		}
		if matched, err := MatchFilter(filter, value, field); err != nil || !matched {
			return false
		}
	}
	return true
}

// ruleValue is a record's value of a field an access rule can filter on:
// one of the object's stored fields, or the record's owner, id or times.
func ruleValue(schema meta.ObjectSchema, name string, row Stored) (any, meta.FieldDef, bool) {
	text := func(s *string) any {
		if s == nil {
			return nil
		}
		return *s
	}
	switch name {
	case "id":
		return row.ID, meta.FieldDef{Type: meta.TypeText}, true
	case "ownerId":
		return text(row.OwnerID), meta.FieldDef{Type: meta.TypeText}, true
	case "createdAt", "updatedAt":
		at := row.CreatedAt
		if name == "updatedAt" {
			at = row.UpdatedAt
		}
		if at == nil {
			return nil, meta.FieldDef{Type: meta.TypeDatetime}, true
		}
		return at.UTC().Format(meta.DateTimeLayout), meta.FieldDef{Type: meta.TypeDatetime}, true
	}
	field, ok := schema.Field(name)
	if !ok {
		return nil, meta.FieldDef{}, false
	}
	return row.Data[name], field, true
}
