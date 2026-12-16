//go:build unix

package review

import (
	"os"
	"syscall"
)

const noFollow = syscall.O_NOFOLLOW

// lockFileExclusive waits for the one writer lock of the log directory. The
// system releases it when the process ends, so a crash leaves no stale lock.
func lockFileExclusive(f *os.File) error {
	for {
		err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX)
		if err != syscall.EINTR {
			return err
		}
	}
}
