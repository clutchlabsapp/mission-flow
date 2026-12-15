package cipher

import (
	"context"
	"strings"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/startup"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// The key check is a known value sealed with the key and kept in the
// database. Opening it at startup proves ENCRYPTION_KEY is the key the data
// was written with, before anyone saves a record under the wrong one.
const (
	checkPlaintext = "mission-flow encryption check"
	checkObject    = "_system"
	checkField     = "encryptionCheck"
	// checkSetting is the setting the sealed value is kept in.
	checkSetting = "encryptionCheck"
)

// Verify refuses to start when there are encrypted fields and the key is
// missing or not the one they were written with. The first time a key is
// used, it writes the check value.
func (c *Cipher) Verify(ctx context.Context, d *db.DB, schemas []meta.ObjectSchema) error {
	var encrypted []string
	for _, schema := range schemas {
		for _, field := range schema.EncryptedFields() {
			encrypted = append(encrypted, schema.Label+" › "+field.Label)
		}
	}
	if len(encrypted) == 0 {
		return nil
	}
	list := strings.Join(encrypted, ", ")
	if !c.IsConfigured() {
		return startup.Error("These fields are encrypted: " + list + ". Set ENCRYPTION_KEY to the key they were " +
			"encrypted with; without it they cannot be read or saved.")
	}
	var stored string
	_, _, found, err := store.Setting(ctx, d, checkSetting, &stored)
	switch {
	case err == nil && !found:
		return c.WriteCheck(ctx, d)
	case err != nil:
		return err
	case c.Open(stored, checkObject, checkField) != checkPlaintext:
		return startup.Error("ENCRYPTION_KEY is not the key the encrypted fields (" + list + ") were written with. " +
			"Set the original key. To change keys, set the new one as ENCRYPTION_KEY, the old one " +
			"as ENCRYPTION_KEY_PREVIOUS, and run the rekey command.")
	}
	return nil
}

// WriteCheck stores the check value under the current key, replacing any
// older one.
func (c *Cipher) WriteCheck(ctx context.Context, d *db.DB) error {
	sealed, err := c.Seal(checkPlaintext, checkObject, checkField)
	if err != nil {
		return err
	}
	return store.SaveSetting(ctx, d.Write, d, checkSetting, sealed, nil, time.Now())
}
