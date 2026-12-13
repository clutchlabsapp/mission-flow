package plugins

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing/object"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
)

// pluginRepo makes a repository on disk with a plugin's files committed.
type pluginRepo struct {
	t    *testing.T
	dir  string
	repo *git.Repository
}

func newPluginRepo(t *testing.T) *pluginRepo {
	dir := t.TempDir()
	repo, err := git.PlainInit(dir, false)
	if err != nil {
		t.Fatal(err)
	}
	return &pluginRepo{t: t, dir: dir, repo: repo}
}

func (r *pluginRepo) url() string { return "file://" + r.dir }

var signature = &object.Signature{Name: "Test", Email: "test@example.com", When: time.Unix(1700000000, 0)}

// commit writes files and commits them, returning the commit hash.
func (r *pluginRepo) commit(files map[string]string) string {
	r.t.Helper()
	tree, err := r.repo.Worktree()
	if err != nil {
		r.t.Fatal(err)
	}
	for name, body := range files {
		full := filepath.Join(r.dir, name)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			r.t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			r.t.Fatal(err)
		}
		if _, err := tree.Add(name); err != nil {
			r.t.Fatal(err)
		}
	}
	hash, err := tree.Commit("release", &git.CommitOptions{Author: signature})
	if err != nil {
		r.t.Fatal(err)
	}
	return hash.String()
}

func (r *pluginRepo) tag(name, commit string, annotated bool) {
	r.t.Helper()
	var opts *git.CreateTagOptions
	if annotated {
		opts = &git.CreateTagOptions{Tagger: signature, Message: name}
	}
	head, err := r.repo.Head()
	if err != nil {
		r.t.Fatal(err)
	}
	if head.Hash().String() != commit {
		r.t.Fatalf("tagging %s, which is not the latest commit", commit)
	}
	if _, err := r.repo.CreateTag(name, head.Hash(), opts); err != nil {
		r.t.Fatal(err)
	}
}

func manifestFor(version string) string {
	return `{"format": 1, "id": "grants", "name": "Grants", "version": "` + version + `",
		"setup": {"objects": ["objects/grant.json"]}}`
}

func TestReleasesAreFetchedAtTheirTag(t *testing.T) {
	repo := newPluginRepo(t)
	first := repo.commit(map[string]string{ManifestFile: manifestFor("1.0.0"), "objects/grant.json": `{"v": 1}`})
	repo.tag("v1.0.0", first, false)
	second := repo.commit(map[string]string{ManifestFile: manifestFor("1.1.0"), "objects/grant.json": `{"v": 2}`})
	repo.tag("v1.1.0", second, true)
	repo.tag("not-a-release", second, false)
	ctx := context.Background()

	tags, err := Releases(ctx, repo.url(), "")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(tags, " ") != "v1.1.0 v1.0.0" {
		t.Fatalf("releases are %v, want newest first and only versions", tags)
	}

	for _, want := range []struct{ tag, commit, body string }{
		{"v1.0.0", first, `{"v": 1}`},
		{"v1.1.0", second, `{"v": 2}`}, // annotated
	} {
		release, err := Fetch(ctx, repo.url(), want.tag, "")
		if err != nil {
			t.Fatalf("%s: %v", want.tag, err)
		}
		if release.Commit != want.commit || release.Manifest.ID != "grants" ||
			string(release.Files["objects/grant.json"]) != want.body {
			t.Fatalf("%s fetched as %+v", want.tag, release)
		}
	}
}

func TestBadReleasesAreRefused(t *testing.T) {
	repo := newPluginRepo(t)
	hash := repo.commit(map[string]string{ManifestFile: manifestFor("2.0.0")})
	repo.tag("v1.0.0", hash, false) // the manifest says 2.0.0 and its file is missing
	ctx := context.Background()

	for tag, reason := range map[string]string{
		"v1.0.0": "tagged v1.0.0 but its manifest says version 2.0.0",
		"v9.9.9": "no such release",
		"main":   "not a release tag",
	} {
		_, err := Fetch(ctx, repo.url(), tag, "")
		if abort, ok := err.(api.Abort); !ok || !strings.Contains(abort.Reason, reason) {
			t.Fatalf("%s: got %v, want %q", tag, err, reason)
		}
	}

	repo.tag("v2.0.0", hash, false)
	if _, err := Fetch(ctx, repo.url(), "v2.0.0", ""); err == nil || !strings.Contains(err.Error(), "no objects/grant.json") {
		t.Fatalf("a missing setup file gave %v", err)
	}
}

func TestRepositoryAddresses(t *testing.T) {
	for raw, want := range map[string]string{
		"github.com/acme/grants":               "https://github.com/acme/grants",
		" https://gitlab.com/acme/grants.git/": "https://gitlab.com/acme/grants.git",
		"https://codeberg.org/acme/grants?x=1": "https://codeberg.org/acme/grants",
		"http://github.com/acme/grants":        "",
		"file:///etc":                          "",
		"https://user:pw@github.com/acme/g":    "",
		"github.com":                           "",
	} {
		got, err := RepositoryURL(raw)
		if (err != nil) != (want == "") || got != want {
			t.Errorf("%q gave %q, %v; want %q", raw, got, err, want)
		}
	}
}

func TestLogicIsReadAndBuilt(t *testing.T) {
	repo := newPluginRepo(t)
	manifest := `{"format": 1, "id": "grants", "name": "Grants", "version": "1.0.0",
		"logic": {"entry": "logic/index.ts"}}`
	hash := repo.commit(map[string]string{
		ManifestFile:                    manifest,
		"logic/index.ts":                `import { double } from "./math"; export const run = () => double(21)`,
		"logic/math.ts":                 `export const double = (n: number) => n * 2`,
		"logic/README.md":               `not code, left out`,
		"logic/node_modules/x/index.js": `left out`,
		"other/secret.ts":               `outside the folder, left out`,
	})
	repo.tag("v1.0.0", hash, false)
	release, err := Fetch(context.Background(), repo.url(), "v1.0.0", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(release.Code.Sources) != 2 || release.Code.Sources["logic/math.ts"] == "" || !strings.Contains(release.Code.Logic, "__plugin") {
		t.Fatalf("got %+v", release.Code)
	}

	broken := repo.commit(map[string]string{"logic/index.ts": `import fs from "fs"; export const x = fs`,
		ManifestFile: strings.Replace(manifest, "1.0.0", "1.0.1", 1)})
	repo.tag("v1.0.1", broken, false)
	if _, err := Fetch(context.Background(), repo.url(), "v1.0.1", ""); err == nil || !strings.Contains(err.Error(), "may not use") {
		t.Fatalf("a refused import gave %v", err)
	}
}

func TestRepositoriesInsideTheNetworkAreRefused(t *testing.T) {
	_, err := Releases(context.Background(), "https://127.0.0.1/acme/grants", "")
	if err == nil || !strings.Contains(err.Error(), "not on the public internet") {
		t.Errorf("a local repository = %v", err)
	}
}
