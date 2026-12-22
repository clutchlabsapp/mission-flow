// Package must is for errors that can't happen, such as writing a value as
// JSON that was just read from JSON. Handling one is a branch no test can
// reach, and dropping one would hide it if the impossible happened.
package must

// Get is value; it panics on an error. The server answers a request that
// panics with an error, and undoes what it saved.
func Get[T any](value T, err error) T {
	if err != nil {
		panic(err)
	}
	return value
}
