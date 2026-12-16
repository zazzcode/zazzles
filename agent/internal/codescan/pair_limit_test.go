package codescan

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// TestManifestByteLimit checks that the Agent reads a manifest up to the limit
// with which the scanner writes it (RunManifestMaxBytes).
func TestManifestByteLimit(t *testing.T) {
	source, err := os.ReadFile("../../../scan/internal/analysis/run.go")
	if err != nil {
		t.Fatal(err)
	}
	match := regexp.MustCompile(`RunManifestMaxBytes\s*=\s*(\d+) << 20`).FindSubmatch(source)
	if match == nil {
		t.Fatal("the scanner's limit is not in its source")
	}
	mebibytes, err := strconv.ParseInt(string(match[1]), 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	scannerLimit := mebibytes << 20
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
