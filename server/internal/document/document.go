// Package document describes a printout, such as a form entry or a record,
// apart from how it is drawn. Content is the data in a shape any source can
// fill: labelled fields in sections, some holding a table. Build lays
// Content out as a Document, which a renderer such as document/pdf draws.
//
// Keeping the three apart lets new sources (records) and new layouts (a
// filled-in Word template) reuse what is already here: a source only fills
// Content, and a layout only makes a Document.
package document

import "time"

// Content is what a printout shows, whatever it came from.
type Content struct {
	Title string
	// Subtitle is a line under the title, such as when an entry came in.
	Subtitle string
	Sections []Section
}

// Section is a heading, which may be blank, and the fields under it.
type Section struct {
	Title  string
	Fields []Field
}

// Field is one labelled value, already written as people read it.
type Field struct {
	// Key is the field's API name, so a template can find it.
	Key   string
	Label string
	Value string
	// Table, when set, is the field's rows: a repeating section, or later a
	// related list. Value is then unused.
	Table *Table
}

// Value returns the field with the given key, and whether there is one.
func (c Content) Value(key string) (Field, bool) {
	for _, s := range c.Sections {
		for _, f := range s.Fields {
			if f.Key == key {
				return f, true
			}
		}
	}
	return Field{}, false
}

// Document is a printout laid out as blocks, top to bottom, on pages of one
// size, each with the same header and footer.
type Document struct {
	// Title and Author go into the file's properties.
	Title  string
	Author string
	Size   PageSize
	Header Header
	// Footer is a line at the foot of every page, beside the page number.
	Footer string
	Blocks []Block
}

// PageSize is a page's width and height in points (1/72 inch).
type PageSize struct{ Width, Height float64 }

var (
	Letter = PageSize{Width: 612, Height: 792}
	A4     = PageSize{Width: 595.28, Height: 841.89}
)

// Header is what tops every page: the logo, or failing that the name.
type Header struct {
	Name string
	// Logo is a PNG, JPEG, GIF or WebP image. Other kinds are left out.
	Logo []byte
}

// Block is one piece of a document's body.
type Block interface{ block() }

// Heading is a title: level 1 for the document, 2 for a section, 3 below.
type Heading struct {
	Level int
	Text  string
}

// Paragraph is running text. Line breaks in Text start new lines.
type Paragraph struct {
	Text  string
	Muted bool
}

// Fields is a list of labelled values, the label beside its value.
type Fields struct{ Fields []Field }

// Table is a grid of text under a row of column names.
type Table struct {
	Columns []string
	Rows    [][]string
}

// Image is a picture at the given width in points, or its own width when
// that is 0, never wider than the page.
type Image struct {
	Data  []byte
	Width float64
}

// PageBreak starts a new page.
type PageBreak struct{}

func (Heading) block()   {}
func (Paragraph) block() {}
func (Fields) block()    {}
func (Table) block()     {}
func (Image) block()     {}
func (PageBreak) block() {}

// Options are what Build adds around the content.
type Options struct {
	// Name is the organisation's name, shown in the header.
	Name string
	Logo []byte
	Size PageSize
	// Generated is when the printout was made, shown in the footer.
	Generated time.Time
}

// Build lays each content out in turn, each starting on a new page.
func Build(options Options, contents ...Content) Document {
	doc := Document{
		Author: options.Name,
		Size:   options.Size,
		Header: Header{Name: options.Name, Logo: options.Logo},
	}
	if doc.Size == (PageSize{}) {
		doc.Size = Letter
	}
	if !options.Generated.IsZero() {
		doc.Footer = "Printed " + options.Generated.Format("2 January 2006")
	}
	for i, c := range contents {
		if i == 0 {
			doc.Title = c.Title
		} else {
			doc.Blocks = append(doc.Blocks, PageBreak{})
		}
		doc.Blocks = append(doc.Blocks, Heading{Level: 1, Text: c.Title})
		if c.Subtitle != "" {
			doc.Blocks = append(doc.Blocks, Paragraph{Text: c.Subtitle, Muted: true})
		}
		for _, s := range c.Sections {
			if len(s.Fields) == 0 {
				continue
			}
			if s.Title != "" {
				doc.Blocks = append(doc.Blocks, Heading{Level: 2, Text: s.Title})
			}
			doc.Blocks = append(doc.Blocks, Fields{Fields: s.Fields})
		}
	}
	if len(contents) > 1 {
		doc.Title = ""
	}
	return doc
}
