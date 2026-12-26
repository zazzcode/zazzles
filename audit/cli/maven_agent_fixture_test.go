package cli

import (
	"bytes"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/internal/mavenprobe"
)

// agentMavenFixture is the saved run that the tests of the remediation Agent read. They cannot make
// a Maven run without the network, because only this package can give one its registry.
const agentMavenFixture = "../../agent/internal/intake/testdata/maven-probe-run"

// TestMavenRunOnACommit audits the committed probe and compares the evidence with the saved run.
// ZAZZLES_UPDATE_AGENT_MAVEN_FIXTURE=1 writes the saved run again.
func TestMavenRunOnACommit(t *testing.T) {
	parallel(t)
	target, revision := mavenprobe.Repository(t)
	if _, again := mavenprobe.Repository(t); again != revision {
		t.Fatalf("the same files gave the commits %s and %s", revision, again)
	}
	out := filepath.Join(t.TempDir(), "out")
	mavenScanner(t, probeScan(t), 1)
	expect(t, 0, mavenCentral(t, nil), "run", "--target", target, "--out", out)
	if got := runManifest(t, out).TargetRevision; got != revision {
		t.Errorf("the run records the revision %q, want %s", got, revision)
	}
	modules := savedInventory(t, out).Modules
	if len(modules) != len(mavenprobe.Files) {
		t.Fatalf("modules %+v", modules)
	}
	for i, name := range mavenprobe.Files {
		if m := modules[i]; m.Manifest != name || m.ManifestSHA256 != digest(get(t, filepath.Join(target, name))) {
			t.Errorf("%s: %s %s", name, m.Manifest, m.ManifestSHA256)
		}
	}
	files := agentEvidence(t, out)
	if os.Getenv("ZAZZLES_UPDATE_AGENT_MAVEN_FIXTURE") == "1" {
		if err := os.RemoveAll(agentMavenFixture); err != nil {
			t.Fatal(err)
		}
		for name, data := range files {
			put(t, filepath.Join(agentMavenFixture, name), data)
		}
	}
	saved := agentEvidence(t, agentMavenFixture)
	if want, got := slices.Sorted(maps.Keys(files)), slices.Sorted(maps.Keys(saved)); !slices.Equal(got, want) {
		t.Fatalf("the saved run holds %q, want %q", got, want)
	}
	for name, data := range files {
		if !bytes.Equal(saved[name], data) {
			t.Errorf("%s of the saved run is not what Audit writes now; set ZAZZLES_UPDATE_AGENT_MAVEN_FIXTURE=1 and review the difference", name)
		}
	}
}

// agentEvidence reads the files of a run that the Agent reads: the evidence, not the reports that are
// drawn from it. The clock and the cache use of the run are left out.
func agentEvidence(t *testing.T, dir string) map[string][]byte {
	t.Helper()
	files := map[string][]byte{}
	err := filepath.WalkDir(dir, func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		rel, err := filepath.Rel(dir, name)
		if err != nil {
			return err
		}
		switch rel = filepath.ToSlash(rel); {
		case rel == "raw/run.json":
			files[rel] = withoutRunRecord(t, get(t, name))
		case slices.Contains([]string{"findings.json", dependenciesName, digestName}, rel), filepath.Dir(rel) != ".":
			files[rel] = get(t, name)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}
