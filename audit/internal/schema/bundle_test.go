package schema

import (
	"bytes"
	"compress/gzip"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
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

// zeroBomb is a gzip stream of n zero bytes, compressed to a few hundred kilobytes.
func zeroBomb(t *testing.T, n int64) []byte {
	t.Helper()
	var out bytes.Buffer
	w := gzip.NewWriter(&out)
	if _, err := io.CopyN(w, zeroReader{}, n); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

type zeroReader struct{}

func (zeroReader) Read(p []byte) (int, error) {
	clear(p)
	return len(p), nil
}

// allocated is the bytes the function allocates.
func allocated(f func()) uint64 {
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	f()
	runtime.ReadMemStats(&after)
	return after.TotalAlloc - before.TotalAlloc
}

// TestDecompressInputsStopsAtLimit checks that a stream expanding past the limit is refused
// without buffering it, and that one within the limit is decompressed whole.
func TestDecompressInputsStopsAtLimit(t *testing.T) {
	bomb := zeroBomb(t, InputsLimit+1)
	var err error
	used := allocated(func() { _, err = DecompressInputs(bomb) })
	if err == nil {
		t.Fatal("a stream past the limit was decompressed")
	}
	if used > 8<<20 {
		t.Fatalf("refusing the stream allocated %d bytes", used)
	}
	small := zeroBomb(t, 1<<20)
	plain, err := DecompressInputs(small)
	if err != nil || len(plain) != 1<<20 {
		t.Fatalf("a stream within the limit: %d bytes, %v", len(plain), err)
	}
}
