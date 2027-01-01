package records

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/formula"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/sqlq"
)

// Write runs body in one transaction, so a record, its search entry and its
// logs land together or not at all. Several record writes can share one
// call, which is how a multi-record save stays all-or-nothing.
//
// The event feed reads a few seconds behind now, so an event committed
// later than that is stepped over. Nothing here can stop a slow write, but
// one that outruns the window is logged, because the remedy (a longer
// EVENT_LAG_SECONDS) is the operator's.
func (s *Service) Write(ctx context.Context, what string, body func(tx *db.Tx) error) error {
	started := time.Now()
	tx, err := s.DB.Write.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := body(tx); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	if elapsed := time.Since(started); s.Lag > 0 && elapsed > s.Lag && s.Log != nil {
		s.Log.Warn(fmt.Sprintf("A %s took %.1fs, longer than the %.0fs event lag window: its events may not "+
			"reach a consumer that polled during the write. Raise EVENT_LAG_SECONDS above the slowest write.",
			what, elapsed.Seconds(), s.Lag.Seconds()))
	}
	return nil
}

// writable is the part of the input the caller may edit; the rest is
// ignored, as a form would never have offered it. A relationship's Mirror
// is the server's to set, which it does whatever the caller may edit.
func (s *Service) writable(ctx context.Context, schema meta.ObjectSchema, input meta.Data) meta.Data {
	_, relationship := isRelationship(schema)
	kept := meta.Data{}
	for key, value := range input {
		if relationship && key == meta.RelationshipMirror {
			if mirroring(ctx) {
				kept[key] = value
			}
		} else if s.Caller.FieldAccess(schema.APIName, key) == meta.FieldEdit {
			kept[key] = value
		}
	}
	return kept
}

// Create saves a new record and returns it as the caller sees it. Only an
// administrator may give it an owner other than themselves.
func (s *Service) Create(ctx context.Context, schema meta.ObjectSchema, input meta.Data, ownerID *string) (Record, error) {
	return together(ctx, s, func(s *Service) (Record, error) {
		var id string
		err := s.Write(ctx, "create on "+schema.APIName, func(tx *db.Tx) error {
			var err error
			id, err = s.CreateIn(ctx, tx, schema, input, ownerID)
			return err
		})
		if err != nil {
			return Record{}, err
		}
		return s.Get(ctx, schema, id)
	})
}

// together makes a save and reading it back one action: were only the
// reading to fail, the caller would think nothing was saved and save again.
func together[T any](ctx context.Context, s *Service, action func(s *Service) (T, error)) (T, error) {
	var result T
	err := s.DB.InTx(ctx, func(d *db.DB) error {
		inside := *s
		inside.DB = d
		var err error
		result, err = action(&inside)
		return err
	})
	if err != nil {
		var none T
		return none, err
	}
	return result, nil
}

// CreateIn is Create inside a transaction the caller runs, returning the
// new record's id.
func (s *Service) CreateIn(ctx context.Context, tx sqlq.Querier, schema meta.ObjectSchema, input meta.Data, ownerID *string) (string, error) {
	if !s.Caller.Object(schema.APIName).Create {
		return "", api.Fail(http.StatusForbidden, "You cannot create "+schema.LabelPlural)
	}
	owner := s.Caller.UserID
	if ownerID != nil && s.Caller.IsAdmin {
		if err := s.requireUser(ctx, tx, *ownerID); err != nil {
			return "", err
		}
		owner = strings.ToUpper(*ownerID)
	}
	validator, err := s.validator(ctx, tx, schema)
	if err != nil {
		return "", err
	}
	values, err := validator.Validate(ctx, s.writable(ctx, schema, input), nil, "", s.user())
	if err != nil {
		return "", err
	}
	if values, err = s.beforeSave(ctx, validator, schema, "", nil, values); err != nil {
		return "", err
	}
	if err := s.checkRelationship(ctx, tx, schema, "", values); err != nil {
		return "", err
	}
	if err := ApplyAutoNumbers(ctx, tx, schema, values); err != nil {
		return "", err
	}
	sealed, err := s.Cipher.SealRecord(values, schema)
	if err != nil {
		return "", err
	}
	encoded := jsonMarshal(sealed)
	id := db.NewID()
	now := s.DB.Flavor.Time(time.Now())
	caller := s.DB.Flavor.ID(s.Caller.UserID)
	if _, err := tx.ExecContext(ctx, `INSERT INTO records
		(id, object_api_name, data, owner_id, created_by, updated_by, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $5, $6, $6)`,
		s.DB.Flavor.ID(id), schema.APIName, encoded, s.DB.Flavor.ID(owner), caller, now); err != nil {
		return "", err
	}
	if err := (SearchIndex{Flavor: s.DB.Flavor}).Record(ctx, tx, id, schema, values); err != nil {
		return "", err
	}
	if err := s.log(tx, schema).Record(ctx, &Change{Kind: Created, Object: schema.APIName, RecordID: id,
		Actor: s.Caller.Actor(), OwnerID: &owner, Data: values}); err != nil {
		return "", err
	}
	if err := s.childChanged(ctx, tx, schema, nil, values); err != nil {
		return "", err
	}
	return id, s.mirrorSaved(ctx, tx, schema, id, values, nil)
}

// Update changes the fields given and leaves the rest. An administrator or
// a modifyAll holder may also reassign the record.
func (s *Service) Update(ctx context.Context, schema meta.ObjectSchema, id string, input meta.Data, ownerID *string) (Record, error) {
	return together(ctx, s, func(s *Service) (Record, error) {
		err := s.Write(ctx, "save on "+schema.APIName, func(tx *db.Tx) error {
			return s.UpdateIn(ctx, tx, schema, id, input, ownerID)
		})
		if err != nil {
			return Record{}, err
		}
		return s.Get(ctx, schema, id)
	})
}

// errChanged refuses a save made from a copy of a record that someone has
// saved since.
var errChanged = api.Fail(http.StatusConflict, "Someone else changed this record since you opened it")

// UpdateSince is Update for a caller that opened the record when it was last
// saved at loaded: if it has been saved since, nothing is written.
func (s *Service) UpdateSince(ctx context.Context, schema meta.ObjectSchema, id string, loaded time.Time, input meta.Data, ownerID *string) (Record, error) {
	return together(ctx, s, func(s *Service) (Record, error) {
		err := s.Write(ctx, "save on "+schema.APIName, func(tx *db.Tx) error {
			// On Postgres the row is locked first, so a second save waits
			// for this one and then sees it; SQLite writes one at a time.
			if s.DB.Flavor == db.Postgres && validID(id) {
				if _, err := tx.ExecContext(ctx, `SELECT 1 FROM records WHERE id = $1 FOR UPDATE`, s.DB.Flavor.ID(id)); err != nil {
					return err
				}
			}
			row, err := s.load(ctx, tx, schema, id)
			if err != nil {
				return err
			}
			if !CanEdit(s.Caller, schema, row) {
				return api.Fail(http.StatusForbidden, "You cannot edit this record")
			}
			if row.UpdatedAt == nil || !row.UpdatedAt.Equal(loaded) {
				return errChanged
			}
			return s.UpdateIn(ctx, tx, schema, id, input, ownerID)
		})
		if err != nil {
			return Record{}, err
		}
		return s.Get(ctx, schema, id)
	})
}

// UpdateIn is Update inside a transaction the caller runs.
func (s *Service) UpdateIn(ctx context.Context, tx sqlq.Querier, schema meta.ObjectSchema, id string, input meta.Data, ownerID *string) error {
	row, err := s.load(ctx, tx, schema, id)
	if err != nil {
		return err
	}
	if !CanEdit(s.Caller, schema, row) {
		return api.Fail(http.StatusForbidden, "You cannot edit this record")
	}
	before := s.Cipher.OpenRecord(row.Data, schema)
	validator, err := s.validator(ctx, tx, schema)
	if err != nil {
		return err
	}
	after, err := validator.Validate(ctx, s.writable(ctx, schema, input), before, row.ID, s.user())
	if err != nil {
		return err
	}
	if after, err = s.beforeSave(ctx, validator, schema, row.ID, before, after); err != nil {
		return err
	}
	if err := s.checkRelationship(ctx, tx, schema, row.ID, after); err != nil {
		return err
	}
	owner := row.OwnerID
	if ownerID != nil && (s.Caller.IsAdmin || s.Caller.Object(schema.APIName).ModifyAll) {
		if err := s.requireUser(ctx, tx, *ownerID); err != nil {
			return err
		}
		moved := strings.ToUpper(*ownerID)
		owner = &moved
	}
	change := NewUpdate(schema.APIName, row.ID, s.Caller.Actor(), owner, row.OwnerID, before, after)
	if change == nil {
		return nil // nothing changed, so nothing is written or logged
	}
	sealed, err := s.Cipher.SealRecord(after, schema)
	if err != nil {
		return err
	}
	encoded := jsonMarshal(sealed)
	ownerArg := s.DB.Flavor.OptionalID(owner)
	if _, err := tx.ExecContext(ctx, `UPDATE records SET data = $1, owner_id = $2, updated_by = $3, updated_at = $4
		WHERE id = $5`, encoded, ownerArg, s.DB.Flavor.ID(s.Caller.UserID),
		s.DB.Flavor.Time(time.Now()), s.DB.Flavor.ID(row.ID)); err != nil {
		return err
	}
	if err := (SearchIndex{Flavor: s.DB.Flavor}).Record(ctx, tx, row.ID, schema, after); err != nil {
		return err
	}
	if err := s.log(tx, schema).Record(ctx, change); err != nil {
		return err
	}
	if err := s.childChanged(ctx, tx, schema, before, after); err != nil {
		return err
	}
	return s.mirrorSaved(ctx, tx, schema, row.ID, after, ChangedKeys(before, after))
}

// BeforeSave sees a record about to be saved: its values before (nil when
// new) and after. It returns the values to change, which are checked again
// like any input, or an error that stops the save.
type BeforeSave func(ctx context.Context, caller *auth.Context, schema meta.ObjectSchema, recordID string,
	before, after meta.Data) (meta.Data, error)

// beforeSave runs the hook, if any, and checks what it changed.
func (s *Service) beforeSave(ctx context.Context, validator Validator, schema meta.ObjectSchema, recordID string,
	before, after meta.Data) (meta.Data, error) {
	if s.BeforeSave == nil {
		return after, nil
	}
	changes, err := s.BeforeSave(ctx, s.Caller, schema, recordID, before, after)
	if err != nil || len(changes) == 0 {
		return after, err
	}
	if recordID == "" {
		// A new record is checked whole, so defaults do not undo what the
		// first check settled.
		merged := meta.Data{}
		for key, value := range after {
			merged[key] = value
		}
		for key, value := range changes {
			merged[key] = value
		}
		return validator.Validate(ctx, merged, nil, "", s.user())
	}
	return validator.Validate(ctx, changes, after, recordID, s.user())
}

func (s *Service) log(tx sqlq.Querier, schema meta.ObjectSchema) ChangeLog {
	return ChangeLog{DB: tx, Flavor: s.DB.Flavor, Cipher: s.Cipher, Schema: schema}
}

// requireUser refuses an owner who is not an active user.
func (s *Service) requireUser(ctx context.Context, q sqlq.Querier, id string) error {
	ownerField := "ownerId"
	refuse := api.ValidationFailure{Errors: []api.FieldError{{Field: &ownerField, Message: "Owner must be an active user"}}}
	if !validID(id) {
		return refuse
	}
	found, err := exists(ctx, q, sqlq.Text("SELECT 1 FROM users WHERE id = ? AND is_active = ?", s.DB.Flavor.ID(id), true))
	if err != nil {
		return err
	}
	if !found {
		return refuse
	}
	return nil
}

// validator checks writes to schema inside tx. It loads the other objects
// only when a rule reads through a lookup.
func (s *Service) validator(ctx context.Context, tx sqlq.Querier, schema meta.ObjectSchema) (Validator, error) {
	v := Validator{Schema: schema, Dialect: s.dialect(), DB: tx, Cipher: s.Cipher, Caller: s.Caller}
	for _, rule := range schema.ValidationRules {
		if rule.Active && len(formula.SourceRelationshipPaths(rule.Condition)) > 0 {
			schemas, err := s.Schemas(ctx)
			if err != nil {
				return Validator{}, err
			}
			v.Schemas = schemas
			break
		}
	}
	return v, nil
}
