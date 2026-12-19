package desktop

import "syscall"

// hide marks a file hidden. Windows doesn't hide dot files on its own.
func hide(path string) error {
	name, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	attributes, err := syscall.GetFileAttributes(name)
	if err != nil {
		return err
	}
	return syscall.SetFileAttributes(name, attributes|syscall.FILE_ATTRIBUTE_HIDDEN)
}
