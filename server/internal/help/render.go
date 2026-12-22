package help

import (
	"bytes"
	"net/url"
	"path"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"

	"github.com/clutchlabsapp/mission-flow/server/internal/must"
)

// ImagePath is where the app serves help images, by name.
const ImagePath = "/api/help/images/"

var markdown = goldmark.New(
	goldmark.WithExtensions(extension.GFM),
	goldmark.WithParserOptions(parser.WithAutoHeadingID()),
	// Not WithUnsafe: HTML written into a page is left out, and links to
	// javascript: and the like are dropped, so a page cannot run anything.
)

// Render turns a page's markdown into HTML that is safe to show. base is
// the page's place among the documentation's files, such as
// admin/forms.md, which relative links are read from: a link to another
// page's file goes to that page in the app, and a picture in the
// documentation's images folder to where the app serves it. Links leaving
// the app open in a new tab.
func Render(body, base string) string {
	source := []byte(body)
	doc := markdown.Parser().Parse(text.NewReader(source))
	ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch node := n.(type) {
		case *ast.Link:
			href, external := linkTo(string(node.Destination), base)
			node.Destination = []byte(href)
			if external {
				node.SetAttributeString("target", []byte("_blank"))
				node.SetAttributeString("rel", []byte("noopener noreferrer"))
			}
		case *ast.Image:
			node.Destination = []byte(imageAt(string(node.Destination), base))
		}
		return ast.WalkContinue, nil
	})
	var out bytes.Buffer
	must.Do(markdown.Renderer().Render(&out, source, doc)) // only a failing writer stops it
	return out.String()
}

// BaseOf is where a page's relative links are read from: its file, or for a
// page administrators made, a file named after its slug.
func BaseOf(source, slug string) string {
	if source != "" {
		return source
	}
	return slug + ".md"
}

func linkTo(dest, base string) (href string, external bool) {
	u, err := url.Parse(dest)
	if err != nil || u.Scheme != "" || u.Host != "" {
		return dest, err == nil
	}
	if u.Path == "" || strings.HasPrefix(u.Path, "/") || path.Ext(u.Path) != ".md" {
		return dest, false
	}
	href = "/help/" + SlugOf(path.Join(path.Dir(base), u.Path))
	if u.Fragment != "" {
		href += "#" + u.Fragment
	}
	return href, false
}

func imageAt(dest, base string) string {
	u, err := url.Parse(dest)
	if err != nil || u.Scheme != "" || u.Host != "" || strings.HasPrefix(u.Path, "/") {
		return dest
	}
	resolved := path.Join(path.Dir(base), u.Path)
	if name, ok := strings.CutPrefix(resolved, ImagesDir+"/"); ok {
		return ImagePath + name
	}
	return dest
}
