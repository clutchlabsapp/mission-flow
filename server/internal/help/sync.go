package help

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/db"
)

// Synced counts what Sync did.
type Synced struct {
	// Added are shipped pages new to this database; on the first start,
	// every page.
	Added int
	// Followed are unedited pages brought up to a newer shipped version.
	Followed int
}

// Sync brings the documentation the server shipped with into the help
// pages. New pages are added under their parents. A page nobody edited
// takes the shipped version's words; an edited page keeps its own, and
// shows that a newer version came. Pages administrators deleted stay
// deleted.
func Sync(ctx context.Context, d *db.DB, shipped []Shipped) (Synced, error) {
	var done Synced
	type known struct {
		id, hash        string
		edited, deleted bool
	}
	bySource := map[string]known{}
	slugs := map[string]bool{}
	rows, err := d.Read.QueryContext(ctx, `SELECT id, slug, title, body, source, shipped_hash, deleted_at FROM help_pages`)
	if err != nil {
		return done, err
	}
	for rows.Next() {
		var id db.NullID
		var slug, title, body string
		var source, hash sql.NullString
		var deleted db.NullTime
		if err := rows.Scan(&id, &slug, &title, &body, &source, &hash, &deleted); err != nil {
			rows.Close()
			return done, err
		}
		slugs[slug] = true
		if source.Valid {
			bySource[source.String] = known{id.ID, hash.String, Hash(title, body) != hash.String, deleted.Valid}
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return done, err
	}
	now := time.Now()
	err = inTx(ctx, d, func(tx *sql.Tx) error {
		for _, s := range shipped {
			page, found := bySource[s.Source]
			if found {
				if page.edited || page.hash == s.Hash {
					continue
				}
				// Deleted pages are followed too, so one restored by hand is current.
				if _, err := tx.ExecContext(ctx, `UPDATE help_pages SET title = $1, body = $2, shipped_hash = $3,
					updated_at = $4 WHERE id = $5`, s.Title, s.Body, s.Hash, d.Time(now), d.ID(page.id)); err != nil {
					return err
				}
				done.Followed++
				continue
			}
			p := Page{ID: db.NewID(), Slug: freeSlug(s.Slug, slugs), Title: s.Title, Body: s.Body, Position: s.Position,
				AdminOnly: s.AdminOnly, Source: s.Source, ShippedHash: s.Hash}
			// Under a deleted parent, it goes at the top instead.
			if parent, ok := bySource[s.Parent]; ok && s.Parent != "" && !parent.deleted {
				p.ParentID = &parent.id
			}
			if err := insert(ctx, tx, d, p, nil, now); err != nil {
				return err
			}
			slugs[p.Slug] = true
			bySource[s.Source] = known{id: p.ID, hash: s.Hash}
			done.Added++
		}
		return nil
	})
	return done, err
}

// freeSlug is slug, or slug-2, slug-3 and on when an administrator's page
// already has it.
func freeSlug(slug string, taken map[string]bool) string {
	candidate := slug
	for n := 2; taken[candidate]; n++ {
		candidate = fmt.Sprintf("%s-%d", slug, n)
	}
	return candidate
}
