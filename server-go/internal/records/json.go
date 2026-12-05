package records

import (
	"bytes"
	"encoding/json"
)

// jsonMarshal writes JSON without escaping <, > and &, as the API does.
func jsonMarshal(value any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(value); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}
