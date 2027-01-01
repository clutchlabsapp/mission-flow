package app

import (
	"net/http"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/config"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

func TestSidebarFollowsProfileAndAccess(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	seedObjects(t, a)
	admin := &auth.Context{UserID: adaID, Name: "Ada", IsAdmin: true}
	readPeople := meta.PermissionSet{Objects: map[string]meta.ObjectPermission{"person": {Read: true}}}
	staff := &store.Profile{Name: "Staff", Permissions: readPeople}
	if err := store.SaveProfile(t.Context(), a.DB, staff); err != nil {
		t.Fatal(err)
	}
	worker := &auth.Context{UserID: "worker", ProfileID: &staff.ID, Permissions: readPeople}
	var people viewSummary
	callAs(t, a, admin, "POST", "/api/views", `{"name":"Everyone","visibility":"shared","definition":{"objectApiName":"person","columns":["name"]}}`, &people)

	titles := func(groups []navGroupOut) string {
		var parts []string
		for _, g := range groups {
			var links []string
			for _, l := range g.Items {
				links = append(links, l.Title)
			}
			parts = append(parts, g.Title+":"+strings.Join(links, ","))
		}
		return strings.Join(parts, " | ")
	}

	// The standard sidebar, before anyone arranges one.
	var mine myNavOut
	if w := callAs(t, a, worker, "GET", "/api/nav", "", &mine); w.Code != http.StatusOK {
		t.Fatalf("nav = %d %s", w.Code, w.Body)
	}
	if got := titles(mine.Groups); got != ":Home | Objects:People | Analyze:Views,Dashboards,Help" || len(mine.Pins) != 0 {
		t.Errorf("standard = %q", got)
	}

	// A form that shares its entries with a user group. Entry access belongs
	// to groups, and a group's people can hold any profile, so the entries
	// page cannot be put on one profile rather than another.
	desk := &store.Group{Name: "Front desk"}
	if err := store.SaveGroup(t.Context(), a.DB, desk); err != nil {
		t.Fatal(err)
	}
	var made formSummary
	if w := callAs(t, a, admin, "POST", "/api/admin/forms", signUp, &made); w.Code != http.StatusOK {
		t.Fatalf("form = %d %s", w.Code, w.Body)
	}
	share := strings.Replace(signUp, `"definition"`, `"accessRules":[{"apiName":"desk","label":"Desk","groups":["`+strings.ToLower(desk.ID)+`"],"access":"read"}],"definition"`, 1)
	if w := callAs(t, a, admin, "PUT", "/api/admin/forms/"+made.ID, share, nil); w.Code != http.StatusOK {
		t.Fatalf("share = %d %s", w.Code, w.Body)
	}

	// The builder offers what each profile can open, saying which can.
	helpers := &store.Profile{Name: "Helpers"}
	if err := store.SaveProfile(t.Context(), a.DB, helpers); err != nil {
		t.Fatal(err)
	}
	var options sidebarOptionsOut
	if w := callAs(t, a, admin, "GET", "/api/admin/sidebar-options", "", &options); w.Code != http.StatusOK || len(options.Standard) == 0 {
		t.Fatalf("options = %d %s", w.Code, w.Body)
	}
	offered := map[string][]string{}
	for _, o := range options.Options {
		offered[string(o.Type)+":"+o.Ref] = o.Profiles
	}
	if p := offered["object:person"]; !hasID(p, staff.ID) || hasID(p, helpers.ID) {
		t.Errorf("person = %v", p)
	}
	if p := offered["object:group"]; hasID(p, staff.ID) || hasID(p, helpers.ID) {
		t.Errorf("groups = %v", p)
	}
	if p := offered["page:home"]; !hasID(p, staff.ID) || !hasID(p, helpers.ID) {
		t.Errorf("home = %v", p)
	}
	// The entries page is offered to every profile, since the group's people
	// could hold any of them.
	if p := offered["page:entries"]; !hasID(p, staff.ID) || !hasID(p, helpers.ID) {
		t.Errorf("entries = %v", p)
	}

	sidebar := func(profiles, items string) string {
		return `{"name":"Work","profiles":[` + profiles + `],"groups":[{"title":"Work","items":[` + items + `]},{"title":"Empty","items":[]}]}`
	}
	both := `"` + staff.ID + `","` + helpers.ID + `"`
	for items, want := range map[string]string{
		`{"type":"object","ref":"group"}`:                         "None of the profiles using this sidebar can read Groups",
		`{"type":"object","ref":"spaceship"}`:                     "There is no object 'spaceship'",
		`{"type":"view","ref":"` + adaID + `"}`:                   "names a view that none of its profiles can open",
		`{"type":"record","ref":"person/` + adaID + `"}`:          "Records can be pinned",
		`{"type":"link","ref":"javascript:alert(1)","title":"x"}`: "could not be read",
	} {
		if w := callAs(t, a, admin, "POST", "/api/admin/sidebars", sidebar(both, items), nil); w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), want) {
			t.Errorf("%s: %d %s", items, w.Code, w.Body)
		}
	}
	if w := callAs(t, a, worker, "POST", "/api/admin/sidebars", sidebar(both, ""), nil); w.Code != http.StatusForbidden {
		t.Errorf("as staff = %d", w.Code)
	}
	// People only Staff can read is allowed on a sidebar Helpers share.
	good := sidebar(both, `{"type":"view","ref":"`+people.ID+`","title":"Our people"},{"type":"object","ref":"person"},
		{"type":"link","ref":"https://example.org/handbook","title":"Handbook"}`)
	var built sidebarSummary
	if w := callAs(t, a, admin, "POST", "/api/admin/sidebars", good, &built); w.Code != http.StatusOK || len(built.Groups) != 2 || len(built.Profiles) != 2 {
		t.Fatalf("save = %d %s", w.Code, w.Body)
	}

	// The worker gets the arranged sidebar, without its empty group.
	callAs(t, a, worker, "GET", "/api/nav", "", &mine)
	if got := titles(mine.Groups); got != "Work:Our people,People,Handbook" {
		t.Errorf("arranged = %q", got)
	}
	if l := mine.Groups[0].Items; l[0].To != "/views/"+people.ID || l[1].To != "/o/person" || l[2].Href != "https://example.org/handbook" {
		t.Errorf("links = %+v", l)
	}
	// Someone sharing the sidebar without read access gets only the link.
	helper := &auth.Context{UserID: "helper", ProfileID: &helpers.ID}
	callAs(t, a, helper, "GET", "/api/nav", "", &mine)
	if got := titles(mine.Groups); got != "Work:Handbook" {
		t.Errorf("without access = %q", got)
	}

	// Pins: in order, without repeats, records by their current name.
	var ada records.Record
	callAs(t, a, admin, "POST", "/api/records/person", `{"data":{"name":"Ada"}}`, &ada)
	pins := `{"pins":[{"type":"record","ref":"person/` + ada.ID + `"},{"type":"page","ref":"dashboards"},{"type":"page","ref":"dashboards"}]}`
	var saved []navLink
	if w := callAs(t, a, admin, "PUT", "/api/nav/pins", pins, &saved); w.Code != http.StatusOK || len(saved) != 2 {
		t.Fatalf("pins = %d %s", w.Code, w.Body)
	}
	callAs(t, a, admin, "PATCH", "/api/records/person/"+ada.ID, `{"data":{"name":"Ada Lovelace"},`+loadedAt(ada)+`}`, nil)
	callAs(t, a, admin, "GET", "/api/nav", "", &mine)
	if len(mine.Pins) != 2 || mine.Pins[0].Title != "Ada Lovelace" || mine.Pins[0].To != "/o/person/"+ada.ID || mine.Pins[1].Title != "Dashboards" {
		t.Errorf("pins = %+v", mine.Pins)
	}
	many := ""
	for i := range 51 {
		many += `{"type":"link","title":"x","ref":"https://example.org/` + string(rune('a'+i%26)) + strings.Repeat("x", i/26) + `"},`
	}
	if w := callAs(t, a, admin, "PUT", "/api/nav/pins", `{"pins":[`+strings.TrimSuffix(many, ",")+`]}`, nil); w.Code != http.StatusBadRequest {
		t.Errorf("51 pins = %d", w.Code)
	}

	// Deleting the sidebar brings back the standard one.
	if w := callAs(t, a, admin, "DELETE", "/api/admin/sidebars/"+built.ID, "", nil); w.Code != http.StatusNoContent {
		t.Errorf("delete = %d %s", w.Code, w.Body)
	}
	callAs(t, a, worker, "GET", "/api/nav", "", &mine)
	if got := titles(mine.Groups); !strings.HasPrefix(got, ":Home") {
		t.Errorf("after reset = %q", got)
	}
}

func TestSidebarKeysTheTitlesItWroteItself(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	seedObjects(t, a)
	admin := &auth.Context{UserID: adaID, Name: "Ada", IsAdmin: true}
	// A title the app wrote travels with the key the web looks it up in, so
	// its words can change with the language the person chose. A name someone
	// gave a thing has no key, and is shown exactly as they typed it.
	var mine myNavOut
	callAs(t, a, admin, "GET", "/api/nav", "", &mine)
	var keyed []string
	for _, g := range mine.Groups {
		if g.TitleKey != "" {
			keyed = append(keyed, "group:"+g.Title+"="+g.TitleKey)
		}
		for _, l := range g.Items {
			if l.TitleKey != "" {
				keyed = append(keyed, "link:"+l.Title+"="+l.TitleKey)
			}
		}
	}
	for _, want := range []string{
		"link:Home=nav.page.home", "link:Views=nav.page.views", "link:Help=nav.page.help",
		"group:Objects=nav.group.objects", "group:Analyze=nav.group.analyze",
	} {
		if !hasID(keyed, want) {
			t.Errorf("%s missing from %v", want, keyed)
		}
	}
	// A pin keeps the key of the page it points at, and a record's name is
	// never looked up.
	var ada records.Record
	callAs(t, a, admin, "POST", "/api/records/person", `{"data":{"name":"Ada"}}`, &ada)
	var saved []navLink
	callAs(t, a, admin, "PUT", "/api/nav/pins", `{"pins":[{"type":"page","ref":"home"},{"type":"record","ref":"person/`+ada.ID+`"}]}`, &saved)
	if len(saved) != 2 || saved[0].TitleKey != "nav.page.home" || saved[1].TitleKey != "" {
		t.Errorf("pins = %+v", saved)
	}
}

func hasID(ids []string, id string) bool {
	for _, x := range ids {
		if strings.EqualFold(x, id) {
			return true
		}
	}
	return false
}
