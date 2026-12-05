// Package importer loads a spreadsheet's rows into an object's records.
package importer

import (
	"strings"
	"unicode/utf8"
)

// Rows reads delimited text the way spreadsheets write it: a field holding
// the separator, a quote or a line break is quoted, and a quote inside is
// doubled. Line endings may be CRLF, LF or a lone CR. Blank lines are
// dropped, since each would otherwise be an error row.
func Rows(text string, separator rune) [][]string {
	var (
		rows   [][]string
		row    []string
		field  strings.Builder
		quoted bool
	)
	endField := func() {
		row = append(row, field.String())
		field.Reset()
	}
	endRow := func() {
		endField()
		if !(len(row) == 1 && strings.TrimSpace(row[0]) == "") {
			rows = append(rows, row)
		}
		row = nil
	}
	runes := []rune(text)
	for i := 0; i < len(runes); i++ {
		c := runes[i]
		switch {
		case quoted && c == '"':
			if i+1 < len(runes) && runes[i+1] == '"' {
				field.WriteRune('"')
				i++
			} else {
				quoted = false
			}
		case quoted:
			field.WriteRune(c)
		case c == '"' && field.Len() == 0:
			quoted = true
		case c == separator:
			endField()
		case c == '\r' && i+1 < len(runes) && runes[i+1] == '\n':
			endRow()
			i++
		case c == '\n' || c == '\r':
			endRow()
		default:
			field.WriteRune(c)
		}
	}
	if field.Len() > 0 || len(row) > 0 {
		endRow()
	}
	return rows
}

// Text decodes a file's bytes, dropping the byte-order mark Excel writes.
// UTF-8 first; otherwise Windows-1252, which older exports usually are, so
// an accented name does not fail the whole import. False for binary files.
func Text(content []byte) (string, bool) {
	if len(content) >= 3 && content[0] == 0xEF && content[1] == 0xBB && content[2] == 0xBF {
		content = content[3:]
	}
	if utf8.Valid(content) {
		return string(content), !strings.ContainsRune(string(content), 0)
	}
	var decoded strings.Builder
	for _, b := range content {
		switch {
		case b == 0:
			return "", false
		case b >= 0x80 && b <= 0x9F:
			r := cp1252[b-0x80]
			if r == 0 {
				return "", false
			}
			decoded.WriteRune(r)
		default:
			decoded.WriteRune(rune(b))
		}
	}
	return decoded.String(), true
}

// cp1252 is where Windows-1252 differs from Latin-1; zero is unassigned.
var cp1252 = [32]rune{
	'€', 0, '‚', 'ƒ', '„', '…', '†', '‡', 'ˆ', '‰', 'Š', '‹', 'Œ', 0, 'Ž', 0,
	0, '‘', '’', '“', '”', '•', '–', '—', '˜', '™', 'š', '›', 'œ', 0, 'ž', 'Ÿ',
}

// GuessSeparator is whichever of comma, semicolon or tab the first line
// uses most outside quotes; a comma when it uses none. European Excel
// writes semicolons.
func GuessSeparator(text string) rune {
	counts := map[rune]int{}
	quoted := false
	for _, c := range text {
		if c == '\n' || c == '\r' {
			break
		}
		if c == '"' {
			quoted = !quoted
			continue
		}
		if !quoted && (c == ',' || c == ';' || c == '\t') {
			counts[c]++
		}
	}
	best := ','
	for _, c := range []rune{',', ';', '\t'} {
		if counts[c] > counts[best] {
			best = c
		}
	}
	return best
}
