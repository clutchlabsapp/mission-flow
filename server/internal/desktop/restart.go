package desktop

import (
	"os"
	"os/exec"
	"strconv"
	"time"
)

// AfterFlag starts the app once the process it names has quit, so a
// restarted app doesn't find its old self still running.
const AfterFlag = "--after"

// Relaunch starts executable again, told to wait until this process ends.
// The caller then quits.
func Relaunch(executable string) error {
	command := exec.Command(executable, AfterFlag, strconv.Itoa(os.Getpid()))
	if err := command.Start(); err != nil {
		return err
	}
	return command.Process.Release()
}

// WaitAfter reads AfterFlag from args and waits, for up to a minute, until
// that process has quit.
func WaitAfter(args []string) {
	for i, arg := range args {
		if arg == AfterFlag && i+1 < len(args) {
			if pid, err := strconv.Atoi(args[i+1]); err == nil {
				deadline := time.Now().Add(time.Minute)
				for running(pid) && time.Now().Before(deadline) {
					time.Sleep(200 * time.Millisecond)
				}
			}
		}
	}
}
