package auth

import (
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

// BannedPasswords may never be a user's password: the old built-in default
// is published in the documentation, so anyone could try it.
var BannedPasswords = []string{"changeme123"}

// IsBannedPassword is true for a password on the banned list, however it
// is capitalised or padded.
func IsBannedPassword(password string) bool {
	trimmed := strings.TrimSpace(password)
	for _, banned := range BannedPasswords {
		if strings.EqualFold(trimmed, banned) {
			return true
		}
	}
	return false
}

// MaxPasswordBytes is the longest password allowed. An accented letter is
// two bytes or more.
const MaxPasswordBytes = 72

// CheckPassword is why a password may not be used, or nil.
func CheckPassword(password string) error {
	if utf8.RuneCountInString(password) < MinPasswordLength {
		return fmt.Errorf("Password must be at least %d characters", MinPasswordLength)
	}
	// bcrypt, which stores passwords, takes no more.
	if len(password) > MaxPasswordBytes {
		return fmt.Errorf("Password must be %d characters or fewer", MaxPasswordBytes)
	}
	if IsBannedPassword(password) {
		return errors.New("That password is not allowed. Choose another")
	}
	return nil
}

// NewPassword is a random password of 20 letters, digits, - and _, for an
// administrator made without one.
func NewPassword() string {
	return base64.RawURLEncoding.EncodeToString(randomBytes(15))
}
