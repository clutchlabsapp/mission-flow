//go:build !windows

package desktop

import "syscall"

// running says whether a process is still going.
func running(pid int) bool {
	return syscall.Kill(pid, 0) == nil
}
