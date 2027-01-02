// Package cipher encrypts the values of fields marked encrypted, so the
// database never holds them in the clear: not in records, field history or
// the event feed.
//
// AES-256-GCM with a key derived from ENCRYPTION_KEY. Values are sealed at the
// storage boundary and opened as they are read, so validation, formulas and
// the API all see plain values. A sealed value is the text
//
//	enc:v1:<key id>:<base64 of nonce, ciphertext and tag>
//
// The key id says which key sealed it, so values written under the previous
// key still open during a rotation. The object and field are bound in as
// associated data, so a value copied into another field will not open there.
// Every seal uses a fresh random nonce: the same value never encrypts to the
// same text twice, which is why these fields cannot be searched, filtered,
// sorted, grouped or kept unique.
package cipher

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"unicode/utf8"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/must"
	"github.com/clutchlabsapp/mission-flow/server/internal/startup"
)

// MinimumKeyLength is in characters: a passphrase this long, or the output
// of generate-key, carries enough entropy for the derived key.
const MinimumKeyLength = 32

// Prefix starts every sealed value.
const Prefix = "enc:v1:"

// Key is a derived key and its short public fingerprint.
type Key struct {
	ID   string
	aead cipher.AEAD
	// signing is a second key from the same secret, for signatures. It is
	// never stored, so reading the database does not give it away.
	signing []byte
}

// Cipher holds the current key and, during a rotation, the previous one.
// Either may be nil; with no current key, encrypted fields cannot be saved.
type Cipher struct {
	Current  *Key
	Previous *Key
}

// FromEnvironment reads ENCRYPTION_KEY and, during a rotation,
// ENCRYPTION_KEY_PREVIOUS. A key that is set but too short stops the server
// rather than being ignored.
func FromEnvironment(getenv func(string) string) (*Cipher, error) {
	key := func(name string) (*Key, error) {
		secret := getenv(name)
		if secret == "" {
			return nil, nil
		}
		if n := utf8.RuneCountInString(secret); n < MinimumKeyLength {
			return nil, startup.Error(fmt.Sprintf("%s is %d characters; it must be at least %d. "+
				"Generate one with: mission-flow generate-key (or openssl rand -base64 32).", name, n, MinimumKeyLength))
		}
		return Derive(secret), nil
	}
	current, err := key("ENCRYPTION_KEY")
	if err != nil {
		return nil, err
	}
	previous, err := key("ENCRYPTION_KEY_PREVIOUS")
	if err != nil {
		return nil, err
	}
	if previous != nil && current == nil {
		return nil, startup.Error("ENCRYPTION_KEY_PREVIOUS is set without ENCRYPTION_KEY; set the new key too.")
	}
	if previous != nil && previous.ID == current.ID {
		previous = nil
	}
	return &Cipher{Current: current, Previous: previous}, nil
}

// Derive stretches a secret into a 256-bit key with HKDF, whatever its
// length. The id is a fingerprint of the result: enough to tell two keys
// apart, useless for recovering either.
func Derive(secret string) *Key {
	derived := must.Get(hkdf.Key(sha256.New, []byte(secret), []byte("mission-flow"), "field-encryption-v1", 32))
	aead := must.Get(cipher.NewGCM(must.Get(aes.NewCipher(derived))))
	signing := must.Get(hkdf.Key(sha256.New, []byte(secret), []byte("mission-flow"), "signing-v1", 32))
	fingerprint := sha256.Sum256(derived)
	return &Key{ID: hex.EncodeToString(fingerprint[:4]), aead: aead, signing: signing}
}

// SigningKey is a key for purpose, derived from the current secret, or nil
// with none. Different purposes get unrelated keys.
func (c *Cipher) SigningKey(purpose string) []byte {
	if !c.IsConfigured() {
		return nil
	}
	return must.Get(hkdf.Key(sha256.New, c.Current.signing, nil, purpose, 32))
}

// IsConfigured is true when encrypted fields can be saved.
func (c *Cipher) IsConfigured() bool { return c != nil && c.Current != nil }

// KeyID is the key id a sealed value names, or "" for anything else.
func KeyID(value any) string {
	text, ok := value.(string)
	if !ok || !strings.HasPrefix(text, Prefix) {
		return ""
	}
	id, _, found := strings.Cut(text[len(Prefix):], ":")
	if !found {
		return ""
	}
	return id
}

func (c *Cipher) key(id string) *Key {
	for _, key := range []*Key{c.Current, c.Previous} {
		if key != nil && key.ID == id {
			return key
		}
	}
	return nil
}

// ErrNoKey is saving an encrypted field on a server with no key.
var ErrNoKey = api.Fail(http.StatusServiceUnavailable, "This field is encrypted, and ENCRYPTION_KEY is not set on the server")

// Seal encrypts one value of one field. Blank stays blank, so required checks
// still work. A value already sealed for this field is left alone, so sealing
// twice is safe; so is one sealed under a key that is not loaded, which
// cannot be checked and would only be buried by sealing again. Text that
// merely looks sealed, typed in by hand, is encrypted like any other value.
func (c *Cipher) Seal(value any, object, field string) (any, error) {
	if meta.IsBlank(value) {
		return value, nil
	}
	if id := KeyID(value); id != "" {
		if c.key(id) == nil || !reflect.DeepEqual(c.Open(value, object, field), value) {
			return value, nil
		}
	}
	if !c.IsConfigured() {
		return nil, ErrNoKey
	}
	plain := must.Get(json.Marshal(value))
	nonce := make([]byte, c.Current.aead.NonceSize())
	rand.Read(nonce)
	sealed := c.Current.aead.Seal(nonce, nonce, plain, []byte(object+"."+field))
	return Prefix + c.Current.ID + ":" + base64.StdEncoding.EncodeToString(sealed), nil
}

// Open decrypts one value. Anything not sealed comes back as it is. So does
// a value sealed under a key that is not set, or that fails to open: still
// encrypted, rather than a blank a later save could write over the only copy.
func (c *Cipher) Open(value any, object, field string) any {
	id := KeyID(value)
	if id == "" || c == nil {
		return value
	}
	key := c.key(id)
	if key == nil {
		return value
	}
	encoded := value.(string)[len(Prefix)+len(id)+1:]
	sealed, err := base64.StdEncoding.DecodeString(encoded)
	nonceSize := key.aead.NonceSize()
	if err != nil || len(sealed) < nonceSize {
		return value
	}
	plain, err := key.aead.Open(nil, sealed[:nonceSize], sealed[nonceSize:], []byte(object+"."+field))
	if err != nil {
		return value
	}
	var decoded any
	if json.Unmarshal(plain, &decoded) != nil {
		return value
	}
	return decoded
}

// IsCurrent is true when a value was sealed under the current key; a rekey
// rewrites only the ones that were not.
func (c *Cipher) IsCurrent(value any) bool {
	return c.IsConfigured() && KeyID(value) == c.Current.ID
}

// SealRecord seals the object's encrypted fields in a record's values.
func (c *Cipher) SealRecord(data map[string]any, schema meta.ObjectSchema) (map[string]any, error) {
	result := copyData(data)
	for _, field := range schema.EncryptedFields() {
		if value, ok := data[field.APIName]; ok {
			sealed, err := c.Seal(value, schema.APIName, field.APIName)
			if err != nil {
				return nil, err
			}
			result[field.APIName] = sealed
		}
	}
	return result, nil
}

// OpenRecord opens the object's encrypted fields in a record's values.
func (c *Cipher) OpenRecord(data map[string]any, schema meta.ObjectSchema) map[string]any {
	result := copyData(data)
	for _, field := range schema.EncryptedFields() {
		if value, ok := data[field.APIName]; ok {
			result[field.APIName] = c.Open(value, schema.APIName, field.APIName)
		}
	}
	return result
}

func copyData(data map[string]any) map[string]any {
	result := make(map[string]any, len(data))
	for key, value := range data {
		result[key] = value
	}
	return result
}

// filesMagic starts every file sealed with SealBytes, then the key id.
const filesMagic = "mfenc1:"

// SealBytes encrypts a file's bytes before they leave for a store outside
// the database. bound ties them to one file, so bytes copied onto another
// won't open there.
func (c *Cipher) SealBytes(plain []byte, bound string) ([]byte, error) {
	if !c.IsConfigured() {
		return nil, ErrNoFileKey
	}
	nonce := make([]byte, c.Current.aead.NonceSize())
	rand.Read(nonce)
	out := append([]byte(filesMagic+c.Current.ID+":"), nonce...)
	return c.Current.aead.Seal(out, nonce, plain, []byte("file."+bound)), nil
}

// OpenBytes decrypts what SealBytes made, under the current key or the
// previous one during a rotation.
func (c *Cipher) OpenBytes(sealed []byte, bound string) ([]byte, error) {
	rest, ok := strings.CutPrefix(string(sealed[:min(len(sealed), 64)]), filesMagic)
	id, _, found := strings.Cut(rest, ":")
	if !ok || !found || c == nil {
		return nil, ErrSealedFile
	}
	key := c.key(id)
	if key == nil {
		return nil, ErrSealedFile
	}
	body := sealed[len(filesMagic)+len(id)+1:]
	if len(body) < key.aead.NonceSize() {
		return nil, ErrSealedFile
	}
	plain, err := key.aead.Open(nil, body[:key.aead.NonceSize()], body[key.aead.NonceSize():], []byte("file."+bound))
	if err != nil {
		return nil, ErrSealedFile
	}
	return plain, nil
}

// ErrNoFileKey is encrypting files on a server with no key.
var ErrNoFileKey = api.Fail(http.StatusServiceUnavailable, "Files can't be encrypted: ENCRYPTION_KEY is not set on the server")

// ErrSealedFile is a file that won't open: its key isn't set, or it was
// changed.
var ErrSealedFile = errors.New("the file won't open: it was encrypted with a key the server doesn't have, or it was changed")
