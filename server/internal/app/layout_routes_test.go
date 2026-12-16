package app

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/config"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

func TestLayoutRoutes(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	seedObjects(t, a)
	admin := &auth.Context{UserID: adaID, Name: "Ada", IsAdmin: true}
	if w := callAs(t, a, standardUser, "GET", "/api/admin/layouts", "", nil); w.Code != http.StatusForbidden {
		t.Errorf("not an admin = %d", w.Code)
	}
	var generated meta.LayoutDef
	callAs(t, a, admin, "GET", "/api/admin/layouts/group", "", &generated)
	if len(generated.Sections) != 1 || generated.Sections[0].Label != "Details" {
		t.Errorf("generated = %+v", generated)
	}
	body := `{"sections":[{"label":"Main","fields":[{"fieldApiName":"name"}]}],"listViewColumns":["name"]}`
	if w := callAs(t, a, admin, "PUT", "/api/admin/layouts/group", body, nil); w.Code != http.StatusOK {
		t.Fatalf("save = %d %s", w.Code, w.Body)
	}
	bad := `{"sections":[{"label":"Main","fields":[{"fieldApiName":"nope"}]}]}`
	if w := callAs(t, a, admin, "PUT", "/api/admin/layouts/group", bad, nil); w.Code != http.StatusBadRequest {
		t.Errorf("unknown field = %d", w.Code)
	}
	var saved meta.LayoutDef
	callAs(t, a, admin, "GET", "/api/admin/layouts/group", "", &saved)
	if saved.Sections[0].Label != "Main" {
		t.Errorf("saved = %+v", saved)
	}
	var list []store.LayoutSummary
	callAs(t, a, admin, "GET", "/api/admin/layouts", "", &list)
	found := false
	for _, l := range list {
		found = found || (l.ObjectAPIName == "group" && l.Name == "Group Layout")
	}
	if !found {
		t.Errorf("list = %+v", list)
	}
}

func TestNewLookupsAddRelatedListsToTheirParent(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	seedObjects(t, a)
	admin := &auth.Context{UserID: adaID, Name: "Ada", IsAdmin: true}
	lists := func(object string) []meta.RelatedList {
		t.Helper()
		var layout meta.LayoutDef
		if w := callAs(t, a, admin, "GET", "/api/metadata/objects/"+object+"/layout", "", &layout); w.Code != http.StatusOK {
			t.Fatalf("layout of %s: %d %s", object, w.Code, w.Body)
		}
		return layout.RelatedLists
	}
	save := func(method, path, body string) {
		t.Helper()
		if w := callAs(t, a, admin, method, path, body, nil); w.Code != http.StatusOK {
			t.Fatalf("%s %s: %d %s", method, path, w.Code, w.Body)
		}
	}

	// Person gets a saved layout with no related lists; Group keeps the one
	// made for it.
	save("PUT", "/api/admin/layouts/person", `{"sections":[{"label":"Main","fields":[{"fieldApiName":"name"}]}]}`)
	pet := `{"apiName":"pet","label":"Pet","labelPlural":"Pets","nameField":"name","fields":[
		{"apiName":"name","label":"Name","type":"text"},
		{"apiName":"legs","label":"Legs","type":"number"},
		{"apiName":"home","label":"Home","type":"reference","referenceTo":"group"}%s]}`
	save("POST", "/api/admin/objects", strings.Replace(pet, "%s", "", 1))

	if got := lists("group"); len(got) != 1 || got[0].ChildObject != "pet" || got[0].ViaField != "home" ||
		got[0].Label != "Pets" || strings.Join(got[0].Columns, ",") != "name,legs" {
		t.Errorf("group's made layout lists %+v", got)
	}
	if got := lists("person"); len(got) != 0 {
		t.Errorf("person lists %+v before any pet looks a person up", got)
	}

	// Two lookups at Person: each gets its own list, named by the lookup.
	keepers := `,{"apiName":"keeper","label":"Keeper","type":"reference","referenceTo":"person"},
		{"apiName":"vet","label":"Vet","type":"reference","referenceTo":"person"}`
	save("PUT", "/api/admin/objects/pet", strings.Replace(pet, "%s", keepers, 1))
	got := lists("person")
	if len(got) != 2 || got[0].ViaField != "keeper" || got[0].Label != "Pets (Keeper)" || got[1].ViaField != "vet" {
		t.Fatalf("person's saved layout lists %+v", got)
	}

	// An admin takes one off; saving the pet again doesn't put it back.
	var layout meta.LayoutDef
	callAs(t, a, admin, "GET", "/api/admin/layouts/person", "", &layout)
	layout.RelatedLists = layout.RelatedLists[:1]
	encoded, _ := json.Marshal(layout)
	save("PUT", "/api/admin/layouts/person", string(encoded))
	save("PUT", "/api/admin/objects/pet", strings.Replace(pet, "%s", keepers, 1))
	if got := lists("person"); len(got) != 1 || got[0].ViaField != "keeper" {
		t.Errorf("after removing one, person lists %+v", got)
	}
}
