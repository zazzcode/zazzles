package cli

import (
	"bytes"
	"crypto/sha256"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

var updateOperandRoles = flag.Bool("update", false, "rewrite the operand-roles comparison fixture")

const operandRolesRepository = "urn:zazzles:fixtures:operand-roles"

// operandRoleCaptures are the fixture's pairs: the before tree captured by a
// scanner without operand positions and by this one, and the after tree.
var operandRoleCaptures = []struct {
	name, tree, producer string
	without              bool
}{
	{"before-without", "before", "fixture-without-positions", true},
	{"before", "before", "fixture-with-positions", false},
	{"after", "after", "fixture-with-positions", false},
}

var operandRolePinnedFiles = []string{
	"before/app.js", "before/package.json", "after/app.js", "after/package.json",
	"reference/before-without/findings.json", "reference/before-without/scan-run.json",
	"reference/before/findings.json", "reference/before/scan-run.json",
	"reference/after/findings.json", "reference/after/scan-run.json",
}

// emulateScannerWithoutOperandPositions makes this test's scans write reports
// as the scanner before operand positions did: no use carries the field, so
// claim roles derive exactly as that scanner derived them.
func emulateScannerWithoutOperandPositions(t *testing.T) {
	t.Helper()
	old := prepareOperandPositions
	t.Cleanup(func() { prepareOperandPositions = old })
	prepareOperandPositions = func(r *analysis.AnalysisReport) error {
		for i := range r.Uses {
			r.Uses[i].OperandPositions = nil
		}
		return nil
	}
}

// TestOperandRoleFixture generates the operand-roles comparison pairs from
// the source snapshots in a fixed Git repository, with judgment disabled, and
// checks them against the checked-in reference; -update rewrites it.
func TestOperandRoleFixture(t *testing.T) {
	source, err := filepath.Abs("../testdata/remediation/operand-roles")
	if err != nil {
		t.Fatal(err)
	}
	if !*updateOperandRoles {
		if err := checkOperandRoleDigests(source); err != nil {
			t.Fatal(err)
		}
	}
	git, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	parent, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(parent, "target")
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	gitCommand := func(args ...string) string {
		t.Helper()
		cmd := exec.Command(git, append([]string{"-C", root}, args...)...)
		cmd.Env = []string{
			"PATH=" + os.Getenv("PATH"), "HOME=" + parent, "LC_ALL=C",
			"GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=" + os.DevNull, "GIT_OPTIONAL_LOCKS=0",
			"GIT_AUTHOR_NAME=Fixture", "GIT_AUTHOR_EMAIL=fixture@example.invalid",
			"GIT_COMMITTER_NAME=Fixture", "GIT_COMMITTER_EMAIL=fixture@example.invalid",
			"GIT_AUTHOR_DATE=2000-01-01T00:00:00Z", "GIT_COMMITTER_DATE=2000-01-01T00:00:00Z",
		}
		b, err := cmd.Output()
		if err != nil {
			t.Fatalf("fixture git %s: %v (%s)", args[0], err, b)
		}
		return strings.TrimSpace(string(b))
	}
	gitCommand("init", "--quiet", "--template=", "--object-format=sha1", "--initial-branch=fixture")
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(parent)
	defer t.Chdir(wd)
	committed := ""
	for _, capture := range operandRoleCaptures {
		if committed != capture.tree {
			for _, name := range []string{"app.js", "package.json"} {
				if err := os.WriteFile(filepath.Join(root, name), targetTestRead(t, filepath.Join(source, capture.tree, name)), 0644); err != nil {
					t.Fatal(err)
				}
			}
			gitCommand("add", "app.js", "package.json")
			gitCommand("-c", "commit.gpgsign=false", "commit", "--quiet", "-m", "Synthetic operand roles "+capture.tree)
			committed = capture.tree
		}
		manifest, findings := operandRoleCapture(t, capture.without, capture.producer)
		checkOperandRoleCapture(t, capture.name, capture.without, findings)
		dir := filepath.Join(source, "reference", capture.name)
		if *updateOperandRoles {
			if err := os.MkdirAll(dir, 0755); err != nil {
				t.Fatal(err)
			}
			for name, b := range map[string][]byte{analysis.RunManifestName: manifest, analysis.RunFindingsName: findings} {
				if err := os.WriteFile(filepath.Join(dir, name), b, 0644); err != nil {
					t.Fatal(err)
				}
			}
			continue
		}
		checkOperandRoleReference(t, dir, manifest, findings)
	}
	if *updateOperandRoles {
		var sums strings.Builder
		for _, name := range operandRolePinnedFiles {
			fmt.Fprintf(&sums, "%x  %s\n", sha256.Sum256(targetTestRead(t, filepath.Join(source, name))), name)
		}
		if err := os.WriteFile(filepath.Join(source, "SHA256SUMS"), []byte(sums.String()), 0644); err != nil {
			t.Fatal(err)
		}
	}
}

// operandRoleCapture scans the committed tree and records the producer as a
// fixed scanner version, so the two scanners of the fixture stay distinct.
func operandRoleCapture(t *testing.T, without bool, producer string) ([]byte, []byte) {
	t.Helper()
	production := prepareOperandPositions
	if without {
		emulateScannerWithoutOperandPositions(t)
	}
	raw, findings, dir := buildCoverageTestRun(t, "target", "--repository-id", operandRolesRepository)
	prepareOperandPositions = production
	var m analysis.RunManifest
	decodeCoverageFixture(t, raw, &m)
	m.Producer.ScannerVersion = &producer
	m.Limits = slices.DeleteFunc(m.Limits, func(limit string) bool { return limit == "scanner_version_unknown" })
	manifest, err := analysis.RunCanonicalJSON(m)
	if err != nil {
		t.Fatal(err)
	}
	validateCoveragePair(t, dir, manifest, "")
	return manifest, findings
}

func checkOperandRoleCapture(t *testing.T, name string, without bool, findings []byte) {
	t.Helper()
	report, err := analysis.DecodeRunFindings(findings)
	if err != nil {
		t.Fatal(err)
	}
	documents := 0
	for _, u := range report.Uses {
		if u.Kind != "nosql_query_candidate" {
			continue
		}
		documents++
		if without != (u.OperandPositions == nil) {
			t.Fatalf("%s: use %s operand positions present=%v", name, u.Sink.Text, u.OperandPositions != nil)
		}
		if u.Assessment.Status != "not_run" {
			t.Fatalf("%s: judgment must be disabled in the fixture", name)
		}
	}
	if documents != 6 {
		t.Fatalf("%s: %d document operations, want 6", name, documents)
	}
}

func checkOperandRoleReference(t *testing.T, dir string, manifest, findings []byte) {
	t.Helper()
	refFindings := targetTestRead(t, filepath.Join(dir, analysis.RunFindingsName))
	refManifest := targetTestRead(t, filepath.Join(dir, analysis.RunManifestName))
	var out, stderr bytes.Buffer
	if code := Run([]string{"--validate-run", dir}, &out, &stderr); code != 0 {
		t.Fatalf("reference capture %s exit %d: %s", dir, code, &stderr)
	}
	if !bytes.Equal(refFindings, findings) {
		t.Fatalf("%s: regenerated findings differ from the pinned capture", dir)
	}
	var m, ref analysis.RunManifest
	decodeCoverageFixture(t, manifest, &m)
	decodeCoverageFixture(t, refManifest, &ref)
	// The executable identity changes when the test binary is rebuilt.
	m.Producer.BinarySHA256, ref.Producer.BinarySHA256 = nil, nil
	m.Producer.BuildRevision, ref.Producer.BuildRevision = nil, nil
	m.Limits, ref.Limits = sharedHelperEvidenceLimits(m.Limits), sharedHelperEvidenceLimits(ref.Limits)
	if !reflect.DeepEqual(m, ref) {
		t.Fatalf("%s: regenerated receipt evidence differs from the pinned capture", dir)
	}
}

func checkOperandRoleDigests(source string) error {
	sums, err := os.ReadFile(filepath.Join(source, "SHA256SUMS"))
	if err != nil {
		return err
	}
	lines := strings.Split(string(sums), "\n")
	if len(lines) != len(operandRolePinnedFiles)+1 || lines[len(lines)-1] != "" {
		return fmt.Errorf("SHA256SUMS must list exactly the operand-roles pinned files")
	}
	for i, name := range operandRolePinnedFiles {
		raw, err := os.ReadFile(filepath.Join(source, name))
		if err != nil {
			return err
		}
		if lines[i] != fmt.Sprintf("%x  %s", sha256.Sum256(raw), name) {
			return fmt.Errorf("SHA256SUMS mismatch for %s", name)
		}
	}
	return nil
}

// TestSavedOperandPositions: saved validation checks operand positions
// against the use's own dependencies and facts; an unknown value is a schema
// failure, a changed slot fails the claim descriptor check.
func TestSavedOperandPositions(t *testing.T) {
	source := "../testdata/remediation/operand-roles/reference"
	for _, name := range []string{"before-without", "before", "after"} {
		var out, stderr bytes.Buffer
		if code := Run([]string{"--validate-run", filepath.Join(source, name)}, &out, &stderr); code != 0 {
			t.Fatalf("%s: exit %d: %s", name, code, &stderr)
		}
	}
	entry := func(report map[string]any, kind string) map[string]any {
		for _, raw := range report["uses"].([]any) {
			if u := raw.(map[string]any); u["kind"] == kind && u["operand_positions"] != nil {
				return u["operand_positions"].([]any)[0].(map[string]any)
			}
		}
		t.Fatalf("no %s use with operand positions", kind)
		return nil
	}
	for _, tc := range []struct {
		name, code string
		mutate     func(map[string]any)
	}{
		{"dependency out of range", "invalid_reference", func(r map[string]any) { entry(r, "nosql_query_candidate")["dependency"] = 7 }},
		{"unknown position", "invalid_schema", func(r map[string]any) { entry(r, "nosql_query_candidate")["position"] = "selector" }},
		{"unknown read", "invalid_schema", func(r map[string]any) { entry(r, "nosql_query_candidate")["read"] = "guessed" }},
		{"unknown slot", "invalid_schema", func(r map[string]any) { entry(r, "nosql_query_candidate")["slot"] = "selector" }},
		{"changed slot", "invalid_reference", func(r map[string]any) { entry(r, "nosql_query_candidate")["slot"] = "update" }},
		{"at is not a transfer or source", "invalid_reference", func(r map[string]any) {
			entry(r, "nosql_query_candidate")["at"].(map[string]any)["text"] = "req.body.other"
		}},
		{"wrong order", "invalid_reference", func(r map[string]any) {
			for _, raw := range r["uses"].([]any) {
				if u := raw.(map[string]any); u["kind"] == "nosql_query_candidate" && u["operand_positions"] != nil {
					list := u["operand_positions"].([]any)
					u["operand_positions"] = append(list, list[0])
					return
				}
			}
		}},
		{"edited existing fact", "invalid_reference", func(r map[string]any) {
			e := entry(r, "command_execution_candidate")
			e["slot"], e["position"] = "argument", "argument"
		}},
		{"edited rendering context", "invalid_reference", func(r map[string]any) {
			e := entry(r, "xss_candidate")
			e["slot"], e["position"] = "script", "script"
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var report map[string]any
			decodeCoverageFixture(t, targetTestRead(t, filepath.Join(source, "before", analysis.RunFindingsName)), &report)
			tc.mutate(report)
			findings, err := analysis.RunCanonicalJSON(report)
			if err != nil {
				t.Fatal(err)
			}
			var m analysis.RunManifest
			decodeCoverageFixture(t, targetTestRead(t, filepath.Join(source, "before", analysis.RunManifestName)), &m)
			m.Artifact.Bytes, m.Artifact.SHA256 = int64(len(findings)), fmt.Sprintf("%x", sha256.Sum256(findings))
			manifest, err := analysis.RunCanonicalJSON(m)
			if err != nil {
				t.Fatal(err)
			}
			dir := t.TempDir()
			writeCoverageFixture(t, dir, analysis.RunFindingsName, string(findings))
			validateCoveragePair(t, dir, manifest, tc.code)
		})
	}
}
