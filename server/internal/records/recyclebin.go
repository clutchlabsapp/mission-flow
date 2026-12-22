package records

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/sqlq"
)

// BinEntry is one delete in the recycle bin: the record someone deleted,
// with a count of what its lookups took along.
type BinEntry struct {
	ID          string `json:"id"`
	Object      string `json:"objectApiName"`
	ObjectLabel string `json:"objectLabel"`
	// Name is empty when the caller could not have read it on the record.
	Name       string    `json:"name"`
	NameHidden bool      `json:"nameHidden,omitempty"`
	DeletedAt  *api.Time `json:"deletedAt,omitempty"`
	DeletedBy  *string   `json:"deletedBy,omitempty"`
	// DeletedByName is who deleted it: the last to change the row.
	DeletedByName *string `json:"deletedByName,omitempty"`
	AlsoDeleted   int     `json:"alsoDeleted"`
}

// BinPage is a page of the recycle bin, newest delete first.
type BinPage struct {
	Entries  []BinEntry `json:"entries"`
	Total    int        `json:"total"`
	Page     int        `json:"page"`
	PageSize int        `json:"pageSize"`
}

// MaxBinPageSize caps a recycle bin page.
const MaxBinPageSize = 200

func (s *Service) requireAdmin() error {
	if !s.Caller.Can(meta.AdminData) {
		return api.Fail(http.StatusForbidden, "The recycle bin needs the "+meta.AdminData.Label()+" admin permission type")
	}
	return nil
}

// RecycleBin lists deletes, not rows. A record taken by a cascade never
// shows alone: restoring it would put a child back under a parent still in
// the bin. An empty object lists every object.
func (s *Service) RecycleBin(ctx context.Context, object string, page, pageSize int) (BinPage, error) {
	if err := s.requireAdmin(); err != nil {
		return BinPage{}, err
	}
	if pageSize <= 0 {
		pageSize = 50
	}
	page, pageSize = max(page, 1), min(pageSize, MaxBinPageSize)
	where := sqlq.Text("deleted_at IS NOT NULL AND delete_batch = id")
	if object != "" {
		where = sqlq.Q(where, " AND object_api_name = ", sqlq.Arg(object))
	}
	result := BinPage{Entries: []BinEntry{}, Page: page, PageSize: pageSize}
	if err := sqlq.Q("SELECT COUNT(*) FROM records WHERE ", where).QueryRow(ctx, s.DB.Read).Scan(&result.Total); err != nil {
		return BinPage{}, err
	}
	schemas, err := s.Schemas(ctx)
	if err != nil {
		return BinPage{}, err
	}
	rows, err := sqlq.Q(`SELECT id, object_api_name, owner_id, data, deleted_at, updated_by,
		(SELECT COUNT(*) FROM records kin WHERE kin.delete_batch = records.delete_batch AND kin.id <> records.id)
		FROM records WHERE `, where, ` ORDER BY deleted_at DESC, id LIMIT `, sqlq.Arg(pageSize),
		` OFFSET `, sqlq.Arg((page-1)*pageSize)).Query(ctx, s.DB.Read)
	if err != nil {
		return BinPage{}, err
	}
	defer rows.Close()
	people := map[string]bool{}
	for rows.Next() {
		var (
			e       BinEntry
			id, by  db.NullID
			owner   db.NullID
			encoded []byte
			at      db.NullTime
		)
		if err := rows.Scan(&id, &e.Object, &owner, &encoded, &at, &by, &e.AlsoDeleted); err != nil {
			return BinPage{}, err
		}
		e.ID, e.DeletedAt, e.DeletedBy, e.ObjectLabel = id.ID, api.TimeOf(at.Ptr()), by.Ptr(), e.Object
		if schema, ok := schemas[e.Object]; ok {
			var data meta.Data
			if err := json.Unmarshal(encoded, &data); err != nil {
				return BinPage{}, err
			}
			data = s.Cipher.OpenRecord(data, schema)
			e.ObjectLabel = schema.Label
			// The bin is Setup's, but what a record says is still the
			// record's: its name shows only to who could have read it.
			if s.Caller.Object(e.Object).Read && Visible(s.Caller, schema, Stored{ID: e.ID, Object: e.Object, OwnerID: owner.Ptr(), Data: data}) {
				e.Name = binName(s.visibleData(schema, data), schema)
			} else {
				e.NameHidden = true
			}
		}
		if e.DeletedBy != nil {
			people[*e.DeletedBy] = true
		}
		result.Entries = append(result.Entries, e)
	}
	if err := rows.Err(); err != nil {
		return BinPage{}, err
	}
	names, err := s.userNames(ctx, people)
	if err != nil {
		return BinPage{}, err
	}
	for i, e := range result.Entries {
		if e.DeletedBy != nil {
			if name, ok := names[*e.DeletedBy]; ok {
				result.Entries[i].DeletedByName = &name
			}
		}
	}
	return result, nil
}

// binName is what to call a deleted record. A formula name works from a
// live record, which this no longer is, so the stored fields search uses
// stand in: the first two that hold something.
func binName(data meta.Data, schema meta.ObjectSchema) string {
	if field, ok := schema.Field(schema.NameField); ok && !field.IsComputed() {
		return meta.DisplayString(data[field.APIName])
	}
	var parts []string
	for _, field := range schema.SearchableFields() {
		if len(parts) == 2 {
			break
		}
		if text := meta.DisplayString(data[field.APIName]); text != "" {
			parts = append(parts, text)
		}
	}
	return strings.Join(parts, " ")
}

// Restore puts a delete back: the record and all it took along, searchable
// again, each logged as created. It refuses when a unique value has since
// been taken by another record, rather than leave two holding it.
func (s *Service) Restore(ctx context.Context, batch string) (int, error) {
	if err := s.requireAdmin(); err != nil {
		return 0, err
	}
	count := 0
	err := s.Write(ctx, "restore", func(tx *sql.Tx) error {
		rows, err := s.batch(ctx, tx, batch)
		if err != nil {
			return err
		}
		if len(rows) == 0 {
			return api.Fail(http.StatusNotFound, "Nothing to restore")
		}
		if _, err := tx.ExecContext(ctx, `UPDATE records SET deleted_at = NULL, delete_batch = NULL WHERE delete_batch = $1`,
			s.DB.Flavor.ID(batch)); err != nil {
			return err
		}
		schemas, err := s.Schemas(ctx)
		if err != nil {
			return err
		}
		restored := make([]meta.Data, len(rows))
		for i, row := range rows {
			schema, ok := schemas[row.Object]
			if !ok {
				continue
			}
			data := s.Cipher.OpenRecord(row.Data, schema)
			restored[i] = data
			validator := Validator{Schema: schema, Dialect: s.dialect(), DB: tx}
			clashes, err := validator.checkUnique(ctx, data, row.ID)
			if err != nil {
				return err
			}
			if len(clashes) > 0 {
				return api.Fail(http.StatusConflict, "Cannot restore: "+clashes[0].Message)
			}
			if err := (SearchIndex{Flavor: s.DB.Flavor}).Record(ctx, tx, row.ID, schema, data); err != nil {
				return err
			}
			if err := (ChangeLog{DB: tx, Flavor: s.DB.Flavor, Cipher: s.Cipher, Schema: schema}).Record(ctx, &Change{
				Kind: Created, Object: row.Object, RecordID: row.ID, Actor: s.Caller.Actor(), OwnerID: row.OwnerID, Data: data,
			}); err != nil {
				return err
			}
		}
		// Once every record is back: the parents they count towards, and
		// their own roll-ups, which missed whatever changed meanwhile.
		for i, row := range rows {
			schema, ok := schemas[row.Object]
			if !ok {
				continue
			}
			if err := s.childChanged(ctx, tx, schema, nil, restored[i]); err != nil {
				return err
			}
			if err := s.Recount(ctx, tx, schema, row.ID); err != nil {
				return err
			}
		}
		count = len(rows)
		return nil
	})
	return count, err
}

// Purge finishes a delete for good: the records, their search entries,
// their comments and the mentions of them, and their files where nothing
// else holds them. Events and field history stay, as the audit trail.
func (s *Service) Purge(ctx context.Context, batch string) (int, error) {
	if err := s.requireAdmin(); err != nil {
		return 0, err
	}
	count := 0
	err := s.Write(ctx, "purge", func(tx *sql.Tx) error {
		rows, err := s.batch(ctx, tx, batch)
		if err != nil {
			return err
		}
		if len(rows) == 0 {
			return api.Fail(http.StatusNotFound, "Nothing to purge")
		}
		ids := make([]string, len(rows))
		args := make([]sqlq.Frag, len(rows))
		for i, row := range rows {
			ids[i], args[i] = row.ID, sqlq.Arg(s.DB.Flavor.ID(row.ID))
		}
		in := sqlq.Q("(", sqlq.Join(", ", args), ")")
		files, err := s.attachedFiles(ctx, tx, in)
		if err != nil {
			return err
		}
		if _, err := sqlq.Q("DELETE FROM file_links WHERE record_id IN ", in).Exec(ctx, tx); err != nil {
			return err
		}
		if err := deleteUnusedFiles(ctx, tx, s.DB.Flavor, files); err != nil {
			return err
		}
		if err := removeComments(ctx, tx, sqlq.Q("record_id IN ", in)); err != nil {
			return err
		}
		if _, err := sqlq.Q("DELETE FROM comment_mentions WHERE record_id IN ", in).Exec(ctx, tx); err != nil {
			return err
		}
		if err := (SearchIndex{Flavor: s.DB.Flavor}).Remove(ctx, tx, ids...); err != nil {
			return err
		}
		if _, err := sqlq.Q("DELETE FROM records WHERE id IN ", in).Exec(ctx, tx); err != nil {
			return err
		}
		count = len(rows)
		return nil
	})
	return count, err
}

// batch reads the deleted records of one delete, still sealed.
func (s *Service) batch(ctx context.Context, q sqlq.Querier, batch string) ([]Stored, error) {
	if !validID(batch) {
		return nil, nil
	}
	return queryStored(ctx, q, sqlq.Q("SELECT ", storedColumns,
		" FROM records WHERE delete_batch = ", sqlq.Arg(s.DB.Flavor.ID(batch)), " AND deleted_at IS NOT NULL"))
}

func (s *Service) attachedFiles(ctx context.Context, q sqlq.Querier, in sqlq.Frag) ([]string, error) {
	rows, err := sqlq.Q("SELECT DISTINCT file_id FROM file_links WHERE record_id IN ", in).Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id db.NullID
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id.ID)
	}
	return ids, rows.Err()
}

// EraseObject deletes every record of an object for good, deleted ones too,
// with what hangs off them: attachments (and files nothing else uses),
// comments, mentions, field history, events and search entries. For an
// object that is itself being erased; nothing can bring the records back.
func EraseObject(ctx context.Context, q sqlq.Querier, flavor db.Flavor, objectAPIName string) (int, error) {
	object := sqlq.Arg(objectAPIName)
	rows, err := sqlq.Q("SELECT DISTINCT file_id FROM file_links WHERE object_api_name = ", object).Query(ctx, q)
	if err != nil {
		return 0, err
	}
	var files []string
	for rows.Next() {
		var id db.NullID
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return 0, err
		}
		files = append(files, id.ID)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}
	steps := []sqlq.Frag{
		sqlq.Q("DELETE FROM file_links WHERE object_api_name = ", object),
		sqlq.Q("DELETE FROM comment_mentions WHERE object_api_name = ", object),
		sqlq.Q("DELETE FROM field_history WHERE object_api_name = ", object),
		sqlq.Q("DELETE FROM events WHERE object_api_name = ", object),
	}
	for _, step := range steps {
		if _, err := step.Exec(ctx, q); err != nil {
			return 0, err
		}
	}
	if err := deleteUnusedFiles(ctx, q, flavor, files); err != nil {
		return 0, err
	}
	if err := removeComments(ctx, q, sqlq.Q("object_api_name = ", object)); err != nil {
		return 0, err
	}
	if flavor == db.SQLite {
		if _, err := sqlq.Q("DELETE FROM "+SearchTable+" WHERE object_api_name = ", object).Exec(ctx, q); err != nil {
			return 0, err
		}
	}
	result, err := sqlq.Q("DELETE FROM records WHERE object_api_name = ", object).Exec(ctx, q)
	if err != nil {
		return 0, err
	}
	n, err := result.RowsAffected()
	return int(n), err
}
