// Package mfa is two-step sign-in: after their password, a person types the
// 6-digit code an authenticator app shows (TOTP, RFC 6238), or one of their
// one-time recovery codes.
//
// Secrets are sealed with the server's ENCRYPTION_KEY, so a copy of the
// database cannot make codes; without the key, two-step sign-in cannot be
// set up at all. Recovery codes are stored only as hashes.
package mfa

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/base32"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"image/png"
	"strconv"
	"strings"
	"time"

	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"

	"github.com/clutchlabsapp/mission-flow/server/internal/cipher"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/must"
)

// Period is how long each code lasts, and Digits how long it is: what every
// authenticator app expects by default.
const (
	Period = 30
	Digits = otp.DigitsSix
)

// Skew is how many steps either side of now a code may come from, for a
// phone whose clock is a little off.
const Skew = 1

// RecoveryCodeCount is how many recovery codes a person is given.
const RecoveryCodeCount = 10

// TicketLifetime is how long after the password someone has to type a code.
const TicketLifetime = 5 * time.Minute

// The secret is sealed as if it were this field of this object, so a sealed
// value copied from anywhere else does not open as a secret.
const (
	sealObject = "_users"
	sealField  = "mfa_secret"
)

// ErrNoKey is two-step sign-in asked of a server without ENCRYPTION_KEY.
var ErrNoKey = errors.New("two-step sign-in needs ENCRYPTION_KEY to be set")

// Available is whether two-step sign-in can be used on this server.
func Available(c *cipher.Cipher) bool { return c.IsConfigured() }

// Setup is a new secret, as the person setting it up sees it: a QR code to
// scan and the same secret as text, to type in by hand.
type Setup struct {
	// Secret is the base32 secret, in groups of four to make typing easier.
	Secret string `json:"secret"`
	// URL is the otpauth:// link the QR code holds.
	URL string `json:"url"`
	// QR is the QR code as a PNG data URL.
	QR string `json:"qr"`
	// Issuer and Account are what the authenticator app lists it as.
	Issuer  string `json:"issuer"`
	Account string `json:"account"`
	// Sealed is the secret sealed for storage; never sent.
	Sealed string `json:"-"`
}

// NewSetup makes a secret for account (an email address), listed in the
// authenticator app under issuer.
func NewSetup(c *cipher.Cipher, issuer, account string) (*Setup, error) {
	if !Available(c) {
		return nil, ErrNoKey
	}
	key, err := totp.Generate(totp.GenerateOpts{Issuer: issuer, AccountName: account, Period: Period,
		Digits: Digits, Algorithm: otp.AlgorithmSHA1, SecretSize: 20})
	if err != nil {
		return nil, err
	}
	image, err := key.Image(240, 240)
	if err != nil {
		return nil, err // too long for a QR code
	}
	var encoded bytes.Buffer
	must.Get(0, png.Encode(&encoded, image))
	sealed, err := Seal(c, key.Secret())
	if err != nil {
		return nil, err
	}
	return &Setup{Secret: group(key.Secret()), URL: key.URL(), Issuer: issuer, Account: account, Sealed: sealed,
		QR: "data:image/png;base64," + base64.StdEncoding.EncodeToString(encoded.Bytes())}, nil
}

// group splits a secret into groups of four characters.
func group(secret string) string {
	var parts []string
	for len(secret) > 4 {
		parts = append(parts, secret[:4])
		secret = secret[4:]
	}
	return strings.Join(append(parts, secret), " ")
}

// Seal encrypts a secret for storage.
func Seal(c *cipher.Cipher, secret string) (string, error) {
	if !Available(c) {
		return "", ErrNoKey
	}
	text, _ := must.Get(c.Seal(secret, sealObject, sealField)).(string)
	return text, nil
}

// Open decrypts a stored secret. ok is false when it cannot be opened: no
// key, or a key that is not the one it was sealed with.
func Open(c *cipher.Cipher, sealed string) (secret string, ok bool) {
	if sealed == "" || !Available(c) || cipher.KeyID(sealed) == "" {
		return "", false
	}
	opened, isText := c.Open(sealed, sealObject, sealField).(string)
	if !isText || cipher.KeyID(opened) != "" {
		return "", false
	}
	return opened, true
}

// Check reports whether code is right for secret at now, and the step it
// belongs to, which the caller records so the code cannot be used again.
func Check(secret, code string, now time.Time) (step int64, ok bool) {
	code = strings.ReplaceAll(strings.TrimSpace(code), " ", "")
	if len(code) != Digits.Length() {
		return 0, false
	}
	if _, err := strconv.Atoi(code); err != nil {
		return 0, false
	}
	current := now.Unix() / Period
	options := totp.ValidateOpts{Period: Period, Digits: Digits, Algorithm: otp.AlgorithmSHA1}
	// Every candidate is computed, so how long a check takes does not show
	// which step matched.
	for offset := int64(-Skew); offset <= Skew; offset++ {
		candidate := current + offset
		want, err := totp.GenerateCodeCustom(secret, time.Unix(candidate*Period, 0), options)
		if err != nil {
			return 0, false
		}
		if subtle.ConstantTimeCompare([]byte(want), []byte(code)) == 1 && !ok {
			step, ok = candidate, true
		}
	}
	return step, ok
}

// LooksLikeCode is text shaped like an app's code rather than a recovery
// code.
func LooksLikeCode(text string) bool {
	text = strings.ReplaceAll(strings.TrimSpace(text), " ", "")
	if len(text) != Digits.Length() {
		return false
	}
	_, err := strconv.Atoi(text)
	return err == nil
}

// recoveryEncoding leaves out i, l, o and 1, easily mistaken for others.
var recoveryEncoding = base32.NewEncoding("abcdefghjkmnpqrstuvwxyz023456789").WithPadding(base32.NoPadding)

// NewRecoveryCodes makes a person's recovery codes, as they are shown once,
// and the hashes that are stored.
func NewRecoveryCodes() (codes, hashes []string) {
	for range RecoveryCodeCount {
		raw := make([]byte, 7)
		rand.Read(raw)
		text := recoveryEncoding.EncodeToString(raw)[:10]
		codes = append(codes, text[:5]+"-"+text[5:])
		hashes = append(hashes, HashRecoveryCode(text))
	}
	return codes, hashes
}

// HashRecoveryCode is how a recovery code is stored and looked up. Case,
// spaces and dashes do not matter. Each code is 50 random bits, too many to
// guess, so a fast hash is enough.
func HashRecoveryCode(code string) string {
	normal := strings.ToLower(strings.NewReplacer("-", "", " ", "").Replace(strings.TrimSpace(code)))
	sum := sha256.Sum256([]byte("mission-flow-recovery:" + normal))
	return hex.EncodeToString(sum[:])
}

// Ticket purposes: what someone who has passed the password step may do
// next.
const (
	// PurposeCode is typing a code to finish signing in.
	PurposeCode = "code"
	// PurposeEnroll is setting up two-step sign-in, which their profile
	// requires, to finish signing in.
	PurposeEnroll = "enroll"
)

// Ticket is proof that someone typed the right password a moment ago. It is
// signed, not stored, and names the password it was given for, so it stops
// working when the password changes.
type Ticket struct {
	Purpose string
	UserID  string
	Expires time.Time
	// Password is a fingerprint of the password hash at the time.
	Password string
}

// PasswordFingerprint ties a ticket to a password hash without carrying it.
func PasswordFingerprint(passwordHash string) string {
	sum := sha256.Sum256([]byte("mission-flow-ticket:" + passwordHash))
	return hex.EncodeToString(sum[:8])
}

func ticketKey(c *cipher.Cipher) []byte { return c.SigningKey("mfa-ticket-v1") }

// Sign makes the ticket's text.
func (t Ticket) Sign(c *cipher.Cipher) (string, error) {
	key := ticketKey(c)
	if key == nil {
		return "", ErrNoKey
	}
	payload := strings.Join([]string{t.Purpose, t.UserID, strconv.FormatInt(t.Expires.Unix(), 10), t.Password}, "|")
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(payload))
	return base64.RawURLEncoding.EncodeToString([]byte(payload)) + "." +
		base64.RawURLEncoding.EncodeToString(mac.Sum(nil)), nil
}

// ErrBadTicket is a ticket that is forged, for another purpose, or expired.
var ErrBadTicket = errors.New("the sign-in step has expired")

// ReadTicket checks a ticket's signature, purpose and expiry.
func ReadTicket(c *cipher.Cipher, text, purpose string, now time.Time) (Ticket, error) {
	key := ticketKey(c)
	encoded, signature, found := strings.Cut(text, ".")
	if key == nil || !found {
		return Ticket{}, ErrBadTicket
	}
	payload, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil {
		return Ticket{}, ErrBadTicket
	}
	given, err := base64.RawURLEncoding.DecodeString(signature)
	if err != nil {
		return Ticket{}, ErrBadTicket
	}
	mac := hmac.New(sha256.New, key)
	mac.Write(payload)
	if !hmac.Equal(given, mac.Sum(nil)) {
		return Ticket{}, ErrBadTicket
	}
	parts := strings.Split(string(payload), "|")
	if len(parts) != 4 || parts[0] != purpose {
		return Ticket{}, ErrBadTicket
	}
	expires, err := strconv.ParseInt(parts[2], 10, 64)
	if err != nil || !now.Before(time.Unix(expires, 0)) {
		return Ticket{}, ErrBadTicket
	}
	return Ticket{Purpose: parts[0], UserID: parts[1], Expires: time.Unix(expires, 0), Password: parts[3]}, nil
}

// KeySchemas names two-step sign-in's secrets as an encrypted field, when
// any are stored, so startup refuses to run without the key that sealed
// them, as it does for encrypted fields.
func KeySchemas(ctx context.Context, d *db.DB) ([]meta.ObjectSchema, error) {
	var n int
	err := d.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM users
		WHERE mfa_secret IS NOT NULL OR mfa_pending IS NOT NULL`).Scan(&n)
	if err != nil || n == 0 {
		return nil, err
	}
	return []meta.ObjectSchema{{APIName: sealObject, Label: "Users", Fields: []meta.FieldDef{
		{APIName: sealField, Label: "Two-step sign-in", Type: meta.TypeText, Encrypted: true},
	}}}, nil
}

// Rekey seals every stored secret, in use or pending, again under the
// current key, and reports how many rows changed.
func Rekey(ctx context.Context, tx *db.Tx, d *db.DB, c *cipher.Cipher) (int, error) {
	rows, err := tx.QueryContext(ctx, `SELECT id, mfa_secret, mfa_pending FROM users
		WHERE mfa_secret IS NOT NULL OR mfa_pending IS NOT NULL`)
	if err != nil {
		return 0, err
	}
	type stored struct {
		id              string
		secret, pending sql.NullString
	}
	var stale []stored
	for rows.Next() {
		var row stored
		var id db.NullID
		if err := rows.Scan(&id, &row.secret, &row.pending); err != nil {
			rows.Close()
			return 0, err
		}
		row.id = id.ID
		if (row.secret.Valid && !c.IsCurrent(row.secret.String)) || (row.pending.Valid && !c.IsCurrent(row.pending.String)) {
			stale = append(stale, row)
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}
	reseal := func(value sql.NullString) (any, error) {
		if !value.Valid {
			return nil, nil
		}
		secret, ok := Open(c, value.String)
		if !ok {
			return nil, fmt.Errorf("a two-step sign-in secret cannot be opened with ENCRYPTION_KEY or ENCRYPTION_KEY_PREVIOUS")
		}
		return Seal(c, secret)
	}
	for _, row := range stale {
		secret, err := reseal(row.secret)
		if err != nil {
			return 0, err
		}
		pending, err := reseal(row.pending)
		if err != nil {
			return 0, err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE users SET mfa_secret = $2, mfa_pending = $3 WHERE id = $1`,
			d.ID(row.id), secret, pending); err != nil {
			return 0, err
		}
	}
	return len(stale), nil
}
