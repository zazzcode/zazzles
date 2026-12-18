package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	reportpkg "github.com/zazzcode/zazzles/scan/internal/report"
)

// TestCardBundlePreparedOnce counts the work behind every output mode of the
// cards fixture: a scan enriches its report and builds its homes once, a
// published bundle reads its validated pair once more, and an export of a
// saved report reads it once without Enrich. The bundle's SARIF equals the
// export of its findings.json, and no export changes a saved artifact.
func TestCardBundlePreparedOnce(t *testing.T) {
	t.Setenv("SCAN_FINDINGS_DIR", "")
	t.Setenv("JUDGE_SKIP_FAMILY", "")
	t.Setenv("JUDGE_ONLY_FAMILY", "")
	parent, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	copyTree(t, filepath.Join(sharedFixtureRoot, "cards"), filepath.Join(parent, "app"))
	t.Chdir(parent)
	old := newJudgeClient
	newJudgeClient = sharedCodeStubClient(t)
	t.Cleanup(func() { newJudgeClient = old })
	t.Setenv("OPENAI_API_KEY", "synthetic-key")
	type counts struct{ enrich, fresh, saved int64 }
	runCounted := func(args ...string) ([]byte, counts) {
		t.Helper()
		reportpkg.ResetPrepareCounts()
		var out, errOut bytes.Buffer
		if code := run(args, &out, &errOut); code != exitOK {
			t.Fatalf("%v: exit %d: %s", args, code, errOut.String())
		}
		e, f, s := reportpkg.PrepareCounts()
		return out.Bytes(), counts{e, f, s}
	}
	scan := []string{"--analyze", "--judge", "openai", "--judge-model", "gpt-6-luna", "--only-family", "sql,xss"}
	bundle := func(extra ...string) (string, counts) {
		dir := t.TempDir()
		_, c := runCounted(append(append(append([]string{}, scan...), "--output-dir", dir), append(extra, "app")...)...)
		found, _ := filepath.Glob(filepath.Join(dir, "*", "run-*"))
		if len(found) != 1 {
			t.Fatalf("bundles: %v", found)
		}
		return found[0], c
	}
	fresh := counts{1, 1, 0}
	published, c := bundle("--run-manifest")
	if c != (counts{1, 1, 1}) {
		t.Errorf("published bundle: %+v", c)
	}
	plain, c := bundle()
	if c != fresh {
		t.Errorf("bundle: %+v", c)
	}
	for _, mode := range [][]string{{"--json"}, {"--sarif"}, {}} {
		if _, c := runCounted(append(append(append([]string{}, scan...), mode...), "app")...); c != fresh {
			t.Errorf("%v: %+v", mode, c)
		}
	}
	for _, dir := range []string{published, plain} {
		findings := filepath.Join(dir, "findings.json")
		before := map[string][]byte{}
		names, _ := filepath.Glob(filepath.Join(dir, "*"))
		for _, name := range names {
			before[name], _ = os.ReadFile(name)
		}
		sarif, c := runCounted("--export-sarif", findings)
		if c != (counts{0, 0, 1}) {
			t.Errorf("export-sarif: %+v", c)
		}
		if !bytes.Equal(sarif, before[filepath.Join(dir, "findings.sarif")]) {
			t.Errorf("%s: the bundle's SARIF differs from the export of its findings.json", filepath.Base(dir))
		}
		if _, c := runCounted("--export-html", findings); c != (counts{0, 0, 1}) {
			t.Errorf("export-html: %+v", c)
		}
		if dir == published {
			if _, c := runCounted("--export-html", findings, "--run-manifest-file", filepath.Join(dir, "scan-run.json")); c != (counts{0, 0, 1}) {
				t.Errorf("export-html with its manifest: %+v", c)
			}
		}
		for name, raw := range before {
			if now, _ := os.ReadFile(name); !bytes.Equal(now, raw) {
				t.Errorf("an export changed %s", filepath.Base(name))
			}
		}
	}
}
