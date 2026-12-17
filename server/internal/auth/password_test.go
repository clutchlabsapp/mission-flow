package auth

import "testing"

func TestTheOldDefaultPasswordIsNeverAllowed(t *testing.T) {
	for _, p := range []string{"changeme123", "ChangeMe123", " changeme123 "} {
		if CheckPassword(p) == nil || !IsBannedPassword(p) {
			t.Errorf("%q was allowed", p)
		}
	}
	if err := CheckPassword("short"); err == nil {
		t.Error("a short password was allowed")
	}
	if p := NewPassword(); len(p) != 20 || CheckPassword(p) != nil {
		t.Errorf("a new password = %q", p)
	}
}
