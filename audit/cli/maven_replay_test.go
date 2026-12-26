package cli

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// sameRun compares every file of two runs. The clock of a run, its cache use and the name of the
// command that wrote it are no evidence and are left out.
func sameRun(t *testing.T, first, second string) {
	t.Helper()
	files := func(dir string) []string {
		var names []string
		err := filepath.WalkDir(dir, func(name string, entry fs.DirEntry, err error) error {
			if err == nil && !entry.IsDir() {
				name, err = filepath.Rel(dir, name)
				names = append(names, filepath.ToSlash(name))
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		return names
	}
	names := files(first)
	if got := files(second); !slices.Equal(got, names) {
		t.Fatalf("files %q, want %q", got, names)
	}
	for _, name := range names {
		a, b := get(t, filepath.Join(first, name)), get(t, filepath.Join(second, name))
		if name == "raw/run.json" {
			a, b = withoutRunRecord(t, a), withoutRunRecord(t, b)
		}
		if !bytes.Equal(withoutReplayMarker(a), withoutReplayMarker(b)) {
			t.Errorf("%s changed", name)
		}
	}
}

// replayed rebuilds a run in an empty directory, without its target and without the network.
func replayed(t *testing.T, code int, out string) string {
	t.Helper()
	replay := filepath.Join(t.TempDir(), "replay")
	env := testEnv()
	env.packageTransport, env.advisoryTransport = failingTransport(t), failingTransport(t)
	expect(t, code, env, "ingest", "--raw", filepath.Join(out, "raw"), "--out", replay)
	return replay
}

func TestMavenReplayIsByteEqual(t *testing.T) {
	parallel(t)
	for _, scope := range []string{"all", "prod", "dev"} {
		target, out, _ := runProbe(t, "--scope", scope)
		if err := os.RemoveAll(target); err != nil {
			t.Fatal(err)
		}
		sameRun(t, out, replayed(t, 0, out))
	}
}
