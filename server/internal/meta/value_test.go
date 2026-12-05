package meta

import "testing"

func TestBlankMeansNothingToSee(t *testing.T) {
	for _, value := range []any{nil, "", "  \n", []any{}} {
		if !IsBlank(value) {
			t.Errorf("%#v should be blank", value)
		}
	}
	for _, value := range []any{"x", 0.0, false, []any{"a"}, map[string]any{}} {
		if IsBlank(value) {
			t.Errorf("%#v should not be blank", value)
		}
	}
}

func TestValuesReadAsNumbersAndBooleans(t *testing.T) {
	if n, ok := DoubleValue("2.5"); !ok || n != 2.5 {
		t.Errorf("text number: %v %v", n, ok)
	}
	if _, ok := DoubleValue("two"); ok {
		t.Error("words are not numbers")
	}
	for value, want := range map[any]bool{"YES": true, "no": false, "1": true, 0.0: false, 3.0: true, true: true} {
		if got, ok := BoolValue(value); !ok || got != want {
			t.Errorf("%#v: got %v %v", value, got, ok)
		}
	}
	if _, ok := BoolValue("maybe"); ok {
		t.Error("maybe is not a boolean")
	}
}

func TestDisplayStrings(t *testing.T) {
	cases := map[string]any{
		"":          nil,
		"true":      true,
		"3":         3.0,
		"-4":        -4.0,
		"2.5":       2.5,
		"0.1":       0.1,
		"a;b;1":     []any{"a", "b", 1.0},
		"[object]":  map[string]any{"x": 1.0},
		"plain":     "plain",
		"1234567.5": 1234567.5,
		"0.0001":    0.0001,
		"1.5e-05":   0.000015,
	}
	for want, value := range cases {
		if got := DisplayString(value); got != want {
			t.Errorf("%#v: got %q, want %q", value, got, want)
		}
	}
}
