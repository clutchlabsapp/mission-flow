package records

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/clutchlabsapp/mission-flow/server-go/internal/api"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/formula"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/sqlq"
)

// Validator checks a record before it is saved: types, required fields,
// uniqueness, references, then the administrator's rules. Each stage runs
// only when the one before found nothing, so messages stay relevant.
type Validator struct {
	Schema  meta.ObjectSchema
	Dialect Dialect
	DB      sqlq.Querier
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
		if field.IsComputed() || field.Type == meta.TypeAutoNumber {
			delete(values, field.APIName)
			continue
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
		if !field.Required || field.IsComputed() || field.Type == meta.TypeAutoNumber || failed[field.APIName] {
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

	if errs = v.runRules(values, user); len(errs) > 0 {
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
func (v Validator) runRules(values meta.Data, user formula.User) []api.FieldError {
	var errs []api.FieldError
	context := formula.Context{
		Fields:    formula.FieldContext(v.Schema, values),
		Variables: formula.UserVariables(user),
	}
	for _, rule := range v.Schema.ValidationRules {
		if !rule.Active {
			continue
		}
		result, err := formula.Evaluate(rule.Condition, context)
		switch {
		case err != nil:
			errs = append(errs, api.FieldError{Field: rule.ErrorField,
				Message: fmt.Sprintf("Validation rule '%s' could not be evaluated: %s", rule.Label, err)})
		case formula.Truthy(result):
			errs = append(errs, api.FieldError{Field: rule.ErrorField, Message: rule.ErrorMessage})
		}
	}
	return errs
}

func exists(ctx context.Context, q sqlq.Querier, query sqlq.Frag) (bool, error) {
	var one int
	err := query.QueryRow(ctx, q).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}
