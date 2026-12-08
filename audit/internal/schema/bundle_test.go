package schema

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// copyFixture copies the fixture bundle into a writable directory.
func copyFixture(t *testing.T) string {
	t.Helper()
	from := filepath.Join(testdata, "recommendations", "bundle")
	to := filepath.Join(t.TempDir(), "bundle")
	err := filepath.WalkDir(from, func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		target := filepath.Join(to, strings.TrimPrefix(name, from))
		if entry.IsDir() {
			return os.MkdirAll(target, 0755)
		}
		data, err := os.ReadFile(name)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0644)
	})
	if err != nil {
		t.Fatal(err)
	}
	return to
}

// TestValidateBundleBoundedReads checks that bundle validation reads no file through a link
// and no file beyond its limit, and reports either as a failure.
func TestValidateBundleBoundedReads(t *testing.T) {
	if mode, err := ValidateBundle(copyFixture(t), currentEvaluator); err != nil || mode != Current {
		t.Fatalf("fixture bundle: %s %v", mode, err)
	}
	t.Run("link out", func(t *testing.T) {
		bundle := copyFixture(t)
		outside := filepath.Join(t.TempDir(), "findings.json")
		data, err := os.ReadFile(filepath.Join(bundle, "findings.json"))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(outside, data, 0644); err != nil {
			t.Fatal(err)
		}
		if err := os.Remove(filepath.Join(bundle, "findings.json")); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(outside, filepath.Join(bundle, "findings.json")); err != nil {
			t.Fatal(err)
		}
		if _, err := ValidateBundle(bundle, currentEvaluator); err == nil || !strings.Contains(err.Error(), "not a regular file inside the bundle") {
			t.Fatalf("a linked findings.json was read: %v", err)
		}
	})
	t.Run("over the limit", func(t *testing.T) {
		bundle := copyFixture(t)
		files, err := OpenRoot(bundle)
		if err != nil {
			t.Fatal(err)
		}
		defer files.Close()
		if _, err := files.Read("findings.json", 16); err == nil || !strings.Contains(err.Error(), "exceeds its 16-byte limit") {
			t.Fatalf("a file over its limit was read: %v", err)
		}
		if _, err := files.Read("../bundle/findings.json", FindingsLimit); err == nil {
			t.Fatal("a path out of the bundle was read")
		}
		if _, err := files.Read("absent.json", FindingsLimit); err == nil || !strings.Contains(err.Error(), "missing") {
			t.Fatalf("a missing file: %v", err)
		}
	})
}
