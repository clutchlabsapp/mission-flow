package cipher

import (
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server-go/internal/meta"
)

const secret = "an encryption key that is long enough"

func withKeys(current, previous string) *Cipher {
	c, err := FromEnvironment(func(name string) string {
		return map[string]string{"ENCRYPTION_KEY": current, "ENCRYPTION_KEY_PREVIOUS": previous}[name]
	})
	if err != nil {
		panic(err)
	}
	return c
}

func TestSealsAndOpensAndNeverRepeats(t *testing.T) {
	c := withKeys(secret, "")
	first, err := c.Seal("123-45-6789", "person", "ssn")
	if err != nil {
		t.Fatal(err)
	}
	second, _ := c.Seal("123-45-6789", "person", "ssn")
	if first == second || !strings.HasPrefix(first.(string), Prefix+c.Current.ID+":") {
		t.Errorf("%v %v", first, second)
	}
	if got := c.Open(first, "person", "ssn"); got != "123-45-6789" {
		t.Error(got)
	}
	if again, _ := c.Seal(first, "person", "ssn"); again != first {
		t.Error("sealing twice changed the value")
	}
	if blank, _ := c.Seal("  ", "person", "ssn"); blank != "  " {
		t.Error("blank was sealed")
	}
}

func TestAValueOnlyOpensInItsOwnField(t *testing.T) {
	c := withKeys(secret, "")
	sealed, _ := c.Seal("secret", "person", "ssn")
	if got := c.Open(sealed, "person", "notes"); got != sealed {
		t.Error("opened in another field:", got)
	}
	if resealed, _ := c.Seal(sealed, "person", "notes"); resealed == sealed {
		t.Error("a value copied from another field must be sealed afresh")
	}
}

func TestTextThatLooksSealedIsStillEncrypted(t *testing.T) {
	c := withKeys(secret, "")
	forged := Prefix + c.Current.ID + ":bm90IHJlYWxseQ=="
	sealed, _ := c.Seal(forged, "person", "ssn")
	if sealed == forged || c.Open(sealed, "person", "ssn") != forged {
		t.Error(sealed)
	}
	// Under a key that is not loaded it cannot be checked, so it is kept.
	unknown := Prefix + "deadbeef:bm90IHJlYWxseQ=="
	if kept, _ := c.Seal(unknown, "person", "ssn"); kept != unknown {
		t.Error(kept)
	}
}

func TestTheKeyMustBeLongEnough(t *testing.T) {
	_, err := FromEnvironment(func(name string) string {
		if name == "ENCRYPTION_KEY" {
			return "short"
		}
		return ""
	})
	if err == nil || !strings.Contains(err.Error(), "ENCRYPTION_KEY is 5 characters; it must be at least 32") {
		t.Error(err)
	}
	_, err = FromEnvironment(func(name string) string {
		if name == "ENCRYPTION_KEY_PREVIOUS" {
			return secret
		}
		return ""
	})
	if err == nil {
		t.Error("a previous key without a current one")
	}
}

func TestAPreviousKeyStillOpensDuringARotation(t *testing.T) {
	old := withKeys(secret, "")
	sealed, _ := old.Seal("kept", "person", "ssn")
	rotated := withKeys("a brand new key that is also long enough", secret)
	if rotated.Open(sealed, "person", "ssn") != "kept" || rotated.IsCurrent(sealed) {
		t.Error("the previous key did not open the value")
	}
	if resealed, _ := rotated.Seal("kept", "person", "ssn"); !rotated.IsCurrent(resealed) {
		t.Error("new values use the new key")
	}
	if withKeys("a brand new key that is also long enough", "").Open(sealed, "person", "ssn") != sealed {
		t.Error("an unopenable value must come back as it was, not blank")
	}
}

func TestWithoutAKeyNothingCanBeSaved(t *testing.T) {
	var none Cipher
	if _, err := none.Seal("x", "person", "ssn"); err != ErrNoKey {
		t.Error(err)
	}
}

func TestRecordsSealOnlyEncryptedFields(t *testing.T) {
	c := withKeys(secret, "")
	schema := meta.ObjectSchema{APIName: "person", Fields: []meta.FieldDef{
		{APIName: "name", Type: meta.TypeText}, {APIName: "ssn", Type: meta.TypeText, Encrypted: true},
	}}
	data := map[string]any{"name": "Ada", "ssn": "123"}
	sealed, err := c.SealRecord(data, schema)
	if err != nil || sealed["name"] != "Ada" || KeyID(sealed["ssn"]) != c.Current.ID || data["ssn"] != "123" {
		t.Fatal(sealed, err)
	}
	if opened := c.OpenRecord(sealed, schema); opened["ssn"] != "123" {
		t.Error(opened)
	}
}
