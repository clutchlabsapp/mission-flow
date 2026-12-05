package records

import "testing"

func TestIsSafeLink(t *testing.T) {
	for value, want := range map[string]bool{
		"https://example.org":      true,
		"HTTP://example.org":       true,
		"mailto:ada@example.org":   true,
		"example.org":              true,
		"/a:b":                     true,
		"javascript:alert(1)":      false,
		"JavaScript:alert(1)":      false,
		"java\tscript:alert(1)":    false,
		" \x01javascript:alert(1)": false,
		"data:text/html,hi":        false,
		"vbscript:x":               false,
	} {
		if got := IsSafeLink(value); got != want {
			t.Errorf("%q = %v", value, got)
		}
	}
}
