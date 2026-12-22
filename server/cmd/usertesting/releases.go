package main

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"os"
	"path/filepath"
	"slices"

	"github.com/clutchlabsapp/mission-flow/server/internal/plugins"
)

// releasesIn is a folder standing in for a plugin's repository. A release's
// commit is made from its tag.
type releasesIn string

func (f releasesIn) Releases(context.Context, string, string) ([]string, error) {
	entries, err := os.ReadDir(string(f))
	if err != nil {
		return nil, err
	}
	var tags []string
	for _, e := range entries {
		tags = append(tags, e.Name())
	}
	slices.SortFunc(tags, func(a, b string) int {
		if plugins.Newer(a, b) {
			return -1
		}
		return 1
	})
	return tags, nil
}

func (f releasesIn) Fetch(_ context.Context, repoURL, tag, _ string) (plugins.Release, error) {
	release, err := plugins.ReadRelease(os.DirFS(filepath.Join(string(f), filepath.Base(tag))), repoURL)
	commit := sha1.Sum([]byte(tag))
	release.Tag, release.Commit = tag, hex.EncodeToString(commit[:])
	return release, err
}
