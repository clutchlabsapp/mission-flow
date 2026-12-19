//go:build !windows

package desktop

// hide does nothing: on a Mac or Linux the leading dot hides the file.
func hide(string) error { return nil }
