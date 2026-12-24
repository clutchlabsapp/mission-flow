// Package files decides what an uploaded file is and what it may be called.
// The bytes decide the type, never the name or the browser's header, so a
// file cannot pass itself off as something safer than it is.
package files

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"mime"
	"path"
	"strings"
	"unicode"
	"unicode/utf8"
)

// MaximumBytes is the most a picture in a help page may be.
const MaximumBytes = 10 * 1024 * 1024

// The largest file a record takes is an administrator's choice, in MB: big
// enough for a scan or a deck, small enough that a request holds one in
// memory without thought. Raising the most means streaming.
const (
	LeastLimitMB   = 1
	MostLimitMB    = 25
	DefaultLimitMB = 10
)

// Digest is the content's identity: the same bytes are stored once.
func Digest(content []byte) string {
	sum := sha256.Sum256(content)
	return hex.EncodeToString(sum[:])
}

// ContentType reads the type from the bytes. Zipped office documents look
// identical, so the extension picks between them; it cannot make them
// dangerous, since nothing is served as markup.
func ContentType(content []byte, filename, declared string) string {
	starts := func(magic string, offset int) bool {
		return len(content) >= offset+len(magic) && string(content[offset:offset+len(magic)]) == magic
	}
	switch {
	case starts("%PDF", 0):
		return "application/pdf"
	case starts("\x89PNG", 0):
		return "image/png"
	case starts("\xFF\xD8\xFF", 0):
		return "image/jpeg"
	case starts("GIF8", 0):
		return "image/gif"
	case starts("RIFF", 0) && starts("WEBP", 8):
		return "image/webp"
	case starts("PK\x03\x04", 0):
		return zipType(filename)
	}
	head := content[:min(len(content), 1024)]
	if bytes.Contains(bytes.ToLower(head), []byte("<svg")) {
		return "image/svg+xml"
	}
	return textType(declared)
}

// textTypes are the text types kept as the browser declared them. Any other
// text type, such as text/html, is stored as text/plain: the declared type
// is the browser's word, not the bytes', and markup must never be stored as
// markup, whatever route serves it later.
var textTypes = map[string]bool{"text/plain": true, "text/csv": true, "text/tab-separated-values": true}

func textType(declared string) string {
	mediaType, _, err := mime.ParseMediaType(declared)
	if err != nil || !strings.HasPrefix(mediaType, "text/") {
		return "application/octet-stream"
	}
	if textTypes[mediaType] {
		return mediaType
	}
	return "text/plain"
}

func zipType(filename string) string {
	switch strings.ToLower(path.Ext(filename)) {
	case ".docx":
		return "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	case ".xlsx":
		return "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	case ".pptx":
		return "application/vnd.openxmlformats-officedocument.presentationml.presentation"
	}
	return "application/zip"
}

// SafeName is a name fit for a header and a disk: no folders, no control or
// invisible characters, no quotes, at most 200 characters, never empty.
func SafeName(filename string) string {
	base := filename
	if i := strings.LastIndexAny(base, `/\`); i >= 0 {
		base = base[i+1:]
	}
	var kept strings.Builder
	for _, r := range base {
		if r == utf8.RuneError || r < 32 || r == '"' || unicode.Is(unicode.Cf, r) || r == 0x7F {
			continue
		}
		kept.WriteRune(r)
	}
	name := strings.TrimSpace(kept.String())
	if name == "" {
		return "file"
	}
	if runes := []rune(name); len(runes) > 200 {
		name = string(runes[:200])
	}
	return name
}

// ShownInPlace is true for images and PDFs; anything else downloads, so a
// spreadsheet never renders as a page.
func ShownInPlace(contentType string) bool {
	switch contentType {
	case "image/png", "image/jpeg", "image/gif", "image/webp", "application/pdf":
		return true
	}
	return false
}
