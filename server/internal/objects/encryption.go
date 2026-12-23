package objects

import (
	"context"

	"github.com/clutchlabsapp/mission-flow/server/internal/cipher"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/sqlq"
)

// Encryption rewrites stored values when encryption changes: a field
// switched on or off, or everything moved to a new key. Every copy is
// rewritten — records (deleted ones too, so a restore brings back the right
// form), field history and the event feed — so none is left in the old form.
// Give it the transaction the schema is saved on, so the two always agree.
type Encryption struct {
	DB     sqlq.Querier
	Flavor db.Flavor
	Cipher *cipher.Cipher
}

// Encrypt seals these fields' stored values. It returns how many stored
// rows changed.
func (e Encryption) Encrypt(ctx context.Context, schema meta.ObjectSchema, fields []string) (int, error) {
	return e.rewrite(ctx, schema, fields, func(value any, field string) (any, error) {
		return e.Cipher.Seal(value, schema.APIName, field)
	})
}

// Decrypt opens these fields' stored values. One that will not open is
// left sealed rather than lost.
func (e Encryption) Decrypt(ctx context.Context, schema meta.ObjectSchema, fields []string) (int, error) {
	return e.rewrite(ctx, schema, fields, func(value any, field string) (any, error) {
		return e.Cipher.Open(value, schema.APIName, field), nil
	})
}

// Rekey moves every value sealed under the previous key onto the current
// one. A value no loaded key opens is left as it is.
func (e Encryption) Rekey(ctx context.Context, schemas []meta.ObjectSchema) (int, error) {
	changed := 0
	for _, schema := range schemas {
		var fields []string
		for _, field := range schema.EncryptedFields() {
			fields = append(fields, field.APIName)
		}
		n, err := e.rewrite(ctx, schema, fields, func(value any, field string) (any, error) {
			if cipher.KeyID(value) == "" || e.Cipher.IsCurrent(value) {
				return value, nil
			}
			opened := e.Cipher.Open(value, schema.APIName, field)
			if cipher.KeyID(opened) != "" {
				return value, nil
			}
			return e.Cipher.Seal(opened, schema.APIName, field)
		})
		if err != nil {
			return changed, err
		}
		changed += n
	}
	return changed, nil
}

type change func(value any, field string) (any, error)

// rewrite changes these fields' values wherever they are kept.
func (e Encryption) rewrite(ctx context.Context, schema meta.ObjectSchema, fields []string, fn change) (int, error) {
	changes := map[string]fieldChange{}
	for _, field := range fields {
		changes[field] = fieldChange{to: field, value: func(_ place, value any) (any, error) { return fn(value, field) }}
	}
	return e.reshape(ctx, schema.APIName, changes)
}
