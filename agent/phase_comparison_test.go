package agent

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestPhaseEffectComparison(t *testing.T) {
	mustState(t, leadSkill, "guides/phase-writing.md", "met_in_compared_state", "objective_result.regressions", "comparison_id", "+before_predicate", "actual parent")
	mustState(t, leadSkill, "templates/plan-phase.md", "--objective", "comparison_id")
	phases, _ := filepath.Glob("testdata/plan-example/plan/phases/0[1-5]-*.md")
	for _, p := range phases {
		verify := section(examplePhase(t, filepath.Base(p)), "## Verify")
		for _, key := range []string{" compare --before ", "--objective", "comparison_id", "met_in_compared_state"} {
			if !strings.Contains(verify, key) {
				t.Errorf("%s missing %s", p, key)
			}
		}
	}
}

func TestComparisonHolds(t *testing.T) {
	mustState(t, leadSkill, "guides/phase-writing.md", "Not verified", "--format jsonl", "--row", "ambiguous_lineage", "ambiguous_replacement", "binding_conflict", "environment_unobserved", "severity_unknown", "detector_version_changed", "prerelease_successor", "predicate_changed", "feed_omission_same_version", "binding_unbound", "counts.advisory_transitions.whole.inconclusive")
}

func TestMemberLockfileLedgerLine(t *testing.T) {
	mustState(t, leadSkill, "process/03-plan.md", "member_lockfile_unaudited", "left open", "zero copies")
}

func TestNoHandComparison(t *testing.T) {
	for _, file := range []string{"../.zazz/specifications/agent/contract.md", assetRoot + "/" + leadSkill + "/process/06-verify.md"} {
		b, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(b), "Not verified: audit compare unavailable") || strings.Contains(string(b), "compares advisory IDs and aliases by hand") {
			t.Errorf("%s lacks fallback", file)
		}
	}
}

func TestCaptureContextEverywhere(t *testing.T) {
	const file = "plan/phases/02-refresh-set.md"
	const flag = "--comparison-context .zazzles/ephemeral/2026-12-09-1/comparison-context.json"
	for _, tc := range []struct{ name, mutation string }{
		{"missing", ""}, {"second", "--comparison-context .zazzles/ephemeral/2026-12-09-1/comparison-context.json && audit run --target ."},
		{"continuation", "\\\n --target ."}, {"wrong", "--comparison-context another.json"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := copyExample(t)
			edit(t, dir, file, replaceOnce(flag, tc.mutation))
			if out, code := lintRun(t, dir); code == 0 || !strings.Contains(out, "context-flag") {
				t.Errorf("exit %d: %s", code, out)
			}
		})
	}
}

func TestPlanLintPhaseObjective(t *testing.T) {
	for _, tc := range []string{"missing-file", "wrong-phase", "no-command"} {
		t.Run(tc, func(t *testing.T) {
			dir := copyExample(t)
			const file = "plan/phases/02-refresh-set.md"
			switch tc {
			case "missing-file":
				if err := os.Remove(filepath.Join(dir, "plan/phases/02-objective.json")); err != nil {
					t.Fatal(err)
				}
			case "wrong-phase":
				edit(t, dir, file, func(s string) string { return strings.ReplaceAll(s, "02-objective.json", "01-objective.json") })
			case "no-command":
				edit(t, dir, file, replaceOnce(" compare --before ", " query --before "))
			}
			if out, code := lintRun(t, dir); code == 0 || !strings.Contains(out, "effect-check") {
				t.Errorf("exit %d: %s", code, out)
			}
		})
	}
}

// Exercise the consumer across the public process boundary with the shipped offline detector.
func TestPhaseComparisonCLI(t *testing.T) {
	binary := os.Getenv("ZAZZLES_AUDIT_BIN")
	if binary == "" {
		t.Skip("set ZAZZLES_AUDIT_BIN to a built Audit CLI")
	}
	scratch := t.TempDir()
	if err := os.Mkdir(filepath.Join(scratch, "bin"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(scratch, "bin/npm-cli.js"), nil, 0644); err != nil {
		t.Fatal(err)
	}
	fake, err := os.ReadFile("../audit/testdata/fake-tools/tool.sh")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(scratch, "npm"), fake, 0755); err != nil {
		t.Fatal(err)
	}
	run := func(code int, args ...string) []byte {
		t.Helper()
		cmd := exec.Command(binary, args...)
		cmd.Env = []string{"PATH=" + scratch, "HOME=" + scratch, "FAKE_LOG=" + filepath.Join(scratch, "argv")}
		out, err := cmd.Output()
		if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != code {
			t.Fatalf("%v: %v %s", args, err, out)
		}
		return out
	}
	bundles := map[string]string{}
	for _, name := range []string{"base", "fix-one", "feed-drop"} {
		target := filepath.Join(scratch, "target-"+name)
		if err := os.CopyFS(target, os.DirFS("../audit/testdata/compare/npm/"+name)); err != nil {
			t.Fatal(err)
		}
		bundles[name] = filepath.Join(scratch, name)
		run(0, "run", "--offline", "--no-input", "--target", target, "--out", bundles[name], "--comparison-context", "testdata/plan-example/evidence/comparison-context.json")
	}
	type summary struct {
		BeforeID  string `json:"before_id"`
		Objective struct {
			Result      string
			Regressions int
		} `json:"objective_result"`
		Counts struct {
			Transitions struct {
				Whole struct{ Cleared, Inconclusive int }
			} `json:"advisory_transitions"`
		}
	}
	compare := func(after string, extra ...string) summary {
		t.Helper()
		var s summary
		if err := json.Unmarshal(run(0, append([]string{"compare", "--before", bundles["base"], "--after", bundles[after]}, extra...)...), &s); err != nil {
			t.Fatal(err)
		}
		return s
	}
	var obj map[string]any
	data, err := os.ReadFile("testdata/plan-example/plan/phases/01-objective.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &obj); err != nil {
		t.Fatal(err)
	}
	// The independent key is the nested a > vuln copy of the lower fixture.
	obj["before_id"] = compare("base").BeforeID
	obj["targets"] = []map[string]string{{"ecosystem": "npm", "dir": ".", "unit": "copy", "id": "c-b28e7c700a", "advisory": "GHSA-aaaa-aaaa-aaaa"}}
	data, err = json.Marshal(obj)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(scratch, "objective.json")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		after, result        string
		clear, regress, hold int
	}{
		{"base", "open", 0, 0, 0}, {"fix-one", "met_in_compared_state", 1, 1, 0}, {"feed-drop", "inconclusive", 0, 0, 2},
	} {
		s := compare(tc.after, "--objective", path)
		if s.Objective.Result != tc.result || s.Objective.Regressions != tc.regress || s.Counts.Transitions.Whole.Cleared != tc.clear || s.Counts.Transitions.Whole.Inconclusive != tc.hold {
			t.Errorf("%s: %+v", tc.after, s)
		}
	}
	run(2, "compare", "--before", bundles["fix-one"], "--after", bundles["base"], "--objective", path)
}

func TestPhaseNoClearLint(t *testing.T) {
	dir := copyExample(t)
	edit(t, dir, "plan.md", replaceOnce("| dependency | 2 | 01 |", "| dependency | 2 | left open |"))
	edit(t, dir, "plan/phases/01-removals.md", func(s string) string {
		s = strings.Replace(s, "## Verify\n", "## Verify\n\nNo objective: removal promises no advisory clear.\n", 1)
		var lines []string
		for _, line := range strings.Split(s, "\n") {
			switch {
			case strings.HasPrefix(line, "| Bind objective"), strings.HasPrefix(line, "| Decide objective"):
				continue
			case strings.HasPrefix(line, "| Effect objective"):
				start := strings.Index(line, " --objective ")
				end := strings.Index(line, " --format summary")
				if start < 0 || end < start {
					t.Fatal("expected a bounded comparison in the example")
				}
				line = line[:start] + line[end:]
			}
			lines = append(lines, line)
		}
		return strings.Join(lines, "\n")
	})
	if out, code := lintRun(t, dir); code != 0 {
		t.Fatalf("no-clear phase: %s", out)
	}
	edit(t, dir, "plan/phases/01-removals.md", replaceOnce("No objective:", "Omitted:"))
	if out, code := lintRun(t, dir); code == 0 || !strings.Contains(out, "effect-check") {
		t.Fatalf("missing no-clear reason: %d %s", code, out)
	}
}

func TestReviewedPhaseExecution(t *testing.T) {
	for _, file := range []string{"01-removals.md", "02-refresh-set.md", "03-bumps.md", "04-marked-major.md", "05-overrides.md"} {
		text := examplePhase(t, file)
		pre := section(text, "### Step 1: Check the preconditions")
		if !strings.Contains(pre, "bind-objective.sh") {
			t.Errorf("%s binds after changing parent", file)
		}
		cut := section(text, "## Checkpoint")
		start := strings.Index(cut, "git switch -c")
		end := strings.Index(cut[start:], "\ngit switch zazzles")
		if end < 0 {
			t.Fatal("missing return from cut")
		}
		branch := cut[start : start+end]
		for _, token := range []string{"bind-objective.sh", "check-effect.sh", "--comparison-context", "--objective", "cut-attempt-1"} {
			if !strings.Contains(branch, token) {
				t.Errorf("%s cut omits %s", file, token)
			}
		}
	}
	for _, token := range []string{"06-objective.json", "06-threshold.json", "npm audit --json", "--omit=dev"} {
		if !strings.Contains(examplePhase(t, "06-final-verification.md"), token) {
			t.Errorf("final example omits %s", token)
		}
	}
}

func TestObjectiveSubstitution(t *testing.T) {
	const phase = "plan/phases/02-refresh-set.md"
	for _, test := range []string{"same-name", "alter-targets"} {
		t.Run(test, func(t *testing.T) {
			dir := copyExample(t)
			if test == "same-name" {
				edit(t, dir, phase, func(s string) string {
					return regexp.MustCompile(`--objective [^ ]*/02-objective.json`).ReplaceAllString(s, "--objective /missing/phases/02-objective.json")
				})
			} else {
				edit(t, dir, "plan/phases/02-objective.json", replaceOnce("c-", "c-substituted-"))
			}
			if out, code := lintRun(t, dir); code == 0 || !strings.Contains(out, "effect-check") {
				t.Errorf("exit %d: %s", code, out)
			}
		})
	}
}

func TestPlanLintNativeOnlyContext(t *testing.T) {
	dir := copyExample(t)
	const unavailable = "Not verified: audit compare unavailable"
	files, _ := filepath.Glob(filepath.Join(dir, "plan/phases/*.md"))
	for _, p := range append(files, filepath.Join(dir, "plan.md")) {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		var kept []string
		for _, line := range strings.Split(string(b), "\n") {
			if strings.HasPrefix(line, "| Comparison context |") {
				line = "| Comparison context | " + unavailable + " |"
			}
			if strings.TrimSpace(line) == "## Verify" {
				line += "\n\n" + unavailable
			}
			if strings.Contains(line, "| dependency |") || strings.Contains(line, "| set |") {
				line = regexp.MustCompile(`\| 0[1-5] \|$`).ReplaceAllString(line, "| left open |")
			}
			if strings.Contains(line, "run --comparison-context") {
				continue
			}
			kept = append(kept, line)
		}
		if err := os.WriteFile(p, []byte(strings.Join(kept, "\n")), 0644); err != nil {
			t.Fatal(err)
		}
	}
	out, nativeExit := lintRun(t, dir)
	if nativeExit != 0 {
		t.Fatal(out)
	}
	edit(t, dir, "plan.md", replaceOnce("## Run\n", "## Run\n\naudit run --target .\n"))
	if out, code := lintRun(t, dir); code == 0 || !strings.Contains(out, "context-flag") {
		t.Fatalf("unbound capture: %s", out)
	}
}
