package keys

import (
	"encoding/base64"
	"testing"
)

func TestAKeyIs32RandomBytes(t *testing.T) {
	first, second := Generate(), Generate()
	raw, err := base64.StdEncoding.DecodeString(first)
	if err != nil || len(raw) != 32 {
		t.Fatalf("want 32 bytes of base64, got %q (%v)", first, err)
	}
	if len(first) < 32 {
		t.Fatalf("shorter than the 32-character minimum: %d", len(first))
	}
	if first == second {
		t.Fatal("two keys came out the same")
	}
}
