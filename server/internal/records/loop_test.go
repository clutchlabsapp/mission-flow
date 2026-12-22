package records

import (
	"context"
	"fmt"
	"maps"
	"strings"
	"testing"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
)

// loopFixture is teams and sites that look each other up, twice over, and
// each keep the name of the one that changed last. Changing a team changes
// both sites, which changes both teams, and so on.
type loopFixture struct {
	*fixture
	s          *Service
	team, site meta.ObjectSchema
	teams      [2]string
	sites      [2]string
}

func newLoopFixture(t *testing.T) loopFixture {
	t.Helper()
	f := loopFixture{fixture: newFixture(t)}
	define := func(name, label, other string) meta.ObjectSchema {
		last := func(via string) string {
			return fmt.Sprintf(`"type":"rollup","rollup":{"object":%q,"via":%q,"function":"last","field":"name","orderBy":"updatedAt","resultType":"text"}`, other, via)
		}
		return f.define(t, fmt.Sprintf(`{"apiName":%q,"label":%q,"labelPlural":"%ss","nameField":"name","sharingModel":"publicReadWrite","fields":[
			{"apiName":"name","label":"Name","type":"text"},
			{"apiName":"note","label":"Note","type":"number"},
			{"apiName":"one","label":"One","type":"reference","referenceTo":%q},
			{"apiName":"two","label":"Two","type":"reference","referenceTo":%q},
			{"apiName":"lastOne","label":"Last one",%s},
			{"apiName":"lastTwo","label":"Last two",%s}]}`, name, label, label, other, other, last("one"), last("two")))
	}
	f.site = define("site", "Site", "team")
	f.team = define("team", "Team", "site")
	for i := range f.teams {
		f.teams[i] = f.insert(t, "team", meID, meta.Data{"name": fmt.Sprintf("Team %d", i+1)}, i)
	}
	for i := range f.sites {
		f.sites[i] = f.insert(t, "site", meID, meta.Data{"name": fmt.Sprintf("Site %d", i+1), "one": f.teams[0], "two": f.teams[1]}, i+2)
	}
	full := meta.ObjectPermission{Create: true, Read: true, Edit: true}
	f.s = f.as(meID, map[string]meta.ObjectPermission{"team": full, "site": full})
	return f
}

// link looks both sites up from a team. Doing it for both closes the loop.
func (f loopFixture) link(team string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	_, err := f.s.Update(ctx, f.team, team, meta.Data{"one": f.sites[0], "two": f.sites[1]}, nil)
	return err
}

// all is every record's data, by id.
func (f loopFixture) all(t *testing.T) map[string]string {
	t.Helper()
	data := map[string]string{}
	for schema, ids := range map[*meta.ObjectSchema][2]string{&f.team: f.teams, &f.site: f.sites} {
		for _, id := range ids {
			record, err := f.s.Get(context.Background(), *schema, id)
			if err != nil {
				t.Fatal(err)
			}
			data[id] = fmt.Sprint(record.Data)
		}
	}
	return data
}

func TestRollupsThatSetEachOtherOffSettle(t *testing.T) {
	f := newLoopFixture(t)
	for _, team := range f.teams {
		if err := f.link(team); err != nil {
			t.Fatal(err)
		}
	}
	// They settled on the right values: working them out again changes none.
	settled := f.all(t)
	if err := f.s.Write(context.Background(), "recount", func(tx *db.Tx) error {
		for schema, ids := range map[*meta.ObjectSchema][2]string{&f.team: f.teams, &f.site: f.sites} {
			for _, id := range ids {
				if err := f.s.Recount(context.Background(), tx, *schema, id); err != nil {
					return err
				}
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if again := f.all(t); !maps.Equal(settled, again) {
		t.Errorf("a recount moved them:\nbefore %v\nafter  %v", settled, again)
	}
}

// A plugin that changes a record on every save keeps the loop going, so the
// save is refused, and nothing of it is kept.
func TestACascadeAPluginKeepsGoingIsRefused(t *testing.T) {
	f := newLoopFixture(t)
	n := 0
	f.s.BeforeSave = func(_ context.Context, _ *auth.Context, _ meta.ObjectSchema, _ string, _, _ meta.Data) (meta.Data, error) {
		n++
		return meta.Data{"name": fmt.Sprintf("Name %d", n)}, nil
	}
	for _, team := range f.teams {
		before := f.all(t)
		err := f.link(team)
		if err == nil {
			continue // the loop isn't closed yet
		}
		if !invalid(err) || !strings.Contains(err.Error(), "keep changing each other") {
			t.Fatalf("err = %v, want the loop refused", err)
		}
		if after := f.all(t); !maps.Equal(before, after) {
			t.Errorf("part of the refused save was kept:\nbefore %v\nafter  %v", before, after)
		}
		return
	}
	t.Fatal("the loop was never refused")
}
