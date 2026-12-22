package auth

import (
	"strings"
	"testing"
)

func TestAPasswordTooLongToStoreIsRefused(t *testing.T) {
	if err := CheckPassword(strings.Repeat("a1", MaxPasswordBytes)); err == nil || !strings.Contains(err.Error(), "or fewer") {
		t.Errorf("a long password: %v", err)
	}
}
