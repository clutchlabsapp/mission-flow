// Package filestoretest is a file store kept in memory, for tests.
package filestoretest

import (
	"context"
	"strings"
	"sync"

	"github.com/clutchlabsapp/mission-flow/server/internal/cipher"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/filestore"
)

// Memory is a store outside the database that keeps files in a map.
type Memory struct {
	mu      sync.Mutex
	Objects map[string][]byte
}

func (m *Memory) Put(_ context.Context, key, _ string, data []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Objects[key] = append([]byte(nil), data...)
	return nil
}

func (m *Memory) Get(_ context.Context, key string) ([]byte, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	data, ok := m.Objects[key]
	if !ok {
		return nil, filestore.ErrFileMissing
	}
	return data, nil
}

func (m *Memory) Delete(_ context.Context, key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.Objects, key)
	return nil
}

// Chosen is files kept in a new Memory store, chosen as where files go.
func Chosen(ctx context.Context, d *db.DB) (*filestore.Files, *Memory, error) {
	m := &Memory{Objects: map[string][]byte{}}
	f := &filestore.Files{DB: d, Cipher: &cipher.Cipher{Current: cipher.Derive(strings.Repeat("k", 40))},
		Remotes: func(context.Context, string) (filestore.Remote, error) { return m, nil }}
	return f, m, f.Save(ctx, filestore.Choice{Store: "plugin:memory"})
}
