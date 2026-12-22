package formula

import (
	"math"
	"reflect"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
)

// Context is what a formula can read: the record's fields by API name (and
// related values by path, such as "group.name"), and $-prefixed variables
// such as "$User.name".
type Context struct {
	Fields    map[string]any
	Variables map[string]any
	// Now is the moment TODAY and NOW report; zero means the real time.
	Now time.Time
}

// Evaluate parses and works out a formula.
func Evaluate(source string, context Context) (any, error) {
	expr, err := Parse(source)
	if err != nil {
		return nil, err
	}
	return EvaluateExpr(expr, context)
}

// EvaluateExpr works out a parsed formula.
func EvaluateExpr(expr Expr, context Context) (any, error) {
	switch e := expr.(type) {
	case literal:
		return e.value, nil
	case identifier:
		values := context.Fields
		if strings.HasPrefix(e.name, "$") {
			values = context.Variables
		}
		value, ok := values[e.name]
		if !ok {
			if column, isColumn := columnOf(e.name, context.Fields); isColumn {
				return column, nil
			}
			return nil, unknownIdentifier(e.name)
		}
		return value, nil
	case unary:
		value, err := EvaluateExpr(e.operand, context)
		if err != nil {
			return nil, err
		}
		if e.op == "NOT" {
			return !Truthy(value), nil
		}
		number, ok := meta.DoubleValue(value)
		if !ok {
			return nil, typeError("cannot negate '%s'", meta.DisplayString(value))
		}
		return -number, nil
	case binary:
		// AND and OR stop as soon as the answer is known.
		if e.op == "AND" || e.op == "OR" {
			left, err := EvaluateExpr(e.left, context)
			if err != nil {
				return nil, err
			}
			if Truthy(left) == (e.op == "OR") {
				return e.op == "OR", nil
			}
			right, err := EvaluateExpr(e.right, context)
			if err != nil {
				return nil, err
			}
			return Truthy(right), nil
		}
		left, err := EvaluateExpr(e.left, context)
		if err != nil {
			return nil, err
		}
		right, err := EvaluateExpr(e.right, context)
		if err != nil {
			return nil, err
		}
		return finite(applyBinary(e.op, left, right))
	case call:
		return finite(callFunction(e.name, e.args, context))
	}
	return nil, syntaxError("unknown expression")
}

// finite refuses an answer too large to be a number, which could not be
// saved or sent.
func finite(value any, err error) (any, error) {
	if n, ok := value.(float64); ok && (math.IsNaN(n) || math.IsInf(n, 0)) {
		return nil, typeError("the number is too large")
	}
	return value, err
}

// Truthy is how a value reads as a condition: booleans and yes/no words as
// themselves, numbers as non-zero, and anything else as true unless blank.
func Truthy(value any) bool {
	if b, ok := meta.BoolValue(value); ok {
		return b
	}
	return !meta.IsBlank(value)
}

func applyBinary(op string, left, right any) (any, error) {
	switch op {
	case "&":
		return meta.DisplayString(left) + meta.DisplayString(right), nil
	case "==":
		return equals(left, right), nil
	case "!=":
		return !equals(left, right), nil
	case "<", "<=", ">", ">=":
		// A blank compares as zero against a number, as arithmetic treats it.
		// Otherwise "amount < 0" on an empty amount compared "" with "0" as
		// text, which is true, and the rule fired on every blank field.
		a, aOK := numericForComparison(left)
		b, bOK := numericForComparison(right)
		_, leftNumber := meta.DoubleValue(left)
		_, rightNumber := meta.DoubleValue(right)
		if aOK && bOK && (leftNumber || rightNumber) {
			return compare(op, a, b), nil
		}
		// ISO dates order correctly as text.
		return compareText(op, meta.DisplayString(left), meta.DisplayString(right)), nil
	case "+":
		_, leftText := left.(string)
		_, rightText := right.(string)
		if leftText || rightText {
			return meta.DisplayString(left) + meta.DisplayString(right), nil
		}
	}
	a, err := number(left)
	if err != nil {
		return nil, err
	}
	b, err := number(right)
	if err != nil {
		return nil, err
	}
	switch op {
	case "+":
		return a + b, nil
	case "-":
		return a - b, nil
	case "*":
		return a * b, nil
	case "/":
		if b == 0 {
			return nil, typeError("division by zero")
		}
		return a / b, nil
	}
	return nil, syntaxError("unknown operator '%s'", op)
}

// numericForComparison is a number, zero for a blank, or not a number.
func numericForComparison(value any) (float64, bool) {
	if n, ok := meta.DoubleValue(value); ok {
		return n, true
	}
	return 0, meta.IsBlank(value)
}

func compare(op string, a, b float64) bool {
	switch op {
	case "<":
		return a < b
	case "<=":
		return a <= b
	case ">":
		return a > b
	}
	return a >= b
}

func compareText(op string, a, b string) bool {
	switch op {
	case "<":
		return a < b
	case "<=":
		return a <= b
	case ">":
		return a > b
	}
	return a >= b
}

// equals is loose: two blanks are equal, numbers compare as numbers even
// when one is text, and anything else compares as displayed.
func equals(left, right any) bool {
	if reflect.DeepEqual(left, right) {
		return true
	}
	if meta.IsBlank(left) && meta.IsBlank(right) {
		return true
	}
	a, aOK := meta.DoubleValue(left)
	b, bOK := meta.DoubleValue(right)
	if aOK && bOK {
		return a == b
	}
	return meta.DisplayString(left) == meta.DisplayString(right)
}

// number is a value for arithmetic; null counts as zero.
func number(value any) (float64, error) {
	if value == nil {
		return 0, nil
	}
	n, ok := meta.DoubleValue(value)
	if !ok {
		return 0, typeError("'%s' is not a number", meta.DisplayString(value))
	}
	return n, nil
}

func callFunction(name string, args []Expr, context Context) (any, error) {
	arg := func(i int) (any, error) {
		if i >= len(args) {
			return nil, wrongArity(name, itoa(i+1), len(args))
		}
		return EvaluateExpr(args[i], context)
	}
	numberArg := func(i int) (float64, error) {
		value, err := arg(i)
		if err != nil {
			return 0, err
		}
		return number(value)
	}
	text := func(i int) (string, error) {
		value, err := arg(i)
		return meta.DisplayString(value), err
	}
	arity := func(n int) error {
		if len(args) != n {
			return wrongArity(name, itoa(n), len(args))
		}
		return nil
	}

	switch name {
	case "IF":
		if err := arity(3); err != nil {
			return nil, err
		}
		condition, err := arg(0)
		if err != nil {
			return nil, err
		}
		if Truthy(condition) {
			return arg(1)
		}
		return arg(2)
	case "AND", "OR":
		stopAt := name == "OR"
		for i := range args {
			value, err := arg(i)
			if err != nil {
				return nil, err
			}
			if Truthy(value) == stopAt {
				return stopAt, nil
			}
		}
		return !stopAt, nil
	case "NOT", "ISBLANK", "ISNULL", "NOTBLANK":
		if err := arity(1); err != nil {
			return nil, err
		}
		value, err := arg(0)
		if err != nil {
			return nil, err
		}
		switch name {
		case "NOT":
			return !Truthy(value), nil
		case "NOTBLANK":
			return !meta.IsBlank(value), nil
		}
		return meta.IsBlank(value), nil
	case "LEN", "UPPER", "LOWER", "TRIM", "TEXT":
		if err := arity(1); err != nil {
			return nil, err
		}
		s, err := text(0)
		if err != nil {
			return nil, err
		}
		switch name {
		case "LEN":
			return float64(utf8.RuneCountInString(s)), nil
		case "UPPER":
			return strings.ToUpper(s), nil
		case "LOWER":
			return strings.ToLower(s), nil
		case "TRIM":
			return strings.TrimSpace(s), nil
		}
		return s, nil
	case "VALUE":
		if err := arity(1); err != nil {
			return nil, err
		}
		value, err := arg(0)
		if err != nil {
			return nil, err
		}
		if n, ok := meta.DoubleValue(value); ok {
			return n, nil
		}
		return nil, nil
	case "CONTAINS", "STARTSWITH", "ENDSWITH":
		if err := arity(2); err != nil {
			return nil, err
		}
		haystack, err := text(0)
		if err != nil {
			return nil, err
		}
		needle, err := text(1)
		if err != nil {
			return nil, err
		}
		switch name {
		case "CONTAINS":
			return strings.Contains(haystack, needle), nil
		case "STARTSWITH":
			return strings.HasPrefix(haystack, needle), nil
		}
		return strings.HasSuffix(haystack, needle), nil
	case "INCLUDES":
		// INCLUDES(multipicklistField, "value")
		if err := arity(2); err != nil {
			return nil, err
		}
		haystack, err := arg(0)
		if err != nil {
			return nil, err
		}
		needle, err := text(1)
		if err != nil {
			return nil, err
		}
		values, isList := haystack.([]any)
		if !isList {
			for _, part := range strings.Split(meta.DisplayString(haystack), ";") {
				values = append(values, part)
			}
		}
		for _, value := range values {
			if meta.DisplayString(value) == needle {
				return true, nil
			}
		}
		return false, nil
	case "ABS", "FLOOR", "CEILING":
		if err := arity(1); err != nil {
			return nil, err
		}
		n, err := numberArg(0)
		if err != nil {
			return nil, err
		}
		switch name {
		case "ABS":
			return math.Abs(n), nil
		case "FLOOR":
			return math.Floor(n), nil
		}
		return math.Ceil(n), nil
	case "ROUND":
		if len(args) != 1 && len(args) != 2 {
			return nil, wrongArity(name, "1 or 2", len(args))
		}
		n, err := numberArg(0)
		if err != nil {
			return nil, err
		}
		places := 0.0
		if len(args) == 2 {
			if places, err = numberArg(1); err != nil {
				return nil, err
			}
		}
		factor := math.Pow(10, math.Trunc(places))
		return math.Round(n*factor) / factor, nil
	case "COUNT":
		if err := arity(1); err != nil {
			return nil, err
		}
		value, err := arg(0)
		if err != nil {
			return nil, err
		}
		list, isList := value.([]any)
		if !isList {
			if meta.IsBlank(value) {
				return 0.0, nil
			}
			return 1.0, nil
		}
		count := 0.0
		for _, item := range list {
			if !meta.IsBlank(item) {
				count++
			}
		}
		return count, nil
	case "SUM", "AVG", "MIN", "MAX":
		if len(args) == 0 {
			return nil, wrongArity(name, "1+", 0)
		}
		var numbers []float64
		for i := range args {
			value, err := arg(i)
			if err != nil {
				return nil, err
			}
			// A list, such as a column of a repeating question, gives each
			// of its answers; blank answers are left out.
			items, isList := value.([]any)
			if !isList {
				items = []any{value}
			}
			for _, item := range items {
				if isList && meta.IsBlank(item) {
					continue
				}
				n, err := number(item)
				if err != nil {
					return nil, err
				}
				numbers = append(numbers, n)
			}
		}
		if len(numbers) == 0 {
			if name == "SUM" {
				return 0.0, nil
			}
			return nil, nil
		}
		result := numbers[0]
		for _, n := range numbers[1:] {
			switch name {
			case "SUM", "AVG":
				result += n
			case "MIN":
				result = math.Min(result, n)
			default:
				result = math.Max(result, n)
			}
		}
		if name == "AVG" {
			result /= float64(len(numbers))
		}
		return result, nil
	case "TODAY", "NOW":
		if err := arity(0); err != nil {
			return nil, err
		}
		now := context.Now
		if now.IsZero() {
			now = time.Now()
		}
		if name == "TODAY" {
			return meta.Today(now).Format(meta.DateLayout), nil
		}
		return now.UTC().Format(meta.DateTimeLayout), nil
	case "YEAR", "MONTH", "DAY":
		if err := arity(1); err != nil {
			return nil, err
		}
		s, err := text(0)
		if err != nil {
			return nil, err
		}
		if len(s) > 10 {
			s = s[:10]
		}
		parts := strings.Split(s, "-")
		index := map[string]int{"YEAR": 0, "MONTH": 1, "DAY": 2}[name]
		if len(parts) != 3 {
			return nil, nil
		}
		if n, ok := meta.DoubleValue(parts[index]); ok {
			return n, nil
		}
		return nil, nil
	case "DAYSBETWEEN":
		if err := arity(2); err != nil {
			return nil, err
		}
		from, err := text(0)
		if err != nil {
			return nil, err
		}
		to, err := text(1)
		if err != nil {
			return nil, err
		}
		start, startOK := meta.ParseDate(from)
		end, endOK := meta.ParseDate(to)
		if !startOK || !endOK {
			return nil, nil
		}
		return math.Round(end.Sub(start).Hours() / 24), nil
	case "BLANKVALUE":
		if err := arity(2); err != nil {
			return nil, err
		}
		value, err := arg(0)
		if err != nil || !meta.IsBlank(value) {
			return value, err
		}
		return arg(1)
	}
	return nil, &Error{"Unknown function '" + name + "'"}
}

// columnOf reads "rows.column" as that column's answer in each row, when
// rows is a list of rows such as a repeating question's answer. A blank
// list has no rows.
func columnOf(name string, fields map[string]any) ([]any, bool) {
	list, column, found := strings.Cut(name, ".")
	if !found || strings.HasPrefix(name, "$") {
		return nil, false
	}
	value, ok := fields[list]
	if !ok {
		return nil, false
	}
	if value == nil {
		return []any{}, true
	}
	rows, isList := value.([]any)
	if !isList {
		return nil, false
	}
	out := make([]any, len(rows))
	for i, row := range rows {
		if values, isRow := row.(map[string]any); isRow {
			out[i] = values[column]
		}
	}
	return out, true
}

func itoa(n int) string { return meta.FormatNumber(float64(n)) }
