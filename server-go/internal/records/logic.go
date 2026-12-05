package records

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"unicode"

	"github.com/clutchlabsapp/mission-flow/server-go/internal/api"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/sqlq"
)

// CombineFilters joins numbered filter clauses using logic such as
// "1 AND (2 OR 3)". Without logic every clause must hold. No clauses gives
// an empty fragment.
func CombineFilters(clauses []sqlq.Frag, logic string) (sqlq.Frag, error) {
	if len(clauses) == 0 {
		return sqlq.Frag{}, nil
	}
	if strings.TrimSpace(logic) == "" {
		wrapped := make([]sqlq.Frag, len(clauses))
		for i, c := range clauses {
			wrapped[i] = sqlq.Q("(", c, ")")
		}
		return sqlq.Join(" AND ", wrapped), nil
	}
	tokens, err := logicTokens(logic)
	if err != nil {
		return sqlq.Frag{}, err
	}
	p := &logicParser{tokens: tokens, clauses: clauses}
	result, err := p.or()
	if err != nil {
		return sqlq.Frag{}, err
	}
	if p.peek() != "" {
		return sqlq.Frag{}, badLogic("Invalid filter logic")
	}
	return result, nil
}

func badLogic(reason string) error { return api.Fail(http.StatusBadRequest, reason) }

// logicTokens splits logic into numbers, parentheses and the words AND, OR
// and NOT (any case; && and || also work).
func logicTokens(logic string) ([]string, error) {
	var tokens []string
	chars := []rune(logic)
	for i := 0; i < len(chars); {
		c := chars[i]
		switch {
		case unicode.IsSpace(c):
			i++
		case c == '(' || c == ')':
			tokens = append(tokens, string(c))
			i++
		case strings.HasPrefix(string(chars[i:]), "&&"):
			tokens = append(tokens, "AND")
			i += 2
		case strings.HasPrefix(string(chars[i:]), "||"):
			tokens = append(tokens, "OR")
			i += 2
		case unicode.IsDigit(c) || unicode.IsLetter(c):
			start := i
			for i < len(chars) && (unicode.IsDigit(chars[i]) || unicode.IsLetter(chars[i])) {
				i++
			}
			tokens = append(tokens, strings.ToUpper(string(chars[start:i])))
		default:
			return nil, badLogic("Invalid filter logic")
		}
	}
	return tokens, nil
}

type logicParser struct {
	tokens  []string
	clauses []sqlq.Frag
	pos     int
}

func (p *logicParser) peek() string {
	if p.pos < len(p.tokens) {
		return p.tokens[p.pos]
	}
	return ""
}

func (p *logicParser) take(token string) bool {
	if p.peek() == token {
		p.pos++
		return true
	}
	return false
}

func (p *logicParser) or() (sqlq.Frag, error) {
	left, err := p.and()
	for err == nil && p.take("OR") {
		var right sqlq.Frag
		if right, err = p.and(); err == nil {
			left = sqlq.Q("(", left, ") OR (", right, ")")
		}
	}
	return left, err
}

func (p *logicParser) and() (sqlq.Frag, error) {
	left, err := p.unary()
	for err == nil && p.take("AND") {
		var right sqlq.Frag
		if right, err = p.unary(); err == nil {
			left = sqlq.Q("(", left, ") AND (", right, ")")
		}
	}
	return left, err
}

func (p *logicParser) unary() (sqlq.Frag, error) {
	if p.take("NOT") {
		inner, err := p.unary()
		return sqlq.Q("NOT (", inner, ")"), err
	}
	if p.take("(") {
		inner, err := p.or()
		if err != nil {
			return inner, err
		}
		if !p.take(")") {
			return sqlq.Frag{}, badLogic("Invalid filter logic: expected ')'")
		}
		return inner, nil
	}
	n, err := strconv.Atoi(p.peek())
	if err != nil {
		return sqlq.Frag{}, badLogic("Invalid filter logic")
	}
	p.pos++
	if n < 1 || n > len(p.clauses) {
		return sqlq.Frag{}, badLogic(fmt.Sprintf("Filter logic references filter %d, which does not exist", n))
	}
	return p.clauses[n-1], nil
}
