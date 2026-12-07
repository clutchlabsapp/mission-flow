package records

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"unicode"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/sqlq"
)

// CombineFilters joins numbered filter clauses using logic such as
// "1 AND (2 OR 3)". Without logic every clause must hold. No clauses gives
// an empty fragment.
func CombineFilters(clauses []sqlq.Frag, logic string) (sqlq.Frag, error) {
	if len(clauses) == 0 {
		return sqlq.Frag{}, nil
	}
	wrap := func(c sqlq.Frag) sqlq.Frag { return sqlq.Q("(", c, ")") }
	if strings.TrimSpace(logic) == "" {
		wrapped := make([]sqlq.Frag, len(clauses))
		for i, c := range clauses {
			wrapped[i] = wrap(c)
		}
		return sqlq.Join(" AND ", wrapped), nil
	}
	return combine(clauses, logic, logicOps[sqlq.Frag]{
		and: func(l, r sqlq.Frag) sqlq.Frag { return sqlq.Q(wrap(l), " AND ", wrap(r)) },
		or:  func(l, r sqlq.Frag) sqlq.Frag { return sqlq.Q(wrap(l), " OR ", wrap(r)) },
		not: func(c sqlq.Frag) sqlq.Frag { return sqlq.Q("NOT ", wrap(c)) },
	})
}

// MatchFilters is CombineFilters for filters already worked out, true or
// false: whether the logic holds. Without logic every one must; none
// always holds.
func MatchFilters(results []bool, logic string) (bool, error) {
	if strings.TrimSpace(logic) == "" || len(results) == 0 {
		for _, result := range results {
			if !result {
				return false, nil
			}
		}
		return true, nil
	}
	return combine(results, logic, logicOps[bool]{
		and: func(l, r bool) bool { return l && r },
		or:  func(l, r bool) bool { return l || r },
		not: func(c bool) bool { return !c },
	})
}

// CheckLogic is whether logic reads, for count filters.
func CheckLogic(count int, logic string) error {
	_, err := MatchFilters(make([]bool, count), logic)
	return err
}

// logicOps joins the filters, whatever they are.
type logicOps[T any] struct {
	and, or func(T, T) T
	not     func(T) T
}

func combine[T any](leaves []T, logic string, ops logicOps[T]) (T, error) {
	var zero T
	tokens, err := logicTokens(logic)
	if err != nil {
		return zero, err
	}
	p := &logicParser[T]{tokens: tokens, leaves: leaves, ops: ops}
	result, err := p.or()
	if err != nil {
		return zero, err
	}
	if p.peek() != "" {
		return zero, badLogic("Invalid filter logic")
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

type logicParser[T any] struct {
	tokens []string
	leaves []T
	ops    logicOps[T]
	pos    int
}

func (p *logicParser[T]) peek() string {
	if p.pos < len(p.tokens) {
		return p.tokens[p.pos]
	}
	return ""
}

func (p *logicParser[T]) take(token string) bool {
	if p.peek() == token {
		p.pos++
		return true
	}
	return false
}

func (p *logicParser[T]) or() (T, error) {
	left, err := p.and()
	for err == nil && p.take("OR") {
		var right T
		if right, err = p.and(); err == nil {
			left = p.ops.or(left, right)
		}
	}
	return left, err
}

func (p *logicParser[T]) and() (T, error) {
	left, err := p.unary()
	for err == nil && p.take("AND") {
		var right T
		if right, err = p.unary(); err == nil {
			left = p.ops.and(left, right)
		}
	}
	return left, err
}

func (p *logicParser[T]) unary() (T, error) {
	var zero T
	if p.take("NOT") {
		inner, err := p.unary()
		return p.ops.not(inner), err
	}
	if p.take("(") {
		inner, err := p.or()
		if err != nil {
			return inner, err
		}
		if !p.take(")") {
			return zero, badLogic("Invalid filter logic: expected ')'")
		}
		return inner, nil
	}
	n, err := strconv.Atoi(p.peek())
	if err != nil {
		return zero, badLogic("Invalid filter logic")
	}
	p.pos++
	if n < 1 || n > len(p.leaves) {
		return zero, badLogic(fmt.Sprintf("Filter logic references filter %d, which does not exist", n))
	}
	return p.leaves[n-1], nil
}
