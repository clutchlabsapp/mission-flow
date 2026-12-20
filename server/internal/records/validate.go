package records

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/cipher"
	"github.com/clutchlabsapp/mission-flow/server/internal/formula"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/sqlq"
)

// Validator checks a record before it is saved: types, required fields,
// uniqueness, references, then the administrator's rules. Each stage runs
// only when the one before found nothing, so messages stay relevant.
type Validator struct {
	Schema  meta.ObjectSchema
	Dialect Dialect
	DB      sqlq.Querier
	// Schemas and Cipher let rules read related records. Needed only when
	// a rule reads through a lookup.
	Schemas map[string]meta.ObjectSchema
	Cipher  *cipher.Cipher
	// Caller, when set, is who is saving. A rule reading anything hidden
	// from them blocks the save without its own message, which would tell
	// them something about values they cannot see. Nil shows every message.
	Caller *auth.Context
}

// Validate returns the values to store. existing is the stored record when
// updating, where fields not in input are left as they are; recordID is
// empty when creating.
func (v Validator) Validate(ctx context.Context, input, existing meta.Data, recordID string, user formula.User) (meta.Data, error) {
	creating := recordID == ""
	values := meta.Data{}
	for key, value := range existing {
		values[key] = value
	}
	var errs []api.FieldError
	failed := map[string]bool{}

	for _, field := range v.Schema.Fields {
		if field.IsComputed() {
			delete(values, field.APIName)
			continue
		}
		if field.SetBySystem() {
			// A new record has nothing to count yet, so its counts and
			// totals start at 0 rather than blank.
			if creating && field.Rollup != nil && (field.Rollup.Function == meta.AggCount || field.Rollup.Function == meta.AggSum) {
				values[field.APIName] = 0.0
			}
			continue // input can't set it; an update keeps the stored value
		}
		value, provided := input[field.APIName]
		if !provided {
			if !creating {
				continue // untouched on update
			}
			value = field.DefaultValue
		}
		coerced, problem := Coerce(value, field)
		if problem != nil {
			errs = append(errs, *problem)
			failed[field.APIName] = true
			continue
		}
		values[field.APIName] = coerced
	}

	// On update this catches a required field being cleared; on create, one
	// never given. A field already wrong is not also called missing.
	for _, field := range v.Schema.Fields {
		if !field.Required || field.IsComputed() || field.SetBySystem() || failed[field.APIName] {
			continue
		}
		if meta.IsBlank(values[field.APIName]) {
			_, touched := input[field.APIName]
			if creating || touched {
				name := field.APIName
				errs = append(errs, api.FieldError{Field: &name, Message: field.Label + " is required"})
			}
		}
	}
	if len(errs) > 0 {
		return nil, api.ValidationFailure{Errors: errs}
	}

	for _, check := range []func(context.Context, meta.Data, string) ([]api.FieldError, error){v.checkUnique, v.checkReferences} {
		found, err := check(ctx, values, recordID)
		if err != nil {
			return nil, err
		}
		errs = append(errs, found...)
	}
	if len(errs) > 0 {
		return nil, api.ValidationFailure{Errors: errs}
	}

	errs, err := v.runRules(ctx, values, user)
	if err != nil {
		return nil, err
	}
	if len(errs) > 0 {
		return nil, api.ValidationFailure{Errors: errs}
	}
	return values, nil
}

// checkUnique is one indexed lookup per unique field.
func (v Validator) checkUnique(ctx context.Context, values meta.Data, recordID string) ([]api.FieldError, error) {
	var errs []api.FieldError
	for _, field := range v.Schema.Fields {
		value := values[field.APIName]
		if !field.Unique || field.Encrypted || meta.IsBlank(value) {
			continue
		}
		lhs, err := v.Dialect.Text(field.APIName)
		if err != nil {
			return nil, err
		}
		query := sqlq.Q("SELECT 1 FROM records WHERE object_api_name = ", sqlq.Arg(v.Schema.APIName),
			" AND deleted_at IS NULL AND ", lhs, " = ", sqlq.Arg(meta.DisplayString(value)))
		if recordID != "" {
			query = sqlq.Q(query, " AND id <> ", sqlq.Arg(v.Dialect.Flavor.ID(recordID)))
		}
		taken, err := exists(ctx, v.DB, sqlq.Q(query, " LIMIT 1"))
		if err != nil {
			return nil, err
		}
		if taken {
			name := field.APIName
			errs = append(errs, api.FieldError{Field: &name, Message: fmt.Sprintf(
				"%s must be unique; '%s' is already used", field.Label, meta.DisplayString(value))})
		}
	}
	return errs, nil
}

// checkReferences makes sure each lookup points at a live record of the
// right object. One in the recycle bin does not count.
func (v Validator) checkReferences(ctx context.Context, values meta.Data, _ string) ([]api.FieldError, error) {
	var errs []api.FieldError
	for _, field := range v.Schema.ReferenceFields() {
		id, ok := values[field.APIName].(string)
		if !ok || id == "" || field.ReferenceTo == nil {
			continue
		}
		found, err := exists(ctx, v.DB, sqlq.Text(
			"SELECT 1 FROM records WHERE id = ? AND object_api_name = ? AND deleted_at IS NULL",
			v.Dialect.Flavor.ID(id), *field.ReferenceTo))
		if err != nil {
			return nil, err
		}
		if !found {
			name := field.APIName
			errs = append(errs, api.FieldError{Field: &name, Message: field.Label + " points to a record that does not exist"})
		}
	}
	return errs, nil
}

// runRules blocks the save for each active rule whose condition is true. A
// rule that cannot be worked out blocks it too, saying so.
func (v Validator) runRules(ctx context.Context, values meta.Data, user formula.User) ([]api.FieldError, error) {
	var errs []api.FieldError
	fields, unseen, err := v.ruleFields(ctx, values)
	if err != nil {
		return nil, err
	}
	context := formula.Context{Fields: fields, Variables: formula.UserVariables(user)}
	for _, rule := range v.Schema.ValidationRules {
		if !rule.Active {
			continue
		}
		result, err := formula.Evaluate(rule.Condition, context)
		switch {
		case (err != nil || formula.Truthy(result)) && (v.readsHidden(rule) || readsUnseen(rule, unseen)):
			errs = append(errs, api.FieldError{Field: rule.ErrorField, Message: HiddenRuleMessage})
		case err != nil:
			errs = append(errs, api.FieldError{Field: rule.ErrorField,
				Message: fmt.Sprintf("Validation rule '%s' could not be evaluated: %s", rule.Label, err)})
		case formula.Truthy(result):
			errs = append(errs, api.FieldError{Field: rule.ErrorField, Message: rule.ErrorMessage})
		}
	}
	return errs, nil
}

// HiddenRuleMessage is what someone is told when a rule that reads data
// hidden from them blocks their save.
const HiddenRuleMessage = "This record cannot be saved because of a validation rule that reads data you cannot see. Ask an administrator."

// readsHidden is whether the rule reads a field hidden from the caller, or
// reads through a lookup into an object they cannot read. Rules are worked
// out with full access, so their verdict on such data is not the caller's to
// learn; a rule that cannot be read is treated as hidden.
func (v Validator) readsHidden(rule meta.ValidationRule) bool {
	if v.Caller == nil || v.Caller.IsAdmin {
		return false
	}
	expr, err := formula.Parse(rule.Condition)
	if err != nil {
		return true
	}
	for name := range formula.Identifiers(expr) {
		if strings.HasPrefix(name, "$") {
			continue // $User and the like are the caller's own
		}
		current := v.Schema
		segments := strings.Split(name, ".")
		for i, segment := range segments {
			if v.Caller.FieldAccess(current.APIName, segment) == meta.FieldHidden {
				return true
			}
			if i == len(segments)-1 {
				break
			}
			field, ok := current.Field(segment)
			if !ok || field.ReferenceTo == nil {
				return true
			}
			next, ok := v.Schemas[*field.ReferenceTo]
			if !ok || !v.Caller.Object(next.APIName).Read {
				return true
			}
			current = next
		}
	}
	return false
}

// readsUnseen is whether the rule read through a linked record the person
// saving may not see, such as another owner's record of a private object.
func readsUnseen(rule meta.ValidationRule, unseen map[string]bool) bool {
	for _, path := range formula.SourceRelationshipPaths(rule.Condition) {
		if unseen[path] {
			return true
		}
	}
	return false
}

// ruleFields is the record's values plus whatever the active rules read
// through lookups. Related records are read with full access, so a rule
// holds the same for everyone: a value hidden from the person saving
// would otherwise read as blank and quietly let them past it. unseen are
// the lookup paths that passed through a record the caller may not see.
func (v Validator) ruleFields(ctx context.Context, values meta.Data) (map[string]any, map[string]bool, error) {
	fields := formula.FieldContext(v.Schema, values)
	seen := map[string]bool{}
	var paths []string
	for _, rule := range v.Schema.ValidationRules {
		if !rule.Active {
			continue
		}
		for _, path := range formula.SourceRelationshipPaths(rule.Condition) {
			if !seen[path] {
				seen[path] = true
				paths = append(paths, path)
			}
		}
	}
	if len(paths) == 0 {
		return fields, nil, nil
	}
	if v.Schemas == nil {
		return nil, nil, errors.New("validation rules read related records but no schemas were given")
	}
	const self = "record"
	unseen := map[string]bool{}
	resolver := Resolver{DB: v.DB, Flavor: v.Dialect.Flavor, Cipher: v.Cipher,
		Caller: &auth.Context{IsAdmin: true}, Schemas: v.Schemas, Unseen: unseen}
	if v.Caller != nil && !v.Caller.IsAdmin {
		resolver.Viewer = v.Caller
	}
	related, err := resolver.Resolve(ctx, paths, v.Schema, []Stored{{ID: self, Data: values}})
	if err != nil {
		return nil, nil, err
	}
	for _, path := range paths {
		fields[path] = related[self][path]
	}
	return fields, unseen, nil
}

func exists(ctx context.Context, q sqlq.Querier, query sqlq.Frag) (bool, error) {
	var one int
	err := query.QueryRow(ctx, q).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}
