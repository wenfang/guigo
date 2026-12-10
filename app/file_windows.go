//go:build windows

package app

import (
	"os"
	"syscall"
)

// openShared opens the file at path to read it, sharing its deletion as
// Notepad and VS Code do: os.Open shares reading and writing only, so
// while the app read a file, another app deleting it, or replacing it
// as editors save, was refused ("Access is denied"). Shared, a deletion
// or a POSIX-semantics rename (FILE_RENAME_POSIX_SEMANTICS) goes through;
// a classic MoveFileEx is refused while any handle is open, and such an
// app tries again.
func openShared(path string) (*os.File, error) {
	p, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return nil, &os.PathError{Op: "open", Path: path, Err: err}
	}
	h, err := syscall.CreateFile(p, syscall.GENERIC_READ, syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE|syscall.FILE_SHARE_DELETE, nil, syscall.OPEN_EXISTING, syscall.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		return nil, &os.PathError{Op: "open", Path: path, Err: err}
	}
	return os.NewFile(uintptr(h), path), nil
}
