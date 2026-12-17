package forms

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/sqlq"
)

const columnList = `id, name, slug, definition, is_active, created_by, created_at, updated_at, entry_profiles`

func scan(row func(...any) error) (Form, error) {
	var (
		f                Form
		id, createdBy    db.NullID
		definition       []byte
		profiles         []byte
		created, updated db.NullTime
	)
	if err := row(&id, &f.Name, &f.Slug, &definition, &f.IsActive, &createdBy, &created, &updated, &profiles); err != nil {
		return f, err
	}
	f.ID, f.CreatedBy = id.ID, createdBy.Ptr()
	f.CreatedAt, f.UpdatedAt = created.Ptr(), updated.Ptr()
	if err := json.Unmarshal(definition, &f.Definition); err != nil {
		return f, err
	}
	f.EntryProfiles = []string{}
	if err := json.Unmarshal(profiles, &f.EntryProfiles); err != nil {
		return f, err
	}
	Normalize(&f.Definition)
	return f, nil
}

func one(ctx context.Context, d *db.DB, where string, arg any) (*Form, error) {
	f, err := scan(d.Read.QueryRowContext(ctx, `SELECT `+columnList+` FROM forms WHERE `+where, arg).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &f, nil
}

// List is every form, by name.
func List(ctx context.Context, d *db.DB) ([]Form, error) {
	rows, err := d.Read.QueryContext(ctx, `SELECT `+columnList+` FROM forms ORDER BY name, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Form{}
	for rows.Next() {
		f, err := scan(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

// ByID is one form, or nil.
func ByID(ctx context.Context, d *db.DB, id string) (*Form, error) {
	if _, err := uuid.Parse(id); err != nil {
		return nil, nil
	}
	return one(ctx, d, "id = $1", d.ID(id))
}

// BySlug is the form at a link, or nil.
func BySlug(ctx context.Context, d *db.DB, slug string) (*Form, error) {
	return one(ctx, d, "slug = $1", slug)
}

// SlugTaken is true when another form already uses the link.
func SlugTaken(ctx context.Context, d *db.DB, slug, exceptID string) (bool, error) {
	f, err := BySlug(ctx, d, slug)
	return f != nil && f.ID != exceptID, err
}

// Save inserts a form without an id, giving it one, or updates one with.
// Anything in also runs on the same transaction, after the form is written,
// such as rewriting its entries for a change of encryption.
func Save(ctx context.Context, d *db.DB, f *Form, also ...func(*sql.Tx) error) error {
	Normalize(&f.Definition)
	definition, err := json.Marshal(f.Definition)
	if err != nil {
		return err
	}
	if f.EntryProfiles == nil {
		f.EntryProfiles = []string{}
	}
	profiles, err := json.Marshal(f.EntryProfiles)
	if err != nil {
		return err
	}
	now := time.Now()
	inserting := f.ID == ""
	var createdBy any
	if inserting {
		if f.CreatedBy != nil {
			createdBy = d.ID(*f.CreatedBy)
		}
		f.ID, f.CreatedAt = db.NewID(), &now
	}
	err = inTx(ctx, d, func(tx *sql.Tx) error {
		var err error
		if inserting {
			_, err = tx.ExecContext(ctx, `INSERT INTO forms (`+columnList+`)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $7, $8)`,
				d.ID(f.ID), f.Name, f.Slug, string(definition), f.IsActive, createdBy, d.Time(now), string(profiles))
		} else {
			_, err = tx.ExecContext(ctx, `UPDATE forms SET name = $1, slug = $2, definition = $3,
				is_active = $4, updated_at = $5, entry_profiles = $7 WHERE id = $6`,
				f.Name, f.Slug, string(definition), f.IsActive, d.Time(now), d.ID(f.ID), string(profiles))
		}
		for _, step := range also {
			if err == nil {
				err = step(tx)
			}
		}
		return err
	})
	if err == nil {
		f.UpdatedAt = &now
	}
	return err
}

// Delete removes a form and every entry it collected, in one go.
func Delete(ctx context.Context, d *db.DB, id string) error {
	tx, err := d.Write.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, statement := range []string{`DELETE FROM form_entries WHERE form_id = $1`, `DELETE FROM forms WHERE id = $1`} {
		if _, err := tx.ExecContext(ctx, statement, d.ID(id)); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// EntryCounts is how many entries each form holds, by form id.
func EntryCounts(ctx context.Context, d *db.DB) (map[string]int, error) {
	rows, err := d.Read.QueryContext(ctx, `SELECT form_id, COUNT(*) FROM form_entries GROUP BY form_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	counts := map[string]int{}
	for rows.Next() {
		var id db.NullID
		var count int
		if err := rows.Scan(&id, &count); err != nil {
			return nil, err
		}
		counts[id.ID] = count
	}
	return counts, rows.Err()
}

// Entry is one filled-in form.
type Entry struct {
	ID          string     `json:"id"`
	FormID      string     `json:"formId"`
	Status      string     `json:"status"`
	Data        meta.Data  `json:"data"`
	SubmittedAt time.Time  `json:"-"`
	UpdatedAt   *time.Time `json:"-"`
	UpdatedBy   *string    `json:"updatedBy,omitempty"`
}

const entryColumns = `id, form_id, status, data, submitted_at, updated_at, updated_by`

func scanEntry(row func(...any) error) (Entry, error) {
	var (
		e                   Entry
		id, formID, updater db.NullID
		data                []byte
		submitted, updated  db.NullTime
	)
	if err := row(&id, &formID, &e.Status, &data, &submitted, &updated, &updater); err != nil {
		return e, err
	}
	e.ID, e.FormID, e.UpdatedBy = id.ID, formID.ID, updater.Ptr()
	e.SubmittedAt, e.UpdatedAt = submitted.Time, updated.Ptr()
	return e, json.Unmarshal(data, &e.Data)
}

// EntryQuery is one page of a form's entries, newest first.
type EntryQuery struct {
	Status   string
	Page     int
	PageSize int
}

// Entries is a page of a form's entries and how many match in all.
func Entries(ctx context.Context, d *db.DB, formID string, q EntryQuery) ([]Entry, int, error) {
	where := sqlq.Text("form_id = ?", d.ID(formID))
	if q.Status != "" {
		where = sqlq.Q(where, sqlq.Text(" AND status = ?", q.Status))
	}
	var total int
	if err := sqlq.Q("SELECT COUNT(*) FROM form_entries WHERE ", where).QueryRow(ctx, d.Read).Scan(&total); err != nil {
		return nil, 0, err
	}
	size := min(max(q.PageSize, 1), 500)
	page := max(q.Page, 1)
	rows, err := sqlq.Q("SELECT "+entryColumns+" FROM form_entries WHERE ", where,
		" ORDER BY submitted_at DESC, id LIMIT ", sqlq.Arg(size), " OFFSET ", sqlq.Arg((page-1)*size)).Query(ctx, d.Read)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []Entry{}
	for rows.Next() {
		e, err := scanEntry(rows.Scan)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, e)
	}
	return out, total, rows.Err()
}

// AllEntries is every entry of a form, newest first, for a view of them;
// a form with more than MaxReportEntries is refused rather than reported
// on in part.
func AllEntries(ctx context.Context, d *db.DB, formID string) ([]Entry, error) {
	var total int
	if err := sqlq.Text("SELECT COUNT(*) FROM form_entries WHERE form_id = ?", d.ID(formID)).QueryRow(ctx, d.Read).Scan(&total); err != nil {
		return nil, err
	}
	if total > MaxReportEntries {
		return nil, api.Fail(http.StatusBadRequest, fmt.Sprintf(
			"This form has %d entries; a view can read at most %d. Delete old entries to report on it.", total, MaxReportEntries))
	}
	rows, err := sqlq.Text("SELECT "+entryColumns+" FROM form_entries WHERE form_id = ? ORDER BY submitted_at DESC, id",
		d.ID(formID)).Query(ctx, d.Read)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Entry, 0, total)
	for rows.Next() {
		e, err := scanEntry(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// EntryByID is one of a form's entries, or nil.
func EntryByID(ctx context.Context, d *db.DB, formID, id string) (*Entry, error) {
	if _, err := uuid.Parse(id); err != nil {
		return nil, nil
	}
	e, err := scanEntry(d.Read.QueryRowContext(ctx, `SELECT `+entryColumns+` FROM form_entries
		WHERE id = $1 AND form_id = $2`, d.ID(id), d.ID(formID)).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &e, nil
}

// Submit saves a new entry with the form's first status, and tells the
// change feed, in one transaction.
func Submit(ctx context.Context, d *db.DB, form Form, data meta.Data) (Entry, error) {
	entry := Entry{ID: db.NewID(), FormID: form.ID, Status: form.Definition.Statuses[0], Data: data, SubmittedAt: time.Now()}
	encoded, err := json.Marshal(data)
	if err != nil {
		return entry, err
	}
	err = inTx(ctx, d, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `INSERT INTO form_entries (id, form_id, status, data, submitted_at)
			VALUES ($1, $2, $3, $4, $5)`, d.ID(entry.ID), d.ID(form.ID), entry.Status, string(encoded), d.Time(entry.SubmittedAt)); err != nil {
			return err
		}
		return feed(ctx, tx, d, created, form, entry, auth.Actor{Kind: auth.ActorGuest}, nil)
	})
	return entry, err
}

// SetStatus moves an entry to another of its form's statuses. Moving it to
// the status it has already changes nothing and logs nothing.
func SetStatus(ctx context.Context, d *db.DB, form Form, entry *Entry, status string, actor auth.Actor) error {
	if entry.Status == status {
		return nil
	}
	prior := meta.Data{"status": entry.Status}
	now := time.Now()
	return inTx(ctx, d, func(tx *sql.Tx) error {
		var by any
		if actor.ID != nil {
			by = d.ID(*actor.ID)
		}
		if _, err := tx.ExecContext(ctx, `UPDATE form_entries SET status = $1, updated_at = $2, updated_by = $3 WHERE id = $4`,
			status, d.Time(now), by, d.ID(entry.ID)); err != nil {
			return err
		}
		entry.Status, entry.UpdatedAt, entry.UpdatedBy = status, &now, actor.ID
		return feed(ctx, tx, d, updated, form, *entry, actor, prior)
	})
}

// DeleteEntry removes an entry for good.
func DeleteEntry(ctx context.Context, d *db.DB, form Form, entry Entry, actor auth.Actor) error {
	return inTx(ctx, d, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `DELETE FROM form_entries WHERE id = $1`, d.ID(entry.ID)); err != nil {
			return err
		}
		return feed(ctx, tx, d, deleted, form, entry, actor, nil)
	})
}

func inTx(ctx context.Context, d *db.DB, body func(*sql.Tx) error) error {
	tx, err := d.Write.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := body(tx); err != nil {
		return err
	}
	return tx.Commit()
}
