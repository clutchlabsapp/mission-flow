package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"strings"
)

// TokenScheme starts every API token, so one is recognisable as such.
const TokenScheme = "mf_"

// NewAPIToken is a new API token: the plaintext to show once, the hash to
// store, and a recognisable prefix to list it by.
func NewAPIToken() (plaintext, hash, prefix string) {
	plaintext = TokenScheme + base64.RawURLEncoding.EncodeToString(randomBytes(32))
	return plaintext, HashAPIToken(plaintext), plaintext[:11]
}

// HashAPIToken is SHA-256, not bcrypt: a token is 256 random bits rather
// than a guessable password, and this runs on every API request.
func HashAPIToken(plaintext string) string {
	sum := sha256.Sum256([]byte(plaintext))
	return hex.EncodeToString(sum[:])
}

// MinPasswordLength is the shortest password a user may have, in characters.
const MinPasswordLength = 10

// NewSessionToken is a browser session's cookie value: 32 random bytes in
// base64, with / swapped for _.
func NewSessionToken() string {
	return strings.ReplaceAll(base64.StdEncoding.EncodeToString(randomBytes(32)), "/", "_")
}

func randomBytes(n int) []byte {
	b := make([]byte, n)
	rand.Read(b)
	return b
}
