package plugins

import (
	"context"
	"testing"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/storage/memory"

	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/dbtest"
)

func TestPlanningAnInstallReportsADatabaseFailure(t *testing.T) {
	ctx := context.Background()
	i, d := installer(t)
	const repo = "https://github.com/acme/grants"
	first, err := i.Plan(ctx, release(repo, funderJSON))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := i.Install(ctx, first, nil); err != nil {
		t.Fatal(err)
	}
	if _, _, err := i.Remove(ctx, "grants", false); err != nil {
		t.Fatal(err)
	}
	dbtest.Take(t, d).Sweep(t, dbtest.SweepOptions{Name: "planning"}, func(d *db.DB) dbtest.Outcome {
		on := Installer{DB: d, Objects: i.Objects}
		on.Objects.DB = d
		_, err := on.Plan(ctx, release(repo, funderJSON))
		return dbtest.Outcome{Failed: err != nil}
	})
}

func TestAPluginWhoseObjectsOrManifestAreWrongIsRefused(t *testing.T) {
	i, _ := installer(t)
	nameless := `{"apiName": "grants__funder", "label": "Funder", "labelPlural": "Funders", "nameField": "nope",
		"fields": [{"apiName": "name", "label": "Name", "type": "text"}]}`
	if _, err := i.Plan(context.Background(), release("https://github.com/acme/grants", nameless)); statusOf(err) != 400 {
		t.Errorf("an object named by a field it doesn't have: %v", err)
	}
	repo := newPluginRepo(t)
	repo.tag("v1.0.0", repo.commit(map[string]string{ManifestFile: "nonsense"}), false)
	cloned, err := git.Clone(memory.NewStorage(), nil, &git.CloneOptions{URL: repo.url(), ReferenceName: plumbing.NewTagReferenceName("v1.0.0")})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := read(cloned, Release{Tag: "v1.0.0"}); statusOf(err) != 400 {
		t.Errorf("a manifest that isn't one: %v", err)
	}
}

func TestADamagedPluginIsNotLoaded(t *testing.T) {
	for _, bad := range [][2]string{{"nonsense", "[]"}, {"{}", "nonsense"}} {
		_, err := scanLoaded(func(into ...any) error {
			*into[0].(*[]byte), *into[1].(*[]byte) = []byte(bad[0]), []byte(bad[1])
			return nil
		})
		if err == nil {
			t.Errorf("loaded %v", bad)
		}
	}
}
