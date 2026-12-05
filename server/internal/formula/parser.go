package formula

import "strings"

// Expr is a parsed formula.
type Expr interface{ isExpr() }

type (
	literal    struct{ value any }
	identifier struct{ name string }
	unary      struct {
		op      string
		operand Expr
	}
	binary struct {
		op          string
		left, right Expr
	}
	call struct {
		name string
		args []Expr
	}
)

func (literal) isExpr()    {}
func (identifier) isExpr() {}
func (unary) isExpr()      {}
func (binary) isExpr()     {}
func (call) isExpr()       {}

// Parse reads a formula. Precedence, loosest first: OR, AND, NOT,
// comparisons, + - &, * /, unary minus.
func Parse(source string) (Expr, error) {
	tokens, err := tokenize(source)
	if err != nil {
		return nil, err
	}
	p := &parser{tokens: tokens}
	expr, err := p.or()
	if err != nil {
		return nil, err
	}
	if p.peek().kind != tokenEOF {
		return nil, syntaxError("unexpected trailing input")
	}
	return expr, nil
}

type parser struct {
	tokens []token
	pos    int
}

func (p *parser) peek() token { return p.tokens[p.pos] }

func (p *parser) advance() token {
	t := p.tokens[p.pos]
	if p.pos < len(p.tokens)-1 {
		p.pos++
	}
	return t
}

// match consumes an operator, which may also be written as a word: AND, OR,
// NOT in any case.
func (p *parser) match(op string) bool {
	t := p.peek()
	if (t.kind == tokenOperator && t.text == op) || (t.kind == tokenIdentifier && strings.ToUpper(t.text) == op) {
		p.advance()
		return true
	}
	return false
}

// leftAssociative parses next (op next)* for the given operators.
func (p *parser) leftAssociative(next func() (Expr, error), ops ...string) (Expr, error) {
	left, err := next()
	if err != nil {
		return nil, err
	}
	for {
		matched := ""
		for _, op := range ops {
			if p.match(op) {
				matched = op
				break
			}
		}
		if matched == "" {
			return left, nil
		}
		right, err := next()
		if err != nil {
			return nil, err
		}
		left = binary{matched, left, right}
	}
}

func (p *parser) or() (Expr, error)  { return p.leftAssociative(p.and, "OR") }
func (p *parser) and() (Expr, error) { return p.leftAssociative(p.not, "AND") }

func (p *parser) not() (Expr, error) {
	if p.match("NOT") || p.match("!") {
		operand, err := p.not()
		if err != nil {
			return nil, err
		}
		return unary{"NOT", operand}, nil
	}
	return p.comparison()
}

// comparison allows one comparison: a < b < c is an error, not a chain.
func (p *parser) comparison() (Expr, error) {
	left, err := p.additive()
	if err != nil {
		return nil, err
	}
	for _, op := range []string{"==", "!=", "<=", ">=", "<", ">"} {
		if p.match(op) {
			right, err := p.additive()
			if err != nil {
				return nil, err
			}
			return binary{op, left, right}, nil
		}
	}
	return left, nil
}

func (p *parser) additive() (Expr, error) {
	return p.leftAssociative(p.multiplicative, "+", "-", "&")
}

func (p *parser) multiplicative() (Expr, error) {
	return p.leftAssociative(p.unaryMinus, "*", "/")
}

func (p *parser) unaryMinus() (Expr, error) {
	if p.match("-") {
		operand, err := p.unaryMinus()
		if err != nil {
			return nil, err
		}
		return unary{"-", operand}, nil
	}
	return p.primary()
}

func (p *parser) primary() (Expr, error) {
	t := p.advance()
	switch t.kind {
	case tokenNumber:
		return literal{t.number}, nil
	case tokenString:
		return literal{t.text}, nil
	case tokenIdentifier:
		switch strings.ToUpper(t.text) {
		case "TRUE":
			return literal{true}, nil
		case "FALSE":
			return literal{false}, nil
		case "NULL":
			return literal{nil}, nil
		}
		if p.peek().kind != tokenLeftParen {
			return identifier{t.text}, nil
		}
		p.advance()
		var args []Expr
		if p.peek().kind != tokenRightParen {
			for {
				arg, err := p.or()
				if err != nil {
					return nil, err
				}
				args = append(args, arg)
				if p.peek().kind != tokenComma {
					break
				}
				p.advance()
			}
		}
		if p.peek().kind != tokenRightParen {
			return nil, syntaxError("expected ')' after %s(", t.text)
		}
		p.advance()
		return call{strings.ToUpper(t.text), args}, nil
	case tokenLeftParen:
		expr, err := p.or()
		if err != nil {
			return nil, err
		}
		if p.peek().kind != tokenRightParen {
			return nil, syntaxError("expected ')'")
		}
		p.advance()
		return expr, nil
	case tokenOperator:
		return nil, syntaxError("unexpected operator '%s'", t.text)
	case tokenComma:
		return nil, syntaxError("unexpected ','")
	case tokenRightParen:
		return nil, syntaxError("unexpected ')'")
	}
	return nil, syntaxError("unexpected end of expression")
}
