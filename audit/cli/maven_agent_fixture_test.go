package cli

import (
	"bytes"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/inventory"
	"github.com/zazzcode/zazzles/internal/mavenprobe"
)

// agentFixtures holds the saved runs that the tests of the remediation Agent read. They cannot make a
// Maven run without the network, because only this package can give one its registry.
const agentFixtures = "../../agent/internal/intake/testdata"

// TestMavenRunOnACommit audits the committed probe and compares the evidence with the saved run.
func TestMavenRunOnACommit(t *testing.T) {
	parallel(t)
	target, revision := mavenprobe.Repository(t)
	if _, again := mavenprobe.Repository(t); again != revision {
		t.Fatalf("the same files gave the commits %s and %s", revision, again)
	}
	mavenScanner(t, probeScan(t), 1)
	i := runForTheAgent(t, "maven-probe-run", mavenCentral(t, nil), target, revision)
	if len(i.Modules) != len(mavenprobe.Files) || i.Files != nil || i.Passed != nil {
		t.Fatalf("inventory %+v", i)
	}
	for n, name := range mavenprobe.Files {
		if m := i.Modules[n]; m.Manifest != name || m.ManifestSHA256 != digest(get(t, filepath.Join(target, name))) {
			t.Errorf("%s: %s %s", name, m.Manifest, m.ManifestSHA256)
		}
	}
}

// TestMavenRunWithParentsOnACommit does the same for a project whose parents are no modules and whose
// scan uses an osv-scanner.toml.
func TestMavenRunWithParentsOnACommit(t *testing.T) {
	parallel(t)
	target, revision := mavenprobe.ParentsRepository(t)
	setenv(t, "PATH", t.TempDir())
	fakeAuditTool(t, fakeTool{tool: "osv-scanner", version: "2.7.1", help: osvYarnHelp, lock: "bom.cdx.json", requireConfig: true,
		raw: []byte(`{"results":[{"source":{"type":"sbom"},"packages":[{"package":{"name":"org.yaml:snakeyaml","version":"1.33","ecosystem":"Maven"}}]}]}`)})
	parent := mavenprobe.RemoteParent
	i := runForTheAgent(t, "maven-parents-run", mavenCentral(t, map[string]*string{"g/remote/1/remote-1.pom": &parent}), target, revision)
	of := func(name string) string { return digest([]byte(mavenprobe.Parents[name])) }
	if want := []inventory.File{{Path: "parent/base.xml", SHA256: of("parent/base.xml")}}; len(i.Modules) != 3 || !slices.Equal(i.Files, want) {
		t.Errorf("%d modules, files %+v", len(i.Modules), i.Files)
	}
	if want := []inventory.Passed{{Path: "gone/pom.xml", Reason: "no file is there"},
		{Path: "other/base.xml", SHA256: of("other/base.xml"), Reason: "it is not the parent g:remote:1 that lib/pom.xml names"}}; !slices.Equal(i.Passed, want) {
		t.Errorf("passed %+v", i.Passed)
	}
}

// runForTheAgent audits a committed target and compares the evidence with a saved run.
// ZAZZLES_UPDATE_AGENT_MAVEN_FIXTURE=1 writes the saved run again.
func runForTheAgent(t *testing.T, fixture string, env Env, target, revision string) inventory.Inventory {
	t.Helper()
	fixture = filepath.Join(agentFixtures, fixture)
	out := filepath.Join(t.TempDir(), "out")
	expect(t, 0, env, "run", "--target", target, "--out", out)
	if got := runManifest(t, out).TargetRevision; got != revision {
		t.Errorf("the run records the revision %q, want %s", got, revision)
	}
	files := agentEvidence(t, out)
	if os.Getenv("ZAZZLES_UPDATE_AGENT_MAVEN_FIXTURE") == "1" {
		if err := os.RemoveAll(fixture); err != nil {
			t.Fatal(err)
		}
		for name, data := range files {
			put(t, filepath.Join(fixture, name), data)
		}
	}
	saved := agentEvidence(t, fixture)
	if want, got := slices.Sorted(maps.Keys(files)), slices.Sorted(maps.Keys(saved)); !slices.Equal(got, want) {
		t.Fatalf("the saved run holds %q, want %q", got, want)
	}
	for name, data := range files {
		if !bytes.Equal(saved[name], data) {
			t.Errorf("%s of the saved run is not what Audit writes now; set ZAZZLES_UPDATE_AGENT_MAVEN_FIXTURE=1 and review the difference", name)
		}
	}
	return savedInventory(t, out)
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
