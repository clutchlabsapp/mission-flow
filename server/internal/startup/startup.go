// Package startup holds the error for a reason the server cannot start.
package startup

// Error is a reason the server cannot start, said as it is: the message is
// logged alone, with no stack or wrapping, because it tells the person
// running the server what to change.
type Error string

func (e Error) Error() string { return string(e) }
