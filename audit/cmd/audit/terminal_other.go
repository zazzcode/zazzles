//go:build !linux && !darwin && !freebsd && !openbsd && !netbsd && !dragonfly

package main

import "os"

func isTerminal(_ *os.File) bool { return false }
