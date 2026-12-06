package help

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
)

// Page is one help page.
type Page struct {
	ID        string
	Slug      string
	Title     string
	ParentID  *string
	Position  int
	Body      string
	AdminOnly bool
	// Source is the documentation file a shipped page came from, and
	// ShippedHash the version of it the page last matched. Both are empty
	// on a page administrators made.
	Source      string
	ShippedHash string
	UpdatedAt   *time.Time
	UpdatedBy   *string
}

// Edited is true once a shipped page's words differ from the version it
// came as.
func (p Page) Edited() bool {
	return p.Source != "" && Hash(p.Title, p.Body) != p.ShippedHash
}

// Base is where the page's relative links are read from.
func (p Page) Base() string { return BaseOf(p.Source, p.Slug) }

const columnList = `id, slug, title, parent_id, position, body, admin_only, source, shipped_hash, updated_at, updated_by`

func scan(row func(...any) error) (Page, error) {
	var (
		p                  Page
		id, parent, editor db.NullID
		source, hash       sql.NullString
		updated            db.NullTime
	)
	err := row(&id, &p.Slug, &p.Title, &parent, &p.Position, &p.Body, &p.AdminOnly, &source, &hash, &updated, &editor)
	p.ID, p.ParentID, p.Source, p.ShippedHash = id.ID, parent.Ptr(), source.String, hash.String
	p.UpdatedAt, p.UpdatedBy = updated.Ptr(), editor.Ptr()
	return p, err
}

// All is every page, in order within its parent.
func All(ctx context.Context, d *db.DB) ([]Page, error) {
	rows, err := d.Read.QueryContext(ctx, `SELECT `+columnList+` FROM help_pages
		WHERE deleted_at IS NULL ORDER BY position, title, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	pages := []Page{}
	for rows.Next() {
		p, err := scan(rows.Scan)
		if err != nil {
			return nil, err
		}
		pages = append(pages, p)
	}
	return pages, rows.Err()
}

// Tree puts pages in reading order: each page, then the pages under it.
// A page whose parent is missing comes at the top.
func Tree(pages []Page) []Page {
	ids := map[string]bool{}
	for _, p := range pages {
		ids[p.ID] = true
	}
	under := map[string][]Page{}
	for _, p := range pages {
		parent := ""
		if p.ParentID != nil && ids[*p.ParentID] {
			parent = *p.ParentID
		}
		under[parent] = append(under[parent], p)
	}
	out := make([]Page, 0, len(pages))
	var walk func(parent string)
	walk = func(parent string) {
		for _, p := range under[parent] {
			out = append(out, p)
			walk(p.ID)
		}
	}
	walk("")
	return out
}

func one(ctx context.Context, d *db.DB, where string, arg any) (*Page, error) {
	p, err := scan(d.Read.QueryRowContext(ctx, `SELECT `+columnList+` FROM help_pages
		WHERE deleted_at IS NULL AND `+where, arg).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// ByID is one page, or nil.
func ByID(ctx context.Context, d *db.DB, id string) (*Page, error) {
	if _, err := uuid.Parse(id); err != nil {
		return nil, nil
	}
	return one(ctx, d, "id = $1", d.ID(id))
}

// BySlug is the page at an address, or nil.
func BySlug(ctx context.Context, d *db.DB, slug string) (*Page, error) {
	return one(ctx, d, "slug = $1", slug)
}

var slugPattern = regexp.MustCompile(`^[a-z0-9]+(?:[-/][a-z0-9]+)*$`)

func fail(format string, args ...any) error {
	return api.Fail(http.StatusBadRequest, fmt.Sprintf(format, args...))
}

// check refuses a page that cannot be saved: no title, a bad or taken
// address, or a parent that is missing or sits under the page itself.
func check(ctx context.Context, d *db.DB, p Page) error {
	if strings.TrimSpace(p.Title) == "" {
		return fail("A page needs a title")
	}
	if !slugPattern.MatchString(p.Slug) {
		return fail("'%s' cannot be a page's address: use lowercase letters, numbers, dashes and slashes, such as volunteer-policy", p.Slug)
	}
	var owner db.NullID
	err := d.Read.QueryRowContext(ctx, `SELECT id FROM help_pages WHERE slug = $1`, p.Slug).Scan(&owner)
	if err == nil && owner.ID != p.ID {
		return api.Fail(http.StatusConflict, "Another page already uses the address '"+p.Slug+"'")
	}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if p.ParentID == nil {
		return nil
	}
	pages, err := All(ctx, d)
	if err != nil {
		return err
	}
	for at := p.ParentID; at != nil; {
		if *at == p.ID {
			return fail("A page cannot sit under itself or one of its own pages")
		}
		i := slices.IndexFunc(pages, func(q Page) bool { return q.ID == *at })
		if i < 0 {
			return fail("The page it goes under no longer exists")
		}
		at = pages[i].ParentID
	}
	return nil
}

// Save writes a page: a new one, without an id, goes last under its
// parent. Moving a page is Move's job; Save keeps its place.
func Save(ctx context.Context, d *db.DB, p *Page, by *string) error {
	p.Title, p.Slug = strings.TrimSpace(p.Title), strings.TrimSpace(p.Slug)
	if err := check(ctx, d, *p); err != nil {
		return err
	}
	now := time.Now()
	var editor any
	if by != nil {
		editor = d.ID(*by)
	}
	return inTx(ctx, d, func(tx *sql.Tx) error {
		if p.ID != "" {
			_, err := tx.ExecContext(ctx, `UPDATE help_pages SET slug = $1, title = $2, body = $3, admin_only = $4,
				updated_at = $5, updated_by = $6 WHERE id = $7`,
				p.Slug, p.Title, p.Body, p.AdminOnly, d.Time(now), editor, d.ID(p.ID))
			p.UpdatedAt, p.UpdatedBy = &now, by
			return err
		}
		last, err := siblingCount(ctx, tx, d, p.ParentID)
		if err != nil {
			return err
		}
		p.ID, p.Position, p.UpdatedAt, p.UpdatedBy = db.NewID(), last, &now, by
		return insert(ctx, tx, d, *p, editor, now)
	})
}

func insert(ctx context.Context, tx *sql.Tx, d *db.DB, p Page, editor any, now time.Time) error {
	var parent, source, hash any
	if p.ParentID != nil {
		parent = d.ID(*p.ParentID)
	}
	if p.Source != "" {
		source, hash = p.Source, p.ShippedHash
	}
	_, err := tx.ExecContext(ctx, `INSERT INTO help_pages (id, slug, title, parent_id, position, body, admin_only,
		source, shipped_hash, updated_by, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $11)`,
		d.ID(p.ID), p.Slug, p.Title, parent, p.Position, p.Body, p.AdminOnly, source, hash, editor, d.Time(now))
	return err
}

func siblingCount(ctx context.Context, tx *sql.Tx, d *db.DB, parent *string) (int, error) {
	var count int
	var err error
	if parent == nil {
		err = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM help_pages WHERE parent_id IS NULL AND deleted_at IS NULL`).Scan(&count)
	} else {
		err = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM help_pages WHERE parent_id = $1 AND deleted_at IS NULL`, d.ID(*parent)).Scan(&count)
	}
	return count, err
}

// Move puts a page under parent (nil for the top), at position among the
// pages already there, and numbers them all again.
func Move(ctx context.Context, d *db.DB, p *Page, parent *string, position int) error {
	moved := *p
	moved.ParentID = parent
	if err := check(ctx, d, moved); err != nil {
		return err
	}
	pages, err := All(ctx, d)
	if err != nil {
		return err
	}
	var siblings []string
	for _, q := range pages {
		if q.ID != p.ID && same(q.ParentID, parent) {
			siblings = append(siblings, q.ID)
		}
	}
	position = min(max(position, 0), len(siblings))
	siblings = slices.Insert(siblings, position, p.ID)
	err = inTx(ctx, d, func(tx *sql.Tx) error {
		var parentArg any
		if parent != nil {
			parentArg = d.ID(*parent)
		}
		if _, err := tx.ExecContext(ctx, `UPDATE help_pages SET parent_id = $1 WHERE id = $2`, parentArg, d.ID(p.ID)); err != nil {
			return err
		}
		for i, id := range siblings {
			if _, err := tx.ExecContext(ctx, `UPDATE help_pages SET position = $1 WHERE id = $2`, i, d.ID(id)); err != nil {
				return err
			}
		}
		return nil
	})
	if err == nil {
		p.ParentID, p.Position = parent, position
	}
	return err
}

func same(a, b *string) bool {
	return (a == nil && b == nil) || (a != nil && b != nil && *a == *b)
}

// Delete removes a page with no pages under it. A shipped page is only
// marked, so the next start does not bring it back.
func Delete(ctx context.Context, d *db.DB, p Page) error {
	var children int
	err := d.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM help_pages WHERE parent_id = $1 AND deleted_at IS NULL`,
		d.ID(p.ID)).Scan(&children)
	if err != nil {
		return err
	}
	if children > 0 {
		return api.Fail(http.StatusConflict, "Move or delete the pages under '"+p.Title+"' first")
	}
	if p.Source == "" {
		_, err = d.Write.ExecContext(ctx, `DELETE FROM help_pages WHERE id = $1`, d.ID(p.ID))
		return err
	}
	// Its address is freed for a new page.
	_, err = d.Write.ExecContext(ctx, `UPDATE help_pages SET deleted_at = $1, slug = $2 WHERE id = $3`,
		d.Time(time.Now()), "deleted/"+p.ID, d.ID(p.ID))
	return err
}

// Reset puts a shipped page's words back to the version this server came
// with; where it sits and who sees it stay as they are.
func Reset(ctx context.Context, d *db.DB, p *Page, shipped Shipped, by *string) error {
	now := time.Now()
	var editor any
	if by != nil {
		editor = d.ID(*by)
	}
	_, err := d.Write.ExecContext(ctx, `UPDATE help_pages SET title = $1, body = $2, shipped_hash = $3,
		updated_at = $4, updated_by = $5 WHERE id = $6`,
		shipped.Title, shipped.Body, shipped.Hash, d.Time(now), editor, d.ID(p.ID))
	if err == nil {
		p.Title, p.Body, p.ShippedHash, p.UpdatedAt, p.UpdatedBy = shipped.Title, shipped.Body, shipped.Hash, &now, by
	}
	return err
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

var nonWord = regexp.MustCompile(`[^a-z0-9]+`)
