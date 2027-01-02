package help

import (
	"context"
	"errors"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/dbtest"
	"github.com/clutchlabsapp/mission-flow/server/internal/filestore/filestoretest"
	"github.com/clutchlabsapp/mission-flow/server/internal/migrate"
)

var png = []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR\x00\x00\x00\x01\x00\x00\x00\x01\x08\x06\x00\x00\x00")

// docs is a small documentation set shaped like the real one.
func docs() fstest.MapFS {
	return fstest.MapFS{
		"README.md": {Data: []byte("# MissionFlow documentation\n\n## [Administrator Guide](admin/README.md)\n\n" +
			"## [User Guide](guide/README.md)\n")},
		"guide/README.md": {Data: []byte("[Documentation](../README.md) › User Guide\n\n# User Guide\n\n" +
			"| [Money](money.md) | Gifts |\n| [Activity](activity.md) | Tasks |\n")},
		"guide/activity.md": {Data: []byte("# Activity\n\nLog a call.\n")},
		"guide/money.md": {Data: []byte("[Documentation](../README.md) › [User Guide](README.md)\n\n# Money\n\n" +
			"Record a pledge. See [forms](../admin/forms.md#statuses) and ![a gift](../images/gift.png).\n")},
		"admin/README.md":      {Data: []byte("# Administrator Guide\n\n- [Forms](forms.md)\n")},
		"admin/forms.md":       {Data: []byte("# Forms\n\nPublic pages, and their statuses.\n")},
		"development/notes.md": {Data: []byte("# Notes\n\nInside.\n")},
		"images/gift.png":      {Data: png},
		"compose.yml":          {Data: []byte("services: {}\n")},
	}
}

func TestReadShapesTheDocumentationIntoPages(t *testing.T) {
	pages, err := Read(docs())
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, p := range pages {
		line := p.Slug + " '" + p.Title + "' under " + p.Parent
		if p.AdminOnly {
			line += " (admins)"
		}
		got = append(got, line)
	}
	want := []string{
		"index 'MissionFlow documentation' under ",
		"admin 'Administrator Guide' under README.md (admins)",
		"guide 'User Guide' under README.md",
		"admin/forms 'Forms' under admin/README.md (admins)",
		"development/notes 'Notes' under README.md (admins)",
		"guide/activity 'Activity' under guide/README.md",
		"guide/money 'Money' under guide/README.md",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("pages:\n%s", strings.Join(got, "\n"))
	}
	byID := map[string]Shipped{}
	for _, p := range pages {
		byID[p.Slug] = p
	}
	// The trail of links above the title is dropped, and the order is the
	// parent's.
	if money := byID["guide/money"]; strings.Contains(money.Body, "Documentation") || !strings.HasPrefix(money.Body, "Record a pledge") {
		t.Errorf("money body %q", money.Body)
	}
	if byID["guide/money"].Position != 0 || byID["guide/activity"].Position != 1 || byID["admin"].Position != 0 ||
		byID["guide"].Position != 1 || byID["development/notes"].Position != 1000 {
		t.Errorf("positions %+v", byID)
	}
}

func TestRenderKeepsLinksInTheAppAndDropsAnythingThatCouldRun(t *testing.T) {
	html := Render("## Gifts and pledges\n\nSee [forms](../admin/forms.md#statuses), [the guide](README.md), "+
		"[a site](https://example.org) and ![a gift](../images/gift.png).\n\n<script>alert(1)</script>\n\n"+
		"[bad](javascript:alert(1)) <b onclick=\"x\">bold</b>\n\n| a | b |\n| - | - |\n| 1 | 2 |\n", "guide/money.md")
	for _, want := range []string{
		`<h2 id="gifts-and-pledges">`, `href="/help/admin/forms#statuses"`, `href="/help/guide"`,
		`href="https://example.org" target="_blank" rel="noopener noreferrer"`, `src="/api/help/images/gift.png"`, `<table>`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s in\n%s", want, html)
		}
	}
	for _, unwanted := range []string{"<script", "javascript:", "onclick"} {
		if strings.Contains(html, unwanted) {
			t.Errorf("kept %s in\n%s", unwanted, html)
		}
	}
	if got := Render("[policy](volunteer-policy.md)", BaseOf("", "volunteer-guide")); !strings.Contains(got, `href="/help/volunteer-policy"`) {
		t.Errorf("an administrator's page: %s", got)
	}
}

func migrated(t *testing.T) *db.DB {
	t.Helper()
	d := dbtest.Empty(t)
	if _, err := migrate.Run(context.Background(), d, migrate.All()); err != nil {
		t.Fatal(err)
	}
	return d
}

func TestPagesSyncWithTheDocumentationUntilEdited(t *testing.T) {
	ctx := context.Background()
	d := migrated(t)
	shipped, _ := Read(docs())
	if done, err := Sync(ctx, d, shipped); err != nil || done.Added != 7 {
		t.Fatal(done, err)
	}
	if done, _ := Sync(ctx, d, shipped); done != (Synced{}) {
		t.Errorf("a second start changed %+v", done)
	}
	money, _ := BySlug(ctx, d, "guide/money")
	guide, _ := BySlug(ctx, d, "guide")
	if money == nil || money.ParentID == nil || *money.ParentID != guide.ID || money.Edited() {
		t.Fatalf("money %+v", money)
	}
	money.Body += "Our own note.\n"
	if err := Save(ctx, d, money, nil); err != nil {
		t.Fatal(err)
	}
	notes, _ := BySlug(ctx, d, "development/notes")
	if err := Delete(ctx, d, *notes); err != nil {
		t.Fatal(err)
	}

	// The next version changes every page and adds one.
	next := docs()
	for name, file := range next {
		if strings.HasSuffix(name, ".md") {
			file.Data = append(file.Data, []byte("New in this version.\n")...)
		}
	}
	next["guide/files.md"] = &fstest.MapFile{Data: []byte("# Files\n\nAttach them.\n")}
	shipped, _ = Read(next)
	done, err := Sync(ctx, d, shipped)
	if err != nil || done.Added != 1 || done.Followed != 6 {
		t.Fatalf("%+v %v", done, err)
	}
	activity, _ := BySlug(ctx, d, "guide/activity")
	money, _ = BySlug(ctx, d, "guide/money")
	files, _ := BySlug(ctx, d, "guide/files")
	if !strings.Contains(activity.Body, "New in this version") || activity.Edited() {
		t.Errorf("an unedited page did not follow: %q", activity.Body)
	}
	if strings.Contains(money.Body, "New in this version") || !money.Edited() {
		t.Errorf("an edited page lost its changes: %q", money.Body)
	}
	if files == nil || *files.ParentID != guide.ID {
		t.Errorf("the new page: %+v", files)
	}
	if gone, _ := BySlug(ctx, d, "development/notes"); gone != nil {
		t.Error("a deleted page came back")
	}

	// Reset takes the newest version.
	var latest Shipped
	for _, s := range shipped {
		if s.Source == money.Source {
			latest = s
		}
	}
	if err := Reset(ctx, d, money, latest, nil); err != nil || money.Edited() || !strings.Contains(money.Body, "New in this version") {
		t.Fatalf("reset %v %q", err, money.Body)
	}
}

func TestPagesAreMadeMovedAndDeletedSafely(t *testing.T) {
	ctx := context.Background()
	d := migrated(t)
	shipped, _ := Read(docs())
	Sync(ctx, d, shipped)
	guide, _ := BySlug(ctx, d, "guide")
	policy := Page{Title: "Volunteer policy", Slug: "volunteer-policy", ParentID: &guide.ID, Body: "Be kind.\n"}
	if err := Save(ctx, d, &policy, nil); err != nil || policy.Position != 2 {
		t.Fatalf("%v %d", err, policy.Position)
	}
	for slug, want := range map[string]string{"guide/money": "already uses", "Bad Slug": "cannot be a page's address"} {
		p := Page{Title: "x", Slug: slug, Body: ""}
		if err := Save(ctx, d, &p, nil); err == nil || !strings.Contains(errorReason(err), want) {
			t.Errorf("%s: %v", slug, err)
		}
	}
	if err := Move(ctx, d, guide, &policy.ID, 0); err == nil || !strings.Contains(errorReason(err), "under itself") {
		t.Errorf("a loop: %v", err)
	}
	if err := Move(ctx, d, &policy, &guide.ID, 0); err != nil {
		t.Fatal(err)
	}
	pages, _ := All(ctx, d)
	var order []string
	for _, p := range pages {
		if p.ParentID != nil && *p.ParentID == guide.ID {
			order = append(order, p.Slug)
		}
	}
	if strings.Join(order, ",") != "volunteer-policy,guide/money,guide/activity" {
		t.Errorf("order %v", order)
	}
	if err := Delete(ctx, d, *guide); err == nil || !strings.Contains(errorReason(err), "Move or delete the pages") {
		t.Errorf("a page with pages under it: %v", err)
	}
	if err := Delete(ctx, d, policy); err != nil {
		t.Fatal(err)
	}
	if found := Search(pages, "pledge", 5); len(found) != 1 || found[0].Page.Slug != "guide/money" || !strings.Contains(found[0].Snippet, "Record a pledge") {
		t.Errorf("search %+v", found)
	}
	if found := Search(pages, "user guide", 5); len(found) == 0 || found[0].Page.Slug != "guide" {
		t.Errorf("title first %+v", found)
	}
}

func TestImagesAreStoredOnceAndServedByName(t *testing.T) {
	ctx := context.Background()
	d := migrated(t)
	shipped := docs()
	name, err := SaveImage(ctx, d, nil, shipped, "Gift.PNG", png, "image/png", nil)
	if err != nil || name != "gift-2.png" {
		t.Fatalf("a shipped picture's name: %q %v", name, err)
	}
	again, _ := SaveImage(ctx, d, nil, shipped, "My photo!.png", png, "", nil)
	if again != "my-photo.png" {
		t.Errorf("tidied %q", again)
	}
	var files int
	d.Read.QueryRow(`SELECT COUNT(*) FROM files`).Scan(&files)
	if files != 1 {
		t.Errorf("%d copies of one picture", files)
	}
	if _, err := SaveImage(ctx, d, nil, shipped, "x.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`), "image/svg+xml", nil); err == nil {
		t.Error("an SVG was taken")
	}
	for _, name := range []string{"gift.png", "gift-2.png"} {
		if image, err := ImageByName(ctx, d, nil, shipped, name); err != nil || image == nil || image.ContentType != "image/png" {
			t.Errorf("%s: %+v %v", name, image, err)
		}
	}
	for _, name := range []string{"nope.png", "../README.md", "compose.yml"} {
		if image, _ := ImageByName(ctx, d, nil, shipped, name); image != nil {
			t.Errorf("served %s", name)
		}
	}
}

func errorReason(err error) string {
	var abort api.Abort
	if errors.As(err, &abort) {
		return abort.Reason
	}
	return ""
}

func TestPicturesGoToTheChosenStore(t *testing.T) {
	ctx := context.Background()
	d := migrated(t)
	stores, remote, err := filestoretest.Chosen(ctx, d)
	if err != nil {
		t.Fatal(err)
	}
	name, err := SaveImage(ctx, d, stores, docs(), "logo.png", png, "image/png", nil)
	if err != nil {
		t.Fatal(err)
	}
	var held int
	d.Read.QueryRow(`SELECT COUNT(*) FROM files WHERE store = 'plugin:memory' AND LENGTH(bytes) = 0`).Scan(&held)
	if held != 1 || len(remote.Objects) != 1 {
		t.Errorf("rows naming the store %d, store holds %d", held, len(remote.Objects))
	}
	if image, err := ImageByName(ctx, d, stores, docs(), name); err != nil || image == nil || string(image.Bytes) != string(png) {
		t.Errorf("read back %+v, %v", image, err)
	}
}
