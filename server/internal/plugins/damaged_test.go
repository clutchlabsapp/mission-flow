package plugins

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"testing"
	"testing/fstest"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/storage/memory"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
)

// damagedStorage is a downloaded repository with one object missing, or
// one whose contents can't be read.
type damagedStorage struct {
	*memory.Storage
	object plumbing.Hash
	how    string
}

var errDisk = errors.New("the disk failed")

func (s damagedStorage) EncodedObject(kind plumbing.ObjectType, hash plumbing.Hash) (plumbing.EncodedObject, error) {
	found, err := s.Storage.EncodedObject(kind, hash)
	if hash != s.object || err != nil {
		return found, err
	}
	switch s.how {
	case "missing":
		return nil, plumbing.ErrObjectNotFound
	case "failing":
		return nil, errDisk
	}
	return unreadable{found}, nil
}

type unreadable struct{ plumbing.EncodedObject }

func (unreadable) Reader() (io.ReadCloser, error) { return nil, errDisk }

// A repository with anything missing or unreadable is refused with a
// reason, whichever part it is.
func TestDamagedRepositoriesAreRefused(t *testing.T) {
	repo := newPluginRepo(t)
	hash := repo.commit(map[string]string{
		ManifestFile: `{"format": 1, "id": "grants", "name": "Grants", "version": "1.0.0",
			"setup": {"objects": ["objects/grant.json"]}, "logic": {"entry": "logic/main.ts"}}`,
		"objects/grant.json": `{}`, "logic/main.ts": `import { n } from "./n"; export default { hooks: {}, n }`, "logic/n.ts": `export const n = 1`})
	repo.tag("v1.0.0", hash, false)
	store := memory.NewStorage()
	cloned, err := git.Clone(store, nil, &git.CloneOptions{URL: repo.url(), ReferenceName: plumbing.NewTagReferenceName("v1.0.0")})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := read(cloned, Release{Tag: "v1.0.0"}); err != nil {
		t.Fatalf("whole: %v", err)
	}
	if len(store.Objects) < 7 {
		t.Fatalf("only %d objects", len(store.Objects))
	}
	for object, found := range store.Objects {
		for _, how := range []string{"missing", "failing", "unreadable"} {
			damaged, err := git.Open(damagedStorage{store, object, how}, nil)
			if err != nil {
				t.Fatal(err)
			}
			_, err = read(damaged, Release{Tag: "v1.0.0"})
			var abort api.Abort
			if !errors.As(err, &abort) || abort.Status != http.StatusBadRequest {
				t.Errorf("%s %s %s: %v", how, found.Type(), object, err)
			}
		}
	}
	if _, err := read(cloned, Release{Tag: "v3.0.0"}); err == nil {
		t.Error("read a tag that isn't there")
	}
}

// brokenFiles fails to open one file.
type brokenFiles struct {
	fs.FS
	name string
}

func (f brokenFiles) Open(name string) (fs.File, error) {
	if name == f.name {
		return nil, errDisk
	}
	return f.FS.Open(name)
}

func TestAFolderMissingAnythingIsNotRead(t *testing.T) {
	whole := fstest.MapFS{
		ManifestFile: {Data: []byte(`{"format": 1, "id": "grants", "name": "Grants", "version": "1.0.0",
			"setup": {"objects": ["objects/grant.json"]}, "logic": {"entry": "logic/main.ts"}}`)},
		"objects/grant.json": {Data: []byte(`{}`)},
		"logic/main.ts":      {Data: []byte(`export default {}`)},
	}
	if _, err := ReadRelease(whole, "builtin:x"); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{ManifestFile, "objects/grant.json", "logic", "logic/main.ts"} {
		if _, err := ReadRelease(brokenFiles{whole, name}, "builtin:x"); err == nil {
			t.Errorf("read a plugin without its %s", name)
		}
	}
	for name, text := range map[string]string{ManifestFile: `{`, "logic/main.ts": `export default {`} {
		broken := fstest.MapFS{}
		for n, f := range whole {
			broken[n] = f
		}
		broken[name] = &fstest.MapFile{Data: []byte(text)}
		if _, err := ReadRelease(broken, "builtin:x"); err == nil {
			t.Errorf("read a plugin with a broken %s", name)
		}
	}
}

func TestACatalogAddressThatCannotBeAskedIsAnError(t *testing.T) {
	for _, url := range []string{"http://%zz", "http://127.0.0.1:1/plugins.yaml"} {
		if _, err := FetchCatalog(context.Background(), url); err == nil {
			t.Errorf("%s answered", url)
		}
	}
}
