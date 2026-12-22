package cli

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/compare"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/report"
)

// TestCompareLegacyAndIntegrity checks the exact downgrade of each legacy shape and that every
// integrity failure exits 3 with empty stdout and a bounded diagnostic.
func TestCompareLegacyAndIntegrity(t *testing.T) {
	parallel(t)
	fakeTools(t, "npm", "pnpm")
	current := auditFixture(t, "npm/base", "npm")
	fix := auditFixture(t, "npm/fix-one", "npm")
	uncaptured := auditFixture(t, "npm/base", "")
	legacy08 := filepath.Join("..", "testdata", "recommendations", "legacy08")
	findingsOnly := oldLayoutBundle(t, t.TempDir())
	if err := os.RemoveAll(filepath.Join(findingsOnly, "raw")); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, before, after string
		downgrades          [2][]string
		binding             []string
	}{
		{"current", current, fix, [2][]string{{}, {}}, []string{}},
		{"missing capture", current, uncaptured, [2][]string{{}, {}}, []string{"capture_absent_after"}},
		{"legacy layout", legacy08, legacy08, [2][]string{{"legacy_layout"}, {"legacy_layout"}}, []string{"capture_absent_after", "capture_absent_before"}},
		{"legacy evaluator", evaluatorFourBundle(t, t.TempDir()), fixtureBundlePath, [2][]string{{"legacy_evaluator_4"}, {}}, []string{"capture_absent_after", "capture_absent_before"}},
		{"findings only", findingsOnly, fixtureBundlePath, [2][]string{{"findings_only"}, {}}, []string{"capture_absent_after", "capture_absent_before", "weak_provenance"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, rows, _ := compareStream(t, tc.before, tc.after)
			if !slices.Equal(s.Binding.BeforeDowngrades, tc.downgrades[0]) || !slices.Equal(s.Binding.AfterDowngrades, tc.downgrades[1]) ||
				!slices.Equal(s.Binding.Reasons, tc.binding) {
				t.Errorf("binding = %+v", s.Binding)
			}
			legacy := len(tc.downgrades[0])+len(tc.downgrades[1]) != 0
			if legacy != slices.Contains(s.StatusReasons, "legacy_evidence") || (len(tc.binding) != 0) != (s.Status == "partial") && !legacy {
				t.Errorf("status = %s %v", s.Status, s.StatusReasons)
			}
			// No legacy or unbound comparison of these unchanged pairs credits a clear.
			if tc.name != "current" {
				for _, r := range rows {
					if r.Kind == compare.KindAdvisory && r.Outcome == compare.OutcomeCleared {
						t.Errorf("%s cleared %s", tc.name, r.Subject)
					}
				}
			}
		})
	}

	// An unrelated legacy baseline: the vulnerable packages are merely absent after, and without a
	// bound lineage that absence earns no clear.
	unrelated := compareSummary(t, legacy08, current)
	if unrelated.Counts.Copy.Whole.Cleared != 0 || unrelated.Counts.Copy.Whole.Inconclusive != 3 {
		t.Errorf("unrelated baseline = %+v", unrelated.Counts.Copy.Whole)
	}

	tamper := func(t *testing.T, src string, edit func(dir string)) string {
		t.Helper()
		dir := filepath.Join(t.TempDir(), "bundle")
		copyTree(t, src, dir)
		edit(dir)
		return dir
	}
	appendTo := func(name string) func(string) {
		return func(dir string) {
			path := filepath.Join(dir, filepath.FromSlash(name))
			put(t, path, append(get(t, path), ' '))
		}
	}
	rewrite := func(name, old, repl string) func(string) {
		return func(dir string) {
			path := filepath.Join(dir, filepath.FromSlash(name))
			body := get(t, path)
			if !bytes.Contains(body, []byte(old)) {
				t.Fatalf("%s lacks %q", name, old)
			}
			put(t, path, bytes.Replace(body, []byte(old), []byte(repl), 1))
		}
	}
	findingsOnlyWith := func(edit func(*model.Findings)) func(string) {
		return func(dir string) {
			path := filepath.Join(dir, "findings.json")
			f, err := report.ReadFindings(get(t, path))
			if err != nil {
				t.Fatal(err)
			}
			edit(&f)
			writeJSON(t, path, f)
		}
	}
	oversize := filepath.Join(t.TempDir(), "objective.json")
	put(t, oversize, bytes.Repeat([]byte(" "), objectiveLimit+1))
	for _, tc := range []struct {
		name, code string
		before     string
		extra      []string
	}{
		{"swapped companion", `"file":"remediation.json"`, tamper(t, current, func(dir string) {
			put(t, filepath.Join(dir, companionName), get(t, filepath.Join(fix, companionName)))
		}), nil},
		{"digest mismatch", "digest_mismatch", tamper(t, current, appendTo("raw/projects/1/package-lock.json")), nil},
		{"tampered capture", "comparison-context", tamper(t, current, rewrite("raw/comparison-context.json", "lineage-compare-npm", "lineage-compare-xyz")), nil},
		{"unknown major", "unsupported run manifest", tamper(t, current, rewrite("raw/run.json", manifestSchema, "zazzles.audit.run/v2")), nil},
		{"truncated findings", `"file":"findings.json"`, tamper(t, current, func(dir string) {
			path := filepath.Join(dir, "findings.json")
			body := get(t, path)
			put(t, path, body[:len(body)/2])
		}), nil},
		{"symlink", `"file":"findings.json"`, tamper(t, current, func(dir string) {
			path := filepath.Join(dir, "findings.json")
			moved := filepath.Join(filepath.Dir(dir), "outside.json")
			put(t, moved, get(t, path))
			if err := os.Remove(path); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(moved, path); err != nil {
				t.Fatal(err)
			}
		}), nil},
		{"duplicate identity", "invalid", tamper(t, findingsOnly, findingsOnlyWith(func(f *model.Findings) {
			f.Projects = append(f.Projects, f.Projects[0])
		})), nil},
		// The findings reader itself refuses a project directory outside the target.
		{"unsafe path", "invalid", tamper(t, findingsOnly, findingsOnlyWith(func(f *model.Findings) {
			f.Projects[0].Dir = "../outside"
		})), nil},
		{"oversize objective", "objective_limit", current, []string{"--objective", oversize}},
		// Without enrichment run.json records no findings digest; replay from the raw evidence
		// still exposes a findings.json edited to claim an upgraded version.
		{"edited findings without digest", "does not match the findings derived", tamper(t, current, findingsOnlyWith(func(f *model.Findings) {
			f.Projects[0].Libraries[0].Version = "1.1.0"
		})), nil},
		{"invented member without digest", "does not match the findings derived", tamper(t, current, findingsOnlyWith(func(f *model.Findings) {
			f.Projects[0].Workspaces = append(f.Projects[0].Workspaces, "apps/invented")
		})), nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, order := range [][2]string{{tc.before, current}, {current, tc.before}} {
				if tc.extra != nil && order[0] != tc.before {
					continue
				}
				got := invoke(ownEnv(t, testEnv()), compareArgs(order[0], order[1], tc.extra...)...)
				if got.code != 3 || got.stdout != "" || got.stderr == "" || len(got.stderr) > 4096 || !strings.Contains(got.stderr, tc.code) {
					t.Errorf("exit %d stdout %q stderr %q", got.code, got.stdout, got.stderr)
				}
			}
		})
	}
}

// TestCompareReviewerGoldens freezes the full comparison stream of three reviewer cases: an exact
// Node copy clear, a Composer record clear and an inconclusive same-version feed omission. The
// goldens are regenerated with -update and hold no host path.
func TestCompareReviewerGoldens(t *testing.T) {
	parallel(t)
	fakeTools(t, "npm", "pnpm")
	base := auditFixture(t, "npm/base", "npm")
	check := func(name, before, after string) {
		t.Helper()
		got := expect(t, 0, testEnv(), compareArgs(before, after, "--format", "jsonl")...).stdout
		for _, leak := range []string{os.TempDir(), "/Users/", "/home/", "/var/folders/"} {
			if strings.Contains(got, leak) {
				t.Fatalf("%s holds a host path", name)
			}
		}
		golden := filepath.Join("../testdata/compare/golden", name+".jsonl")
		if *update {
			put(t, golden, []byte(got))
		}
		if got != string(get(t, golden)) {
			t.Fatalf("%s differs from %s", name, golden)
		}
	}
	check("node-exact-clear", base, auditFixture(t, "npm/fix-one", "npm"))
	check("node-feed-omission", base, auditFixture(t, "npm/feed-drop", "npm"))
	check("composer-record-clear", composerBundle(t, "before", 1, 1, false), composerBundle(t, "after", 1, 0, false))
}

// builtAudit holds the audit command built once per test binary for the tests that run it as
// its own process. runIsolated removes its directory.
var builtAudit struct {
	once sync.Once
	dir  string
	bin  string
	err  error
}

// auditBinary returns the built audit command, building it on first use.
func auditBinary(t *testing.T) string {
	t.Helper()
	builtAudit.once.Do(func() {
		dir, err := os.MkdirTemp("", "zazzles-audit-bin-")
		if err != nil {
			builtAudit.err = err
			return
		}
		builtAudit.dir = dir
		bin := filepath.Join(dir, "audit")
		if out, err := exec.Command("go", "build", "-o", bin, "../cmd/audit").CombinedOutput(); err != nil {
			builtAudit.err = fmt.Errorf("build: %v\n%s", err, out)
			return
		}
		builtAudit.bin = bin
	})
	if builtAudit.err != nil {
		t.Fatal(builtAudit.err)
	}
	return builtAudit.bin
}

// TestCompareBuiltCommand drives one positive and each exit through the built binary, not the
// in-process entry point: 0 for a computed result, 2 for usage, 3 for tampered input.
func TestCompareBuiltCommand(t *testing.T) {
	parallel(t)
	bin := auditBinary(t)
	fakeTools(t, "npm", "pnpm")
	base, fix := auditFixture(t, "npm/base", "npm"), auditFixture(t, "npm/fix-one", "npm")
	tampered := filepath.Join(t.TempDir(), "bundle")
	copyTree(t, fix, tampered)
	path := filepath.Join(tampered, "raw", "projects", "1", "package-lock.json")
	put(t, path, append(get(t, path), ' '))
	for _, tc := range []struct {
		name string
		args []string
		exit int
	}{
		{"computed", compareArgs(base, fix), 0},
		{"usage", compareArgs(base, fix, "--format", "xml"), 2},
		{"tampered", compareArgs(base, tampered), 3},
	} {
		cmd := exec.Command(bin, tc.args...)
		cmd.Env = testVarsOf(t).Environ()
		var stdout, stderr bytes.Buffer
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		err := cmd.Run()
		code := 0
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			code = exit.ExitCode()
		} else if err != nil {
			t.Fatal(err)
		}
		if code != tc.exit || (code == 0) != (stdout.Len() > 0) || (code != 0) != (stderr.Len() > 0) {
			t.Errorf("%s: exit %d stdout %d bytes stderr %q", tc.name, code, stdout.Len(), stderr.String())
		}
	}
}
