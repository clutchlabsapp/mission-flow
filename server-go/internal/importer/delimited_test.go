package importer

import (
	"reflect"
	"testing"
)

func TestRowsReadSpreadsheetCSV(t *testing.T) {
	text := "name,address\r\n\"Ada, Countess\",\"1 \"\"Main\"\" St\nLondon\"\r\n\r\nBob,\rCy,x"
	want := [][]string{{"name", "address"}, {"Ada, Countess", "1 \"Main\" St\nLondon"}, {"Bob", ""}, {"Cy", "x"}}
	if got := Rows(text, ','); !reflect.DeepEqual(got, want) {
		t.Errorf("rows = %q", got)
	}
	if got := Rows("a;b\n1;2\n", ';'); len(got) != 2 || got[1][1] != "2" {
		t.Errorf("semicolons = %q", got)
	}
}

func TestTextAndSeparator(t *testing.T) {
	if text, ok := Text([]byte("\xEF\xBB\xBFname")); !ok || text != "name" {
		t.Errorf("bom = %q", text)
	}
	if text, ok := Text([]byte("Ren\xe9e \x93hi\x94")); !ok || text != "Renée “hi”" {
		t.Errorf("cp1252 = %q", text)
	}
	if _, ok := Text([]byte("PK\x03\x04\x00\x00")); ok {
		t.Error("binary read as text")
	}
	for text, want := range map[string]rune{"a;b;c\n1,2": ';', "a\tb": '\t', "\"a,b\";c": ';', "abc": ','} {
		if got := GuessSeparator(text); got != want {
			t.Errorf("%q: %q", text, got)
		}
	}
}
