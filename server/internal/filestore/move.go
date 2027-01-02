package filestore

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
)

// moveBatch is the most files one run of the move job takes.
const moveBatch = 20

// Waiting is how many files are kept somewhere other than where the move
// job would put them, by store ("" is the database).
func Waiting(ctx context.Context, f *Files) (map[string]int, error) {
	choice, err := Saved(ctx, f.DB)
	if err != nil {
		return nil, err
	}
	query, args := movable(choice)
	rows, err := f.DB.Read.QueryContext(ctx, `SELECT COALESCE(store, ''), COUNT(*) FROM files WHERE `+query+` GROUP BY COALESCE(store, '')`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	counts := map[string]int{}
	for rows.Next() {
		var store string
		var n int
		if err := rows.Scan(&store, &n); err != nil {
			return nil, err
		}
		counts[store] = n
	}
	return counts, rows.Err()
}

// movable picks the files the move job takes: every file kept anywhere
// but the chosen store, and those in it sealed otherwise than chosen, so a
// change to encrypting re-saves them all.
func movable(choice Choice) (string, []any) {
	if choice.Store == Database {
		return `store IS NOT NULL`, nil
	}
	return `(COALESCE(store, '') <> $1 OR sealed <> $2)`, []any{choice.Store, choice.Encrypt}
}

// Move takes a batch of files to the chosen store, for the move job. Each
// file is copied, its row changed, then the old copy deleted. A file
// already in the chosen store but sealed otherwise is saved over itself. A store that
// fails stops the run; the next run starts again where this one stopped.
func (f *Files) Move(ctx context.Context, log *slog.Logger) error {
	if f == nil || f.DB == nil {
		return nil
	}
	choice, err := Saved(ctx, f.DB)
	if err != nil {
		return err
	}
	query, args := movable(choice)
	rows, err := f.DB.Read.QueryContext(ctx, `SELECT id, sha256, COALESCE(store, ''), sealed, bytes, content_type FROM files WHERE `+query+
		fmt.Sprintf(` ORDER BY created_at LIMIT %d`, moveBatch), args...)
	if err != nil {
		return err
	}
	type file struct {
		id, contentType string
		row             Row
	}
	var batch []file
	for rows.Next() {
		var one file
		if err := rows.Scan(&one.id, &one.row.SHA256, &one.row.Store, &one.row.Sealed, &one.row.Bytes, &one.contentType); err != nil {
			rows.Close()
			return err
		}
		batch = append(batch, one)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	moved := 0
	for _, one := range batch {
		if err := ctx.Err(); err != nil {
			return err
		}
		data, err := f.Read(ctx, one.row)
		if err != nil {
			log.Warn("a file couldn't be read to move it", "file", one.id, "store", one.row.Store, "error", err)
			continue
		}
		placed := Placed{Bytes: data}
		if choice.Store != Database {
			if placed, err = f.put(ctx, choice, one.row.SHA256, one.contentType, data); err != nil {
				return fmt.Errorf("moving files stopped: %w", err)
			}
		}
		result, err := f.DB.Write.ExecContext(ctx, `UPDATE files SET store = $1, sealed = $2, bytes = $3
			WHERE id = $4 AND COALESCE(store, '') = $5 AND sealed = $6`, nullable(placed.Store), placed.Sealed, placed.Bytes, one.id, one.row.Store, one.row.Sealed)
		if err != nil {
			return err
		}
		if n, _ := result.RowsAffected(); n == 0 {
			// Deleted or moved while this ran.
			_ = f.RemoveUnlisted(ctx, f.DB, placed, one.row.SHA256)
			continue
		}
		if one.row.Store != Database && one.row.Store != placed.Store {
			old, err := f.remote(ctx, one.row.Store)
			if err == nil {
				err = old.Delete(ctx, Key(one.row.SHA256))
			}
			if err != nil && err != ErrFileMissing {
				log.Warn("a moved file's old copy couldn't be deleted", "file", one.id, "store", one.row.Store, "error", err)
			}
		}
		moved++
	}
	if moved > 0 {
		log.Info("moved files", "count", moved, "to", storeName(choice.Store))
	}
	return nil
}

func storeName(id string) string {
	if id == Database {
		return "database"
	}
	return id
}

// StoreValue is a store's id for a row's store column: NULL for the
// database.
func StoreValue(s string) sql.NullString { return sql.NullString{String: s, Valid: s != ""} }

func nullable(s string) sql.NullString { return StoreValue(s) }
