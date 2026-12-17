package store

import (
	"context"
	"sort"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/db"
)

// Counts is how much the system holds, for the Setup overview.
type Counts struct {
	Users       int   `json:"users"`
	ActiveUsers int   `json:"activeUsers"`
	Admins      int   `json:"admins"`
	Records     int   `json:"records"`
	Files       int   `json:"files"`
	FileBytes   int64 `json:"fileBytes"`
	Plugins     int   `json:"plugins"`
	// ActivePlugins are the plugins switched on.
	ActivePlugins int `json:"activePlugins"`
}

// CountAll counts people (not plugins' users), records not in the recycle
// bin, stored files and plugins.
func CountAll(ctx context.Context, d *db.DB) (Counts, error) {
	var c Counts
	err := d.Read.QueryRowContext(ctx, `SELECT
		(SELECT COUNT(*) FROM users WHERE kind = $1),
		(SELECT COUNT(*) FROM users WHERE kind = $1 AND is_active = $2),
		(SELECT COUNT(*) FROM users WHERE kind = $1 AND is_active = $2 AND is_admin = $2),
		(SELECT COUNT(*) FROM records WHERE deleted_at IS NULL),
		(SELECT COUNT(*) FROM files),
		(SELECT COALESCE(SUM(size), 0) FROM files),
		(SELECT COUNT(*) FROM plugins),
		(SELECT COUNT(*) FROM plugins WHERE is_active = $2)`, UserKindPerson, true).Scan(
		&c.Users, &c.ActiveUsers, &c.Admins, &c.Records, &c.Files, &c.FileBytes, &c.Plugins, &c.ActivePlugins)
	return c, err
}

// TableSize is the space one table takes on disk, its indexes included.
type TableSize struct {
	Name  string `json:"name"`
	Bytes int64  `json:"bytes"`
}

// Storage is the database's size and what takes it up.
type Storage struct {
	// Bytes is the whole database. On SQLite it includes Unused.
	Bytes int64 `json:"bytes"`
	// Unused is space SQLite keeps for reuse after deletes; it is given
	// back to the disk only by VACUUM. Always 0 on Postgres.
	Unused int64       `json:"unused"`
	Tables []TableSize `json:"tables"`
}

// searchTable is SQLite's full-text index. It is stored as several
// tables of its own, counted here as one.
const searchTable = "record_search"

// MeasureStorage reads the size of each table from the database itself:
// SQLite's dbstat, Postgres's relation sizes. It reads every page on
// SQLite, so it is for an admin screen, not a hot path.
func MeasureStorage(ctx context.Context, d *db.DB) (Storage, error) {
	var s Storage
	query := `SELECT m.tbl_name, SUM(s.pgsize) FROM dbstat s JOIN sqlite_schema m ON m.name = s.name GROUP BY m.tbl_name`
	if d.Flavor == db.Postgres {
		query = `SELECT c.relname, pg_total_relation_size(c.oid) FROM pg_class c
			JOIN pg_namespace n ON n.oid = c.relnamespace
			WHERE c.relkind = 'r' AND n.nspname = current_schema()`
	}
	rows, err := d.Read.QueryContext(ctx, query)
	if err != nil {
		return s, err
	}
	defer rows.Close()
	sizes := map[string]int64{}
	for rows.Next() {
		var name string
		var bytes int64
		if err := rows.Scan(&name, &bytes); err != nil {
			return s, err
		}
		if strings.HasPrefix(name, searchTable) {
			name = searchTable
		}
		sizes[name] += bytes
	}
	if err := rows.Err(); err != nil {
		return s, err
	}
	for name, bytes := range sizes {
		s.Tables = append(s.Tables, TableSize{Name: name, Bytes: bytes})
	}
	sort.Slice(s.Tables, func(i, j int) bool {
		if s.Tables[i].Bytes != s.Tables[j].Bytes {
			return s.Tables[i].Bytes > s.Tables[j].Bytes
		}
		return s.Tables[i].Name < s.Tables[j].Name
	})
	if d.Flavor == db.Postgres {
		err = d.Read.QueryRowContext(ctx, `SELECT pg_database_size(current_database())`).Scan(&s.Bytes)
		return s, err
	}
	var pages, free, pageSize int64
	err = d.Read.QueryRowContext(ctx, `SELECT page_count, freelist_count, page_size FROM pragma_page_count(), pragma_freelist_count(), pragma_page_size()`).
		Scan(&pages, &free, &pageSize)
	s.Bytes, s.Unused = pages*pageSize, free*pageSize
	return s, err
}

// TypeSize is what one record type takes up: its records' own data, and
// the files on them. A file on several records counts once, against the
// record it was put on first.
type TypeSize struct {
	Object    string `json:"object"`
	Records   int    `json:"records"`
	DataBytes int64  `json:"dataBytes"`
	FileBytes int64  `json:"fileBytes"`
}

// MeasureTypes sizes each record type's records outside the recycle bin,
// and every file on its records.
func MeasureTypes(ctx context.Context, d *db.DB) ([]TypeSize, error) {
	size := `LENGTH(CAST(data AS BLOB))`
	if d.Flavor == db.Postgres {
		size = `pg_column_size(data)`
	}
	rows, err := d.Read.QueryContext(ctx, `SELECT object_api_name, COUNT(*), COALESCE(SUM(`+size+`), 0)
		FROM records WHERE deleted_at IS NULL GROUP BY object_api_name`)
	if err != nil {
		return nil, err
	}
	byType := map[string]*TypeSize{}
	for rows.Next() {
		t := &TypeSize{}
		if err := rows.Scan(&t.Object, &t.Records, &t.DataBytes); err != nil {
			rows.Close()
			return nil, err
		}
		byType[t.Object] = t
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows, err = d.Read.QueryContext(ctx, `SELECT first.object_api_name, SUM(f.size) FROM (
			SELECT file_id, object_api_name,
				ROW_NUMBER() OVER (PARTITION BY file_id ORDER BY created_at, id) AS n
			FROM file_links WHERE record_id IS NOT NULL
		) first JOIN files f ON f.id = first.file_id
		WHERE first.n = 1 GROUP BY first.object_api_name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var object string
		var bytes int64
		if err := rows.Scan(&object, &bytes); err != nil {
			return nil, err
		}
		if byType[object] == nil {
			byType[object] = &TypeSize{Object: object}
		}
		byType[object].FileBytes = bytes
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := make([]TypeSize, 0, len(byType))
	for _, t := range byType {
		out = append(out, *t)
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i].DataBytes+out[i].FileBytes, out[j].DataBytes+out[j].FileBytes
		if a != b {
			return a > b
		}
		return out[i].Object < out[j].Object
	})
	return out, nil
}
