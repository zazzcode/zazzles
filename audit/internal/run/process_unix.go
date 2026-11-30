//go:build darwin || linux || freebsd || openbsd || netbsd || dragonfly

package run

import (
	"errors"
	"os"
	"os/exec"
	"syscall"
)

func boundProcess(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return killGroup(cmd) }
}

func killGroup(cmd *exec.Cmd) error {
	err := syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	if errors.Is(err, syscall.ESRCH) {
		return os.ErrProcessDone
	}
	return err
}

func openPythonFile(root *os.Root, name string) (*os.File, error) {
	return root.OpenFile(name, syscall.O_RDONLY|syscall.O_NONBLOCK, 0)
}
