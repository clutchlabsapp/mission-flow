package plugins

import (
	"context"
	"net/url"
	"strings"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
)

// Limits on what a release may hold, so a plugin cannot fill the server.
const (
	maxFileSize  = 256 << 10
	maxFiles     = 200
	maxCodeSize  = 2 << 20
	fetchTimeout = 60 * time.Second
	// MaxDownload is the most a repository may send for one release.
	MaxDownload = 20 << 20
)

// releaseVersion is a tag as semver reads it, which needs a leading v.
func releaseVersion(tag string) string {
	if strings.HasPrefix(tag, "v") {
		return tag
	}
	return "v" + tag
}

// Release is one tagged release of a plugin, read from its repository.
type Release struct {
	// URL is the repository's address.
	URL string
	// Tag is the release, such as v1.2.0.
	Tag string
	// Commit is the exact commit the tag pointed to when it was fetched. It
	// is what an installation is pinned to.
	Commit   string
	Manifest Manifest
	// Files are the setup files the manifest lists, by path.
	Files map[string][]byte
	// Code is the plugin's logic, built and as written.
	Code Code
}

// Code is a plugin's logic: the script that runs, and the files it was
// built from, which an administrator can read before installing.
type Code struct {
	// Logic is the built script, or empty for a plugin with no logic.
	Logic string `json:"logic,omitempty"`
	// Sources are the code files as written, by path.
	Sources map[string]string `json:"sources,omitempty"`
}

// RepositoryURL checks an address an administrator pasted and returns it in
// full. "github.com/owner/repo" is short for https://github.com/owner/repo.
// Only https is allowed, so the server never reaches a local file or an
// unencrypted address.
func RepositoryURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || strings.Trim(u.Path, "/") == "" {
		return "", api.BadRequest("Enter the plugin's https repository address, such as github.com/owner/repo")
	}
	u.RawQuery, u.Fragment = "", ""
	return strings.TrimSuffix(u.String(), "/"), nil
}

// Source is where releases come from: git repositories, or a stand-in in
// tests.
type Source interface {
	Releases(ctx context.Context, repoURL, token string) ([]string, error)
	Fetch(ctx context.Context, repoURL, tag, token string) (Release, error)
}

// Git reads releases from git repositories over https.
type Git struct{}

func (Git) Releases(ctx context.Context, repoURL, token string) ([]string, error) {
	return Releases(ctx, repoURL, token)
}

func (Git) Fetch(ctx context.Context, repoURL, tag, token string) (Release, error) {
	return Fetch(ctx, repoURL, tag, token)
}
