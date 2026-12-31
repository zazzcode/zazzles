// Package testprogram writes the stand-in programs that tests start. Only tests import it.
package testprogram

import (
	"os"
	"syscall"
	"testing"
)

// Write writes a program that the test can start at once. While a file is open for writing, a
// child that another test forks gets a copy of the descriptor and keeps it until its own exec.
// Until then Linux refuses to start the file with "text file busy" (go.dev/issue/22315). A fork
// takes ForkLock for writing, so none happens between the open and the close here.
func Write(t testing.TB, name string, program []byte) {
	t.Helper()
	syscall.ForkLock.RLock()
	err := os.WriteFile(name, program, 0o755)
	syscall.ForkLock.RUnlock()
	if err != nil {
		t.Fatal(err)
	}
}
