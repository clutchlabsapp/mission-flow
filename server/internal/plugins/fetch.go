package plugins

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/config"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/go-git/go-git/v5/plumbing/transport"
	"github.com/go-git/go-git/v5/plumbing/transport/client"
	githttp "github.com/go-git/go-git/v5/plumbing/transport/http"
	"github.com/go-git/go-git/v5/storage/memory"
	"golang.org/x/mod/semver"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/netguard"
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

// Repositories are reached only at public addresses, and no answer is read
// past MaxDownload, however the repository's name resolves or redirects.
func init() {
	client.InstallProtocol("https", githttp.NewClient(&http.Client{
		Transport: netguard.Capped(netguard.Transport(), MaxDownload),
		Timeout:   fetchTimeout,
	}))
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

// auth signs in to a private repository with a token, which every common git
// host accepts as the password.
func auth(token string) transport.AuthMethod {
	if token == "" {
		return nil
	}
	return &githttp.BasicAuth{Username: "x-access-token", Password: token}
}

// Releases lists a repository's release tags, newest first. A release tag is
// a version such as v1.2.0; other tags are left out.
func Releases(ctx context.Context, repoURL, token string) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, fetchTimeout)
	defer cancel()
	remote := git.NewRemote(memory.NewStorage(), &config.RemoteConfig{Name: "origin", URLs: []string{repoURL}})
	refs, err := remote.ListContext(ctx, &git.ListOptions{Auth: auth(token)})
	if err != nil {
		return nil, unreachable(err)
	}
	var tags []string
	for _, ref := range refs {
		if !ref.Name().IsTag() {
			continue
		}
		tag := ref.Name().Short()
		if semver.IsValid(releaseVersion(tag)) && !slices.Contains(tags, tag) {
			tags = append(tags, tag)
		}
	}
	slices.SortFunc(tags, func(a, b string) int {
		return semver.Compare(releaseVersion(b), releaseVersion(a))
	})
	return tags, nil
}

// releaseVersion is a tag as semver reads it, which needs a leading v.
func releaseVersion(tag string) string {
	if strings.HasPrefix(tag, "v") {
		return tag
	}
	return "v" + tag
}

// Fetch reads one release: the commit its tag points to, its manifest, and
// the setup files the manifest lists. Nothing is written to disk.
func Fetch(ctx context.Context, repoURL, tag, token string) (Release, error) {
	release := Release{URL: repoURL, Tag: tag}
	if !semver.IsValid(releaseVersion(tag)) {
		return release, api.BadRequest("'%s' is not a release tag, such as v1.2.0", tag)
	}
	ctx, cancel := context.WithTimeout(ctx, fetchTimeout)
	defer cancel()
	repo, err := git.CloneContext(ctx, memory.NewStorage(), nil, &git.CloneOptions{
		URL:           repoURL,
		Auth:          auth(token),
		ReferenceName: plumbing.NewTagReferenceName(tag),
		SingleBranch:  true,
		Depth:         1,
		Tags:          git.NoTags,
	})
	if err != nil {
		return release, unreachable(err)
	}
	return read(repo, release)
}

// read reads the release's tag from a downloaded repository.
func read(repo *git.Repository, release Release) (Release, error) {
	tag := release.Tag
	commit, err := tagCommit(repo, tag)
	if err != nil {
		return release, err
	}
	release.Commit = commit.Hash.String()
	tree, err := commit.Tree()
	if err != nil {
		return release, damaged(tag, err)
	}
	data, err := readFile(tree, ManifestFile)
	if err != nil {
		return release, err
	}
	if release.Manifest, err = ParseManifest(data); err != nil {
		return release, err
	}
	if v := release.Manifest.Version; releaseVersion(v) != releaseVersion(tag) {
		return release, api.BadRequest("The release is tagged %s but its manifest says version %s", tag, v)
	}
	if len(release.Manifest.Setup.Objects) > maxFiles {
		return release, api.BadRequest("The plugin lists more than %d files", maxFiles)
	}
	release.Files = map[string][]byte{}
	for _, file := range release.Manifest.Setup.Objects {
		if release.Files[file], err = readFile(tree, file); err != nil {
			return release, err
		}
	}
	if logic := release.Manifest.Logic; logic != nil {
		sources, err := readCode(tree, path.Dir(logic.Entry))
		if err != nil {
			return release, err
		}
		if release.Code.Logic, err = Bundle(sources, logic.Entry); err != nil {
			return release, err
		}
		release.Code.Sources = map[string]string{}
		for name, data := range sources {
			release.Code.Sources[name] = string(data)
		}
	}
	return release, nil
}

// readCode reads the code files in a folder and below, within the limits.
func readCode(tree *object.Tree, folder string) (map[string][]byte, error) {
	sub, err := tree.Tree(folder)
	if err != nil {
		return nil, api.BadRequest("The release has no folder %s", folder)
	}
	files := map[string][]byte{}
	total := 0
	err = sub.Files().ForEach(func(f *object.File) error {
		if !isCode(f.Name) || strings.Contains(f.Name, "node_modules/") {
			return nil
		}
		name := path.Join(folder, f.Name)
		if len(files) == maxFiles {
			return api.BadRequest("%s holds more than %d code files", folder, maxFiles)
		}
		data, err := readFile(tree, name)
		if err != nil {
			return err
		}
		if total += len(data); total > maxCodeSize {
			return api.BadRequest("The code in %s is larger than %d MB", folder, maxCodeSize>>20)
		}
		files[name] = data
		return nil
	})
	if err != nil && !api.IsAbort(err) {
		err = damaged(folder, err)
	}
	return files, err
}

// tagCommit is the commit a tag points to, through an annotated tag if it is
// one.
func tagCommit(repo *git.Repository, tag string) (*object.Commit, error) {
	ref, err := repo.Reference(plumbing.NewTagReferenceName(tag), true)
	if err != nil {
		return nil, api.BadRequest("The repository has no release %s", tag)
	}
	hash := ref.Hash()
	if annotated, err := repo.TagObject(hash); err == nil {
		hash = annotated.Target
	}
	commit, err := repo.CommitObject(hash)
	if err != nil {
		return nil, damaged(tag, err)
	}
	return commit, nil
}

// damaged is a release whose repository was downloaded but can't be read.
func damaged(what string, err error) error {
	return api.BadRequest("The repository's copy of %s can't be read: %v", what, err)
}

// readFile reads one file from a release, refusing a missing or large one.
func readFile(tree *object.Tree, name string) ([]byte, error) {
	file, err := tree.File(name)
	if errors.Is(err, object.ErrFileNotFound) {
		return nil, api.BadRequest("The release has no %s", name)
	}
	if err != nil {
		return nil, damaged(name, err)
	}
	if file.Size > maxFileSize {
		return nil, api.BadRequest("%s is larger than %d KB", name, maxFileSize>>10)
	}
	reader, err := file.Reader()
	if err != nil {
		return nil, damaged(name, err)
	}
	defer reader.Close()
	return io.ReadAll(io.LimitReader(reader, maxFileSize))
}

// unreachable explains a repository that could not be read. A private
// repository answers as if it did not exist, so both are covered.
func unreachable(err error) error {
	switch {
	case errors.Is(err, transport.ErrRepositoryNotFound), errors.Is(err, transport.ErrAuthenticationRequired),
		errors.Is(err, transport.ErrAuthorizationFailed):
		return api.BadRequest("The repository was not found. If it is private, add a token that can read it")
	case errors.Is(err, plumbing.ErrReferenceNotFound), errors.Is(err, git.NoMatchingRefSpecError{}):
		return api.BadRequest("The repository has no such release")
	case errors.Is(err, context.DeadlineExceeded):
		return api.BadRequest("The repository took too long to answer")
	case errors.Is(err, netguard.ErrNotPublic):
		return api.BadRequest("The repository is not on the public internet, so plugins can't be installed from it")
	case errors.Is(err, netguard.ErrTooLarge):
		return api.BadRequest("The release is larger than %d MB, which is the most a plugin may download", MaxDownload>>20)
	}
	return api.BadRequest("The repository could not be read: %v", err)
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
