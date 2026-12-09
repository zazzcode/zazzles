package agent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// PROBE: reads a documentation file through a path built at run time, which the
// selector cannot see, to show what a missed read costs (reverted before review).
func TestProbeUnselectedRead(t *testing.T) {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(filepath.Dir(wd), "docs", "probe-unselected.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(string(data)) != "ok" {
		t.Fatalf("docs/probe-unselected.txt = %q, want ok", data)
	}
}
