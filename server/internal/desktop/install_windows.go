package desktop

import (
	"os"
	"os/exec"
)

// install runs a downloaded installer silently. It waits for this app to
// quit, replaces it, and opens the new version (the installer's /RELAUNCH).
// The caller quits as soon as this returns.
func install(_ Paths, installer string) error {
	command := exec.Command(installer, "/S", "/RELAUNCH")
	if err := command.Start(); err != nil {
		return err
	}
	return command.Process.Release()
}

// appExecutable is the running program.
func appExecutable() (string, error) { return os.Executable() }
