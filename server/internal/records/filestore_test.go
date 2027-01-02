package records

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/cipher"
	"github.com/clutchlabsapp/mission-flow/server/internal/filestore"
)

// memoryStore is a store outside the database that can be told to fail.
type memoryStore struct {
	mu      sync.Mutex
	objects map[string][]byte
	fail    error
	change  bool
}

func (m *memoryStore) Put(_ context.Context, key, _ string, data []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.fail != nil {
		return m.fail
	}
	m.objects[key] = append([]byte(nil), data...)
	return nil
}

func (m *memoryStore) Get(_ context.Context, key string) ([]byte, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.fail != nil {
		return nil, m.fail
	}
	data, ok := m.objects[key]
	if !ok {
		return nil, filestore.ErrFileMissing
	}
	if m.change {
		data = append([]byte("x"), data...)
	}
	return data, nil
}

func (m *memoryStore) Delete(_ context.Context, key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.fail != nil {
		return m.fail
	}
	delete(m.objects, key)
	return nil
}

func withStore(t *testing.T, f *fixture, s *Service, encrypt bool) (*memoryStore, *[]string) {
	t.Helper()
	remote := &memoryStore{objects: map[string][]byte{}}
	var alerts []string
	s.Files = &filestore.Files{DB: f.d, Cipher: &cipher.Cipher{Current: cipher.Derive(strings.Repeat("k", 40))},
		Remotes: func(context.Context, string) (filestore.Remote, error) { return remote, nil },
		Alert:   func(_ context.Context, _ string, problem error) { alerts = append(alerts, problem.Error()) }}
	if err := s.Files.Save(context.Background(), filestore.Choice{Store: "plugin:memory", Encrypt: encrypt}); err != nil {
		t.Fatal(err)
	}
	return remote, &alerts
}

func TestFilesGoToTheChosenStoreAndComeBackWhole(t *testing.T) {
	for _, encrypt := range []bool{false, true} {
		f := newFixture(t)
		ctx := context.Background()
		s := f.as(meID, nil)
		remote, _ := withStore(t, f, s, encrypt)

		attached, err := s.Attach(ctx, f.schemas["account"], f.mine, pdf("grant report"))
		if err != nil {
			t.Fatal(err)
		}
		key := filestore.Key(attached.SHA256)
		kept, ok := remote.objects[key]
		if !ok {
			t.Fatalf("the store holds %v", remote.objects)
		}
		if readable := strings.Contains(string(kept), "grant report"); readable == encrypt {
			t.Errorf("encrypt %v: the store holds %q", encrypt, kept)
		}
		if n := countRows(t, f, `SELECT COUNT(*) FROM files WHERE store = 'plugin:memory' AND LENGTH(bytes) = 0`); n != 1 {
			t.Errorf("rows naming the store with no bytes here = %d", n)
		}
		file, err := s.File(ctx, attached.Attachment.FileID)
		if err != nil || string(file.Bytes) != "%PDF-grant report" {
			t.Errorf("read back %q, %v", file.Bytes, err)
		}
		if _, err := s.Detach(ctx, f.schemas["account"], f.mine, attached.Attachment.ID); err != nil {
			t.Fatal(err)
		}
		if _, ok := remote.objects[key]; ok {
			t.Error("the store kept a file nothing names")
		}
	}
}

func TestAFailingStoreKeepsEverythingAsItWas(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	s := f.as(meID, nil)
	remote, alerts := withStore(t, f, s, false)
	attached, err := s.Attach(ctx, f.schemas["account"], f.mine, pdf("budget"))
	if err != nil {
		t.Fatal(err)
	}

	remote.fail = errors.New("the service is down")
	for range 2 {
		if _, err := s.Attach(ctx, f.schemas["account"], f.mine, pdf("minutes")); status(err) != http.StatusServiceUnavailable {
			t.Errorf("an upload to a store that's down: %v", err)
		}
	}
	if len(*alerts) != 1 {
		t.Errorf("administrators were told %d times, not once: %v", len(*alerts), *alerts)
	}
	if s.Files.CurrentOutage() == nil {
		t.Error("no outage is shown")
	}
	if _, err := s.Detach(ctx, f.schemas["account"], f.mine, attached.Attachment.ID); status(err) != http.StatusServiceUnavailable {
		t.Errorf("a delete the store refused: %v", err)
	}
	if n := countRows(t, f, `SELECT COUNT(*) FROM file_links`); n != 1 {
		t.Errorf("the record lost its file when the store couldn't delete it: %d links", n)
	}

	remote.fail = nil
	if _, err := s.File(ctx, attached.Attachment.FileID); err != nil || s.Files.CurrentOutage() != nil {
		t.Errorf("once the store works, reading = %v, outage = %+v", err, s.Files.CurrentOutage())
	}
	remote.change = true
	if _, err := s.File(ctx, attached.Attachment.FileID); status(err) != http.StatusBadGateway {
		t.Errorf("changed bytes were given out: %v", err)
	}
	remote.change = false
	delete(remote.objects, filestore.Key(attached.SHA256))
	if _, err := s.File(ctx, attached.Attachment.FileID); status(err) != http.StatusNotFound {
		t.Errorf("a file missing from the store: %v", err)
	}
}

func TestFilesAlreadyInTheDatabaseStayReadable(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	s := f.as(meID, nil)
	before, err := s.Attach(ctx, f.schemas["account"], f.mine, pdf("old"))
	if err != nil {
		t.Fatal(err)
	}
	remote, _ := withStore(t, f, s, false)
	file, err := s.File(ctx, before.Attachment.FileID)
	if err != nil || string(file.Bytes) != "%PDF-old" || len(remote.objects) != 0 {
		t.Errorf("read %q, %v, store %v", file.Bytes, err, remote.objects)
	}
	// The same bytes again reuse the row in the database.
	if again, err := s.Attach(ctx, f.schemas["account"], f.mine, pdf("old")); err != nil || !again.Deduplicated || len(remote.objects) != 0 {
		t.Errorf("again = %+v, %v, store %v", again, err, remote.objects)
	}
}

func TestTheMoveJobTakesFilesToTheChosenStoreAndBack(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	s := f.as(meID, nil)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	var ids []string
	for _, name := range []string{"one", "two", "three"} {
		attached, err := s.Attach(ctx, f.schemas["account"], f.mine, pdf(name))
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, attached.Attachment.FileID)
	}
	remote, _ := withStore(t, f, s, true)
	if waiting, err := filestore.Waiting(ctx, s.Files); err != nil || waiting[""] != 3 {
		t.Fatalf("waiting = %v, %v", waiting, err)
	}

	remote.fail = errors.New("down")
	if err := s.Files.Move(ctx, log); err == nil {
		t.Error("a move to a store that's down said nothing")
	}
	remote.fail = nil
	if err := s.Files.Move(ctx, log); err != nil {
		t.Fatal(err)
	}
	if len(remote.objects) != 3 || countRows(t, f, `SELECT COUNT(*) FROM files WHERE store IS NULL`) != 0 {
		t.Errorf("after the move: store %d, still in the database %d", len(remote.objects), countRows(t, f, `SELECT COUNT(*) FROM files WHERE store IS NULL`))
	}
	for i, id := range ids {
		if file, err := s.File(ctx, id); err != nil || !strings.HasSuffix(string(file.Bytes), []string{"one", "two", "three"}[i]) {
			t.Errorf("file %d after the move: %q, %v", i, file.Bytes, err)
		}
	}

	if err := s.Files.Save(ctx, filestore.Choice{Store: filestore.Database}); err != nil {
		t.Fatal(err)
	}
	if err := s.Files.Move(ctx, log); err != nil {
		t.Fatal(err)
	}
	if len(remote.objects) != 0 || countRows(t, f, `SELECT COUNT(*) FROM files WHERE store IS NULL AND sealed = FALSE AND LENGTH(bytes) > 0`) != 3 {
		t.Errorf("back in the database: store %v", remote.objects)
	}
	if why, err := filestore.InUse(ctx, f.d, "plugin:memory"); why != "" || err != nil {
		t.Errorf("an empty store is still in use: %q, %v", why, err)
	}
}

func TestChangingEncryptionReSavesFilesAlreadyInTheStore(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	s := f.as(meID, nil)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	remote, _ := withStore(t, f, s, false)
	attached, err := s.Attach(ctx, f.schemas["account"], f.mine, pdf("minutes"))
	if err != nil {
		t.Fatal(err)
	}
	key := filestore.Key(attached.SHA256)
	if !strings.Contains(string(remote.objects[key]), "minutes") {
		t.Fatalf("saved before encrypting: %q", remote.objects[key])
	}
	for _, encrypt := range []bool{true, false} {
		if err := s.Files.Save(ctx, filestore.Choice{Store: "plugin:memory", Encrypt: encrypt}); err != nil {
			t.Fatal(err)
		}
		if waiting, _ := filestore.Waiting(ctx, s.Files); waiting["plugin:memory"] != 1 {
			t.Errorf("encrypt %v: waiting = %v", encrypt, waiting)
		}
		if err := s.Files.Move(ctx, log); err != nil {
			t.Fatal(err)
		}
		if readable := strings.Contains(string(remote.objects[key]), "minutes"); readable == encrypt || len(remote.objects) != 1 {
			t.Errorf("encrypt %v: the store holds %q", encrypt, remote.objects)
		}
		if n := countRows(t, f, `SELECT COUNT(*) FROM files WHERE sealed = $1`, encrypt); n != 1 {
			t.Errorf("encrypt %v: rows sealed so = %d", encrypt, n)
		}
		if file, err := s.File(ctx, attached.Attachment.FileID); err != nil || string(file.Bytes) != "%PDF-minutes" {
			t.Errorf("encrypt %v: read back %q, %v", encrypt, file.Bytes, err)
		}
		if waiting, _ := filestore.Waiting(ctx, s.Files); len(waiting) != 0 {
			t.Errorf("encrypt %v: still waiting %v", encrypt, waiting)
		}
	}
}
