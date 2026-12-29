package objects

import (
	"context"
)

// RewriteValues changes a field's stored values on every record, live or in
// the recycle bin, to what rewrite gives for each. History and the change
// feed keep what the field said then. An encrypted field is left alone: its
// stored values are sealed, so there is nothing to read and match. It
// returns how many records changed.
func (a Admin) RewriteValues(ctx context.Context, object, field string, rewrite func(value any) any) (int, error) {
	found, err := a.Find(ctx, object)
	if err != nil {
		return 0, err
	}
	if def, ok := found.Schema.Field(field); !ok || def.Encrypted {
		return 0, nil
	}
	var rows int
	err = a.together(ctx, func(a Admin) error {
		engine := Encryption{DB: a.DB.Write, Flavor: a.DB.Flavor, Cipher: a.Cipher}
		var err error
		rows, err = engine.reshape(ctx, object, map[string]fieldChange{field: {to: field, value: func(at place, value any) (any, error) {
			if at.Record == "" {
				return value, nil
			}
			return rewrite(value), nil
		}}})
		return err
	})
	return rows, err
}
