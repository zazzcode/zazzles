package cli_test

import (
	"bytes"
	"flag"
	"os"
	"path/filepath"
	"testing"
)

var updateGolden = flag.Bool("update", false, "rewrite the scan-inspect golden outputs")

// TestScanInspectGolden pins the exact intake bytes so later commands that
// share the intake projection cannot change what scan-inspect emits.
func TestScanInspectGolden(t *testing.T) {
	inspect := func(label string) map[string]any {
		return map[string]any{"schema": "zazzles.agent.scan-intake/v1", "mode": "inspect", "bundle_dir": scanReference(t, label)}
	}
	for _, tc := range []struct {
		name    string
		request func() map[string]any
		flags   []string
	}{
		{"before.inspect.json", func() map[string]any { return inspect("before") }, nil},
		{"before.evidence.json", func() map[string]any { return inspect("before") }, []string{"--evidence"}},
		{"after.inspect.json", func() map[string]any { return inspect("after") }, nil},
		{"after.evidence.json", func() map[string]any { return inspect("after") }, []string{"--evidence"}},
		{"before.bound.json", func() map[string]any { return scanFixtureBinding(t, "before") }, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := tc.request()
			got := runScanInspectBytes(t, req, 0, tc.flags...)
			for _, private := range []string{req["bundle_dir"].(string), os.TempDir()} {
				if bytes.Contains(got, []byte(private)) {
					t.Fatal("golden intake output contains a local path")
				}
			}
			path := filepath.Join("testdata", "scan-inspect", tc.name)
			if *updateGolden {
				if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, got, 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}
			want, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got, want) {
				t.Fatalf("scan-inspect output differs from %s (%d bytes, want %d)", path, len(got), len(want))
			}
		})
	}
}
