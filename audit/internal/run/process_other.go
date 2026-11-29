//go:build !darwin && !linux && !freebsd && !openbsd && !netbsd && !dragonfly

package run

import "os/exec"

func boundProcess(_ *exec.Cmd) {}

func killGroup(_ *exec.Cmd) error { return nil }
