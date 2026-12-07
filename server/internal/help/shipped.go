// Package help keeps the help pages people read in the app. They start as
// the documentation the server is built with (docs/ in the repository), and
// administrators edit, add, move and remove them from there. A shipped page
// that nobody has edited follows the documentation as new versions of the
// server bring it; an edited one keeps its changes and says a newer version
// came.
package help

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"strings"
)

// The build copies docs/ into shipped; see the Makefile and Dockerfile.
//
//go:embed all:shipped
var embedded embed.FS

// Docs is the documentation built into the binary.
func Docs() fs.FS {
	docs, _ := fs.Sub(embedded, "shipped")
	return docs
}

// Shipped is one page of the documentation, as it comes.
type Shipped struct {
	// Source is the file, such as admin/forms.md.
	Source string
	Slug   string
	Title  string
	Body   string
	// Parent is the source of the page it sits under, if any.
	Parent    string
	Position  int
	AdminOnly bool
	Hash      string
}

// ImagesDir holds the documentation's pictures.
const ImagesDir = "images"

// Read lists the documentation's pages, parents before their children.
func Read(docs fs.FS) ([]Shipped, error) {
	var sources []string
	err := fs.WalkDir(docs, ".", func(name string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() && path.Ext(name) == ".md" {
			sources = append(sources, name)
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	pages := make([]Shipped, 0, len(sources))
	bodies := map[string]string{}
	for _, source := range sources {
		raw, err := fs.ReadFile(docs, source)
		if err != nil {
			return nil, err
		}
		title, body := split(string(raw), source)
		bodies[source] = body
		pages = append(pages, Shipped{
			Source: source, Slug: SlugOf(source), Title: title, Body: body,
			Parent: parentOf(source, sources), AdminOnly: !forEveryone(source), Hash: Hash(title, body),
		})
	}
	for i := range pages {
		if pages[i].Parent != "" {
			pages[i].Position = positionIn(bodies[pages[i].Parent], pages[i].Source, pages[i].Parent)
		}
	}
	slices.SortStableFunc(pages, func(a, b Shipped) int {
		if d := depth(a.Source) - depth(b.Source); d != 0 {
			return d
		}
		return strings.Compare(a.Source, b.Source)
	})
	return pages, nil
}

// forEveryone: the user guide and the front page are for everyone; the
// rest is about running and shaping the system, so administrators only, until
// one of them says otherwise.
func forEveryone(source string) bool {
	return source == "README.md" || strings.HasPrefix(source, "guide/")
}

// Hash identifies a version of a page's words.
func Hash(title, body string) string {
	sum := sha256.Sum256([]byte(title + "\n" + body))
	return hex.EncodeToString(sum[:])
}

// SlugOf is the address of a documentation file: its path without .md, a
// README standing for its folder, and the top README for the front page.
func SlugOf(source string) string {
	slug := strings.TrimSuffix(source, ".md")
	if slug == "README" {
		return FrontPage
	}
	return strings.TrimSuffix(slug, "/README")
}

// FrontPage is the slug of the documentation's first page.
const FrontPage = "index"

// split takes the title from the first heading. What comes before it, the
// trail of links back up, is left out: the app shows where a page sits.
func split(raw, source string) (title, body string) {
	raw = strings.ReplaceAll(raw, "\r\n", "\n")
	lines := strings.Split(raw, "\n")
	for i, line := range lines {
		if strings.HasPrefix(line, "# ") {
			title = strings.TrimSpace(line[2:])
			body = strings.Join(lines[i+1:], "\n")
			return title, strings.TrimSpace(body) + "\n"
		}
	}
	return strings.TrimSuffix(path.Base(source), ".md"), strings.TrimSpace(raw) + "\n"
}

// parentOf is the README nearest above the page.
func parentOf(source string, all []string) string {
	dir := path.Dir(source)
	if path.Base(source) == "README.md" {
		if dir == "." {
			return ""
		}
		dir = path.Dir(dir)
	}
	for {
		readme := path.Join(dir, "README.md")
		if slices.Contains(all, readme) && readme != source {
			return readme
		}
		if dir == "." {
			return ""
		}
		dir = path.Dir(dir)
	}
}

var (
	linkTarget = regexp.MustCompile(`\]\(([^)\s#]+\.md)(?:#[^)]*)?\)`)
	// An entry is a link opening a table row, list item or heading: a
	// contents list, rather than a mention in passing.
	entryLink = regexp.MustCompile(`(?m)^\s*(?:\||[-*]|\d+\.|#+)\s*\[[^\]]*\]\(([^)\s#]+\.md)(?:#[^)]*)?\)`)
)

// positionIn is where the parent lists the page in its contents, else
// where it first links to it; pages it does not link come after the rest.
func positionIn(parentBody, source, parent string) int {
	base := path.Dir(parent)
	entries := entryLink.FindAllStringSubmatch(parentBody, -1)
	for i, match := range entries {
		if path.Join(base, match[1]) == source {
			return i
		}
	}
	for i, match := range linkTarget.FindAllStringSubmatch(parentBody, -1) {
		if path.Join(base, match[1]) == source {
			return len(entries) + i
		}
	}
	return 1000
}

func depth(source string) int {
	n := strings.Count(source, "/")
	if path.Base(source) == "README.md" {
		n--
	}
	return n
}
