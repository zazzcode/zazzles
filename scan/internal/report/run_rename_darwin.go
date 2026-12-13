package report

import (
	"os"
	"syscall"
)

func runExclusiveRenameABI() (trap, flag uintptr) {
	const (
		// Darwin assigns the same renameatx_np number to arm64 and amd64.
		renameatxNP = 488
		renameExcl  = 0x4
	)
	return renameatxNP, renameExcl
}

func sameRunChangeTime(left, right os.FileInfo) bool {
	a, aok := left.Sys().(*syscall.Stat_t)
	b, bok := right.Sys().(*syscall.Stat_t)
	return aok && bok && a.Ctimespec == b.Ctimespec
}
