package app

import (
	"mime"
	"net/http"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/files"
	"github.com/clutchlabsapp/mission-flow/server/internal/help"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// Everyone signed in reads help; administrators write it, and choose which
// pages are theirs alone.
func (a *App) helpRoutes(router *api.Router) {
	router.Handle("GET /api/help", a.helpPages)
	router.Handle("GET /api/help/search", a.searchHelp)
	router.Handle("GET /api/help/pages/{slug...}", a.helpPage)
	router.HandleWriter("GET /api/help/images/{name}", a.helpImage)
	router.Handle("POST /api/admin/help", a.createHelpPage)
	router.Handle("POST /api/admin/help/preview", a.previewHelp)
	router.Handle("POST /api/admin/help/images", a.uploadHelpImage)
	router.Handle("PUT /api/admin/help/{id}", a.updateHelpPage)
	router.Handle("POST /api/admin/help/{id}/move", a.moveHelpPage)
	router.Handle("POST /api/admin/help/{id}/reset", a.resetHelpPage)
	router.Handle("DELETE /api/admin/help/{id}", a.deleteHelpPage)
}

// helpEntry is a page in the list: enough to draw the tree.
type helpEntry struct {
	ID        string  `json:"id"`
	Slug      string  `json:"slug"`
	Title     string  `json:"title"`
	ParentID  *string `json:"parentId"`
	Position  int     `json:"position"`
	AdminOnly bool    `json:"adminOnly"`
	// Shipped pages came with the server and can be reset; Edited ones
	// differ from that version, and UpdateAvailable ones from a newer
	// version this server brought.
	Shipped         bool `json:"shipped"`
	Edited          bool `json:"edited"`
	UpdateAvailable bool `json:"updateAvailable"`
}

type helpPageBody struct {
	helpEntry
	HTML string `json:"html"`
	// Body is the markdown, for administrators to edit.
	Body      string    `json:"body,omitempty"`
	UpdatedAt *api.Time `json:"updatedAt,omitempty"`
}

// shippedHelp is the documentation's pages by file.
func (a *App) shippedHelp() map[string]help.Shipped {
	pages, err := help.Read(a.HelpDocs)
	if err != nil {
		a.Log.Error("could not read the shipped help pages", "error", err)
	}
	bySource := make(map[string]help.Shipped, len(pages))
	for _, p := range pages {
		bySource[p.Source] = p
	}
	return bySource
}

func (a *App) entryOf(p help.Page, shipped map[string]help.Shipped) helpEntry {
	latest, came := shipped[p.Source]
	return helpEntry{
		ID: p.ID, Slug: p.Slug, Title: p.Title, ParentID: p.ParentID, Position: p.Position, AdminOnly: p.AdminOnly,
		Shipped: p.Source != "", Edited: p.Edited(), UpdateAvailable: came && latest.Hash != p.ShippedHash,
	}
}

// readable is the pages the caller may read: anyone with an admin permission
// type sees all; others
// none that are for administrators, nor any page under one.
func readable(pages []help.Page, caller *auth.Context) []help.Page {
	if caller.HoldsAdmin() {
		return pages
	}
	byID := make(map[string]help.Page, len(pages))
	for _, p := range pages {
		byID[p.ID] = p
	}
	hidden := func(p help.Page) bool {
		for seen := 0; seen <= len(pages); seen++ {
			if p.AdminOnly {
				return true
			}
			if p.ParentID == nil {
				return false
			}
			parent, ok := byID[*p.ParentID]
			if !ok {
				return false
			}
			p = parent
		}
		return true
	}
	out := []help.Page{}
	for _, p := range pages {
		if !hidden(p) {
			out = append(out, p)
		}
	}
	return out
}

func (a *App) readableHelp(r *http.Request) ([]help.Page, *auth.Context, error) {
	caller, err := auth.Require(r)
	if err != nil {
		return nil, nil, err
	}
	pages, err := help.All(r.Context(), a.DB)
	if err != nil {
		return nil, nil, err
	}
	return readable(pages, caller), caller, nil
}

func (a *App) helpPages(r *http.Request) (any, error) {
	pages, _, err := a.readableHelp(r)
	if err != nil {
		return nil, err
	}
	pages = help.Tree(pages)
	shipped := a.shippedHelp()
	out := make([]helpEntry, len(pages))
	for i, p := range pages {
		out[i] = a.entryOf(p, shipped)
	}
	return map[string]any{"pages": out}, nil
}

type helpFound struct {
	Slug    string `json:"slug"`
	Title   string `json:"title"`
	Snippet string `json:"snippet"`
}

func (a *App) searchHelp(r *http.Request) (any, error) {
	pages, _, err := a.readableHelp(r)
	if err != nil {
		return nil, err
	}
	found := help.Search(pages, r.URL.Query().Get("q"), 30)
	out := make([]helpFound, len(found))
	for i, f := range found {
		out[i] = helpFound{Slug: f.Page.Slug, Title: f.Page.Title, Snippet: f.Snippet}
	}
	return map[string]any{"results": out}, nil
}

func (a *App) helpPage(r *http.Request) (any, error) {
	pages, caller, err := a.readableHelp(r)
	if err != nil {
		return nil, err
	}
	slug := r.PathValue("slug")
	for _, p := range pages {
		if p.Slug == slug {
			return a.pageJSON(p, caller), nil
		}
	}
	return nil, api.Fail(http.StatusNotFound, "Help page not found")
}

func (a *App) pageJSON(p help.Page, caller *auth.Context) helpPageBody {
	out := helpPageBody{helpEntry: a.entryOf(p, a.shippedHelp()), HTML: help.Render(p.Body, p.Base()), UpdatedAt: api.TimeOf(p.UpdatedAt)}
	if caller.IsAdmin {
		out.Body = p.Body
	}
	return out
}

// helpImage sends a page's picture, uploaded or shipped. Its name never
// points at other bytes once used, so it caches as attachments do.
func (a *App) helpImage(w http.ResponseWriter, r *http.Request) (any, error) {
	if _, err := auth.Require(r); err != nil {
		return nil, err
	}
	image, err := help.ImageByName(r.Context(), a.DB, a.Files, a.HelpDocs, r.PathValue("name"))
	if err != nil {
		return nil, err
	}
	if image == nil {
		return nil, api.Fail(http.StatusNotFound, "Picture not found")
	}
	headers := w.Header()
	headers.Set("Content-Type", image.ContentType)
	headers.Set("ETag", `"`+image.ETag+`"`)
	headers.Set("Cache-Control", "private, max-age=3600")
	headers.Set("X-Content-Type-Options", "nosniff")
	headers.Set("Content-Security-Policy", "default-src 'none'; sandbox")
	headers.Set("Content-Disposition", mime.FormatMediaType("inline", map[string]string{"filename": r.PathValue("name")}))
	if strings.Contains(r.Header.Get("If-None-Match"), image.ETag) {
		w.WriteHeader(http.StatusNotModified)
		return api.Written{}, nil
	}
	w.Write(image.Bytes)
	return api.Written{}, nil
}

type helpInput struct {
	Title     string  `json:"title"`
	Slug      string  `json:"slug"`
	Body      string  `json:"body"`
	AdminOnly bool    `json:"adminOnly"`
	ParentID  *string `json:"parentId"`
}

func (a *App) createHelpPage(r *http.Request) (any, error) {
	caller, err := auth.RequireAdmin(r)
	if err != nil {
		return nil, err
	}
	var input helpInput
	if err := api.DecodeRequired(r, &input, "title", "slug"); err != nil {
		return nil, err
	}
	p := help.Page{Title: input.Title, Slug: input.Slug, Body: input.Body, AdminOnly: input.AdminOnly, ParentID: input.ParentID}
	if err := help.Save(r.Context(), a.DB, &p, &caller.UserID); err != nil {
		return nil, err
	}
	a.Audit(r, store.AuditHelpCreated, AuditOptions{Target: "helpPage", TargetID: p.ID,
		Detail: map[string]any{"title": p.Title, "slug": p.Slug}})
	return a.pageJSON(p, caller), nil
}

func (a *App) findHelpPage(r *http.Request) (*help.Page, *auth.Context, error) {
	caller, err := auth.RequireAdmin(r)
	if err != nil {
		return nil, nil, err
	}
	p, err := help.ByID(r.Context(), a.DB, r.PathValue("id"))
	if err == nil && p == nil {
		err = api.Fail(http.StatusNotFound, "Help page not found")
	}
	return p, caller, err
}

// updateHelpPage changes a page's words, address and who sees it; moving it
// is moveHelpPage's.
func (a *App) updateHelpPage(r *http.Request) (any, error) {
	p, caller, err := a.findHelpPage(r)
	if err != nil {
		return nil, err
	}
	var input helpInput
	if err := api.DecodeRequired(r, &input, "title", "slug", "body"); err != nil {
		return nil, err
	}
	before := *p
	p.Title, p.Slug, p.Body, p.AdminOnly = input.Title, input.Slug, input.Body, input.AdminOnly
	if err := help.Save(r.Context(), a.DB, p, &caller.UserID); err != nil {
		return nil, err
	}
	detail := map[string]any{"title": p.Title, "slug": p.Slug}
	if before.Slug != p.Slug {
		detail["previousSlug"] = before.Slug
	}
	if before.AdminOnly != p.AdminOnly {
		detail["adminOnly"] = p.AdminOnly
	}
	if before.Body != p.Body {
		detail["bodyChanged"] = true
	}
	a.Audit(r, store.AuditHelpUpdated, AuditOptions{Target: "helpPage", TargetID: p.ID, Detail: detail})
	return a.pageJSON(*p, caller), nil
}

func (a *App) moveHelpPage(r *http.Request) (any, error) {
	p, caller, err := a.findHelpPage(r)
	if err != nil {
		return nil, err
	}
	var input struct {
		ParentID *string `json:"parentId"`
		Position int     `json:"position"`
	}
	if err := api.Decode(r, &input); err != nil {
		return nil, err
	}
	if err := help.Move(r.Context(), a.DB, p, input.ParentID, input.Position); err != nil {
		return nil, err
	}
	a.Audit(r, store.AuditHelpMoved, AuditOptions{Target: "helpPage", TargetID: p.ID,
		Detail: map[string]any{"title": p.Title, "parentId": input.ParentID, "position": p.Position}})
	return a.pageJSON(*p, caller), nil
}

// resetHelpPage puts a shipped page's words back to the version this
// server came with.
func (a *App) resetHelpPage(r *http.Request) (any, error) {
	p, caller, err := a.findHelpPage(r)
	if err != nil {
		return nil, err
	}
	shipped, came := a.shippedHelp()[p.Source]
	if p.Source == "" || !came {
		return nil, api.Fail(http.StatusBadRequest, "'"+p.Title+"' did not come with MissionFlow, so it has no original to go back to")
	}
	if err := help.Reset(r.Context(), a.DB, p, shipped, &caller.UserID); err != nil {
		return nil, err
	}
	a.Audit(r, store.AuditHelpReset, AuditOptions{Target: "helpPage", TargetID: p.ID,
		Detail: map[string]any{"title": p.Title, "slug": p.Slug}})
	return a.pageJSON(*p, caller), nil
}

func (a *App) deleteHelpPage(r *http.Request) (any, error) {
	p, _, err := a.findHelpPage(r)
	if err != nil {
		return nil, err
	}
	if err := help.Delete(r.Context(), a.DB, *p); err != nil {
		return nil, err
	}
	a.Audit(r, store.AuditHelpDeleted, AuditOptions{Target: "helpPage", TargetID: p.ID,
		Detail: map[string]any{"title": p.Title, "slug": p.Slug}})
	return nil, nil
}

// previewHelp renders markdown being edited as the page would show it.
func (a *App) previewHelp(r *http.Request) (any, error) {
	if _, err := auth.RequireAdmin(r); err != nil {
		return nil, err
	}
	var input struct {
		Body   string `json:"body"`
		Slug   string `json:"slug"`
		PageID string `json:"pageId"`
	}
	if err := api.Decode(r, &input); err != nil {
		return nil, err
	}
	base := help.BaseOf("", input.Slug)
	if input.PageID != "" {
		p, err := help.ByID(r.Context(), a.DB, input.PageID)
		if err != nil {
			return nil, err
		}
		if p != nil {
			base = help.BaseOf(p.Source, input.Slug)
		}
	}
	return map[string]string{"html": help.Render(input.Body, base)}, nil
}

// uploadHelpImage takes a multipart form with "file", and returns the
// markdown that shows it.
func (a *App) uploadHelpImage(r *http.Request) (any, error) {
	caller, err := auth.RequireAdmin(r)
	if err != nil {
		return nil, err
	}
	upload, err := readUpload(r, files.MaximumBytes)
	if err != nil {
		return nil, err
	}
	name, err := help.SaveImage(r.Context(), a.DB, a.Files, a.HelpDocs, upload.Filename, upload.Bytes, upload.DeclaredType, &caller.UserID)
	if err != nil {
		return nil, err
	}
	a.Audit(r, store.AuditHelpImageAdd, AuditOptions{Target: "helpImage", TargetID: name,
		Detail: map[string]any{"filename": upload.Filename, "size": len(upload.Bytes)}})
	url := help.ImagePath + name
	return map[string]string{"name": name, "url": url, "markdown": "![](" + url + ")"}, nil
}
