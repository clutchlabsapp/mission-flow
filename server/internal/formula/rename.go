package formula

import "strings"

// Rename rewrites the fields and paths a formula reads, leaving its text,
// spacing and functions as they were written. Text that does not read as a
// formula comes back as it is.
func Rename(source string, rename func(name string) string) string {
	tokens, err := tokenize(source)
	if err != nil {
		return source
	}
	chars := []rune(source)
	var out strings.Builder
	at := 0
	for i, t := range tokens {
		if t.kind != tokenIdentifier || tokens[i+1].kind == tokenLeftParen || isWord(t.text) {
			continue
		}
		out.WriteString(string(chars[at:t.start]))
		out.WriteString(rename(t.text))
		at = t.end
	}
	return out.String() + string(chars[at:])
}

// isWord is a name the language keeps for itself.
func isWord(name string) bool {
	switch strings.ToUpper(name) {
	case "AND", "OR", "NOT", "TRUE", "FALSE", "NULL":
		return true
	}
	return false
}

// ReadsAsWord is a field name a formula could never read, as it means
// something else there.
func ReadsAsWord(name string) bool { return isWord(name) }
