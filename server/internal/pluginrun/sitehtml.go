package pluginrun

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	htmltemplate "html/template"
	"regexp"
	"slices"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"github.com/clutchlabsapp/mission-flow/server/internal/plugins"
)

// Site is what a public page is drawn with besides the plugin's answer:
// the organization's name and look, where the server is, and whether this
// is the front page, which carries a Sign in link.
type Site struct {
	Name string
	// Accent and DarkAccent are the organization's colors for links and
	// buttons, on a light screen and a dark one.
	Accent     string
	DarkAccent string
	LogoURL    string
	Origin     string
	Front      bool
	Language   string
	// Addresses are the plugin's pages that are on: its forms may send
	// there, or to its own endpoints, and nowhere else.
	Addresses []string
}

// siteWords are the few words MissionFlow puts on a page itself.
var siteWords = map[string]map[string]string{
	"en": {"signIn": "Sign in", "openForm": "Open the form"},
	"es": {"signIn": "Iniciar sesión", "openForm": "Abrir el formulario"},
	"fr": {"signIn": "Se connecter", "openForm": "Ouvrir le formulaire"},
	"zh": {"signIn": "登录", "openForm": "打开表单"},
}

func (s Site) word(key string) string {
	if words, ok := siteWords[s.Language]; ok {
		return words[key]
	}
	return siteWords["en"][key]
}

var (
	formAddress  = regexp.MustCompile(`^/f/[a-z0-9][a-z0-9-]{0,79}$`)
	colorPattern = regexp.MustCompile(`^#[0-9a-fA-F]{3,8}$`)
)

func imageAddress(src string) bool {
	return strings.HasPrefix(src, "https://") || strings.HasPrefix(src, "/") && !strings.HasPrefix(src, "//")
}

func linkAddress(href string) bool {
	for _, start := range []string{"https://", "http://", "mailto:", "tel:", "#"} {
		if strings.HasPrefix(href, start) {
			return true
		}
	}
	return strings.HasPrefix(href, "/") && !strings.HasPrefix(href, "//")
}

// drawPage turns what the plugin returned into the page to send, and the
// content policy to send it with.
func drawPage(l *plugins.Loaded, d Drawn, site Site) (PageAnswer, error) {
	nonce := base64.RawStdEncoding.EncodeToString(randomBytes(18))
	if d.Script != "" && !l.Manifest.RunsScripts() {
		return PageAnswer{}, errors.New("a page's script needs the site.scripts permission")
	}
	for _, closing := range []struct{ text, tag string }{{d.CSS, "</style"}, {d.Script, "</script"}} {
		if strings.Contains(strings.ToLower(closing.text), closing.tag) {
			return PageAnswer{}, fmt.Errorf("a page's %s can't contain %s", strings.Trim(closing.tag, "</"), closing.tag)
		}
	}
	okAction := func(action string) bool {
		return strings.HasPrefix(action, "/api/plugins/"+l.Manifest.ID+"/") || slices.Contains(site.Addresses, action)
	}
	var content string
	if d.HTML != "" {
		filled, err := fillTemplate(d.HTML, d.Data)
		if err != nil {
			return PageAnswer{}, err
		}
		if content, err = cleanPage(filled, okAction); err != nil {
			return PageAnswer{}, err
		}
	} else {
		var b strings.Builder
		drawParts(&b, d.Parts, site)
		content = b.String()
	}

	accent, dark := "#1b7f6b", "#3dbb9e"
	if colorPattern.MatchString(site.Accent) {
		accent = site.Accent
	}
	if colorPattern.MatchString(site.DarkAccent) {
		dark = site.DarkAccent
	}
	var b strings.Builder
	lang := site.Language
	if lang == "" {
		lang = "en"
	}
	fmt.Fprintf(&b, `<!DOCTYPE html><html lang="%s"><head><meta charset="utf-8">`, html.EscapeString(lang))
	b.WriteString(`<meta name="viewport" content="width=device-width, initial-scale=1">`)
	fmt.Fprintf(&b, `<title>%s · %s</title>`, html.EscapeString(d.Title), html.EscapeString(site.Name))
	if d.Description != "" {
		fmt.Fprintf(&b, `<meta name="description" content="%s">`, html.EscapeString(d.Description))
	}
	fmt.Fprintf(&b, `<style nonce="%s">:root{--mf-accent:%s}@media (prefers-color-scheme:dark){:root{--mf-accent:%s}}%s</style>`,
		nonce, accent, dark, siteCSS)
	if d.CSS != "" {
		fmt.Fprintf(&b, `<style nonce="%s">%s</style>`, nonce, d.CSS)
	}
	b.WriteString(`</head><body class="mf-site">`)
	if d.HTML == "" {
		b.WriteString(`<header class="mf-site-bar">`)
		if site.LogoURL != "" {
			fmt.Fprintf(&b, `<img class="mf-logo" src="%s" alt="">`, html.EscapeString(site.LogoURL))
		}
		fmt.Fprintf(&b, `<span class="mf-name">%s</span>`, html.EscapeString(site.Name))
		if site.Front {
			fmt.Fprintf(&b, `<a class="mf-sign-in" href="/login">%s</a>`, html.EscapeString(site.word("signIn")))
		}
		b.WriteString(`</header><main class="mf-site-main">`)
		b.WriteString(content)
		b.WriteString(`</main>`)
	} else {
		if site.Front {
			fmt.Fprintf(&b, `<a class="mf-sign-in mf-sign-in-corner" href="/login">%s</a>`, html.EscapeString(site.word("signIn")))
		}
		b.WriteString(content)
	}
	if d.Script != "" {
		fmt.Fprintf(&b, `<script nonce="%s">%s</script>`, nonce, d.Script)
	}
	b.WriteString(`</body></html>`)
	return PageAnswer{Body: []byte(b.String()), Status: 200, Policy: pagePolicy(l, site, nonce, d.Script != "")}, nil
}

// pagePolicy sandboxes the page: it gets an origin of its own, so it has no
// cookies and can't reach the app as whoever is signed in. It loads
// nothing but its own styles and script, the hosts the plugin may reach,
// and the server's images; its forms go only to the plugin's own pages and
// endpoints; no other site can frame it.
func pagePolicy(l *plugins.Loaded, site Site, nonce string, scripts bool) string {
	hosts := []string{}
	for _, p := range l.Manifest.Permissions {
		if host, ok := strings.CutPrefix(p, "http:"); ok {
			hosts = append(hosts, "https://"+host)
		}
	}
	own := site.Origin + "/api/plugins/" + l.Manifest.ID + "/"
	actions := []string{own}
	for _, address := range site.Addresses {
		actions = append(actions, site.Origin+address)
	}
	join := func(first string, rest []string) string {
		return strings.TrimSpace(first + " " + strings.Join(rest, " "))
	}
	rules := []string{
		"default-src 'none'", "base-uri 'none'", "frame-ancestors 'none'",
		"form-action " + strings.Join(actions, " "),
		join("img-src "+site.Origin+" data:", hosts),
		join("style-src 'nonce-"+nonce+"'", hosts),
		"style-src-attr 'unsafe-inline'",
		join("font-src", hosts),
	}
	sandbox := "sandbox allow-forms allow-popups allow-popups-to-escape-sandbox"
	if scripts {
		rules = append(rules, "script-src 'nonce-"+nonce+"'", join("connect-src "+own, hosts))
		sandbox += " allow-scripts"
	}
	if len(hosts) == 0 {
		rules = slices.DeleteFunc(rules, func(rule string) bool { return rule == "font-src" })
	}
	return strings.Join(append(rules, sandbox), "; ")
}

func randomBytes(n int) []byte {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return b
}

// drawParts writes MissionFlow's parts as HTML, every text escaped.
func drawParts(b *strings.Builder, parts []Part, site Site) {
	esc := html.EscapeString
	for _, p := range parts {
		switch p.Type {
		case "heading":
			fmt.Fprintf(b, `<h%d class="mf-heading">%s</h%d>`, p.Level, esc(p.Text), p.Level)
		case "text":
			fmt.Fprintf(b, `<p class="mf-text">%s</p>`, strings.ReplaceAll(esc(p.Text), "\n", "<br>"))
		case "image":
			fmt.Fprintf(b, `<img class="mf-image" src="%s" alt="%s" loading="lazy">`, esc(p.Src), esc(p.Alt))
		case "link":
			fmt.Fprintf(b, `<p><a class="mf-link" href="%s">%s</a></p>`, esc(p.Href), esc(p.Text))
		case "card":
			b.WriteString(`<section class="mf-card">`)
			if p.Title != "" {
				fmt.Fprintf(b, `<h2 class="mf-card-title">%s</h2>`, esc(p.Title))
			}
			drawParts(b, p.Children, site)
			b.WriteString(`</section>`)
		case "row":
			b.WriteString(`<div class="mf-row">`)
			drawParts(b, p.Children, site)
			b.WriteString(`</div>`)
		case "table":
			b.WriteString(`<div class="mf-table-wrap"><table class="mf-table"><thead><tr>`)
			for _, c := range p.Columns {
				fmt.Fprintf(b, `<th>%s</th>`, esc(c.Label))
			}
			b.WriteString(`</tr></thead><tbody>`)
			for _, row := range p.Rows {
				b.WriteString(`<tr>`)
				for _, c := range p.Columns {
					fmt.Fprintf(b, `<td>%s</td>`, esc(cellText(row[c.Key])))
				}
				b.WriteString(`</tr>`)
			}
			b.WriteString(`</tbody></table></div>`)
		case "form":
			b.WriteString(`<section class="mf-card mf-form">`)
			if p.Title != "" {
				fmt.Fprintf(b, `<h2 class="mf-card-title">%s</h2>`, esc(p.Title))
			}
			if p.Text != "" {
				fmt.Fprintf(b, `<p class="mf-text">%s</p>`, esc(p.Text))
			}
			fmt.Fprintf(b, `<a class="mf-button" href="%s">%s</a></section>`, esc(p.Form), esc(site.word("openForm")))
		}
	}
}

func cellText(value any) string {
	switch v := value.(type) {
	case nil:
		return ""
	case string:
		return v
	case float64, bool, json.Number:
		return fmt.Sprint(v)
	}
	out, _ := json.Marshal(value)
	return string(out)
}

// limitedBuffer stops a template that writes far more than a page may be.
type limitedBuffer struct{ bytes.Buffer }

func (l *limitedBuffer) Write(p []byte) (int, error) {
	if l.Len()+len(p) > MaxEndpointResponse {
		return 0, fmt.Errorf("the page is larger than %d MB", MaxEndpointResponse>>20)
	}
	return l.Buffer.Write(p)
}

// fillTemplate fills the plugin's HTML with its data. Go's html/template
// escapes each value for where it lands; the html filter lets HTML in data
// through, keeping only plain formatting.
func fillTemplate(source string, data json.RawMessage) (string, error) {
	t, err := htmltemplate.New("page").Funcs(htmltemplate.FuncMap{
		"html": func(value any) htmltemplate.HTML { return htmltemplate.HTML(cleanData(cellText(value))) },
	}).Parse(source)
	if err != nil {
		return "", fmt.Errorf("the page's html can't be read: %v", err)
	}
	var values any
	if len(data) > 0 {
		if err := json.Unmarshal(data, &values); err != nil {
			return "", err
		}
	}
	var out limitedBuffer
	if err := t.Execute(&out, values); err != nil {
		return "", fmt.Errorf("the page's html can't be filled in: %v", err)
	}
	return out.String(), nil
}

// dropped are elements a page's HTML never keeps: what runs code, loads
// another page inside it, or changes where the page's links go or how it is
// read.
var dropped = map[atom.Atom]bool{atom.Script: true, atom.Iframe: true, atom.Frame: true, atom.Frameset: true,
	atom.Object: true, atom.Embed: true, atom.Applet: true, atom.Base: true, atom.Meta: true, atom.Link: true,
	atom.Noscript: true, atom.Template: true}

// urlAttributes hold addresses, which must be ordinary ones.
var urlAttributes = map[string]bool{"href": true, "src": true, "action": true, "formaction": true, "poster": true,
	"xlink:href": true, "background": true, "cite": true, "data": true, "srcset": true, "ping": true}

// cleanPage keeps the plugin's HTML but what could run code or send a
// visitor's answers elsewhere: script, frames, on… attributes and
// javascript: addresses go, and a password box or a form that sends to
// another address stops the page.
func cleanPage(source string, okAction func(string) bool) (string, error) {
	nodes, err := html.ParseFragment(strings.NewReader(source), &html.Node{Type: html.ElementNode, Data: "body", DataAtom: atom.Body})
	if err != nil {
		return "", err
	}
	var problem error
	var walk func(n *html.Node)
	walk = func(n *html.Node) {
		for c := n.FirstChild; c != nil; {
			next := c.NextSibling
			if c.Type == html.ElementNode && (dropped[c.DataAtom] || c.Namespace != "" && c.Data == "script") {
				n.RemoveChild(c)
				c = next
				continue
			}
			if c.Type == html.ElementNode {
				if err := cleanElement(c, okAction); err != nil && problem == nil {
					problem = err
				}
				walk(c)
			}
			if c.Type == html.CommentNode {
				n.RemoveChild(c)
			}
			c = next
		}
	}
	var out strings.Builder
	for _, n := range nodes {
		holder := &html.Node{Type: html.ElementNode, Data: "div", DataAtom: atom.Div}
		holder.AppendChild(n)
		walk(holder)
		for c := holder.FirstChild; c != nil; c = c.NextSibling {
			if err := html.Render(&out, c); err != nil {
				return "", err
			}
		}
	}
	return out.String(), problem
}

func cleanElement(n *html.Node, okAction func(string) bool) error {
	kept := n.Attr[:0]
	for _, a := range n.Attr {
		key := strings.ToLower(a.Key)
		switch {
		case strings.HasPrefix(key, "on"):
			continue
		case n.DataAtom == atom.Input && key == "type" && strings.EqualFold(strings.TrimSpace(a.Val), "password"):
			return errors.New("a page can't have a password box")
		case key == "action" || key == "formaction":
			if !okAction(strings.TrimSpace(a.Val)) {
				return fmt.Errorf("a page's form can only send to the plugin's own pages and endpoints, not '%s'", a.Val)
			}
		case urlAttributes[key] && !safeURL(a.Val, n.DataAtom == atom.Img && key == "src"):
			continue
		case key == "http-equiv":
			continue
		}
		kept = append(kept, a)
	}
	n.Attr = kept
	if n.DataAtom == atom.Form && !slices.ContainsFunc(n.Attr, func(a html.Attribute) bool { return strings.EqualFold(a.Key, "action") }) {
		return errors.New("a page's form needs an action: one of the plugin's own pages or endpoints")
	}
	return nil
}

// safeURL is an ordinary address: on the web, by email or phone, on this
// server, or a place on the page; for an image, a data: picture too.
func safeURL(value string, image bool) bool {
	v := strings.ToLower(strings.TrimSpace(value))
	// Browsers ignore tabs and newlines inside a scheme.
	v = strings.NewReplacer("\t", "", "\n", "", "\r", "").Replace(v)
	if image && strings.HasPrefix(v, "data:image/") && !strings.HasPrefix(v, "data:image/svg") {
		return true
	}
	scheme, _, found := strings.Cut(v, ":")
	if !found || strings.ContainsAny(scheme, "/?#") {
		return true
	}
	return slices.Contains([]string{"http", "https", "mailto", "tel"}, scheme)
}

// dataTags are what the html filter keeps of HTML in data: formatting and
// links, nothing that can be a form or load more than an image.
var dataTags = map[atom.Atom]bool{atom.P: true, atom.Br: true, atom.B: true, atom.Strong: true, atom.I: true,
	atom.Em: true, atom.U: true, atom.A: true, atom.Ul: true, atom.Ol: true, atom.Li: true, atom.H1: true, atom.H2: true,
	atom.H3: true, atom.H4: true, atom.Blockquote: true, atom.Code: true, atom.Pre: true, atom.Span: true, atom.Div: true,
	atom.Img: true, atom.Table: true, atom.Thead: true, atom.Tbody: true, atom.Tr: true, atom.Th: true, atom.Td: true,
	atom.Hr: true, atom.Small: true, atom.Sub: true, atom.Sup: true}

var dataAttributes = map[string]bool{"href": true, "src": true, "alt": true, "title": true}

// cleanData keeps the formatting of HTML that came in data, such as a
// record's notes, and drops the rest: other tags lose their markup but keep
// their words; script and style lose both.
func cleanData(source string) string {
	nodes, err := html.ParseFragment(strings.NewReader(source), &html.Node{Type: html.ElementNode, Data: "div", DataAtom: atom.Div})
	if err != nil {
		return html.EscapeString(source)
	}
	var out strings.Builder
	var write func(n *html.Node)
	write = func(n *html.Node) {
		switch n.Type {
		case html.TextNode:
			out.WriteString(html.EscapeString(n.Data))
		case html.ElementNode:
			if n.DataAtom == atom.Script || n.DataAtom == atom.Style || dropped[n.DataAtom] || n.Namespace != "" {
				return
			}
			keep := dataTags[n.DataAtom]
			if keep {
				out.WriteString("<" + n.Data)
				for _, a := range n.Attr {
					key := strings.ToLower(a.Key)
					if dataAttributes[key] && (!urlAttributes[key] || safeURL(a.Val, key == "src")) {
						fmt.Fprintf(&out, ` %s="%s"`, key, html.EscapeString(a.Val))
					}
				}
				out.WriteString(">")
			}
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				write(c)
			}
			if keep && n.DataAtom != atom.Br && n.DataAtom != atom.Img && n.DataAtom != atom.Hr {
				out.WriteString("</" + n.Data + ">")
			}
		}
	}
	for _, n := range nodes {
		write(n)
	}
	return out.String()
}

// siteCSS is MissionFlow's look for a page, which a plugin's CSS adds to.
const siteCSS = `*{box-sizing:border-box}body.mf-site{margin:0;font:16px/1.55 system-ui,-apple-system,"Segoe UI",Roboto,sans-serif;color:#1d2433;background:#f6f7f9}` +
	`.mf-site-bar{display:flex;align-items:center;gap:10px;padding:12px 20px;background:#fff;border-bottom:1px solid #e3e6eb}` +
	`.mf-logo{height:32px;width:auto}.mf-name{font-weight:600;flex:1}` +
	`.mf-sign-in{color:var(--mf-accent);font-weight:600;text-decoration:none}.mf-sign-in-corner{position:fixed;top:12px;right:16px;z-index:10}` +
	`.mf-site-main{max-width:960px;margin:0 auto;padding:24px 20px 48px}` +
	`.mf-heading{line-height:1.25;margin:1.2em 0 .5em}h1.mf-heading{font-size:2rem;margin-top:.4em}h2.mf-heading{font-size:1.5rem}h3.mf-heading{font-size:1.2rem}` +
	`.mf-text{margin:0 0 1em}.mf-image{max-width:100%;height:auto;border-radius:8px;margin:0 0 1em}` +
	`a{color:var(--mf-accent)}.mf-card{background:#fff;border:1px solid #e3e6eb;border-radius:10px;padding:18px 20px;margin:0 0 16px}` +
	`.mf-card-title{font-size:1.15rem;margin:0 0 .6em}.mf-row{display:flex;flex-wrap:wrap;gap:16px}.mf-row>*{flex:1 1 240px;min-width:0}` +
	`.mf-table-wrap{overflow-x:auto;margin:0 0 1em}.mf-table{border-collapse:collapse;width:100%;background:#fff}` +
	`.mf-table th,.mf-table td{text-align:left;padding:8px 10px;border-bottom:1px solid #e3e6eb}.mf-table th{font-size:.85rem;color:#5b6474}` +
	`.mf-button{display:inline-block;background:var(--mf-accent);color:#fff;padding:9px 16px;border-radius:8px;text-decoration:none;font-weight:600}` +
	`@media (prefers-color-scheme:dark){body.mf-site{color:#e6e9ef;background:#121619}.mf-site-bar,.mf-card,.mf-table{background:#1b2126;border-color:#2c343b}` +
	`.mf-table th,.mf-table td{border-color:#2c343b}.mf-table th{color:#a7b0bd}.mf-button{color:#0b1714}}`
