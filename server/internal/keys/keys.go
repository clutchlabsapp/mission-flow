// Package keys makes new encryption keys.
package keys

import (
	"crypto/rand"
	"encoding/base64"
)

// Generate returns 32 random bytes as base64: a key suitable for
// ENCRYPTION_KEY, comfortably past the 32-character minimum.
func Generate() string {
	bytes := make([]byte, 32)
	// crypto/rand never fails on the systems Go supports; a failure here
	// would mean the operating system has no randomness to give.
	if _, err := rand.Read(bytes); err != nil {
		panic(err)
	}
	return base64.StdEncoding.EncodeToString(bytes)
}
