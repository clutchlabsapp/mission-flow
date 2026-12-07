package formula

import (
	"reflect"
	"testing"
)

func TestPrecedence(t *testing.T) {
	expr, err := Parse("a OR NOT b AND c = 1 + 2 * -3")
	if err != nil {
		t.Fatal(err)
	}
	want := binary{"OR", identifier{"a"},
		binary{"AND", unary{"NOT", identifier{"b"}},
			binary{"==", identifier{"c"},
				binary{"+", literal{1.0}, binary{"*", literal{2.0}, unary{"-", literal{3.0}}}}}}}
	if !reflect.DeepEqual(expr, want) {
		t.Errorf("%#v", expr)
	}
}

func TestFunctionNamesAndWordsAreCaseInsensitive(t *testing.T) {
	expr, err := Parse("if(true, null, False)")
	if err != nil {
		t.Fatal(err)
	}
	if want := (call{"IF", []Expr{literal{true}, literal{nil}, literal{false}}}); !reflect.DeepEqual(expr, want) {
		t.Errorf("%#v", expr)
	}
}
