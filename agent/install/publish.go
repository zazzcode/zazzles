package main

import (
	"fmt"
	"os"
	"path"
	"syscall"
	"unsafe"
)

// The exclusive rename keeps a first publication atomic even if the process
// exits immediately afterward. Both leaf names resolve against one directory FD.
func (t target) publishNew(staged, name string) error {
	dir := path.Dir(name)
	if dir != path.Dir(staged) {
		return fmt.Errorf("stage %s beside %s before publication", staged, name)
	}
	if err := t.checkDirectories(dir); err != nil {
		return err
	}
	parent, err := t.root.OpenFile(dir, os.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW, 0)
	if err != nil {
		return err
	}
	defer parent.Close()
	if err := renameExclusive(parent.Fd(), path.Base(staged), path.Base(name)); err != nil {
		return &os.LinkError{Op: "publish without replacement", Old: staged, New: name, Err: err}
	}
	return nil
}

func renameExclusive(dir uintptr, old, new string) error {
	trap, flag := exclusiveRenameABI()
	if trap == 0 {
		return syscall.ENOSYS
	}
	from, err := syscall.BytePtrFromString(old)
	if err != nil {
		return err
	}
	to, err := syscall.BytePtrFromString(new)
	if err != nil {
		return err
	}
	_, _, errno := syscall.Syscall6(trap, dir, uintptr(unsafe.Pointer(from)), dir, uintptr(unsafe.Pointer(to)), flag, 0)
	if errno != 0 {
		return errno
	}
	return nil
}
