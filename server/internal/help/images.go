package help

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/clutchlabsapp/mission-flow/server/internal/filestore"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strings"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/files"
)

// Pictures a page can show. SVG is left out: opened on its own, it could
// run script.
// The value is the name's extension.
var imageTypes = map[string]string{"image/png": ".png", "image/jpeg": ".jpg", "image/gif": ".gif", "image/webp": ".webp"}

// Image is a picture as it is served.
type Image struct {
	Bytes       []byte
	ContentType string
	ETag        string
}

// SaveImage stores an uploaded picture under a name made from its file
// name, kept clear of the shipped pictures' and of earlier uploads', and
// returns the name. Its bytes go to the chosen file store, once however
// often they are uploaded, as record attachments' do, and a file link
// names it.
func SaveImage(ctx context.Context, d *db.DB, stores *filestore.Files, docs fs.FS, filename string, content []byte, declared string, by *string) (string, error) {
	if len(content) == 0 {
		return "", api.Fail(http.StatusBadRequest, "The file is empty")
	}
	if len(content) > files.MaximumBytes {
		return "", api.Fail(http.StatusRequestEntityTooLarge, fmt.Sprintf("A picture must be under %d MB", files.MaximumBytes/1024/1024))
	}
	contentType := files.ContentType(content, filename, declared)
	ext, ok := imageTypes[contentType]
	if !ok {
		return "", api.Fail(http.StatusBadRequest, "Pages can show PNG, JPEG, GIF and WebP pictures")
	}
	editor := d.OptionalID(by)
	digest := files.Digest(content)
	exists, err := filestore.Exists(ctx, d, digest)
	if err != nil {
		return "", err
	}
	placed, err := stores.Place(ctx, digest, contentType, content, exists)
	if err != nil {
		return "", err
	}
	var name string
	err = d.WriteTx(ctx, func(tx *db.Tx) error {
		var err error
		if name, err = freeImageName(ctx, tx, docs, filename, ext); err != nil {
			return err
		}
		now := d.Time(time.Now())
		if _, err := tx.ExecContext(ctx, `INSERT INTO files (id, sha256, bytes, content_type, size, filename, uploaded_by, created_at, store, sealed)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10) ON CONFLICT (sha256) DO NOTHING`,
			d.ID(db.NewID()), digest, placed.Bytes, contentType, len(content), files.SafeName(filename), editor, now,
			filestore.StoreValue(placed.Store), placed.Sealed); err != nil {
			return err
		}
		var fileID db.NullID
		if err := tx.QueryRowContext(ctx, `SELECT id FROM files WHERE sha256 = $1`, digest).Scan(&fileID); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO file_links (id, name, file_id, role, created_by, created_at) VALUES ($1, $2, $3, 'help', $4, $5)`,
			d.ID(db.NewID()), name, d.ID(fileID.ID), editor, now)
		return err
	})
	if err != nil {
		_ = stores.RemoveUnlisted(context.WithoutCancel(ctx), d, placed, digest)
	}
	return name, err
}

// freeImageName is the file's name, tidied for an address, with -2, -3 and
// on when it is taken.
func freeImageName(ctx context.Context, tx *db.Tx, docs fs.FS, filename, ext string) (string, error) {
	base := files.SafeName(filename)
	stem := strings.Trim(nonWord.ReplaceAllString(strings.ToLower(strings.TrimSuffix(base, path.Ext(base))), "-"), "-")
	if stem == "" {
		stem = "picture"
	}
	for n := 1; ; n++ {
		name := stem + ext
		if n > 1 {
			name = fmt.Sprintf("%s-%d%s", stem, n, ext)
		}
		if _, err := fs.Stat(docs, path.Join(ImagesDir, name)); err == nil {
			continue
		}
		var count int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM file_links WHERE name = $1`, name).Scan(&count); err != nil {
			return "", err
		}
		if count == 0 {
			return name, nil
		}
	}
}

// ImageByName is an uploaded picture, else one the documentation shipped
// with; nil when there is neither.
//
// Pictures are read from wherever the file store keeps them.
func ImageByName(ctx context.Context, d *db.DB, stores *filestore.Files, docs fs.FS, name string) (*Image, error) {
	var image Image
	var where sql.NullString
	var sealed bool
	err := d.Read.QueryRowContext(ctx, `SELECT f.bytes, f.content_type, f.sha256, f.store, f.sealed FROM file_links h
		JOIN files f ON f.id = h.file_id WHERE h.name = $1 AND h.role = 'help'`, name).Scan(&image.Bytes, &image.ContentType, &image.ETag, &where, &sealed)
	if err == nil {
		image.Bytes, err = stores.Read(ctx, filestore.Row{SHA256: image.ETag, Store: where.String, Sealed: sealed, Bytes: image.Bytes})
		if err != nil {
			return nil, err
		}
		return &image, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if name != path.Base(name) || !fs.ValidPath(name) {
		return nil, nil
	}
	content, err := fs.ReadFile(docs, path.Join(ImagesDir, name))
	if err != nil {
		return nil, nil
	}
	image = Image{Bytes: content, ContentType: mime.TypeByExtension(path.Ext(name)), ETag: files.Digest(content)}
	if _, ok := imageTypes[image.ContentType]; !ok {
		return nil, nil
	}
	return &image, nil
}
