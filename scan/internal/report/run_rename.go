//go:build darwin || linux

package report

import (
	"os"
	"syscall"
	"unsafe"
)

func openRegularRunFile(root *os.Root, name string) (*os.File, error) {
	return root.OpenFile(name, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
}

func runRegularFile(info os.FileInfo) bool {
	if info == nil || !info.Mode().IsRegular() {
		return false
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	return ok && stat.Nlink == 1
}

// Use the same exclusive rename ABI as agent/install. Resolving both names
// relative to one directory descriptor keeps the commit atomic and detached
// from concurrent changes to paths above the trusted run.
func runRenameExclusive(root *os.Root, source, target string) error {
	dir, err := root.OpenFile(".", os.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW, 0)
	if err != nil {
		return err
	}
	defer dir.Close()
	trap, flag := runExclusiveRenameABI()
	if trap == 0 {
		return syscall.ENOSYS
	}
	from, err := syscall.BytePtrFromString(source)
	if err != nil {
		return err
	}
	to, err := syscall.BytePtrFromString(target)
	if err != nil {
		return err
	}
	_, _, errno := syscall.Syscall6(trap, dir.Fd(), uintptr(unsafe.Pointer(from)), dir.Fd(), uintptr(unsafe.Pointer(to)), flag, 0)
	if errno != 0 {
		return errno
	}
	return nil
}
