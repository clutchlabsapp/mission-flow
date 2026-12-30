package records

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
)

// searchFixture adds two objects to the CRM: people, named by a formula so
// search covers their text fields, with a salary note hidden from standard
// users; badges, whose name field is hidden from them; and meters, with
// nothing searchable at all.
func searchFixture(t *testing.T) *fixture {
	t.Helper()
	f := newFixture(t)
	for _, raw := range []string{
		`{"apiName":"person","label":"Person","labelPlural":"People","nameField":"fullName","sharingModel":"publicReadWrite","fields":[
			{"apiName":"first","label":"First","type":"text"},
			{"apiName":"last","label":"Last","type":"text"},
			{"apiName":"salaryNote","label":"Salary note","type":"text"},
			{"apiName":"fullName","label":"Name","type":"formula","formula":"TRIM(first & \" \" & last)","formulaReturnType":"text"}]}`,
		`{"apiName":"badge","label":"Badge","labelPlural":"Badges","nameField":"code","sharingModel":"publicReadWrite","fields":[
			{"apiName":"code","label":"Code","type":"text"}]}`,
		`{"apiName":"meter","label":"Meter","labelPlural":"Meters","nameField":"title","sharingModel":"publicReadWrite","fields":[
			{"apiName":"reading","label":"Reading","type":"number"},
			{"apiName":"title","label":"Title","type":"formula","formula":"reading","formulaReturnType":"number"}]}`,
	} {
		var schema meta.ObjectSchema
		if err := json.Unmarshal([]byte(raw), &schema); err != nil {
			t.Fatal(err)
		}
		f.schemas[schema.APIName] = schema
		exec(t, f.d, `INSERT INTO object_definitions (id, api_name, schema, is_active) VALUES ($1, $2, $3, $4)`,
			db.NewID(), schema.APIName, raw, true)
	}
	return f
}

// searcher is a standard user who may read every object, with the salary
// note and badge codes hidden.
func (f *fixture) searcher(userID string) *Service {
	full := meta.ObjectPermission{Create: true, Read: true, Edit: true, Delete: true}
	return &Service{DB: f.d, Cipher: testCipher, Caller: &auth.Context{UserID: userID, Permissions: meta.PermissionSet{
		Objects: map[string]meta.ObjectPermission{
			"account": full, "contact": full, "note": full, "task": full, "person": full, "badge": full, "meter": full,
		},
		Fields: map[string]meta.FieldAccess{
			"account.tier": meta.FieldHidden, "person.salaryNote": meta.FieldHidden, "badge.code": meta.FieldHidden,
		},
	}}}
}

// index puts every record in the SQLite search index, as saving them
// through the service would have.
func (f *fixture) index(t *testing.T) {
	t.Helper()
	for _, schema := range f.schemas {
		if err := (SearchIndex{Flavor: f.d.Flavor}).Rebuild(context.Background(), f.d.Write, schema); err != nil {
			t.Fatal(err)
		}
	}
}

func groupsOf(results SearchResults) map[string][]string {
	out := map[string][]string{}
	for _, g := range results.Groups {
		for _, m := range g.Matches {
			out[g.ObjectAPIName] = append(out[g.ObjectAPIName], m.Label)
		}
	}
	return out
}

func TestSearchAllFindsOnlyWhatTheCallerMaySee(t *testing.T) {
	f := searchFixture(t)
	ctx := context.Background()
	f.insert(t, "person", otherID, meta.Data{"first": "Ada", "last": "Lovelace", "salaryNote": "globex bonus"}, 5)
	f.insert(t, "badge", otherID, meta.Data{"code": "GLOBEX-7"}, 6)
	// An empty search narrows nothing, so an object with no searchable
	// field must be left out, not matched in full.
	f.insert(t, "meter", otherID, meta.Data{"reading": 42}, 7)
	f.index(t)
	s := f.searcher(meID)

	results, err := s.SearchAll(ctx, "globex")
	if err != nil {
		t.Fatal(err)
	}
	// Globex is someone else's private account; the person matches only
	// through a hidden field; the badge only through its hidden name.
	if len(results.Groups) != 0 {
		t.Errorf("found %v", groupsOf(results))
	}
	results, err = s.SearchAll(ctx, "lovelace")
	if err != nil {
		t.Fatal(err)
	}
	if got := groupsOf(results); len(got) != 1 || len(got["person"]) != 1 || got["person"][0] != "Ada Lovelace" {
		t.Errorf("found %v", got)
	}

	admin := &Service{DB: f.d, Cipher: testCipher, Caller: &auth.Context{UserID: otherID, IsAdmin: true}}
	results, err = admin.SearchAll(ctx, "globex")
	if err != nil {
		t.Fatal(err)
	}
	if got := groupsOf(results); len(got["account"]) != 1 || len(got["person"]) != 1 || len(got["badge"]) != 1 {
		t.Errorf("admin found %v", got)
	}

	noPeople := f.searcher(meID)
	delete(noPeople.Caller.Permissions.Objects, "person")
	if results, err = noPeople.SearchAll(ctx, "lovelace"); err != nil || len(results.Groups) != 0 {
		t.Errorf("without read: %v, %v", groupsOf(results), err)
	}
}

func TestSearchAllRanksAndCaps(t *testing.T) {
	f := searchFixture(t)
	ctx := context.Background()
	f.insert(t, "note", meID, meta.Data{"title": "Big Acme"}, 10)
	f.insert(t, "note", meID, meta.Data{"title": "Acme plan"}, 11)
	f.insert(t, "note", meID, meta.Data{"title": "ACME"}, 9)
	for i := range 7 {
		f.insert(t, "task", meID, meta.Data{"title": fmt.Sprintf("Call zebra %d", i)}, 20+i)
	}
	f.index(t)
	s := f.searcher(meID)

	results, err := s.SearchAll(ctx, "acme")
	if err != nil {
		t.Fatal(err)
	}
	got := groupsOf(results)
	if fmt.Sprint(got["note"]) != "[ACME Acme plan Big Acme]" || fmt.Sprint(got["account"]) != "[Acme]" {
		t.Errorf("found %v", got)
	}
	results, err = s.SearchAll(ctx, "zebra")
	if err != nil {
		t.Fatal(err)
	}
	if len(results.Groups) != 1 || len(results.Groups[0].Matches) != SearchAllPerObject || !results.Groups[0].More {
		t.Errorf("found %+v", results)
	}
	// Newest first when every name matches alike.
	if results.Groups[0].Matches[0].Label != "Call zebra 6" {
		t.Errorf("first = %q", results.Groups[0].Matches[0].Label)
	}
}

func TestSearchAllRefusesShortTerms(t *testing.T) {
	f := searchFixture(t)
	for _, term := range []string{"", "ab", "  a  "} {
		if _, err := f.searcher(meID).SearchAll(context.Background(), term); api.StatusOf(err) != http.StatusBadRequest {
			t.Errorf("%q: %v", term, err)
		}
	}
}

func TestSearchAllTreatsWildcardsAsText(t *testing.T) {
	f := searchFixture(t)
	f.insert(t, "note", meID, meta.Data{"title": "Up 50% now"}, 10)
	f.insert(t, "note", meID, meta.Data{"title": "Up 500 now"}, 11)
	f.index(t)
	results, err := f.searcher(meID).SearchAll(context.Background(), "50%")
	if err != nil {
		t.Fatal(err)
	}
	if got := groupsOf(results); fmt.Sprint(got["note"]) != "[Up 50% now]" {
		t.Errorf("found %v", got)
	}
}

func TestSearchAllFindsAPastedID(t *testing.T) {
	f := searchFixture(t)
	ctx := context.Background()
	s := f.searcher(meID)
	results, err := s.SearchAll(ctx, strings.ToLower(f.mine))
	if err != nil {
		t.Fatal(err)
	}
	if len(results.Groups) != 1 || results.Groups[0].Matches[0].Label != "Acme" {
		t.Errorf("own account: %+v", results)
	}
	// Someone else's private account, and an id nobody has, look the same.
	for _, id := range []string{f.theirs, db.NewID()} {
		if results, err := s.SearchAll(ctx, id); err != nil || len(results.Groups) != 0 {
			t.Errorf("%s: %+v, %v", id, results, err)
		}
	}
}

// A list's own search box on an object with nothing it can match finds
// nothing, rather than ignoring the search and showing every record.
func TestListSearchOnAnObjectWithNothingSearchableFindsNothing(t *testing.T) {
	f := searchFixture(t)
	f.insert(t, "meter", meID, meta.Data{"reading": 42}, 7)
	f.index(t)
	page, err := f.searcher(meID).List(context.Background(), f.schemas["meter"], ListQuery{Search: "zebra"})
	if err != nil || page.Total != 0 {
		t.Errorf("search = %+v, %v", page, err)
	}
	if page, err = f.searcher(meID).List(context.Background(), f.schemas["meter"], ListQuery{}); err != nil || page.Total != 1 {
		t.Errorf("without a search = %+v, %v", page, err)
	}
}
