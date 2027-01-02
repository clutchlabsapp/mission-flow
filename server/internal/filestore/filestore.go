// Package filestore decides where files' bytes live: in the database, as
// they always have, or in a store outside it that a storage plugin reaches,
// such as SharePoint, Google Drive or S3. Every file still has its row in
// the files table, with its name, size, type and fingerprint; the row says
// which store holds the bytes. The database stays the default, and is the
// only store where there are no storage plugins, as in the browser demo.
//
// Nothing here runs plugin code. A store outside the database is a Remote,
// which the server hands in through Files.Remotes, so this package builds
// without the plugin runner.
package filestore

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/cipher"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// Database names the database as a store. A row keeps it as NULL.
const Database = ""

// Remote is a store outside the database. It keeps bytes under a key and
// knows nothing else about them: the database keeps the rest. A key is any
// name, so later work, such as backups, can keep bytes that have no row.
type Remote interface {
	Put(ctx context.Context, key, contentType string, data []byte) error
	Get(ctx context.Context, key string) ([]byte, error)
	Delete(ctx context.Context, key string) error
}

// Choice is where new files go, as an administrator set it under Setup.
type Choice struct {
	// Store is Database, or a store's id, such as plugin:sharepoint.
	Store string `json:"store"`
	// Encrypt seals each file's bytes before they leave for the store, so
	// the service never holds a readable file.
	Encrypt bool `json:"encrypt"`
}

const settingName = "fileStore"

// Files reads and writes files' bytes. Its zero value, and a nil *Files,
// use the database alone.
type Files struct {
	DB     *db.DB
	Cipher *cipher.Cipher
	// Remotes finds a store outside the database by its id. Nil where there
	// are none.
	Remotes func(ctx context.Context, id string) (Remote, error)
	// Alert tells administrators the store failed, once per outage.
	Alert func(ctx context.Context, store string, problem error)

	mu     sync.Mutex
	outage *Outage
}

// Outage is the store failing, from the first failure until a file goes
// through again or an administrator picks another store.
type Outage struct {
	Store   string    `json:"store"`
	Since   time.Time `json:"since"`
	Problem string    `json:"problem"`
}

// Saved is where new files go. One saved for a store no longer there still
// names it, so uploads stop rather than quietly land somewhere else.
func Saved(ctx context.Context, d *db.DB) (Choice, error) {
	var choice Choice
	_, _, _, err := store.Setting(ctx, d, settingName, &choice)
	return choice, err
}

// Save changes where new files go, and whether they are encrypted. Files
// already kept stay as they are until the move job takes them.
func (f *Files) Save(ctx context.Context, choice Choice) error {
	if choice.Encrypt && (choice.Store == Database || !f.Cipher.IsConfigured()) {
		if choice.Store == Database {
			choice.Encrypt = false
		} else {
			return cipher.ErrNoFileKey
		}
	}
	if err := store.SaveSetting(ctx, f.DB.Write, f.DB, settingName, choice, nil, time.Now()); err != nil {
		return err
	}
	f.mu.Lock()
	f.outage = nil
	f.mu.Unlock()
	return nil
}

// CurrentOutage is the store's outage, or nil while it works.
func (f *Files) CurrentOutage() *Outage {
	if f == nil {
		return nil
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.outage == nil {
		return nil
	}
	copied := *f.outage
	return &copied
}

// Placed is where new bytes went, for their row.
type Placed struct {
	Store  string
	Sealed bool
	// Bytes go in the row's bytes column: the file itself in the database,
	// empty when another store holds it.
	Bytes []byte
}

// Exists is whether a row already keeps these bytes, so placing them again
// needs no second copy.
func Exists(ctx context.Context, d *db.DB, digest string) (bool, error) {
	var n int
	err := d.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM files WHERE sha256 = $1`, digest).Scan(&n)
	return n > 0, err
}

// Key is the name a file's bytes have in a store: its fingerprint, so the
// same bytes are kept once there too.
func Key(digest string) string { return "files/" + digest }

// ErrStoreDown refuses an upload while the store isn't working.
func errStoreDown(problem error) error {
	why := message(problem)
	return api.Fail(http.StatusServiceUnavailable, fmt.Sprintf("Files can't be saved right now: the file store isn't working. "+
		"An administrator has been told. (%s)", why))
}

// Place puts new bytes in the chosen store, before their row is written, so
// a row never names bytes that aren't there. It is called outside any
// transaction, since a store can take a while. Bytes already kept, under
// an existing row, need no second copy: exists says so.
func (f *Files) Place(ctx context.Context, digest, contentType string, data []byte, exists bool) (Placed, error) {
	if f == nil || f.DB == nil {
		return Placed{Bytes: data}, nil
	}
	choice, err := Saved(ctx, f.DB)
	if err != nil {
		return Placed{}, err
	}
	if choice.Store == Database || exists {
		return Placed{Bytes: data}, nil
	}
	placed, err := f.put(ctx, choice, digest, contentType, data)
	if err != nil {
		return Placed{}, errStoreDown(err)
	}
	return placed, nil
}

// put sends bytes to a store outside the database, sealed if chosen.
func (f *Files) put(ctx context.Context, choice Choice, digest, contentType string, data []byte) (Placed, error) {
	remote, err := f.remote(ctx, choice.Store)
	if err == nil {
		sending := data
		if choice.Encrypt {
			sending, err = f.Cipher.SealBytes(data, digest)
		}
		if err == nil {
			err = remote.Put(ctx, Key(digest), contentType, sending)
		}
	}
	if err != nil {
		f.failed(ctx, choice.Store, err)
		return Placed{}, err
	}
	f.working(choice.Store)
	return Placed{Store: choice.Store, Sealed: choice.Encrypt, Bytes: []byte{}}, nil
}

// Row is what reading a file's bytes needs from its row.
type Row struct {
	SHA256 string
	Store  string
	Sealed bool
	Bytes  []byte
}

// ErrFileMissing is bytes the store no longer has.
var ErrFileMissing = errors.New("the store has no such file")

// Read is a file's bytes, from wherever they are. Bytes from another store
// must match the file's fingerprint, so a changed file never reaches
// anyone.
func (f *Files) Read(ctx context.Context, row Row) ([]byte, error) {
	if row.Store == Database {
		return row.Bytes, nil
	}
	remote, err := f.remote(ctx, row.Store)
	if err != nil {
		why := message(err)
		return nil, api.Fail(http.StatusServiceUnavailable, fmt.Sprintf("This file can't be opened: the store that holds it isn't available (%s)", why))
	}
	data, err := remote.Get(ctx, Key(row.SHA256))
	if errors.Is(err, ErrFileMissing) {
		f.failed(ctx, row.Store, fmt.Errorf("the file %s is missing from the store", row.SHA256[:12]))
		return nil, api.Fail(http.StatusNotFound, "This file can't be found in the file store. An administrator has been told")
	}
	if err != nil {
		f.failed(ctx, row.Store, err)
		why := message(err)
		return nil, api.Fail(http.StatusServiceUnavailable, fmt.Sprintf("This file can't be opened right now: the file store isn't working (%s)", why))
	}
	if row.Sealed {
		if data, err = f.Cipher.OpenBytes(data, row.SHA256); err != nil {
			f.failed(ctx, row.Store, fmt.Errorf("the file %s won't decrypt", row.SHA256[:12]))
			return nil, api.Fail(http.StatusBadGateway, "This file came back damaged from the file store, so it wasn't opened. An administrator has been told")
		}
	}
	if sum := sha256.Sum256(data); hex.EncodeToString(sum[:]) != row.SHA256 {
		f.failed(ctx, row.Store, fmt.Errorf("the file %s came back changed", row.SHA256[:12]))
		return nil, api.Fail(http.StatusBadGateway, "This file came back damaged from the file store, so it wasn't opened. An administrator has been told")
	}
	f.working(row.Store)
	return data, nil
}

// Remove deletes bytes from the stores that hold them, for rows that are
// going. A store that fails stops the delete, so nothing is left in a store
// with no row naming it: the caller's transaction rolls back and the
// record keeps its file.
func (f *Files) Remove(ctx context.Context, rows []Row) error {
	for _, row := range rows {
		if row.Store == Database {
			continue
		}
		remote, err := f.remote(ctx, row.Store)
		if err == nil {
			err = remote.Delete(ctx, Key(row.SHA256))
		}
		if errors.Is(err, ErrFileMissing) {
			continue
		}
		if err != nil {
			f.failed(ctx, row.Store, err)
			why := message(err)
			return api.Fail(http.StatusServiceUnavailable, fmt.Sprintf("The file couldn't be deleted from the file store, so nothing was deleted. "+
				"Try again later. (%s)", why))
		}
	}
	return nil
}

// RemoveUnlisted deletes placed bytes that no row names, as when the row
// that was to name them was never written.
func (f *Files) RemoveUnlisted(ctx context.Context, d *db.DB, placed Placed, digest string) error {
	if placed.Store == Database {
		return nil
	}
	var count int
	if err := d.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM files WHERE sha256 = $1 AND store = $2`, digest, placed.Store).Scan(&count); err != nil || count > 0 {
		return err
	}
	remote, err := f.remote(ctx, placed.Store)
	if err != nil {
		return err
	}
	return remote.Delete(ctx, Key(digest))
}

func (f *Files) remote(ctx context.Context, id string) (Remote, error) {
	if f == nil || f.Remotes == nil {
		return nil, errors.New("there are no file stores here but the database")
	}
	return f.Remotes(ctx, id)
}

// failed starts an outage, telling administrators once.
func (f *Files) failed(ctx context.Context, id string, problem error) {
	if f == nil {
		return
	}
	f.mu.Lock()
	fresh := f.outage == nil || f.outage.Store != id
	if fresh {
		f.outage = &Outage{Store: id, Since: time.Now().UTC(), Problem: message(problem)}
	}
	f.mu.Unlock()
	if fresh && f.Alert != nil {
		f.Alert(context.WithoutCancel(ctx), id, problem)
	}
}

// working ends an outage of the store: a file went through.
func (f *Files) working(id string) {
	if f == nil {
		return
	}
	f.mu.Lock()
	if f.outage != nil && f.outage.Store == id {
		f.outage = nil
	}
	f.mu.Unlock()
}

// message is what a problem says, without a trailing full stop.
func message(err error) string {
	var failure api.Abort
	text := err.Error()
	if errors.As(err, &failure) {
		text = failure.Reason
	}
	return strings.TrimSuffix(strings.TrimSpace(text), ".")
}

// InUse is why a store can't be taken away: it is where new files go, or
// it holds files. It is "" when nothing needs it.
func InUse(ctx context.Context, d *db.DB, id string) (string, error) {
	choice, err := Saved(ctx, d)
	if err != nil {
		return "", err
	}
	if choice.Store == id {
		return "new files go there: choose another file store under Setup › Overview first", nil
	}
	var held int
	if err := d.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM files WHERE store = $1`, id).Scan(&held); err != nil {
		return "", err
	}
	if held > 0 {
		return fmt.Sprintf("it holds %d files: move them to another store under Setup › Overview first", held), nil
	}
	return "", nil
}
