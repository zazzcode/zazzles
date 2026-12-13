package report

import (
	"os"
	"runtime"
	"syscall"
)

func runExclusiveRenameABI() (trap, flag uintptr) {
	const renameNoReplace = 0x1
	// The frozen syscall package omits SYS_RENAMEAT2 on several Linux
	// architectures. Use the renameat2 number from each Linux syscall table.
	switch runtime.GOARCH {
	case "386":
		return 353, renameNoReplace
	case "amd64":
		return 316, renameNoReplace
	case "arm":
		return 382, renameNoReplace
	case "arm64", "loong64", "riscv64":
		return 276, renameNoReplace
	case "mips", "mipsle":
		return 4351, renameNoReplace
	case "mips64", "mips64le":
		return 5311, renameNoReplace
	case "ppc64", "ppc64le":
		return 357, renameNoReplace
	case "s390x":
		return 347, renameNoReplace
	default:
		return 0, 0
	}
}

func sameRunChangeTime(left, right os.FileInfo) bool {
	a, aok := left.Sys().(*syscall.Stat_t)
	b, bok := right.Sys().(*syscall.Stat_t)
	return aok && bok && a.Ctim == b.Ctim
}
