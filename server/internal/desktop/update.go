package desktop

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// ReleasesURL is where the newest release is read from. Pre-releases are
// never offered: GitHub leaves them out of "latest".
const ReleasesURL = "https://api.github.com/repos/clutchlabsapp/mission-flow/releases/latest"

// ChecksumsName is the release file listing every download's SHA-256; an
// update is only installed if its download matches.
const ChecksumsName = "SHA256SUMS"

// CheckEvery is how often the app looks for a new release.
const CheckEvery = 24 * time.Hour

// Release is a published release, with the download for this computer.
type Release struct {
	Version   string    `json:"version"`
	Page      string    `json:"page"`
	Published time.Time `json:"published"`
	// Asset is this computer's download, and Checksums the list to check it
	// against; empty when the release has none for it.
	Asset     string `json:"asset,omitempty"`
	AssetURL  string `json:"assetUrl,omitempty"`
	AssetSize int64  `json:"assetSize,omitempty"`
	Checksums string `json:"checksums,omitempty"`
}

// AssetName is the release file that updates an installed app: the Windows
// installer, or the Mac app zipped. The release workflow names them so.
func AssetName(version, goos string) string {
	switch goos {
	case "windows":
		return "MissionFlow-" + version + "-windows-x64-setup.exe"
	case "darwin":
		return "MissionFlow-" + version + "-mac.zip"
	}
	return ""
}

// LatestRelease asks GitHub for the newest release.
func LatestRelease(ctx context.Context, client *http.Client, url string) (*Release, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "MissionFlow")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return nil, nil
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub answered %s", resp.Status)
	}
	var body struct {
		Tag       string    `json:"tag_name"`
		Page      string    `json:"html_url"`
		Published time.Time `json:"published_at"`
		Assets    []struct {
			Name string `json:"name"`
			URL  string `json:"browser_download_url"`
			Size int64  `json:"size"`
		} `json:"assets"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&body); err != nil {
		return nil, err
	}
	release := &Release{Version: strings.TrimPrefix(body.Tag, "v"), Page: body.Page, Published: body.Published}
	want := AssetName(release.Version, runtime.GOOS)
	for _, asset := range body.Assets {
		switch asset.Name {
		case want:
			release.Asset, release.AssetURL, release.AssetSize = asset.Name, asset.URL, asset.Size
		case ChecksumsName:
			release.Checksums = asset.URL
		}
	}
	return release, nil
}

// Newer says whether version a is later than b, comparing
// major.minor.patch as numbers. Anything that isn't a version is never newer.
func Newer(a, b string) bool {
	pa, okA := parseVersion(a)
	pb, okB := parseVersion(b)
	if !okA || !okB {
		return false
	}
	for i := range pa {
		if pa[i] != pb[i] {
			return pa[i] > pb[i]
		}
	}
	return false
}

func parseVersion(v string) ([3]int, bool) {
	var parts [3]int
	v, _, _ = strings.Cut(strings.TrimPrefix(v, "v"), "-")
	fields := strings.Split(v, ".")
	if len(fields) != 3 {
		return parts, false
	}
	for i, field := range fields {
		n, err := strconv.Atoi(field)
		if err != nil || n < 0 {
			return parts, false
		}
		parts[i] = n
	}
	return parts, true
}

// Download fetches a release's file for this computer into folder and checks
// it against the release's checksums, returning where it is. A download that
// doesn't match is deleted.
func Download(ctx context.Context, client *http.Client, release *Release, folder string) (string, error) {
	if release.AssetURL == "" || release.Checksums == "" {
		return "", fmt.Errorf("release %s has no download for this computer", release.Version)
	}
	sums, err := fetch(ctx, client, release.Checksums, 1<<20)
	if err != nil {
		return "", err
	}
	want := checksumFor(string(sums), release.Asset)
	if want == "" {
		return "", fmt.Errorf("release %s doesn't list a checksum for %s", release.Version, release.Asset)
	}
	if err := os.MkdirAll(folder, 0o700); err != nil {
		return "", err
	}
	path := filepath.Join(folder, release.Asset)
	partial := path + ".partial"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, release.AssetURL, nil)
	if err != nil {
		return "", err
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("the download answered %s", resp.Status)
	}
	file, err := os.OpenFile(partial, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o700)
	if err != nil {
		return "", err
	}
	hash := sha256.New()
	_, err = io.Copy(io.MultiWriter(file, hash), io.LimitReader(resp.Body, 1<<30))
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err == nil && hex.EncodeToString(hash.Sum(nil)) != want {
		err = fmt.Errorf("the download of %s didn't match its checksum", release.Asset)
	}
	if err != nil {
		os.Remove(partial)
		return "", err
	}
	return path, os.Rename(partial, path)
}

// checksumFor finds a file's SHA-256 in sha256sum's output.
func checksumFor(sums, name string) string {
	for line := range strings.SplitSeq(sums, "\n") {
		fields := strings.Fields(line)
		if len(fields) == 2 && strings.TrimPrefix(fields[1], "*") == name && len(fields[0]) == 64 {
			return strings.ToLower(fields[0])
		}
	}
	return ""
}

func fetch(ctx context.Context, client *http.Client, url string, limit int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s answered %s", url, resp.Status)
	}
	return io.ReadAll(io.LimitReader(resp.Body, limit))
}
