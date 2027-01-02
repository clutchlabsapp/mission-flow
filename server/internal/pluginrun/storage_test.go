package pluginrun

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/connections"
	"github.com/clutchlabsapp/mission-flow/server/internal/filestore"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins"
)

const storageLogic = `import { http } from "mission-flow"

const at = (key) => "https://example.com/bucket/" + key

export const storage = {
  put({ key, contentType, file }) {
    const r = http.fetch(at(key), { connection: "store", method: "PUT", file: file.handle, headers: { "Content-Type": contentType } })
    if (!r.ok) throw new Error("the store said " + r.status)
    return {}
  },
  get({ key }) {
    const r = http.fetch(at(key), { connection: "store", download: true })
    if (r.status === 404) return { missing: true }
    if (!r.ok) throw new Error("the store said " + r.status)
    return { file: r.file }
  },
  delete({ key }) {
    const r = http.fetch(at(key), { connection: "store", method: "DELETE" })
    if (r.status === 404) return { missing: true }
    if (!r.ok) throw new Error("the store said " + r.status)
    return {}
  },
}

export const verify = {
  store() { return { id: "bucket", name: "Bucket" } },
}
`

// bucket is a pretend storage service that checks the connection's key.
type bucket struct {
	mu      sync.Mutex
	objects map[string][]byte
	down    bool
}

func (b *bucket) serve(w http.ResponseWriter, r *http.Request) {
	b.mu.Lock()
	defer b.mu.Unlock()
	switch {
	case r.Header.Get("Authorization") != "Bearer s-1":
		w.WriteHeader(http.StatusUnauthorized)
		return
	case b.down:
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	key := strings.TrimPrefix(r.URL.Path, "/bucket/")
	switch r.Method {
	case http.MethodPut:
		data, _ := io.ReadAll(r.Body)
		b.objects[key] = data
	case http.MethodGet:
		data, ok := b.objects[key]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Write(data)
	case http.MethodDelete:
		if _, ok := b.objects[key]; !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		delete(b.objects, key)
	}
}

func TestAStoragePluginKeepsFilesThroughItsConnection(t *testing.T) {
	ctx := context.Background()
	manifest := plugins.Manifest{Format: 1, ID: "bucket", Name: "Bucket", Version: "1.0.0",
		Logic: &plugins.Logic{Entry: "logic/index.ts"},
		Connections: []plugins.Connection{{ID: "store", Label: "Store", Hosts: []string{"example.com"},
			Auth:   plugins.ConnectionAuth{Kind: plugins.AuthBearer, Token: "key"},
			Fields: []plugins.ConnectionField{{Key: "key", Label: "Key", Secret: true}}}},
		Storage: &plugins.Storage{Connection: "store"}}
	f := setupWith(t, manifest, storageLogic)
	service := &bucket{objects: map[string][]byte{}}
	f.runner.HTTP = fakeServer(t, service.serve)

	if _, err := f.runner.Remote(ctx, "plugin:bucket"); err != nil {
		t.Fatal(err)
	}
	list, err := f.runner.StoragePlugins(ctx)
	if err != nil || len(list) != 1 || list[0].ID != "plugin:bucket" || list[0].Ready {
		t.Errorf("before its keys are saved: %+v, %v", list, err)
	}
	candidate, _ := connections.Candidate(manifest.Connections[0], "bucket", nil, map[string]string{"key": "s-1"})
	if err := f.runner.Connections().Save(ctx, candidate, adminID); err != nil {
		t.Fatal(err)
	}
	if list, _ := f.runner.StoragePlugins(ctx); len(list) != 1 || !list[0].Ready {
		t.Errorf("with its keys: %+v", list)
	}

	remote, _ := f.runner.Remote(ctx, "plugin:bucket")
	data := []byte("%PDF-" + strings.Repeat("x", 3<<20))
	if err := remote.Put(ctx, "files/abc", "application/pdf", data); err != nil {
		t.Fatal(err)
	}
	if len(service.objects["files/abc"]) != len(data) {
		t.Errorf("the service holds %d bytes", len(service.objects["files/abc"]))
	}
	back, err := remote.Get(ctx, "files/abc")
	if err != nil || string(back) != string(data) {
		t.Errorf("read back %d bytes, %v", len(back), err)
	}
	if _, err := remote.Get(ctx, "files/none"); !errors.Is(err, filestore.ErrFileMissing) {
		t.Errorf("a missing file: %v", err)
	}
	if err := remote.Delete(ctx, "files/abc"); err != nil || len(service.objects) != 0 {
		t.Errorf("delete: %v, left %v", err, service.objects)
	}

	service.down = true
	if err := remote.Put(ctx, "files/abc", "application/pdf", data); err == nil || !strings.Contains(err.Error(), "Bucket plugin") ||
		!strings.Contains(err.Error(), "503") {
		t.Errorf("a store that's down: %v", err)
	}
	if _, err := f.runner.Remote(ctx, "plugin:nope"); err == nil {
		t.Error("a store no plugin gives was found")
	}
}

func TestATokenThatRunsOutEarlyIsReplacedOnce(t *testing.T) {
	ctx := context.Background()
	manifest := plugins.Manifest{Format: 1, ID: "bucket", Name: "Bucket", Version: "1.0.0",
		Logic: &plugins.Logic{Entry: "logic/index.ts"},
		Connections: []plugins.Connection{{ID: "store", Label: "Store", Hosts: []string{"example.com"},
			Auth:   plugins.ConnectionAuth{Kind: plugins.AuthOAuth2, Username: "id", Password: "secret", TokenURL: "https://example.com/token"},
			Fields: []plugins.ConnectionField{{Key: "id", Label: "Client id"}, {Key: "secret", Label: "Secret", Secret: true}}}},
		Storage: &plugins.Storage{Connection: "store"}}
	f := setupWith(t, manifest, storageLogic)
	service := &bucket{objects: map[string][]byte{}}
	var mu sync.Mutex
	issued, sent := 0, 0
	f.runner.HTTP = fakeServer(t, func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		if r.URL.Path == "/token" {
			issued++
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"access_token":"t` + string(rune('0'+issued)) + `","expires_in":3600}`))
			mu.Unlock()
			return
		}
		sent++
		// The first token stops working after one request.
		if r.Header.Get("Authorization") == "Bearer t1" && sent > 1 {
			w.WriteHeader(http.StatusUnauthorized)
			mu.Unlock()
			return
		}
		mu.Unlock()
		r.Header.Set("Authorization", "Bearer s-1")
		service.serve(w, r)
	})
	candidate, _ := connections.Candidate(manifest.Connections[0], "bucket", nil, map[string]string{"id": "app", "secret": "shh"})
	if err := f.runner.Connections().Save(ctx, candidate, adminID); err != nil {
		t.Fatal(err)
	}
	remote, _ := f.runner.Remote(ctx, "plugin:bucket")
	for _, key := range []string{"files/a", "files/b"} {
		if err := remote.Put(ctx, key, "text/plain", []byte(key)); err != nil {
			t.Fatalf("%s: %v", key, err)
		}
	}
	if issued != 2 || len(service.objects) != 2 || string(service.objects["files/b"]) != "files/b" {
		t.Errorf("tokens issued %d, kept %v", issued, service.objects)
	}
}

func TestAWrongClockIsNamedPlainly(t *testing.T) {
	ctx := context.Background()
	manifest := plugins.Manifest{Format: 1, ID: "bucket", Name: "Bucket", Version: "1.0.0",
		Logic: &plugins.Logic{Entry: "logic/index.ts"},
		Connections: []plugins.Connection{{ID: "store", Label: "Store", Hosts: []string{"example.com"},
			Auth: plugins.ConnectionAuth{Kind: plugins.AuthSigV4, Username: "access", Password: "secret", Region: "region", Service: "s3"},
			Fields: []plugins.ConnectionField{{Key: "access", Label: "Access key"}, {Key: "secret", Label: "Secret", Secret: true},
				{Key: "region", Label: "Region"}}}},
		Storage: &plugins.Storage{Connection: "store"}}
	f := setupWith(t, manifest, storageLogic)
	f.runner.HTTP = fakeServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte(`<Error><Code>RequestTimeTooSkewed</Code></Error>`))
	})
	candidate, _ := connections.Candidate(manifest.Connections[0], "bucket", nil, map[string]string{"access": "AK", "secret": "shh", "region": "auto"})
	if err := f.runner.Connections().Save(ctx, candidate, adminID); err != nil {
		t.Fatal(err)
	}
	remote, _ := f.runner.Remote(ctx, "plugin:bucket")
	err := remote.Put(ctx, "files/a", "text/plain", []byte("a"))
	if err == nil || !strings.Contains(err.Error(), "this server's clock is wrong") {
		t.Errorf("a wrong clock: %v", err)
	}
}
