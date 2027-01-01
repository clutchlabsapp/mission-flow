// Package jsvm runs a plugin's JavaScript in a locked box: QuickJS compiled
// to WebAssembly, run by wazero inside the server process.
//
// The box has no files, no network, no environment and no clock it can
// stall: each call gets a fresh interpreter, a time limit and a memory cap,
// and the only way out is the host functions the caller hands in, which is
// how a plugin's permissions are enforced. A function it was not granted is
// simply not there.
package jsvm

import (
	"context"
	"encoding/json"
	"time"
)

// Limits bound one call.
const (
	// MemoryPages caps the interpreter's memory: 1024 pages of 64 KB.
	MemoryPages = 1024
	// DefaultTime is how long a call may run when the caller sets no limit.
	DefaultTime = 2 * time.Second
	// MaxLogs is the most lines one call may log; more are dropped.
	MaxLogs = 100
	// MaxLogLength trims each logged line.
	MaxLogLength = 2000
	// MaxResult is the largest answer a call or host function may give.
	MaxResult = 4 << 20
)

// Host is a function the plugin may call. It receives the arguments as a
// JSON array and returns anything that encodes to JSON. An error becomes an
// exception the plugin can catch.
type Host func(ctx context.Context, args json.RawMessage) (any, error)

// Log is one line the plugin logged with console.log, warn or error.
type Log struct {
	Level   string `json:"level"`
	Message string `json:"message"`
}

// Call is one run of a plugin's code.
type Call struct {
	// Bundle is the plugin's code, which sets globalThis.__plugin to the
	// functions it exports.
	Bundle string
	// Function names what to call, such as beforeSave or schedules.nightly.
	Function string
	// Args are passed to it, each encoded as JSON.
	Args []any
	// Hosts are the functions it may call, by name.
	Hosts map[string]Host
	// Time limits the whole call, host functions included.
	Time time.Duration
}

// Result is what a call returned, encoded as JSON, and what it logged.
type Result struct {
	Value json.RawMessage
	Logs  []Log
}

// Error is the plugin's own failure: an exception it threw, or a limit it
// ran into. Its message is fit to show an administrator.
type Error struct{ Message string }

func (e *Error) Error() string { return e.Message }

// Validation is the key of the result a call gives when the plugin threw
// the kit's ValidationError: its value is the list of field errors.
const Validation = "$validation"
