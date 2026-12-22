package records

import (
	"bytes"
	"encoding/json"

	"github.com/clutchlabsapp/mission-flow/server/internal/must"
)

// jsonMarshal writes JSON without escaping <, > and &, as the API does. Its
// values came from JSON or from formulas, so they can always be written.
func jsonMarshal(value any) string {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	must.Do(enc.Encode(value))
	return string(bytes.TrimRight(buf.Bytes(), "\n"))
}
