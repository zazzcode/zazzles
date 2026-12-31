package testprogram

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

// TestWrittenProgramStartsAtOnce writes and starts programs in parallel tests. On Linux some of
// the starts fail with "text file busy" when Write does not hold ForkLock.
func TestWrittenProgramStartsAtOnce(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the program is a shell script")
	}
	for i := range 16 {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			for n := range 100 {
				name := filepath.Join(dir, fmt.Sprint(n))
				Write(t, name, []byte("#!/bin/sh\nexit 0\n"))
				if err := exec.Command(name).Run(); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}
