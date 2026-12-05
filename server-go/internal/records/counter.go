package records

import (
	"context"
	"strconv"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server-go/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/sqlq"
)

// NextNumber takes the next auto-number for an object's field. One
// statement creates the counter on first use or bumps it, so two creates at
// once cannot get the same number, and a deleted record's number is never
// handed out again.
func NextNumber(ctx context.Context, q sqlq.Querier, object, field string) (int64, error) {
	var issued int64
	err := q.QueryRowContext(ctx, `INSERT INTO record_counters (object_api_name, field_api_name, issued)
		VALUES ($1, $2, 1)
		ON CONFLICT (object_api_name, field_api_name) DO UPDATE SET issued = record_counters.issued + 1
		RETURNING issued`, object, field).Scan(&issued)
	return issued, err
}

// ApplyAutoNumbers gives each auto-number field its next number, written
// into the field's format, whose {0} stands for the number ("INV-{0}").
func ApplyAutoNumbers(ctx context.Context, q sqlq.Querier, schema meta.ObjectSchema, values meta.Data) error {
	for _, field := range schema.Fields {
		if field.Type != meta.TypeAutoNumber {
			continue
		}
		n, err := NextNumber(ctx, q, schema.APIName, field.APIName)
		if err != nil {
			return err
		}
		format := meta.DisplayString(field.DefaultValue)
		if format == "" {
			format = "{0}"
		}
		values[field.APIName] = strings.ReplaceAll(format, "{0}", strconv.FormatInt(n, 10))
	}
	return nil
}
