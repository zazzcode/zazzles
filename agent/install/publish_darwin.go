package main

func exclusiveRenameABI() (trap, flag uintptr) {
	const (
		// Darwin assigns the same renameatx_np number to arm64 and amd64.
		renameatxNP = 488
		renameExcl  = 0x4
	)
	return renameatxNP, renameExcl
}
