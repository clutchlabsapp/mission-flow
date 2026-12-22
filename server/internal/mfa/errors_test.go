package mfa

import (
	"strings"
	"testing"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/cipher"
)

func TestSetupThatCannotBeShownIsAnError(t *testing.T) {
	c := &cipher.Cipher{Current: cipher.Derive(strings.Repeat("k", 40))}
	for name, make := range map[string]func() (*Setup, error){
		"no key":              func() (*Setup, error) { return NewSetup(&cipher.Cipher{}, "MissionFlow", "a@b.c") },
		"no account":          func() (*Setup, error) { return NewSetup(c, "MissionFlow", "") },
		"too long for a code": func() (*Setup, error) { return NewSetup(c, "MissionFlow", strings.Repeat("a", 4000)) },
	} {
		if s, err := make(); err == nil || s != nil {
			t.Errorf("%s: %v %v", name, s, err)
		}
	}
	if _, err := Seal(&cipher.Cipher{}, "x"); err != ErrNoKey {
		t.Errorf("sealed without a key: %v", err)
	}
}

func TestGarbledSecretsAndTicketsLetNobodyIn(t *testing.T) {
	now := time.Now()
	if _, ok := Check("not base32!", "123456", now); ok {
		t.Error("a code matched a garbled secret")
	}
	c := &cipher.Cipher{Current: cipher.Derive(strings.Repeat("k", 40))}
	if _, err := (Ticket{}).Sign(&cipher.Cipher{}); err != ErrNoKey {
		t.Errorf("signed without a key: %v", err)
	}
	good, err := Ticket{Purpose: "enroll", UserID: "u", Expires: now.Add(time.Minute), Password: "p"}.Sign(c)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ReadTicket(c, good, "enroll", now); err != nil {
		t.Fatal(err)
	}
	payload, signature, _ := strings.Cut(good, ".")
	for _, text := range []string{"", payload, "*." + signature, payload + ".*", payload + "." + payload, "." + signature} {
		if _, err := ReadTicket(c, text, "enroll", now); err != ErrBadTicket {
			t.Errorf("%q: %v", text, err)
		}
	}
}
