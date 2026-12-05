package records

import "strings"

// safeSchemes are the only link schemes a URL field may hold. The web app
// renders these values as links, so a javascript: value would run as script
// for whoever clicks it.
var safeSchemes = map[string]bool{"http": true, "https": true, "mailto": true}

// IsSafeLink allows a value with no scheme ("example.org") or one in
// safeSchemes.
func IsSafeLink(value string) bool {
	// Browsers ignore tabs and newlines inside a scheme, so "java\tscript:"
	// still runs: whitespace and control characters go before looking.
	compact := strings.Map(func(r rune) rune {
		if r <= 0x20 || r == 0x7F {
			return -1
		}
		return r
	}, value)
	colon := strings.IndexByte(compact, ':')
	if colon < 0 {
		return true
	}
	scheme := compact[:colon]
	if scheme == "" || !isASCIILetter(scheme[0]) {
		return true // what precedes the colon is no scheme, so this is a path
	}
	for i := 0; i < len(scheme); i++ {
		c := scheme[i]
		if !isASCIILetter(c) && !(c >= '0' && c <= '9') && !strings.ContainsRune("+-.", rune(c)) {
			return true
		}
	}
	return safeSchemes[strings.ToLower(scheme)]
}

func isASCIILetter(c byte) bool { return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' }
