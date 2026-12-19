// Package pdf draws a document.Document as a PDF, in pure Go, with the Go
// fonts built in, so it works the same in every install.
//
// Drawing happens in two passes: the body is laid out into pages first,
// then each page is drawn with its header and its "Page n of N" footer.
package pdf

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	_ "image/gif" // logos can be any kind the branding page takes
	_ "image/jpeg"
	"image/png"
	"io"
	"math"
	"strings"
	"unicode"

	"github.com/signintech/gopdf"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goitalic"
	"golang.org/x/image/font/gofont/goregular"
	_ "golang.org/x/image/webp"

	"github.com/clutchlabsapp/mission-flow/server/internal/document"
)

const (
	margin       = 54.0 // three quarters of an inch
	headerHeight = 28.0
	headerGap    = 16.0
	footerGap    = 22.0
	// MaxPages stops a runaway document, such as a huge table, from
	// taking the server's memory.
	MaxPages = 2000
)

// ErrTooLong is a document that would run past MaxPages.
var ErrTooLong = errors.New("the document is too long to print")

type color struct{ r, g, b uint8 }

var (
	ink    = color{31, 35, 40}
	muted  = color{96, 104, 112}
	rule   = color{214, 219, 224}
	shaded = color{243, 245, 247}
)

type font struct {
	family string
	size   float64
}

var (
	titleFont   = font{"bold", 18}
	sectionFont = font{"bold", 13}
	subFont     = font{"bold", 11}
	bodyFont    = font{"regular", 10}
	labelFont   = font{"bold", 9}
	cellFont    = font{"regular", 9}
	smallFont   = font{"regular", 8}
	nameFont    = font{"bold", 11}
)

// op is one thing drawn on a page.
type op interface{}

type textOp struct {
	x, y, w, h float64
	font       font
	color      color
	text       string
	right      bool
}

type lineOp struct {
	x1, y1, x2, y2 float64
	color          color
}

type rectOp struct {
	x, y, w, h float64
	color      color
}

type imageOp struct {
	holder     gopdf.ImageHolder
	x, y, w, h float64
}

type renderer struct {
	gp      *gopdf.GoPdf
	doc     document.Document
	pages   [][]op
	y       float64
	top     float64
	bottom  float64
	left    float64
	width   float64
	current font
}

// Render draws doc as a PDF onto w.
func Render(doc document.Document, w io.Writer) error {
	r, err := newRenderer(doc)
	if err != nil {
		return err
	}
	return r.render(w)
}

func newRenderer(doc document.Document) (*renderer, error) {
	if doc.Size.Width <= 0 || doc.Size.Height <= 0 {
		doc.Size = document.Letter
	}
	gp := &gopdf.GoPdf{}
	gp.Start(gopdf.Config{Unit: gopdf.UnitPT, PageSize: gopdf.Rect{W: doc.Size.Width, H: doc.Size.Height}})
	missing := gopdf.TtfOption{OnGlyphNotFoundSubstitute: func(rune) rune { return '?' }}
	for family, data := range map[string][]byte{"regular": goregular.TTF, "bold": gobold.TTF, "italic": goitalic.TTF} {
		if err := gp.AddTTFFontDataWithOption(family, data, missing); err != nil {
			return nil, fmt.Errorf("loading the %s font: %w", family, err)
		}
	}
	return &renderer{
		gp:     gp,
		doc:    doc,
		top:    margin + headerHeight + headerGap,
		bottom: doc.Size.Height - margin,
		left:   margin,
		width:  doc.Size.Width - 2*margin,
	}, nil
}

func (r *renderer) render(w io.Writer) error {
	doc, gp := r.doc, r.gp
	r.newPage()
	for _, block := range doc.Blocks {
		if err := r.block(block); err != nil {
			return err
		}
		if len(r.pages) > MaxPages {
			return ErrTooLong
		}
	}
	gp.SetInfo(gopdf.PdfInfo{Title: doc.Title, Author: doc.Author, Creator: "MissionFlow"})
	header := r.header()
	for i, page := range r.pages {
		gp.AddPage()
		r.current = font{} // each page sets its own font
		for _, o := range header {
			r.draw(o)
		}
		for _, o := range r.footer(i+1, len(r.pages)) {
			r.draw(o)
		}
		for _, o := range page {
			r.draw(o)
		}
	}
	_, err := gp.WriteTo(w)
	return err
}

func (r *renderer) newPage() {
	r.pages = append(r.pages, nil)
	r.y = r.top
}

func (r *renderer) add(o op) {
	r.pages[len(r.pages)-1] = append(r.pages[len(r.pages)-1], o)
}

// room starts a new page unless h more points fit on this one. A page
// that is still empty keeps whatever comes, however tall.
func (r *renderer) room(h float64) bool {
	if r.y+h <= r.bottom || r.y == r.top {
		return false
	}
	r.newPage()
	return true
}

func (r *renderer) setFont(f font) {
	if r.current != f {
		_ = r.gp.SetFont(f.family, "", f.size)
		r.current = f
	}
}

func (r *renderer) measure(f font, text string) float64 {
	if text == "" {
		return 0
	}
	r.setFont(f)
	w, err := r.gp.MeasureTextWidth(text)
	if err != nil {
		return 0
	}
	return w
}

// clean keeps text that prints: tabs become spaces, and other control
// characters go, except line breaks.
func clean(text string) string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	return strings.Map(func(c rune) rune {
		switch {
		case c == '\n':
			return c
		case c == '\t':
			return ' '
		case unicode.IsControl(c), c == '\uFEFF':
			return -1
		}
		return c
	}, text)
}

// wrap breaks text into lines no wider than width, at spaces where it can
// and inside a word only when the word alone is too wide.
func (r *renderer) wrap(f font, text string, width float64) []string {
	var lines []string
	space := r.measure(f, " ")
	for _, para := range strings.Split(clean(text), "\n") {
		line, lineWidth := "", 0.0
		for _, word := range strings.Fields(para) {
			w := r.measure(f, word)
			for w > width {
				// Too wide for any line: put out what there is, then break the
				// word itself, as much as fits on each line.
				if line != "" {
					lines = append(lines, line)
					line, lineWidth = "", 0
				}
				runes := []rune(word)
				n := len(runes) - 1
				for n > 1 && r.measure(f, string(runes[:n])) > width {
					n = max(1, n*9/10)
				}
				for n+1 < len(runes) && r.measure(f, string(runes[:n+1])) <= width {
					n++
				}
				lines = append(lines, string(runes[:n]))
				word = string(runes[n:])
				w = r.measure(f, word)
			}
			switch {
			case line == "":
				line, lineWidth = word, w
			case lineWidth+space+w <= width:
				line, lineWidth = line+" "+word, lineWidth+space+w
			default:
				lines = append(lines, line)
				line, lineWidth = word, w
			}
		}
		lines = append(lines, line)
	}
	return lines
}

func lineHeight(f font) float64 { return math.Round(f.size*1.4*10) / 10 }

func (r *renderer) block(b document.Block) error {
	switch b := b.(type) {
	case document.Heading:
		r.heading(b)
	case document.Paragraph:
		c := ink
		if b.Muted {
			c = muted
		}
		r.paragraph(bodyFont, c, b.Text)
		r.y += 6
	case document.Fields:
		r.fields(b.Fields)
	case document.Table:
		r.table(b)
	case document.Image:
		return r.image(b)
	case document.PageBreak:
		r.newPage()
	default:
		return fmt.Errorf("pdf: unknown block %T", b)
	}
	return nil
}

func (r *renderer) heading(h document.Heading) {
	f, before, after := subFont, 10.0, 4.0
	switch h.Level {
	case 1:
		f, before, after = titleFont, 0, 4
	case 2:
		f, before, after = sectionFont, 16, 6
	}
	if r.y > r.top {
		r.y += before
	}
	lines := r.wrap(f, h.Text, r.width)
	lh := lineHeight(f)
	// A heading never sits alone at the foot of a page.
	r.room(float64(len(lines))*lh + 3*lineHeight(bodyFont))
	for _, line := range lines {
		r.add(textOp{x: r.left, y: r.y, w: r.width, h: lh, font: f, color: ink, text: line})
		r.y += lh
	}
	if h.Level == 2 {
		r.y += 2
		r.add(lineOp{r.left, r.y, r.left + r.width, r.y, rule})
	}
	r.y += after
}

func (r *renderer) paragraph(f font, c color, text string) {
	lh := lineHeight(f)
	for _, line := range r.wrap(f, text, r.width) {
		r.room(lh)
		r.add(textOp{x: r.left, y: r.y, w: r.width, h: lh, font: f, color: c, text: line})
		r.y += lh
	}
}

// cell is one column of a row: where it sits and its wrapped lines.
type cell struct {
	x, w  float64
	font  font
	color color
	lines []string
}

// row draws cells side by side, line by line. A short row is kept
// together; a taller one runs on, and onNewPage redraws what tops each
// new page, such as a table's column names.
func (r *renderer) row(cells []cell, pad float64, onNewPage func()) {
	lh := 0.0
	n := 1
	for _, c := range cells {
		lh = max(lh, lineHeight(c.font))
		n = max(n, len(c.lines))
	}
	// A short row moves whole to the next page; a long one starts here and
	// runs on, rather than leave most of a page blank.
	if h := float64(n)*lh + 2*pad; h <= (r.bottom-r.top)/3 && r.room(h) && onNewPage != nil {
		onNewPage()
	}
	r.y += pad
	for i := 0; i < n; i++ {
		if r.y+lh > r.bottom && r.y > r.top {
			r.newPage()
			if onNewPage != nil {
				onNewPage()
			}
		}
		for _, c := range cells {
			if i < len(c.lines) && c.lines[i] != "" {
				r.add(textOp{x: c.x, y: r.y, w: c.w, h: lh, font: c.font, color: c.color, text: c.lines[i]})
			}
		}
		r.y += lh
	}
	r.y += pad
}

func (r *renderer) fields(fields []document.Field) {
	labelWidth := math.Round(r.width * 0.32)
	gap := 12.0
	valueX, valueWidth := r.left+labelWidth+gap, r.width-labelWidth-gap
	for _, f := range fields {
		if f.Table != nil {
			r.y += 6
			r.room(lineHeight(labelFont) + 4*lineHeight(cellFont))
			r.paragraph(labelFont, muted, f.Label)
			r.y += 3
			r.table(*f.Table)
			r.y += 4
			continue
		}
		value, c := f.Value, ink
		if strings.TrimSpace(value) == "" {
			value, c = "—", muted
		}
		r.row([]cell{
			{x: r.left, w: labelWidth, font: labelFont, color: muted, lines: r.wrap(labelFont, f.Label, labelWidth)},
			{x: valueX, w: valueWidth, font: bodyFont, color: c, lines: r.wrap(bodyFont, value, valueWidth)},
		}, 5, nil)
		r.add(lineOp{r.left, r.y, r.left + r.width, r.y, rule})
	}
	r.y += 4
}

// columnWidths shares the width out by how much each column holds, so a
// column of short numbers stays narrow beside one of notes.
func (r *renderer) columnWidths(t document.Table, pad float64) []float64 {
	n := len(t.Columns)
	for _, row := range t.Rows {
		n = max(n, len(row))
	}
	if n == 0 {
		return nil
	}
	natural := make([]float64, n)
	for i := range natural {
		if i < len(t.Columns) {
			natural[i] = r.measure(labelFont, t.Columns[i])
		}
	}
	for _, row := range t.Rows {
		for i, text := range row {
			natural[i] = max(natural[i], min(r.measure(cellFont, text), 220))
		}
	}
	total := 0.0
	for i := range natural {
		natural[i] = max(natural[i]+2*pad, 36)
		total += natural[i]
	}
	for i := range natural {
		natural[i] = natural[i] / total * r.width
	}
	return natural
}

func (r *renderer) table(t document.Table) {
	pad := 4.0
	widths := r.columnWidths(t, pad)
	if len(widths) == 0 {
		return
	}
	cells := func(texts []string, f font, c color) []cell {
		out := make([]cell, len(widths))
		x := r.left
		for i, w := range widths {
			text := ""
			if i < len(texts) {
				text = texts[i]
			}
			out[i] = cell{x: x + pad, w: w - 2*pad, font: f, color: c, lines: r.wrap(f, text, w-2*pad)}
			x += w
		}
		return out
	}
	header := cells(t.Columns, labelFont, muted)
	drawHeader := func() {
		n := 1
		for _, c := range header {
			n = max(n, len(c.lines))
		}
		h := float64(n)*lineHeight(labelFont) + 2*pad
		r.add(rectOp{r.left, r.y, r.width, h, shaded})
		r.row(header, pad, nil)
		r.add(lineOp{r.left, r.y, r.left + r.width, r.y, rule})
	}
	r.room(3 * (lineHeight(cellFont) + 2*pad))
	drawHeader()
	if len(t.Rows) == 0 {
		r.row([]cell{{x: r.left + pad, w: r.width - 2*pad, font: cellFont, color: muted, lines: []string{"No rows"}}}, pad, nil)
	}
	for _, row := range t.Rows {
		r.row(cells(row, cellFont, ink), pad, drawHeader)
		r.add(lineOp{r.left, r.y, r.left + r.width, r.y, rule})
	}
	r.y += 6
}

// picture reads an image the PDF can hold, and its size in pixels.
func picture(data []byte) (gopdf.ImageHolder, float64, float64, error) {
	config, kind, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, 0, 0, err
	}
	if config.Width <= 0 || config.Height <= 0 || config.Width*config.Height > 40_000_000 {
		return nil, 0, 0, errors.New("the image is too large")
	}
	if kind != "png" && kind != "jpeg" {
		// GIF and WebP go in as PNG.
		decoded, _, err := image.Decode(bytes.NewReader(data))
		if err != nil {
			return nil, 0, 0, err
		}
		var out bytes.Buffer
		if err := png.Encode(&out, decoded); err != nil {
			return nil, 0, 0, err
		}
		data = out.Bytes()
	}
	holder, err := gopdf.ImageHolderByBytes(data)
	return holder, float64(config.Width), float64(config.Height), err
}

// image draws a picture; one that can't be read is left out.
func (r *renderer) image(b document.Image) error {
	holder, w, h, err := picture(b.Data)
	if err != nil {
		return nil
	}
	width := b.Width
	if width <= 0 {
		width = w * 0.75 // pixels at 96 to the inch
	}
	width = min(width, r.width)
	height := h * width / w
	if height > r.bottom-r.top {
		height = r.bottom - r.top
		width = w * height / h
	}
	r.room(height)
	r.add(imageOp{holder, r.left, r.y, width, height})
	r.y += height + 8
	return nil
}

// header is the logo, or the name where there is no logo it can draw, and
// a rule under it.
func (r *renderer) header() []op {
	var ops []op
	if r.doc.Header.Logo != nil {
		if holder, w, h, err := picture(r.doc.Header.Logo); err == nil {
			height := headerHeight
			width := w * height / h
			if width > 200 {
				width, height = 200, h*200/w
			}
			ops = append(ops, imageOp{holder, r.left, margin + (headerHeight-height)/2, width, height})
		}
	}
	if len(ops) == 0 && r.doc.Header.Name != "" {
		ops = append(ops, textOp{x: r.left, y: margin, w: r.width, h: headerHeight, font: nameFont, color: ink, text: clean(r.doc.Header.Name)})
	}
	y := margin + headerHeight + headerGap/2
	return append(ops, lineOp{r.left, y, r.left + r.width, y, rule})
}

func (r *renderer) footer(page, pages int) []op {
	y := r.doc.Size.Height - margin + footerGap - lineHeight(smallFont)
	h := lineHeight(smallFont)
	ops := []op{textOp{x: r.left, y: y, w: r.width, h: h, font: smallFont, color: muted, text: fmt.Sprintf("Page %d of %d", page, pages), right: true}}
	if r.doc.Footer != "" {
		ops = append(ops, textOp{x: r.left, y: y, w: r.width * 0.7, h: h, font: smallFont, color: muted, text: clean(r.doc.Footer)})
	}
	return ops
}

func (r *renderer) draw(o op) {
	gp := r.gp
	switch o := o.(type) {
	case textOp:
		r.setFont(o.font)
		gp.SetTextColor(o.color.r, o.color.g, o.color.b)
		gp.SetXY(o.x, o.y)
		align := gopdf.Left | gopdf.Middle
		if o.right {
			align = gopdf.Right | gopdf.Middle
		}
		_ = gp.CellWithOption(&gopdf.Rect{W: o.w, H: o.h}, o.text, gopdf.CellOption{Align: align})
	case lineOp:
		gp.SetLineWidth(0.6)
		gp.SetStrokeColor(o.color.r, o.color.g, o.color.b)
		gp.Line(o.x1, o.y1, o.x2, o.y2)
	case rectOp:
		gp.SetFillColor(o.color.r, o.color.g, o.color.b)
		gp.RectFromUpperLeftWithStyle(o.x, o.y, o.w, o.h, "F")
	case imageOp:
		_ = gp.ImageByHolder(o.holder, o.x, o.y, &gopdf.Rect{W: o.w, H: o.h})
	}
}
