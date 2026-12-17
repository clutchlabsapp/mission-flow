//go:build !windows && !darwin

package desktop

import (
	"errors"
	"os"
)

// install isn't offered here: the app is only installed on Windows and Macs.
func install(Paths, string) error {
	return errors.New("updating in place works on Windows and Macs only")
}

// appExecutable is the running program.
func appExecutable() (string, error) { return os.Executable() }
