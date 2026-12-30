package email

import (
	"bytes"
	"html"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/text"

	"github.com/clutchlabsapp/mission-flow/server/internal/must"
)

// markdown writes an email's words as HTML. Not WithUnsafe: HTML typed
// into the words is left out, and links to javascript: and the like are
// dropped, so an email can only carry formatting.
var markdown = goldmark.New(goldmark.WithExtensions(extension.GFM))

// RenderMarkdown is a markdown body as the HTML of an email. Pictures are
// shown as their words: one from a web address would tell the sender each
// time the email is opened, and most mail apps hide them anyway.
func RenderMarkdown(body string) string {
	source := []byte(body)
	doc := markdown.Parser().Parse(text.NewReader(source))
	var images []*ast.Image
	ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if image, ok := n.(*ast.Image); ok && entering {
			images = append(images, image)
		}
		return ast.WalkContinue, nil
	})
	for _, image := range images {
		words := ast.NewString(image.Text(source)) //nolint:staticcheck // the alt text, as it was typed
		image.Parent().ReplaceChild(image.Parent(), image, words)
	}
	var out bytes.Buffer
	must.Do(markdown.Renderer().Render(&out, source, doc)) // only a failing writer stops it
	return out.String()
}

// HTMLDocument is the whole HTML part of a message: the rendered words in a
// page plain enough for every mail app.
func HTMLDocument(subject, rendered string) string {
	return `<!DOCTYPE html><html><head><meta charset="utf-8"><title>` + html.EscapeString(subject) +
		`</title></head><body style="font-family: -apple-system, 'Segoe UI', Helvetica, Arial, sans-serif; font-size: 15px; line-height: 1.5;">` +
		rendered + `</body></html>`
}
