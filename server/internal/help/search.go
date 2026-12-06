package help

import (
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// Found is a page that matches a search, with a few words around the
// first match.
type Found struct {
	Page    Page
	Snippet string
}

var (
	markdownLink = regexp.MustCompile(`!?\[([^\]]*)\]\([^)]*\)`)
	markup       = regexp.MustCompile("[*_`#>|]+|-{3,}")
	spaces       = regexp.MustCompile(`\s+`)
)

// plain is a page's words without their markdown.
func plain(body string) string {
	body = markdownLink.ReplaceAllString(body, "$1")
	body = markup.ReplaceAllString(body, " ")
	return strings.TrimSpace(spaces.ReplaceAllString(body, " "))
}

// Search finds the pages holding every word of query, those with the words
// in their titles first.
func Search(pages []Page, query string, limit int) []Found {
	words := strings.Fields(strings.ToLower(query))
	if len(words) == 0 {
		return []Found{}
	}
	type hit struct {
		found   Found
		inTitle bool
	}
	var hits []hit
	for _, p := range pages {
		text := plain(p.Body)
		title, lower := strings.ToLower(p.Title), strings.ToLower(text)
		if len(lower) != len(text) {
			// A few letters change length in lower case; show the lowered text
			// rather than cut the original at the wrong place.
			text = lower
		}
		inTitle, everywhere := true, true
		for _, w := range words {
			inTitle = inTitle && strings.Contains(title, w)
			everywhere = everywhere && (strings.Contains(title, w) || strings.Contains(lower, w))
		}
		if everywhere {
			hits = append(hits, hit{Found{p, snippet(text, lower, words)}, inTitle})
		}
	}
	slices.SortStableFunc(hits, func(a, b hit) int {
		if a.inTitle != b.inTitle {
			if a.inTitle {
				return -1
			}
			return 1
		}
		return 0
	})
	out := make([]Found, 0, min(len(hits), limit))
	for _, h := range hits[:min(len(hits), limit)] {
		out = append(out, h.found)
	}
	return out
}

// snippet is about twenty words of text around the first word found.
func snippet(text, lower string, words []string) string {
	at := -1
	for _, w := range words {
		if i := strings.Index(lower, w); i >= 0 && (at < 0 || i < at) {
			at = i
		}
	}
	if at < 0 {
		at = 0
	}
	start := max(0, at-60)
	for start > 0 && !utf8.RuneStart(text[start]) {
		start--
	}
	if i := strings.LastIndexByte(text[:start], ' '); start > 0 && i >= 0 {
		start = i + 1
	}
	end := min(len(text), at+100)
	for end < len(text) && !utf8.RuneStart(text[end]) {
		end++
	}
	if i := strings.IndexByte(text[end:], ' '); i >= 0 {
		end += i
	} else {
		end = len(text)
	}
	out := text[start:end]
	if start > 0 {
		out = "…" + out
	}
	if end < len(text) {
		out += "…"
	}
	return out
}
