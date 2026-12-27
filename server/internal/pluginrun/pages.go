package pluginrun

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins/jsvm"
)

// A plugin's public page is one anyone can open, signed in or not. The
// plugin offers it in its manifest; it stays off until an administrator
// turns it on at an address, which the site_pages table keeps, so no two
// pages share one. Opening it runs pages.<id>(request, context) as the
// plugin, reading only, and the answer is drawn on the server: MissionFlow's
// own parts, or the plugin's HTML, cleaned, under a sandbox that gives it
// no way into anyone's signed-in session.

// pagePrefix starts the hook of a log line that records a page opened.
const pagePrefix = "pages."

// SitePage is a page turned on, where it lives.
type SitePage struct {
	Address  string `json:"address"`
	PluginID string `json:"pluginId"`
	PageID   string `json:"pageId"`
	Front    bool   `json:"front"`
}

// SitePages are the pages turned on, of one plugin or, with "", of all.
func (r *Runner) SitePages(ctx context.Context, pluginID string) ([]SitePage, error) {
	query := `SELECT address, plugin_id, page_id, is_front FROM site_pages`
	args := []any{}
	if pluginID != "" {
		query += ` WHERE plugin_id = $1`
		args = append(args, pluginID)
	}
	rows, err := r.DB.Read.QueryContext(ctx, query+` ORDER BY address`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	pages := []SitePage{}
	for rows.Next() {
		var p SitePage
		if err := rows.Scan(&p.Address, &p.PluginID, &p.PageID, &p.Front); err != nil {
			return nil, err
		}
		pages = append(pages, p)
	}
	return pages, rows.Err()
}

// PageAt is the page turned on at an address, of a plugin that is on, or
// nil. An address MissionFlow has since taken for itself is its own.
func (r *Runner) PageAt(ctx context.Context, address string) (*plugins.Loaded, *plugins.Page, error) {
	if plugins.AddressReserved(address) {
		return nil, nil, nil
	}
	return r.pageWhere(ctx, `address = $1`, address)
}

// FrontPage is the page chosen as the front page, if it is on, or nil.
func (r *Runner) FrontPage(ctx context.Context) (*plugins.Loaded, *plugins.Page, error) {
	return r.pageWhere(ctx, `is_front = $1`, true)
}

func (r *Runner) pageWhere(ctx context.Context, where string, arg any) (*plugins.Loaded, *plugins.Page, error) {
	var pluginID, pageID string
	err := r.DB.Read.QueryRowContext(ctx, `SELECT plugin_id, page_id FROM site_pages WHERE `+where, arg).Scan(&pluginID, &pageID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	active, err := r.Active(ctx)
	if err != nil {
		return nil, nil, err
	}
	for _, l := range active {
		if l.Manifest.ID == pluginID {
			if page := l.Manifest.FindPage(pageID); page != nil {
				return l, page, nil
			}
		}
	}
	return nil, nil, nil
}

// SetPage turns a page on at an address, or moves it there, and makes it
// the front page or not; with on false it turns the page off. An address
// another page has is refused, and there is only ever one front page.
func (r *Runner) SetPage(ctx context.Context, pluginID, pageID, address string, on, front bool) error {
	return r.DB.WriteTx(ctx, func(tx *db.Tx) error {
		if !on {
			_, err := tx.ExecContext(ctx, `DELETE FROM site_pages WHERE plugin_id = $1 AND page_id = $2`, pluginID, pageID)
			return err
		}
		if err := plugins.CheckAddress(address); err != nil {
			return err
		}
		var holder, holderPage string
		err := tx.QueryRowContext(ctx, `SELECT plugin_id, page_id FROM site_pages WHERE address = $1`, address).Scan(&holder, &holderPage)
		switch {
		case err == nil && (holder != pluginID || holderPage != pageID):
			return api.Fail(http.StatusConflict, fmt.Sprintf("Another page is already at %s", address))
		case err != nil && !errors.Is(err, sql.ErrNoRows):
			return err
		}
		if front {
			if _, err := tx.ExecContext(ctx, `UPDATE site_pages SET is_front = $1 WHERE is_front = $2`, false, true); err != nil {
				return err
			}
		}
		result, err := tx.ExecContext(ctx, `UPDATE site_pages SET address = $1, is_front = $2 WHERE plugin_id = $3 AND page_id = $4`,
			address, front, pluginID, pageID)
		if err != nil {
			return err
		}
		if n, err := result.RowsAffected(); err != nil || n > 0 {
			return err
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO site_pages (id, address, plugin_id, page_id, is_front, created_at)
			VALUES ($1, $2, $3, $4, $5, $6)`, r.DB.ID(db.NewID()), address, pluginID, pageID, front, r.DB.Time(time.Now()))
		return err
	})
}

// PageRequest is a visit, as the plugin's code sees it.
type PageRequest struct {
	Address string            `json:"address"`
	Query   map[string]string `json:"query"`
	Headers map[string]string `json:"headers"`
}

// NewPageRequest is what the code may see of a visit.
func NewPageRequest(r *http.Request, address string) PageRequest {
	visit := NewEndpointRequest(r, "")
	return PageRequest{Address: address, Query: visit.Query, Headers: visit.Headers}
}

// Drawn is a page as the plugin returned it.
type Drawn struct {
	Title       string          `json:"title"`
	Description string          `json:"description,omitempty"`
	Status      int             `json:"status,omitempty"`
	CSS         string          `json:"css,omitempty"`
	Parts       []Part          `json:"parts,omitempty"`
	HTML        string          `json:"html,omitempty"`
	Data        json.RawMessage `json:"data,omitempty"`
	Script      string          `json:"script,omitempty"`
}

// Part is one piece of a page drawn from MissionFlow's parts.
type Part struct {
	// Type is heading, text, image, link, card, row, table or form.
	Type  string `json:"type"`
	Text  string `json:"text,omitempty"`
	Title string `json:"title,omitempty"`
	Level int    `json:"level,omitempty"`
	// An image's address and words for it; a link's address.
	Src  string `json:"src,omitempty"`
	Alt  string `json:"alt,omitempty"`
	Href string `json:"href,omitempty"`
	// A table's columns and rows.
	Columns []Column         `json:"columns,omitempty"`
	Rows    []map[string]any `json:"rows,omitempty"`
	// A form's address, /f/<slug>.
	Form     string `json:"form,omitempty"`
	Children []Part `json:"children,omitempty"`
}

var partTypes = map[string]bool{"heading": true, "text": true, "image": true, "link": true, "card": true, "row": true,
	"table": true, "form": true}

// PageAnswer is a page drawn: its HTML, status and the content policy it
// must be sent with.
type PageAnswer struct {
	Body   []byte
	Status int
	Policy string
}

// Page draws a page for a visitor. Its code acts as the plugin and only
// reads; it has the time, size and turns of a public endpoint.
func (r *Runner) Page(ctx context.Context, l *plugins.Loaded, page *plugins.Page, visit PageRequest, site Site) (PageAnswer, error) {
	done, err := r.takeTurn(ctx, true)
	if err != nil {
		return PageAnswer{}, err
	}
	defer done()
	started := time.Now()
	name := pagePrefix + page.ID
	value, err := r.run(ctx, l, name, name, []any{visit, map[string]any{"user": nil}}, r.hosts(l, Caller(l), readOnly, nil), EndpointTime)
	answer := PageAnswer{Status: http.StatusOK}
	status := http.StatusOK
	if err == nil {
		var drawn Drawn
		if drawn, err = readPage(value); err == nil {
			answer, err = drawPage(l, drawn, site)
			if drawn.Status != 0 {
				status, answer.Status = drawn.Status, drawn.Status
			}
		}
		if err != nil {
			r.queueLogs(logBatch{pluginID: l.Manifest.ID, hook: name, logs: []jsvm.Log{{Level: "error", Message: err.Error()}}})
		}
	}
	level := "info"
	if err != nil {
		level, status = "error", http.StatusBadGateway
	}
	r.queueLogs(logBatch{pluginID: l.Manifest.ID, hook: callPrefix + name, logs: []jsvm.Log{{Level: level,
		Message: fmt.Sprintf("%s visited: %d in %d ms", visit.Address, status, time.Since(started).Milliseconds())}}})
	if err != nil {
		return PageAnswer{}, api.Fail(status, fmt.Sprintf("The %s plugin could not draw the page at this address", l.Manifest.Name))
	}
	return answer, nil
}

// readPage checks what the code returned: known keys, one way of drawing,
// within limits.
func readPage(value json.RawMessage) (Drawn, error) {
	var drawn Drawn
	decoder := json.NewDecoder(strings.NewReader(string(value)))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&drawn); err != nil {
		return drawn, fmt.Errorf("a page must return { title, parts } or { title, html }: %v", err)
	}
	switch {
	case strings.TrimSpace(drawn.Title) == "":
		return drawn, errors.New("A page needs a title")
	case (len(drawn.Parts) > 0) == (drawn.HTML != ""):
		return drawn, errors.New("a page returns either parts or html")
	case drawn.Status != 0 && drawn.Status != http.StatusOK && drawn.Status != http.StatusNotFound && drawn.Status != http.StatusGone:
		return drawn, fmt.Errorf("a page can't answer with status %d: use 200, 404 or 410", drawn.Status)
	case len(drawn.HTML)+len(drawn.CSS)+len(drawn.Script)+len(drawn.Data) > MaxEndpointResponse:
		return drawn, fmt.Errorf("the page is larger than %d MB", MaxEndpointResponse>>20)
	}
	count := 0
	return drawn, checkParts(drawn.Parts, 1, &count)
}

func checkParts(parts []Part, depth int, count *int) error {
	if depth > maxDepth {
		return fmt.Errorf("the page nests more than %d deep", maxDepth)
	}
	for i := range parts {
		p := &parts[i]
		if *count++; *count > maxNodes {
			return fmt.Errorf("the page has more than %d parts", maxNodes)
		}
		switch {
		case !partTypes[p.Type]:
			return fmt.Errorf("unknown page part '%s'", p.Type)
		case len(p.Text) > maxText:
			return fmt.Errorf("a text is longer than %d characters", maxText)
		case len(p.Rows) > maxRows:
			return fmt.Errorf("a table may show at most %d rows", maxRows)
		case p.Type == "image" && !imageAddress(p.Src):
			return fmt.Errorf("an image's src must start with https:// or /: '%s'", p.Src)
		case p.Type == "link" && !linkAddress(p.Href):
			return fmt.Errorf("a link's href must start with https://, http://, mailto: or /: '%s'", p.Href)
		case p.Type == "form" && !formAddress.MatchString(p.Form):
			return fmt.Errorf("a form part names a form's address, /f/<slug>: '%s'", p.Form)
		}
		if p.Type == "heading" && (p.Level < 1 || p.Level > 3) {
			p.Level = 1
		}
		if err := checkParts(p.Children, depth+1, count); err != nil {
			return err
		}
	}
	return nil
}
