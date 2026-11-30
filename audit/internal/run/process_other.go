//go:build !darwin && !linux && !freebsd && !openbsd && !netbsd && !dragonfly

package run

import (
	"os"
	"os/exec"
)

func boundProcess(_ *exec.Cmd) {}

func killGroup(_ *exec.Cmd) error { return nil }

func openPythonFile(root *os.Root, name string) (*os.File, error) {
	return root.Open(name)
}
