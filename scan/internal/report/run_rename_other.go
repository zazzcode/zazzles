//go:build !darwin && !linux

package report

import "os"

// Keep ordinary report builds available on other platforms. The native run
// profile requires the no-follow read and exclusive rename of supported hosts.
func openRegularRunFile(_ *os.Root, _ string) (*os.File, error) {
	return nil, os.ErrInvalid
}

func runRegularFile(_ os.FileInfo) bool { return false }

func runRenameExclusive(_ *os.Root, _, _ string) error { return os.ErrInvalid }

func sameRunChangeTime(_, _ os.FileInfo) bool { return false }
