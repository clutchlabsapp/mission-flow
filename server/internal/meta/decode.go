package meta

import (
	"encoding/json"
	"fmt"
)

// DecodeError is a definition that does not parse: a missing key, or a value
// of the wrong kind. The API answers it with a 400.
type DecodeError struct{ Reason string }

func (e *DecodeError) Error() string { return e.Reason }

// decodeWith reads data into target, whose fields already hold their
// defaults, after checking that every required key is present and not null.
// Keys left out keep their defaults, as Swift's decodeIfPresent did.
func decodeWith(data []byte, target any, required ...string) error {
	if len(required) > 0 {
		var keys map[string]json.RawMessage
		if err := json.Unmarshal(data, &keys); err != nil {
			return &DecodeError{Reason: fmt.Sprintf("Expected an object: %v", err)}
		}
		for _, key := range required {
			if raw, ok := keys[key]; !ok || string(raw) == "null" {
				return &DecodeError{Reason: fmt.Sprintf("Value required for key '%s'.", key)}
			}
		}
	}
	if err := json.Unmarshal(data, target); err != nil {
		if decodeErr, ok := err.(*DecodeError); ok {
			return decodeErr
		}
		return &DecodeError{Reason: err.Error()}
	}
	return nil
}

// decodeEnum reads a string that must be one of the allowed values.
func decodeEnum[T ~string](data []byte, target *T, allowed ...T) error {
	var text string
	if err := json.Unmarshal(data, &text); err != nil {
		return &DecodeError{Reason: fmt.Sprintf("Expected text: %v", err)}
	}
	for _, value := range allowed {
		if T(text) == value {
			*target = value
			return nil
		}
	}
	return &DecodeError{Reason: fmt.Sprintf("Cannot initialize from invalid value %q", text)}
}

// DecodeEnum reads JSON text that must be one of the allowed values, for
// enumerations defined outside this package.
func DecodeEnum[T ~string](data []byte, target *T, allowed ...T) error {
	return decodeEnum(data, target, allowed...)
}
