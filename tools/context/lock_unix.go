//go:build linux || darwin

package main

import (
	"os"
	"syscall"
)

// Lock the directory itself so a crashed writer leaves no stale lock file.
func lockIndex(path string) (*os.File, error) {
	dir, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(dir.Fd()), syscall.LOCK_EX); err != nil {
		dir.Close()
		return nil, err
	}
	return dir, nil
}
