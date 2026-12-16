package codescan

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestManifestByteLimit checks that the Agent reads a manifest up to the limit
// with which the scanner writes it (RunManifestMaxBytes).
func TestManifestByteLimit(t *testing.T) {
	const scannerLimit = 128 << 20
	dir := t.TempDir()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	path := filepath.Join(dir, "scan-run.json")
	if err := os.WriteFile(path, nil, 0600); err != nil {
		t.Fatal(err)
	}
	for size, want := range map[int64]string{scannerLimit: "", scannerLimit + 1: "size_limit"} {
		if err := os.Truncate(path, size); err != nil {
			t.Fatal(err)
		}
		_, err := readSibling(root, "scan-run.json", maxManifest, &budget{})
		if (err == nil) != (want == "") || err != nil && !strings.HasPrefix(err.Error(), want) {
			t.Errorf("%d bytes: %v", size, err)
		}
	}
}
