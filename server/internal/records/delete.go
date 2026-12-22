package records

import (
	"context"
	"fmt"
	"net/http"
	"sort"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/must"
	"github.com/clutchlabsapp/mission-flow/server/internal/sqlq"
)

// Delete moves a record to the recycle bin, applying each lookup's delete
// rule to the records that point at it, all in one transaction: a
// restrict anywhere down the tree undoes the cascades made before it.
func (s *Service) Delete(ctx context.Context, schema meta.ObjectSchema, id string) error {
	return s.Write(ctx, "delete on "+schema.APIName, func(tx *db.Tx) error {
		return s.DeleteIn(ctx, tx, schema, id)
	})
}

// DeleteIn is Delete inside a transaction the caller runs.
func (s *Service) DeleteIn(ctx context.Context, tx sqlq.Querier, schema meta.ObjectSchema, id string) error {
	row, err := s.load(ctx, tx, schema, id)
	if err != nil {
		return err
	}
	if !CanDelete(s.Caller, schema, row.OwnerID) {
		return api.Fail(http.StatusForbidden, "You cannot delete this record")
	}
	schemas, err := s.Schemas(ctx)
	if err != nil {
		return err
	}
	// The batch is the deleted record's own id, so the recycle bin can tell
	// it from the children that went with it, and restore them together.
	d := deletion{s: s, tx: tx, batch: row.ID, at: time.Now(), schemas: schemas}
	return d.remove(ctx, schema, row)
}

type deletion struct {
	s       *Service
	tx      sqlq.Querier
	batch   string
	at      time.Time
	schemas map[string]meta.ObjectSchema
}

// remove marks one record deleted before following what points at it, so
// a lookup cycle ends rather than loops: deleted records are not found
// again. Attached files stay; the record may come back.
func (d deletion) remove(ctx context.Context, schema meta.ObjectSchema, row Stored) error {
	flavor := d.s.DB.Flavor
	if _, err := d.tx.ExecContext(ctx, `UPDATE records SET deleted_at = $1, delete_batch = $2, updated_by = $3 WHERE id = $4`,
		flavor.Time(d.at), flavor.ID(d.batch), flavor.ID(d.s.Caller.UserID), flavor.ID(row.ID)); err != nil {
		return err
	}
	if err := (SearchIndex{Flavor: flavor}).Remove(ctx, d.tx, row.ID); err != nil {
		return err
	}
	data := d.s.Cipher.OpenRecord(row.Data, schema)
	if err := d.s.log(d.tx, schema).Record(ctx, &Change{Kind: Deleted, Object: schema.APIName, RecordID: row.ID,
		Actor: d.actor(), OwnerID: row.OwnerID, Data: data}); err != nil {
		return err
	}
	if err := d.followLookups(ctx, schema, row.ID); err != nil {
		return err
	}
	// After the children, so a parent going in the same delete is already
	// gone and isn't recounted for nothing.
	return d.s.childChanged(ctx, d.tx, schema, data, nil)
}

// actor is the caller; every record a delete touches is logged as theirs,
// so an integration sees the cascade rather than losing track of children.
func (d deletion) actor() auth.Actor { return d.s.Caller.Actor() }

func (d deletion) followLookups(ctx context.Context, parent meta.ObjectSchema, id string) error {
	names := make([]string, 0, len(d.schemas))
	for name := range d.schemas {
		names = append(names, name)
	}
	sort.Strings(names)
	dialect := d.s.dialect()
	for _, name := range names {
		child := d.schemas[name]
		for _, field := range child.ReferenceFields() {
			if field.ReferenceTo == nil || *field.ReferenceTo != parent.APIName {
				continue
			}
			lookup, err := dialect.Text(field.APIName)
			if err != nil {
				return err
			}
			where := sqlq.Q("object_api_name = ", sqlq.Arg(child.APIName), " AND deleted_at IS NULL AND ", lookup, " = ", sqlq.Arg(id))
			children, err := queryStored(ctx, d.tx, sqlq.Q("SELECT "+storedColumns+" FROM records WHERE ", where, " ORDER BY id"))
			if err != nil {
				return err
			}
			if len(children) == 0 {
				continue
			}
			rule := meta.DeleteSetNull
			if field.DeleteConstraint != nil {
				rule = *field.DeleteConstraint
			}
			switch rule {
			case meta.DeleteRestrict:
				return api.Fail(http.StatusConflict, fmt.Sprintf(
					"Cannot delete: %d %s still reference this record", len(children), child.LabelPlural))
			case meta.DeleteCascade:
				for _, row := range children {
					if err := d.remove(ctx, child, row); err != nil {
						return err
					}
				}
			default:
				if err := d.clear(ctx, child, field, where, children); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// clear empties the lookup on every child, logging each as an update.
func (d deletion) clear(ctx context.Context, child meta.ObjectSchema, field meta.FieldDef, where sqlq.Frag, children []Stored) error {
	// followLookups has already refused a name that can't go into SQL.
	without := must.Get(d.s.dialect().WithoutKey(field.APIName))
	if _, err := sqlq.Q("UPDATE records SET data = ", without, ", updated_at = ", sqlq.Arg(d.s.DB.Flavor.Time(d.at)),
		" WHERE ", where).Exec(ctx, d.tx); err != nil {
		return err
	}
	for _, row := range children {
		before := d.s.Cipher.OpenRecord(row.Data, child)
		after := meta.Data{}
		for key, value := range before {
			if key != field.APIName {
				after[key] = value
			}
		}
		change := NewUpdate(child.APIName, row.ID, d.actor(), row.OwnerID, row.OwnerID, before, after)
		if err := d.s.log(d.tx, child).Record(ctx, change); err != nil {
			return err
		}
		if err := d.s.childChanged(ctx, d.tx, child, before, after); err != nil {
			return err
		}
	}
	return nil
}
