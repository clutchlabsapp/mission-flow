package desktop

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestNewer(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{{"0.2.0", "0.1.9", true}, {"0.10.0", "0.9.0", true}, {"0.1.0", "0.1.0", false}, {"0.1.0", "0.2.0", false},
		{"v1.0.0", "0.9.9", true}, {"junk", "0.1.0", false}, {"0.2.0", "dev", false}} {
		if got := Newer(c.a, c.b); got != c.want {
			t.Errorf("Newer(%s, %s) = %v", c.a, c.b, got)
		}
	}
}

// fakeGitHub serves a release with this computer's download and its checksum.
func fakeGitHub(t *testing.T, version string, content []byte, goodSum bool) *httptest.Server {
	t.Helper()
	asset := AssetName(version, "linux")
	sum := sha256.Sum256(content)
	if !goodSum {
		sum = sha256.Sum256([]byte("something else"))
	}
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/latest":
			json.NewEncoder(w).Encode(map[string]any{"tag_name": "v" + version, "html_url": "https://example.org/r",
				"assets": []map[string]any{
					{"name": "MissionFlow-" + version + "-windows-x64-setup.exe", "browser_download_url": server.URL + "/asset", "size": len(content)},
					{"name": "MissionFlow-" + version + "-mac.zip", "browser_download_url": server.URL + "/asset", "size": len(content)},
					{"name": asset, "browser_download_url": server.URL + "/asset", "size": len(content)},
					{"name": ChecksumsName, "browser_download_url": server.URL + "/sums"}}})
		case "/asset":
			w.Write(content)
		case "/sums":
			fmt.Fprintf(w, "%s  MissionFlow-%s-windows-x64-setup.exe\n%s  MissionFlow-%s-mac.zip\n",
				hex.EncodeToString(sum[:]), version, hex.EncodeToString(sum[:]), version)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	return server
}

func TestDownloadChecksTheChecksum(t *testing.T) {
	ctx := context.Background()
	content := []byte("installer bytes")
	for _, good := range []bool{true, false} {
		server := fakeGitHub(t, "0.9.0", content, good)
		release, err := LatestRelease(ctx, server.Client(), server.URL+"/latest")
		if err != nil || release.Version != "0.9.0" || release.Checksums == "" {
			t.Fatalf("release = %+v, %v", release, err)
		}
		// This test runs on Linux; pretend to be Windows for the asset.
		release.Asset, release.AssetURL = AssetName("0.9.0", "windows"), server.URL+"/asset"
		folder := t.TempDir()
		path, err := Download(ctx, server.Client(), release, folder)
		if good {
			if got, _ := os.ReadFile(path); err != nil || string(got) != string(content) {
				t.Errorf("download: %v %q", err, got)
			}
		} else {
			entries, _ := os.ReadDir(folder)
			if err == nil || !strings.Contains(err.Error(), "checksum") || len(entries) != 0 {
				t.Errorf("bad checksum: %v, %d files left", err, len(entries))
			}
		}
	}
}
