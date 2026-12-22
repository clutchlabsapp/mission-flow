package pdf

import (
	"bytes"
	"image"
	colour "image/color"
	"image/png"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/document"
)

func sample() document.Content {
	rows := [][]string{}
	for i := 0; i < 60; i++ {
		rows = append(rows, []string{"Child " + string(rune('A'+i%26)), "7", "Peanuts, and a note long enough to wrap inside its cell more than once at this width"})
	}
	return document.Content{
		Title:    "Family intake",
		Subtitle: "Submitted 3 May 2026 · New",
		Sections: []document.Section{
			{Title: "About you", Fields: []document.Field{
				{Key: "name", Label: "Name", Value: "Zoë Ångström-Łukasz"},
				{Key: "email", Label: "Email", Value: "zoe@example.org"},
				{Key: "notes", Label: "Anything else we should know before your first visit?", Value: strings.Repeat("A long answer that runs on. ", 200) + "\nA second paragraph.\twith a tab"},
				{Key: "blank", Label: "Left blank", Value: ""},
				{Key: "word", Label: "One very long word", Value: strings.Repeat("x", 300)},
				{Key: "emoji", Label: "Emoji", Value: "Thanks 🎉"},
			}},
			{Title: "Children", Fields: []document.Field{
				{Key: "children", Label: "Children", Table: &document.Table{Columns: []string{"Name", "Age", "Allergies"}, Rows: rows}},
				{Key: "none", Label: "Pets", Table: &document.Table{Columns: []string{"Kind"}}},
			}},
		},
	}
}

func logo() []byte {
	img := image.NewNRGBA(image.Rect(0, 0, 240, 60))
	for x := 0; x < 240; x++ {
		for y := 0; y < 60; y++ {
			img.Set(x, y, colour.NRGBA{27, 127, 107, uint8(255 * x / 240)})
		}
	}
	var out bytes.Buffer
	_ = png.Encode(&out, img)
	return out.Bytes()
}

func TestRenderDrawsEveryPart(t *testing.T) {
	doc := document.Build(document.Options{Name: "Riverside Food Bank", Logo: logo(), Generated: time.Date(2026, 5, 4, 0, 0, 0, 0, time.UTC)}, sample(), sample())
	var out bytes.Buffer
	if err := Render(doc, &out); err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(out.Bytes(), []byte("%PDF-")) {
		t.Fatalf("not a PDF: %q", out.Bytes()[:20])
	}
	if path := os.Getenv("PDF_SAMPLE"); path != "" {
		_ = os.WriteFile(path, out.Bytes(), 0o644)
	}
}

func TestBadPicturesAreLeftOut(t *testing.T) {
	doc := document.Build(document.Options{Name: "No logo here", Logo: []byte("<svg/>")}, document.Content{Title: "x"})
	doc.Blocks = append(doc.Blocks, document.Image{Data: []byte("not an image")})
	var out bytes.Buffer
	if err := Render(doc, &out); err != nil {
		t.Fatal(err)
	}
}

func TestWrapKeepsEveryWord(t *testing.T) {
	r := newRenderer(document.Document{})
	text := "one two\n\nthree " + strings.Repeat("w", 400) + " four"
	lines := r.wrap(bodyFont, text, 120)
	squash := func(s string) string { return strings.Join(strings.Fields(s), "") }
	if squash(strings.Join(lines, " ")) != squash(text) {
		t.Errorf("lines lose text: %q", lines)
	}
	if lines[0] != "one two" || lines[1] != "" || lines[2] != "three" || lines[len(lines)-1] == "" {
		t.Errorf("lines = %q", lines)
	}
	for _, line := range lines {
		if w := r.measure(bodyFont, line); w > 120 {
			t.Errorf("%q is %v wide", line, w)
		}
	}
}

type oddBlock struct{ document.Block }

func TestWhatCannotBeDrawnIsAnError(t *testing.T) {
	doc := document.Document{Blocks: []document.Block{oddBlock{}}}
	if err := Render(doc, io.Discard); err == nil {
		t.Error("drew a block it doesn't know")
	}
	// A GIF that says its size and then stops.
	cut := append([]byte("GIF89a"), 1, 0, 1, 0, 0, 0, 0)
	if _, _, _, err := picture(cut); err == nil {
		t.Error("read a picture that stops partway")
	}
	r := newRenderer(document.Document{})
	for _, text := range []string{"\x00", "\xff\xfe", "日本", "\U0001F600", "\u202e"} {
		if r.measure(bodyFont, text) < 0 {
			t.Errorf("%q has no width", text)
		}
	}
}
