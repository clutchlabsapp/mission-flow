// Package formula is the small expression language used by formula fields and
// validation rules: arithmetic, comparisons, AND/OR/NOT, text joining with &,
// and functions such as IF, ISBLANK and ROUND.
package formula

import (
	"fmt"
	"strconv"
	"unicode"
)

// Error is a formula that cannot be read or worked out. Its message is shown
// to the administrator writing the formula.
type Error struct{ Message string }

func (e *Error) Error() string { return e.Message }

func syntaxError(format string, args ...any) error {
	return &Error{"Syntax error: " + fmt.Sprintf(format, args...)}
}

func typeError(format string, args ...any) error {
	return &Error{"Type error: " + fmt.Sprintf(format, args...)}
}

func unknownIdentifier(name string) error {
	return &Error{fmt.Sprintf("Unknown field or variable '%s'", name)}
}

func wrongArity(name, expected string, got int) error {
	return &Error{fmt.Sprintf("%s expects %s argument(s), got %d", name, expected, got)}
}

type tokenKind int

const (
	tokenNumber tokenKind = iota
	tokenString
	tokenIdentifier
	tokenOperator
	tokenLeftParen
	tokenRightParen
	tokenComma
	tokenEOF
)

type token struct {
	kind   tokenKind
	text   string
	number float64
	// start and end are where a name sits in the source, in characters.
	start, end int
}

// tokenize splits a formula into numbers, strings, names, operators and
// punctuation. = and == both mean equals, <> means not equal, and && and ||
// mean AND and OR.
func tokenize(source string) ([]token, error) {
	chars := []rune(source)
	pos := 0
	var tokens []token
	for {
		for pos < len(chars) && unicode.IsSpace(chars[pos]) {
			pos++
		}
		if pos >= len(chars) {
			return append(tokens, token{kind: tokenEOF}), nil
		}
		c := chars[pos]

		switch {
		case unicode.IsNumber(c) || (c == '.' && pos+1 < len(chars) && unicode.IsNumber(chars[pos+1])):
			start := pos
			for pos < len(chars) && (unicode.IsNumber(chars[pos]) || chars[pos] == '.') {
				pos++
			}
			literal := string(chars[start:pos])
			value, err := strconv.ParseFloat(literal, 64)
			if err != nil {
				return nil, syntaxError("invalid number '%s'", literal)
			}
			tokens = append(tokens, token{kind: tokenNumber, number: value})

		case c == '"' || c == '\'':
			quote := c
			pos++
			var literal []rune
			for pos < len(chars) && chars[pos] != quote {
				if chars[pos] == '\\' && pos+1 < len(chars) {
					pos++
					switch chars[pos] {
					case 'n':
						literal = append(literal, '\n')
					case 't':
						literal = append(literal, '\t')
					default:
						literal = append(literal, chars[pos])
					}
				} else {
					literal = append(literal, chars[pos])
				}
				pos++
			}
			if pos >= len(chars) {
				return nil, syntaxError("unterminated string")
			}
			pos++
			tokens = append(tokens, token{kind: tokenString, text: string(literal)})

		case unicode.IsLetter(c) || c == '_' || c == '$':
			start := pos
			for pos < len(chars) && (unicode.IsLetter(chars[pos]) || unicode.IsNumber(chars[pos]) ||
				chars[pos] == '_' || chars[pos] == '$' || chars[pos] == '.') {
				pos++
			}
			tokens = append(tokens, token{kind: tokenIdentifier, text: string(chars[start:pos]), start: start, end: pos})

		default:
			pos++
			next := func(want rune) bool {
				if pos < len(chars) && chars[pos] == want {
					pos++
					return true
				}
				return false
			}
			op := func(text string) { tokens = append(tokens, token{kind: tokenOperator, text: text}) }
			switch c {
			case '(':
				tokens = append(tokens, token{kind: tokenLeftParen})
			case ')':
				tokens = append(tokens, token{kind: tokenRightParen})
			case ',':
				tokens = append(tokens, token{kind: tokenComma})
			case '=':
				next('=')
				op("==")
			case '!':
				if next('=') {
					op("!=")
				} else {
					op("!")
				}
			case '<':
				switch {
				case next('='):
					op("<=")
				case next('>'):
					op("!=")
				default:
					op("<")
				}
			case '>':
				if next('=') {
					op(">=")
				} else {
					op(">")
				}
			case '&':
				if next('&') {
					op("AND")
				} else {
					op("&")
				}
			case '|':
				if !next('|') {
					return nil, syntaxError("unexpected '|'")
				}
				op("OR")
			case '+', '-', '*', '/':
				op(string(c))
			default:
				return nil, syntaxError("unexpected character '%c'", c)
			}
		}
	}
}
