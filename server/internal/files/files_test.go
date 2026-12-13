package files

import "testing"

func TestContentTypeComesFromTheBytes(t *testing.T) {
	cases := []struct {
		content, name, declared, want string
	}{
		{"%PDF-1.7", "report.txt", "", "application/pdf"},
		{"\x89PNG\r\n", "a.jpg", "image/jpeg", "image/png"},
		{"\xFF\xD8\xFF\xE0", "a", "", "image/jpeg"},
		{"GIF89a", "a", "", "image/gif"},
		{"RIFF\x00\x00\x00\x00WEBPVP8", "a", "", "image/webp"},
		{"PK\x03\x04rest", "Deck.PPTX", "", "application/vnd.openxmlformats-officedocument.presentationml.presentation"},
		{"PK\x03\x04rest", "a.zip", "", "application/zip"},
		{"<?xml?><SVG xmlns>", "a.png", "image/png", "image/svg+xml"},
		{"a,b\n1,2", "a.csv", "text/csv", "text/csv"},
		{"a,b\n1,2", "a.csv", "TEXT/CSV; charset=utf-8", "text/csv"},
		{"<html><script>", "a.html", "text/html", "text/plain"},
		{"<script>", "a.js", "text/javascript", "text/plain"},
		{"hi", "a.txt", "text/", "application/octet-stream"},
		{"<html><script>", "a.html", "application/x-anything", "application/octet-stream"},
		{"", "a", "", "application/octet-stream"},
	}
	for _, c := range cases {
		if got := ContentType([]byte(c.content), c.name, c.declared); got != c.want {
			t.Errorf("ContentType(%q, %q, %q) = %q, want %q", c.content, c.name, c.declared, got, c.want)
		}
	}
}

func TestSafeName(t *testing.T) {
	cases := map[string]string{
		"../../etc/passwd":     "passwd",
		`C:\Users\a\b.txt`:     "b.txt",
		"a\"b\nc.txt":          "abc.txt",
		"  \u200bspaced.pdf  ": "spaced.pdf",
		"":                     "file",
		"folder/":              "file",
		"résumé.docx":          "résumé.docx",
	}
	for in, want := range cases {
		if got := SafeName(in); got != want {
			t.Errorf("SafeName(%q) = %q, want %q", in, got, want)
		}
	}
	long := make([]rune, 300)
	for i := range long {
		long[i] = 'é'
	}
	if got := []rune(SafeName(string(long))); len(got) != 200 {
		t.Errorf("long name kept %d characters", len(got))
	}
}

func TestDigest(t *testing.T) {
	if got := Digest([]byte("abc")); got != "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad" {
		t.Errorf("Digest = %s", got)
	}
}
