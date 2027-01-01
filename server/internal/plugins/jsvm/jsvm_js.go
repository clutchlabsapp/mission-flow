//go:build js

package jsvm

import "context"

// Run refuses in the browser demo, which leaves the interpreter out to keep
// the download small: plugins don't run there.
func Run(context.Context, Call) (Result, error) {
	return Result{}, &Error{Message: "Plugins don't run in the browser demo"}
}
