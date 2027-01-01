package records

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/files"
	"github.com/clutchlabsapp/mission-flow/server/internal/filestore"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/must"
	"github.com/clutchlabsapp/mission-flow/server/internal/sqlq"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// AttachmentRole is why a file is on a record.
type AttachmentRole string

const (
	// RoleAttachment hangs off the record, listed on its page.
	RoleAttachment AttachmentRole = "attachment"
	// RoleInline is referred to from inside the record's own content, so
	// removing it breaks something; it is listed apart.
	RoleInline AttachmentRole = "inline"
)

// Attachment is one file on one record, as the record's page lists it.
type Attachment struct {
	ID             string         `json:"id"`
	FileID         string         `json:"fileId"`
	Filename       string         `json:"filename"`
	ContentType    string         `json:"contentType"`
	Size           int64          `json:"size"`
	Role           AttachmentRole `json:"role"`
	AttachedBy     *string        `json:"attachedBy,omitempty"`
	AttachedByName *string        `json:"attachedByName,omitempty"`
	CreatedAt      *api.Time      `json:"createdAt,omitempty"`
	// AttachedElsewhere is how many other records hold the same file, so
	// removing it from this one is an informed choice.
	AttachedElsewhere int `json:"attachedElsewhere"`
}

// StoredFile is uploaded bytes. Files are kept in the database so they
// travel with a backup, and stored once per content hash, so nothing about
// who uploaded one or why belongs here: that is on the attachment.
type StoredFile struct {
	ID          string
	SHA256      string
	Bytes       []byte
	ContentType string
	Size        int64
	// Filename is the name it was first uploaded under.
	Filename string
	// Store holds the bytes: the database, or a store outside it.
	Store  string
	Sealed bool
}

// Upload is a file arriving for a record.
type Upload struct {
	Bytes    []byte
	Filename string
	// DeclaredType is the browser's guess, used only for plain text.
	DeclaredType string
	Role         AttachmentRole
}

// Attached is what an upload did, for the audit log.
type Attached struct {
	Attachment Attachment
	SHA256     string
	// Deduplicated is true when the bytes were already stored, on this
	// record or another, so nothing new was kept.
	Deduplicated bool
}

// Attach stores a file and puts it on a record the caller may edit. The file
// and its link are one transaction: a file with no attachment would be an
// orphan nobody can read or delete. The same file twice on one record is
// one attachment.
//
// The bytes go to the file store first, outside the transaction, since a
// store outside the database can take a while.
func (s *Service) Attach(ctx context.Context, schema meta.ObjectSchema, recordID string, upload Upload) (Attached, error) {
	if len(upload.Bytes) == 0 {
		return Attached{}, api.Fail(http.StatusBadRequest, "The file is empty")
	}
	limit, err := store.FileLimit(ctx, s.DB)
	if err != nil {
		return Attached{}, err
	}
	if len(upload.Bytes) > limit {
		return Attached{}, FileTooBig(limit)
	}
	if _, err := s.editable(ctx, s.DB.Read, schema, recordID); err != nil {
		return Attached{}, err
	}
	placed, err := s.placeFile(ctx, upload)
	if err != nil {
		return Attached{}, err
	}
	attached, err := together(ctx, s, func(s *Service) (Attached, error) { return s.attach(ctx, schema, recordID, upload, placed) })
	if err != nil {
		s.unplace(ctx, placed, files.Digest(upload.Bytes))
	}
	return attached, err
}

// FileTooBig refuses a file over the largest allowed, in bytes.
func FileTooBig(limit int) error {
	return api.Fail(http.StatusRequestEntityTooLarge, fmt.Sprintf("A file must be under %d MB", limit>>20))
}

// NoteSkippedFile leaves a comment on a record the caller may edit, saying
// a file meant for it was too big to keep. size is 0 when nobody knows it.
func (s *Service) NoteSkippedFile(ctx context.Context, schema meta.ObjectSchema, recordID, filename string, size int64, limit int) error {
	if _, err := s.editable(ctx, s.DB.Read, schema, recordID); err != nil {
		return err
	}
	// A name can't pass for a mention of a record.
	name := strings.ReplaceAll(files.SafeName(filename), "@[", "[")
	how := ""
	if size > 0 {
		how = fmt.Sprintf(" (%.1f MB)", float64(size)/(1<<20))
	}
	_, err := s.PostComment(ctx, schema, recordID, fmt.Sprintf("%s%s was not saved: it is over the %d MB a file can be.", name, how, limit>>20))
	return err
}

func (s *Service) attach(ctx context.Context, schema meta.ObjectSchema, recordID string, upload Upload, placed filestore.Placed) (Attached, error) {
	if upload.Role == "" {
		upload.Role = RoleAttachment
	}
	var result Attached
	var fileID string
	err := s.Write(ctx, "file upload", func(tx *db.Tx) error {
		row, err := s.editable(ctx, tx, schema, recordID)
		if err != nil {
			return err
		}
		file, fresh, err := s.storeFile(ctx, tx, upload, placed)
		if err != nil {
			return err
		}
		fileID, result.SHA256, result.Deduplicated = file.ID, file.SHA256, !fresh
		linked, err := s.link(ctx, tx, schema, row.ID, file.ID, upload.Role)
		if err != nil || !linked {
			return err
		}
		return s.fileEvent(ctx, tx, "fileAttached", schema, row, file)
	})
	if err != nil {
		return Attached{}, err
	}
	listed, err := s.Attachments(ctx, schema, recordID)
	if err != nil {
		return Attached{}, err
	}
	for _, attachment := range listed {
		if attachment.FileID == fileID {
			result.Attachment = attachment
			return result, nil
		}
	}
	return Attached{}, errors.New("the file was stored but could not be read back")
}

// Detach takes a file off a record the caller may edit. The bytes go when
// the last link to them does, so no file is kept alive by nothing.
func (s *Service) Detach(ctx context.Context, schema meta.ObjectSchema, recordID, attachmentID string) (StoredFile, error) {
	var file StoredFile
	err := s.Write(ctx, "file removal", func(tx *db.Tx) error {
		if !validID(recordID) || !validID(attachmentID) {
			return errAttachmentNotFound
		}
		var fileID db.NullID
		err := tx.QueryRowContext(ctx, `SELECT file_id FROM file_links WHERE id = $1 AND object_api_name = $2 AND record_id = $3`,
			s.DB.Flavor.ID(attachmentID), schema.APIName, s.DB.Flavor.ID(recordID)).Scan(&fileID)
		if errors.Is(err, sql.ErrNoRows) {
			return errAttachmentNotFound
		}
		if err != nil {
			return err
		}
		row, err := s.editable(ctx, tx, schema, recordID)
		if err != nil {
			return err
		}
		if file, err = s.fileByID(ctx, tx, fileID.ID, false); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM file_links WHERE id = $1`, s.DB.Flavor.ID(attachmentID)); err != nil {
			return err
		}
		if err := deleteUnusedFiles(ctx, tx, s.DB.Flavor, s.Files, []string{fileID.ID}); err != nil {
			return err
		}
		return s.fileEvent(ctx, tx, "fileDetached", schema, row, file)
	})
	return file, err
}

var errAttachmentNotFound = api.Fail(http.StatusNotFound, "Attachment not found")
var errFileNotFound = api.Fail(http.StatusNotFound, "File not found")

// Attachments lists a visible record's files in the order they were added.
func (s *Service) Attachments(ctx context.Context, schema meta.ObjectSchema, recordID string) ([]Attachment, error) {
	if err := s.requireRead(schema); err != nil {
		return nil, err
	}
	row, err := s.load(ctx, s.DB.Read, schema, recordID)
	if err != nil {
		return nil, err
	}
	if !Visible(s.Caller, schema, row) {
		return nil, errNotFound
	}
	list, err := db.List(ctx, s.DB.Read, scanAttachment, `SELECT a.id, a.file_id, f.filename, f.content_type, f.size, a.role, a.created_by, a.created_at,
		(SELECT COUNT(*) FROM file_links o WHERE o.file_id = a.file_id AND o.record_id IS NOT NULL) - 1
		FROM file_links a JOIN files f ON f.id = a.file_id
		WHERE a.object_api_name = $1 AND a.record_id = $2
		ORDER BY a.position, a.created_at`, schema.APIName, s.DB.Flavor.ID(row.ID))
	if err != nil {
		return nil, err
	}
	if err := nameUsers(ctx, s, list, func(a *Attachment) (*string, **string) { return a.AttachedBy, &a.AttachedByName }); err != nil {
		return nil, err
	}
	return list, nil
}

func scanAttachment(scan db.Scan) (Attachment, error) {
	var (
		a              Attachment
		id, fileID, by db.NullID
		at             db.NullTime
	)
	err := scan(&id, &fileID, &a.Filename, &a.ContentType, &a.Size, &a.Role, &by, &at, &a.AttachedElsewhere)
	a.ID, a.FileID, a.AttachedBy, a.CreatedAt = id.ID, fileID.ID, by.Ptr(), api.TimeOf(at.Ptr())
	return a, err
}

// File reads a file the caller may see. A file is not its own permission:
// it is readable because a live record it is on is. One on nothing is an
// upload that never landed, readable only by an administrator. Anything
// else is "not found", so the answer gives nothing away.
func (s *Service) File(ctx context.Context, fileID string) (StoredFile, error) {
	if !validID(fileID) {
		return StoredFile{}, errFileNotFound
	}
	if !s.Caller.IsAdmin {
		readable, err := s.fileReadable(ctx, fileID)
		if err != nil {
			return StoredFile{}, err
		}
		if !readable {
			return StoredFile{}, errFileNotFound
		}
	}
	file, err := s.fileByID(ctx, s.DB.Read, fileID, true)
	if err != nil {
		return StoredFile{}, err
	}
	file.Bytes, err = s.Files.Read(ctx, filestore.Row{SHA256: file.SHA256, Store: file.Store, Sealed: file.Sealed, Bytes: file.Bytes})
	return file, err
}

func (s *Service) fileReadable(ctx context.Context, fileID string) (bool, error) {
	schemas, err := s.Schemas(ctx)
	if err != nil {
		return false, err
	}
	rows, err := s.DB.Read.QueryContext(ctx, `SELECT r.id, r.object_api_name, r.owner_id, r.created_at, r.updated_at, r.data
		FROM file_links a JOIN records r ON r.id = a.record_id AND r.object_api_name = a.object_api_name
		WHERE a.file_id = $1 AND r.deleted_at IS NULL`, s.DB.Flavor.ID(fileID))
	if err != nil {
		return false, err
	}
	defer rows.Close()
	for rows.Next() {
		row, err := scanStored(rows.Scan)
		if err != nil {
			return false, err
		}
		schema, known := schemas[row.Object]
		if known && s.Caller.Object(row.Object).Read && Visible(s.Caller, schema, row) {
			return true, nil
		}
	}
	return false, rows.Err()
}

func (s *Service) fileByID(ctx context.Context, q sqlq.Querier, id string, withBytes bool) (StoredFile, error) {
	columns := "id, sha256, content_type, size, filename, store, sealed"
	if withBytes {
		columns += ", bytes"
	}
	var file StoredFile
	var fileID db.NullID
	var where sql.NullString
	targets := []any{&fileID, &file.SHA256, &file.ContentType, &file.Size, &file.Filename, &where, &file.Sealed}
	if withBytes {
		targets = append(targets, &file.Bytes)
	}
	err := q.QueryRowContext(ctx, "SELECT "+columns+" FROM files WHERE id = $1", s.DB.Flavor.ID(id)).Scan(targets...)
	if errors.Is(err, sql.ErrNoRows) {
		return StoredFile{}, errFileNotFound
	}
	file.ID, file.Store = fileID.ID, where.String
	return file, err
}

// editable loads a live record the caller may change.
func (s *Service) editable(ctx context.Context, q sqlq.Querier, schema meta.ObjectSchema, recordID string) (Stored, error) {
	row, err := s.load(ctx, q, schema, recordID)
	if err != nil {
		return Stored{}, err
	}
	if !s.Caller.Object(schema.APIName).Read || !Visible(s.Caller, schema, row) {
		return Stored{}, errNotFound
	}
	if !CanEdit(s.Caller, schema, row) {
		return Stored{}, api.Fail(http.StatusForbidden, "You cannot change this record")
	}
	return row, nil
}

// placeFile puts new bytes in the chosen file store before their row is
// written, unless the same bytes are kept already.
func (s *Service) placeFile(ctx context.Context, upload Upload) (filestore.Placed, error) {
	digest := files.Digest(upload.Bytes)
	var count int
	if err := s.DB.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM files WHERE sha256 = $1`, digest).Scan(&count); err != nil {
		return filestore.Placed{}, err
	}
	return s.Files.Place(ctx, digest, files.ContentType(upload.Bytes, upload.Filename, upload.DeclaredType), upload.Bytes, count > 0)
}

// unplace takes back bytes placed in a store for a row that was never
// written.
func (s *Service) unplace(ctx context.Context, placed filestore.Placed, digest string) {
	if placed.Store == filestore.Database {
		return
	}
	// Bytes another row kept in the meantime stay.
	_ = s.Files.RemoveUnlisted(ctx, s.DB, placed, digest)
}

// storeFile keeps the bytes, or finds them already kept. Two uploads of the
// same bytes at once both land on the one row.
func (s *Service) storeFile(ctx context.Context, tx *db.Tx, upload Upload, placed filestore.Placed) (StoredFile, bool, error) {
	digest := files.Digest(upload.Bytes)
	result, err := tx.ExecContext(ctx, `INSERT INTO files (id, sha256, bytes, content_type, size, filename, uploaded_by, created_at, store, sealed)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10) ON CONFLICT (sha256) DO NOTHING`,
		s.DB.Flavor.ID(db.NewID()), digest, placed.Bytes,
		files.ContentType(upload.Bytes, upload.Filename, upload.DeclaredType),
		len(upload.Bytes), files.SafeName(upload.Filename), s.DB.Flavor.ID(s.Caller.UserID), s.DB.Flavor.Time(time.Now()),
		nullable(placed.Store), placed.Sealed)
	if err != nil {
		return StoredFile{}, false, err
	}
	inserted := must.Get(result.RowsAffected()) // both drivers know it already
	var id db.NullID
	if err := tx.QueryRowContext(ctx, `SELECT id FROM files WHERE sha256 = $1`, digest).Scan(&id); err != nil {
		return StoredFile{}, false, err
	}
	file, err := s.fileByID(ctx, tx, id.ID, false)
	return file, inserted > 0, err
}

// link puts the file on the record, last in its list; false when it was
// already there.
func (s *Service) link(ctx context.Context, tx *db.Tx, schema meta.ObjectSchema, recordID, fileID string, role AttachmentRole) (bool, error) {
	var count, existing int
	err := tx.QueryRowContext(ctx, `SELECT COUNT(*), COUNT(CASE WHEN file_id = $3 THEN 1 END)
		FROM file_links WHERE object_api_name = $1 AND record_id = $2`,
		schema.APIName, s.DB.Flavor.ID(recordID), s.DB.Flavor.ID(fileID)).Scan(&count, &existing)
	if err != nil || existing > 0 {
		return false, err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO file_links (id, file_id, object_api_name, record_id, role, position, created_by, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		s.DB.Flavor.ID(db.NewID()), s.DB.Flavor.ID(fileID), schema.APIName, s.DB.Flavor.ID(recordID),
		string(role), count, s.DB.Flavor.ID(s.Caller.UserID), s.DB.Flavor.Time(time.Now()))
	return err == nil, err
}

// fileEvent tells the event feed a file came or went. It names the file,
// never its bytes.
func (s *Service) fileEvent(ctx context.Context, tx *db.Tx, kind string, schema meta.ObjectSchema, row Stored, file StoredFile) error {
	data := jsonMarshal(map[string]any{
		"filename": file.Filename, "contentType": file.ContentType, "size": file.Size,
		"sha256": file.SHA256, "fileId": file.ID,
	})
	actor := s.Caller.Actor()
	actorID := s.DB.Flavor.OptionalID(actor.ID)
	ownerID := s.DB.Flavor.OptionalID(row.OwnerID)
	_, err := tx.ExecContext(ctx, `INSERT INTO events
		(occurred_at, object_api_name, type, record_id, actor_kind, actor_id, owner_id, data, via_plugin)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		s.DB.Flavor.Time(time.Now()), schema.APIName, kind, s.DB.Flavor.ID(row.ID),
		string(actor.Kind), actorID, ownerID, data, actor.Via)
	return err
}

// deleteUnusedFiles removes those of the files no attachment points at,
// and their bytes from the store that holds them. A store that can't
// delete them stops it all, so the caller's transaction keeps the file.
func deleteUnusedFiles(ctx context.Context, q sqlq.Querier, flavor db.Flavor, stores *filestore.Files, ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	args := make([]sqlq.Frag, len(ids))
	for i, id := range ids {
		args[i] = sqlq.Arg(flavor.ID(id))
	}
	unused := sqlq.Q("id IN (", sqlq.Join(", ", args),
		") AND NOT EXISTS (SELECT 1 FROM file_links WHERE file_links.file_id = files.id)")
	elsewhere, err := sqlq.List(ctx, q, func(scan db.Scan) (filestore.Row, error) {
		var row filestore.Row
		var where sql.NullString
		err := scan(&row.SHA256, &where)
		row.Store = where.String
		return row, err
	}, sqlq.Q("SELECT sha256, store FROM files WHERE store IS NOT NULL AND ", unused))
	if err != nil {
		return err
	}
	if _, err := sqlq.Q("DELETE FROM files WHERE ", unused).Exec(ctx, q); err != nil {
		return err
	}
	return stores.Remove(ctx, elsewhere)
}

// nullable is NULL for an empty string.
func nullable(value string) any {
	if value == "" {
		return nil
	}
	return value
}
