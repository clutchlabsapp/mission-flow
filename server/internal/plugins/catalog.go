package plugins

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"
	"golang.org/x/mod/semver"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/netguard"
	"github.com/clutchlabsapp/mission-flow/server/internal/version"
)

// The catalog is a list of reviewed plugins kept in a public repository. It
// holds what someone needs to browse and choose; the rest is in each
// plugin's own manifest, read when an administrator picks one.

// CatalogFormat is the list format this server reads.
const CatalogFormat = 1

const (
	maxCatalogSize = 1 << 20
	catalogTimeout = 15 * time.Second
)

// CatalogEntry is one plugin in the list.
type CatalogEntry struct {
	// ID is the plugin's namespace: everything it adds is named ID__something.
	ID       string `yaml:"id" json:"id"`
	Name     string `yaml:"name" json:"name"`
	Summary  string `yaml:"summary" json:"summary"`
	Author   string `yaml:"author" json:"author"`
	Category string `yaml:"category" json:"category"`
	Repo     string `yaml:"repo" json:"repo"`
	// Version is the release tag that was reviewed, and Commit the commit
	// it pointed to then.
	Version string `yaml:"version" json:"version"`
	Commit  string `yaml:"commit" json:"commit"`
	// Requires is the oldest MissionFlow it works with, such as v2026.12.21.
	Requires string `yaml:"requires" json:"requires,omitempty"`
	// Server is a plugin that doesn't work on the desktop app. Its manifest
	// decides that; this lets the list say so before anyone looks.
	Server bool `yaml:"server" json:"-"`
}

// Supported is whether this MissionFlow is new enough for the plugin.
func (e CatalogEntry) Supported() bool { return e.Requires == "" || version.AtLeast(e.Requires) }

var commitPattern = regexp.MustCompile(`^[0-9a-f]{40}$`)

// ParseCatalog reads the list. An entry that can't be used is left out, so
// one mistake doesn't hide the rest, and keys this server doesn't know are
// ignored, so the list can grow.
func ParseCatalog(data []byte) ([]CatalogEntry, error) {
	var list struct {
		Format  int         `yaml:"format"`
		Plugins []yaml.Node `yaml:"plugins"`
	}
	if err := yaml.Unmarshal(data, &list); err != nil {
		return nil, api.BadRequest("The plugin catalog can't be read: %v", err)
	}
	if list.Format != CatalogFormat {
		return nil, api.BadRequest("The plugin catalog is in format %d; this MissionFlow reads format %d", list.Format, CatalogFormat)
	}
	entries, seen := []CatalogEntry{}, map[string]bool{}
	for _, node := range list.Plugins {
		var e CatalogEntry
		if node.Decode(&e) != nil {
			continue
		}
		repo, err := RepositoryURL(e.Repo)
		if err != nil || seen[e.ID] || !idPattern.MatchString(e.ID) || slices.Contains(reservedIDs, e.ID) || !commitPattern.MatchString(e.Commit) ||
			!semver.IsValid(releaseVersion(e.Version)) || strings.TrimSpace(e.Name) == "" ||
			len(e.Name) > 80 || len(e.Summary) > 300 || len(e.Author) > 80 || len(e.Category) > 40 ||
			(e.Requires != "" && !versionValid(e.Requires)) {
			continue
		}
		e.Repo, seen[e.ID] = repo, true
		entries = append(entries, e)
	}
	return entries, nil
}

// FetchCatalog downloads the list, from a public address only.
func FetchCatalog(ctx context.Context, url string) ([]byte, error) {
	return fetchCatalog(ctx, url, netguard.Transport())
}

func fetchCatalog(ctx context.Context, url string, over http.RoundTripper) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, catalogTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	client := &http.Client{Transport: netguard.Capped(over, maxCatalogSize)}
	response, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("the catalog's address answered %d", response.StatusCode)
	}
	return io.ReadAll(response.Body)
}

// Newer is whether one release tag comes after another.
func Newer(tag, than string) bool {
	return semver.Compare(releaseVersion(tag), releaseVersion(than)) > 0
}

// Newest is the newest of a repository's releases, given newest first. A
// trial release, such as v2.0.0-rc1, counts only for someone on one.
func Newest(tags []string, installed string) string {
	for _, tag := range tags {
		if semver.Prerelease(releaseVersion(tag)) == "" || semver.Prerelease(releaseVersion(installed)) != "" {
			return tag
		}
	}
	return ""
}
