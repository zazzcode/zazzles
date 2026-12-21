//go:build !unix

package digest

import (
	"os"
	"runtime"
	"testing"
)

// TestYarnHarness refuses to run where the harness cannot sandbox Yarn: it runs only on macOS,
// under sandbox-exec (specification audit/22, D-2). With ZAZZLES_YARN_HARNESS set it fails, so
// nobody takes a skipped run for a measured one.
func TestYarnHarness(t *testing.T) {
	if os.Getenv("ZAZZLES_YARN_HARNESS") == "" {
		t.Skip("the Yarn harness runs only on macOS, under sandbox-exec")
	}
	t.Fatalf("the Yarn harness runs only on macOS, under sandbox-exec; %s has no sandbox it uses, so nothing ran", runtime.GOOS)
}
