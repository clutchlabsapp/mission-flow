package mfa

import (
	"strings"
	"testing"
	"time"

	"github.com/pquerna/otp/totp"

	"github.com/clutchlabsapp/mission-flow/server/internal/cipher"
)

var testCipher = &cipher.Cipher{Current: cipher.Derive("a test key that is long enough to use")}

func TestCodesAreCheckedWithinOneStep(t *testing.T) {
	// RFC 6238's SHA-1 test secret, "12345678901234567890", in base32.
	const secret = "GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ"
	now := time.Unix(1111111109, 0)
	code, err := totp.GenerateCode(secret, now)
	if err != nil {
		t.Fatal(err)
	}
	if code != "081804" {
		t.Fatalf("RFC 6238 says 081804 at 1111111109, got %s", code)
	}
	for offset, want := range map[time.Duration]bool{0: true, 30 * time.Second: true, -30 * time.Second: true,
		61 * time.Second: false, -61 * time.Second: false} {
		step, ok := Check(secret, code, now.Add(offset))
		if ok != want || (ok && step != 1111111109/30) {
			t.Errorf("checked %v later: step %d, %v", offset, step, ok)
		}
	}
	for _, typed := range []string{"081 804", " 081804 "} {
		if _, ok := Check(secret, typed, now); !ok {
			t.Errorf("%q should be accepted", typed)
		}
	}
	for _, typed := range []string{"081805", "08180", "0818044", "abcdef", ""} {
		if _, ok := Check(secret, typed, now); ok {
			t.Errorf("%q should be refused", typed)
		}
	}
}

func TestSetupShowsTheSecretAsAQRCodeAndAsText(t *testing.T) {
	setup, err := NewSetup(testCipher, "Mission Flow", "ada@example.com")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(setup.QR, "data:image/png;base64,") || len(setup.QR) < 500 {
		t.Errorf("qr = %.60s", setup.QR)
	}
	plain := strings.ReplaceAll(setup.Secret, " ", "")
	if len(plain) != 32 || !strings.Contains(setup.URL, "secret="+plain) || !strings.HasPrefix(setup.URL, "otpauth://totp/") {
		t.Errorf("secret %q, url %q", setup.Secret, setup.URL)
	}
	if strings.Contains(setup.Sealed, plain) {
		t.Error("the stored secret is not encrypted")
	}
	opened, ok := Open(testCipher, setup.Sealed)
	if !ok || opened != plain {
		t.Errorf("opened %q, %v", opened, ok)
	}
	// Sealed for this purpose only: another key cannot open it.
	other := &cipher.Cipher{Current: cipher.Derive("a different key that is long enough")}
	if _, ok := Open(other, setup.Sealed); ok {
		t.Error("opened with the wrong key")
	}
	if _, err := NewSetup(&cipher.Cipher{}, "Mission Flow", "ada@example.com"); err != ErrNoKey {
		t.Errorf("without a key = %v", err)
	}
}

func TestRecoveryCodes(t *testing.T) {
	codes, hashes := NewRecoveryCodes()
	if len(codes) != RecoveryCodeCount || len(hashes) != RecoveryCodeCount {
		t.Fatal(len(codes), len(hashes))
	}
	seen := map[string]bool{}
	for i, code := range codes {
		if len(code) != 11 || code[5] != '-' || seen[code] {
			t.Errorf("code %q", code)
		}
		seen[code] = true
		for _, typed := range []string{code, strings.ToUpper(code), strings.ReplaceAll(code, "-", " ")} {
			if HashRecoveryCode(typed) != hashes[i] {
				t.Errorf("%q does not match its hash", typed)
			}
		}
	}
	if LooksLikeCode(codes[0]) || !LooksLikeCode("123 456") {
		t.Error("recovery codes and app codes are told apart")
	}
}

func TestTickets(t *testing.T) {
	now := time.Now()
	ticket := Ticket{Purpose: PurposeCode, UserID: "u1", Expires: now.Add(TicketLifetime), Password: PasswordFingerprint("hash")}
	text, err := ticket.Sign(testCipher)
	if err != nil {
		t.Fatal(err)
	}
	read, err := ReadTicket(testCipher, text, PurposeCode, now)
	if err != nil || read.UserID != "u1" || read.Password != ticket.Password {
		t.Fatalf("read %+v, %v", read, err)
	}
	payload, signature, _ := strings.Cut(text, ".")
	forged, _ := Ticket{Purpose: PurposeCode, UserID: "admin", Expires: ticket.Expires, Password: ticket.Password}.Sign(
		&cipher.Cipher{Current: cipher.Derive("a different key that is long enough")})
	for name, bad := range map[string]struct {
		text, purpose string
		at            time.Time
	}{
		"other purpose": {text, PurposeEnroll, now},
		"expired":       {text, PurposeCode, now.Add(TicketLifetime)},
		"changed":       {payload + "x." + signature, PurposeCode, now},
		"other key":     {forged, PurposeCode, now},
		"no signature":  {payload, PurposeCode, now},
		"empty":         {"", PurposeCode, now},
	} {
		if _, err := ReadTicket(testCipher, bad.text, bad.purpose, bad.at); err != ErrBadTicket {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := ticket.Sign(&cipher.Cipher{}); err != ErrNoKey {
		t.Errorf("signed without a key: %v", err)
	}
}
