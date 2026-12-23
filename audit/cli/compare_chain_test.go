package cli

import (
	"bytes"
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/compare"
	"github.com/zazzcode/zazzles/audit/internal/evidence"
	"github.com/zazzcode/zazzles/audit/internal/schema"
)

// The answer keys of these tests are the "Chain answer keys" table of
// audit/testdata/compare/README.md, written by hand before any --parent output existed.

// chainEvidence runs audit compare --parent --format evidence, validates the document against
// the published schema, decodes it strictly and returns each comparison's raw bytes.
func chainEvidence(t *testing.T, before, parent, after string, extra ...string) (evidence.ComparisonEvidence, []json.RawMessage) {
	t.Helper()
	got := expect(t, 0, testEnv(), compareArgs(before, after, append([]string{"--parent", parent, "--format", "evidence"}, extra...)...)...)
	if err := schema.Validate(schema.ComparisonEvidence, []byte(got.stdout), schema.Current); err != nil {
		t.Fatalf("chain does not match its schema: %v", err)
	}
	var e evidence.ComparisonEvidence
	dec := json.NewDecoder(strings.NewReader(got.stdout))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&e); err != nil {
		t.Fatalf("decode chain: %v", err)
	}
	var raw struct {
		Comparisons []json.RawMessage `json:"comparisons"`
	}
	if err := json.Unmarshal([]byte(got.stdout), &raw); err != nil {
		t.Fatal(err)
	}
	var roles []string
	for _, v := range e.Comparisons {
		roles = append(roles, v.Role)
	}
	if e.Kind != "chain" || !slices.Equal(roles, []string{"parent_step", "immediate", "full_stack"}) || len(raw.Comparisons) != 3 {
		t.Fatalf("chain header = %s %v", e.Kind, roles)
	}
	return e, raw.Comparisons
}

// pairComparison is the raw comparison object of a standalone pair invocation.
func pairComparison(t *testing.T, before, after string, extra ...string) json.RawMessage {
	t.Helper()
	_, out := compareEvidence(t, before, after, extra...)
	var raw struct {
		Comparisons []json.RawMessage `json:"comparisons"`
	}
	if err := json.Unmarshal([]byte(out), &raw); err != nil {
		t.Fatal(err)
	}
	return raw.Comparisons[0]
}

func unitResults(v evidence.ComparisonView) map[string]string {
	out := map[string]string{}
	for _, u := range v.Units {
		out[u.BeforeUnit.Name] = u.UnitResult
	}
	return out
}

func trackStatuses(v evidence.ComparisonView) map[string]string {
	out := map[string]string{}
	for _, a := range v.Tracking.Advisories {
		out[a.IDs[0]] = a.Status + " " + strengthText(a.Strength)
	}
	return out
}

func chainObjective(t *testing.T, beforeID string) string {
	t.Helper()
	return writeJSON(t, filepath.Join(t.TempDir(), "objective.json"), map[string]any{"schema": compare.ObjectiveSchema, "kind": "all",
		"before_id": beforeID, "scope": "all", "projects": []map[string]any{{"dir": ".", "ecosystem": "npm", "members": []string{"."}}}})
}

func TestComparisonEvidenceChain(t *testing.T) {
	parallel(t)
	fakeTools(t, "npm", "pnpm")
	before := auditFixture(t, "npm/evidence-chain/before", "npm")
	parent := auditFixture(t, "npm/evidence-chain/parent", "npm")
	after := auditFixture(t, "npm/evidence-chain/after", "npm")
	e, raw := chainEvidence(t, before, parent, after)
	step, immediate, full := e.Comparisons[0], e.Comparisons[1], e.Comparisons[2]
	const p, r = "GHSA-pppp-pppp-pppp", "GHSA-rrrr-rrrr-rrrr"

	t.Run("each role is its own comparison", func(t *testing.T) {
		for i, pair := range [][2]string{{before, parent}, {parent, after}, {before, after}} {
			want := pairComparison(t, pair[0], pair[1])
			want = bytes.Replace(want, []byte(`{"role":"pair"`), []byte(`{"role":"`+e.Comparisons[i].Role+`"`), 1)
			if !bytes.Equal(raw[i], want) {
				t.Errorf("%s differs from its standalone pair:\n%s\n%s", e.Comparisons[i].Role, truncateText(string(raw[i]), 300), truncateText(string(want), 300))
			}
		}
	})
	t.Run("parent step", func(t *testing.T) {
		w := step.Associations.Whole
		if w.Cleared != 2 || w.Remaining != 0 || w.New != 0 || w.Inconclusive != 0 || step.BasisCounts.Counts["+before_predicate"] != 2 {
			t.Errorf("parent step = %+v %v", w, step.BasisCounts.Counts)
		}
		checkClaim(t, step, "partial", "before_predicate_clears", "live_feed_basis")
		if got := unitResults(step); len(got) != 2 || got["p"] != "fully_cleared" || got["r"] != "fully_cleared" {
			t.Errorf("units = %v", got)
		}
		if got := trackStatuses(step); len(got) != 2 || got[p] != "remediated live_feed_range" || got[r] != "remediated live_feed_range" {
			t.Errorf("tracking = %v", got)
		}
	})
	t.Run("an immediate step from a clean parent", func(t *testing.T) {
		checkClaim(t, immediate, "no_baseline_association")
		if w := immediate.Associations.Whole; w.New != 1 || w.Cleared != 0 || len(immediate.Units) != 0 {
			t.Errorf("immediate = %+v, %d units", w, len(immediate.Units))
		}
		if got := trackStatuses(immediate); len(got) != 1 || got[p] != "new " {
			t.Errorf("tracking = %v", got)
		}
	})
	t.Run("the full stack keeps the baseline's outcome", func(t *testing.T) {
		if w := full.Associations.Whole; w.Cleared != 1 || w.Remaining != 1 || w.New != 0 {
			t.Errorf("full stack = %+v", w)
		}
		checkClaim(t, full, "partial", "before_predicate_clears", "live_feed_basis", "remaining_transitions")
		if got := unitResults(full); got["p"] != "unchanged_affected" || got["r"] != "fully_cleared" {
			t.Errorf("units = %v", got)
		}
		if got := trackStatuses(full); got[p] != "open " || got[r] != "remediated live_feed_range" {
			t.Errorf("tracking = %v", got)
		}
	})
	t.Run("no sum across comparisons", func(t *testing.T) {
		if step.Associations.Whole.Cleared+immediate.Associations.Whole.Cleared == full.Associations.Whole.Cleared {
			t.Error("the key no longer separates the steps from the full stack")
		}
	})
	t.Run("an objective applies to the full stack", func(t *testing.T) {
		objective := chainObjective(t, decodeSummary(t, expect(t, 0, testEnv(), compareArgs(before, after)...).stdout).BeforeID)
		o, raw := chainEvidence(t, before, parent, after, "--objective", objective)
		for _, v := range o.Comparisons[:2] {
			if v.Associations.Selected != nil || v.Associations.SelectedReason == nil || *v.Associations.SelectedReason != "descriptive" {
				t.Errorf("%s is not descriptive: %+v", v.Role, v.Associations)
			}
		}
		f := o.Comparisons[2].Associations
		if f.Selected == nil || f.Whole != full.Associations.Whole {
			t.Errorf("full stack with an objective: whole %+v selected %+v", f.Whole, f.Selected)
		}
		want := bytes.Replace(pairComparison(t, before, after, "--objective", objective), []byte(`{"role":"pair"`), []byte(`{"role":"full_stack"`), 1)
		if !bytes.Equal(raw[2], want) {
			t.Error("the full stack with an objective differs from its standalone pair")
		}
	})
	t.Run("lookup reports every role", func(t *testing.T) {
		got := expect(t, 0, testEnv(), compareArgs(before, after, "--parent", parent, "--format", "evidence", "--advisory", p)...)
		if err := schema.Validate(schema.ComparisonEvidence, []byte(got.stdout), schema.Current); err != nil {
			t.Fatalf("lookup does not match its schema: %v", err)
		}
		var l evidence.TrackingLookup
		if err := json.Unmarshal([]byte(got.stdout), &l); err != nil {
			t.Fatal(err)
		}
		var statuses []string
		for _, c := range l.Comparisons {
			for _, a := range c.Advisories {
				statuses = append(statuses, c.Role+" "+a.Status)
			}
		}
		if !slices.Equal(statuses, []string{"parent_step remediated", "immediate new", "full_stack open"}) {
			t.Errorf("lookup = %v", statuses)
		}
		if c := l.Comparisons[1]; len(c.Units) != 0 || len(c.Rows) != 1 || c.Claim.Value != "no_baseline_association" {
			t.Errorf("immediate lookup = %+v", c)
		}
		// R is tracked by two roles only; a role without a match is still listed.
		got = expect(t, 0, testEnv(), compareArgs(before, after, "--parent", parent, "--format", "evidence", "--advisory", r)...)
		if err := json.Unmarshal([]byte(got.stdout), &l); err != nil || len(l.Comparisons) != 3 || len(l.Comparisons[1].Advisories) != 0 {
			t.Errorf("R lookup = %v %+v", err, l.Comparisons)
		}
		miss := expect(t, 2, testEnv(), compareArgs(before, after, "--parent", parent, "--format", "evidence", "--advisory", "GHSA-9999-9999-9999")...)
		if miss.stdout != "" || !strings.Contains(miss.stderr, `"unknown_advisory"`) {
			t.Errorf("no role matches: stdout %q stderr %q", miss.stdout, miss.stderr)
		}
	})
	t.Run("usage and invalid parent", func(t *testing.T) {
		for _, args := range [][]string{{}, {"--format", "summary"}, {"--format", "jsonl"}, {"--row", "r-x"}} {
			got := expect(t, 2, testEnv(), compareArgs(before, after, append([]string{"--parent", parent}, args...)...)...)
			if got.stdout != "" || !strings.Contains(got.stderr, `"usage"`) {
				t.Errorf("--parent %v: stdout %q stderr %q", args, got.stdout, got.stderr)
			}
		}
		for _, format := range []string{"evidence", "html"} {
			got := expect(t, 3, testEnv(), compareArgs(before, after, "--parent", t.TempDir(), "--format", format)...)
			if got.stdout != "" || !strings.Contains(got.stderr, `"side":"parent"`) {
				t.Errorf("invalid parent (%s): stdout %q stderr %q", format, got.stdout, got.stderr)
			}
		}
	})
}

// TestComparisonChainRuntimeStep: the chain old PHP → new PHP with the same lock → new PHP with
// the fix clears the whole stack on its two steps, while the pair alone stays undecided.
func TestComparisonChainRuntimeStep(t *testing.T) {
	parallel(t)
	fakeTools(t)
	before := composerBundle(t, "before", 1, 1, true)
	parent := composerBundleOn(t, "before", ">=8.4", 1, 1, true)
	after := composerBundleOn(t, "after", ">=8.4", 1, 0, true)
	e, raw := chainEvidence(t, before, parent, after)
	full := e.Comparisons[2]
	if w := full.Associations.Whole; w.Cleared != 1 || w.Remaining != 1 || w.New != 0 || w.Inconclusive != 0 || full.BasisCounts.Counts["+before_predicate"] != 1 {
		t.Errorf("full stack = %+v %v", w, full.BasisCounts.Counts)
	}
	if !bytes.Contains(raw[2], []byte(`"replacement+runtime_steps+before_predicate"`)) {
		t.Error("the full stack does not name the two steps as the basis of its clear")
	}
	pair, out := compareEvidence(t, before, after)
	if w := pair.Comparisons[0].Associations.Whole; w.Cleared != 0 || w.Inconclusive != 1 || !strings.Contains(out, `"environment_changed"`) {
		t.Errorf("pair without the parent = %+v", w)
	}
	// Without the version change in the last step nothing is cleared.
	e, _ = chainEvidence(t, before, parent, composerBundleOn(t, "before", ">=8.4", 1, 1, true))
	if w := e.Comparisons[2].Associations.Whole; w.Cleared != 0 || w.Remaining != 2 {
		t.Errorf("unchanged packages = %+v", w)
	}
	// Another package version in the middle state: the document and the page say why it stays undecided.
	changed := composerBundleOn(t, "after", ">=8.4", 1, 0, true)
	e, _ = chainEvidence(t, before, changed, after)
	full = e.Comparisons[2]
	if w := full.Associations.Whole; w.Cleared != 0 || w.Inconclusive != 1 {
		t.Errorf("another version in the middle = %+v", w)
	}
	if !slices.ContainsFunc(full.Inconclusive, func(g evidence.InconclusiveGroup) bool { return g.Reason == "first_step_packages_changed" }) {
		t.Errorf("the evidence does not name the changed packages: %+v", full.Inconclusive)
	}
	page := expect(t, 0, testEnv(), compareArgs(before, after, "--parent", changed, "--format", "html")...).stdout
	if !strings.Contains(page, `data-inconclusive="first_step_packages_changed"`) {
		t.Error("the page does not name the changed packages")
	}
}

// TestComparisonChainRuntimeStepBranch: a package locked on a branch keeps its version when the
// branch moves, so its commit tells whether the first step changed it. A production audit is complete
// also with dev-main among the development packages.
func TestComparisonChainRuntimeStepBranch(t *testing.T) {
	parallel(t)
	fakeTools(t)
	branch := func(version, field, commit string) string {
		return `{"name":"acme/branch","version":"` + version + `","` + field + `":{"type":"git","reference":"` + strings.Repeat(commit, 40) + `"}}`
	}
	for _, tc := range []struct {
		name, scope, version, field, middle string
		cleared                             int
	}{
		{"the same commit", "all", "2.x-dev", "source", "a", 1},
		{"another commit", "all", "2.x-dev", "source", "b", 0},
		{"another commit of an archive", "all", "2.x-dev", "dist", "b", 0},
		{"the same commit of a named branch", "prod", "dev-main", "source", "a", 1},
		{"another commit of a named branch", "prod", "dev-main", "source", "b", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before := composerBundleIn(t, tc.scope, "before", "", 1, 1, true, branch(tc.version, tc.field, "a"))
			parent := composerBundleIn(t, tc.scope, "before", ">=8.4", 1, 1, true, branch(tc.version, tc.field, tc.middle))
			after := composerBundleIn(t, tc.scope, "after", ">=8.4", 1, 0, true, branch(tc.version, tc.field, tc.middle))
			e, _ := chainEvidence(t, before, parent, after)
			full := e.Comparisons[2]
			changed := slices.ContainsFunc(full.Inconclusive, func(g evidence.InconclusiveGroup) bool { return g.Reason == "first_step_packages_changed" })
			if w := full.Associations.Whole; w.Cleared != tc.cleared || w.Inconclusive != 1-tc.cleared || changed != (tc.cleared == 0) {
				t.Errorf("full stack = %+v %+v, want %d cleared", w, full.Inconclusive, tc.cleared)
			}
		})
	}
}

// TestComparisonChainRuntimeStepDiscovery: a state whose search for projects missed a part keeps
// the clear when the run names that part, and the comparison says so. When it cannot name the part,
// the row stays undecided.
func TestComparisonChainRuntimeStepDiscovery(t *testing.T) {
	parallel(t)
	fakeTools(t)
	memberLock := func(target string) {
		put(t, filepath.Join(target, "package.json"), []byte(`{"name":"web","private":true,"workspaces":["web"]}`))
		put(t, filepath.Join(target, "package-lock.json"), []byte(`{"name":"web","lockfileVersion":3,"packages":{}}`))
		put(t, filepath.Join(target, "web", "package.json"), []byte(`{"name":"member"}`))
		put(t, filepath.Join(target, "web", "package-lock.json"), []byte(`{"name":"member","lockfileVersion":3,"packages":{}}`))
	}
	unreadable := func(target string) {
		dir := filepath.Join(target, "closed")
		if err := os.Mkdir(dir, 0); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
		if _, err := os.ReadDir(dir); err == nil {
			t.Skip("this user can read every directory")
		}
	}
	var whole func(string)
	bundle := func(t *testing.T, side, php string, prodExit int, edit func(string)) string {
		if edit == nil {
			return composerBundleIn(t, "all", side, php, 1, prodExit, true)
		}
		return composerBundleEdited(t, "all", side, php, 1, prodExit, true, 3, edit)
	}
	for _, tc := range []struct {
		name                  string
		before, parent, after func(string)
		cleared               int
	}{
		{"named in the middle", whole, memberLock, whole, 1},
		{"not named in the baseline", unreadable, whole, whole, 0},
		{"not named in the middle", whole, unreadable, whole, 0},
		{"not named in the final state", whole, whole, unreadable, 0},
		{"one part named and one not", whole, func(target string) { memberLock(target); unreadable(target) }, whole, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before := bundle(t, "before", "", 1, tc.before)
			parent := bundle(t, "before", ">=8.4", 1, tc.parent)
			after := bundle(t, "after", ">=8.4", 0, tc.after)
			e, _ := chainEvidence(t, before, parent, after)
			full := e.Comparisons[2]
			named := slices.ContainsFunc(full.Inconclusive, func(g evidence.InconclusiveGroup) bool { return g.Reason == "discovery_incomplete" })
			if w := full.Associations.Whole; w.Cleared != tc.cleared || w.Inconclusive != 1-tc.cleared || named != (tc.cleared == 0) {
				t.Errorf("full stack = %+v %+v, want %d cleared", w, full.Inconclusive, tc.cleared)
			}
			if tc.cleared == 1 && (full.Status == "comparable" || !slices.Contains(full.StatusReasons, "discovery_incomplete")) {
				t.Errorf("status %s %v does not name the limit", full.Status, full.StatusReasons)
			}
		})
	}
}

// TestComparisonChainRuntimeStepDiscoveryEdited: findings.json without a recorded digest cannot hide
// or rename the part that discovery missed, because run.json still records it.
func TestComparisonChainRuntimeStepDiscoveryEdited(t *testing.T) {
	parallel(t)
	fakeTools(t)
	before := composerBundleOn(t, "before", "", 1, 1, true)
	after := composerBundleOn(t, "after", ">=8.4", 1, 0, true)
	for _, tc := range []struct {
		name string
		edit func(map[string]any)
	}{
		{"flag removed", func(f map[string]any) { delete(f, "discovery_incomplete") }},
		{"limit replaced", func(f map[string]any) { f["limits"] = []string{"web (npm): workspace discovery incomplete"} }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			parent := composerBundleEdited(t, "all", "before", ">=8.4", 1, 1, true, 3, func(target string) {
				dir := filepath.Join(target, "closed")
				if err := os.Mkdir(dir, 0); err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
				if _, err := os.ReadDir(dir); err == nil {
					t.Skip("this user can read every directory")
				}
			})
			name := filepath.Join(parent, "findings.json")
			var f map[string]any
			if err := json.Unmarshal(get(t, name), &f); err != nil {
				t.Fatal(err)
			}
			tc.edit(f)
			data, err := json.Marshal(f)
			if err != nil {
				t.Fatal(err)
			}
			put(t, name, data)
			got := expect(t, 3, testEnv(), compareArgs(before, after, "--parent", parent, "--format", "evidence")...)
			if !strings.Contains(got.stdout+got.stderr, "does not match the findings derived from the raw evidence") {
				t.Errorf("edited findings: %s%s", got.stdout, got.stderr)
			}
		})
	}
}

// pythonBundle audits requirements pins with a fake pip-audit whose interpreter is a virtual
// environment of the given Python version, and returns the bundle.
func pythonBundle(t *testing.T, python, pins, report string) string {
	t.Helper()
	return pythonBundleWith(t, python, pins, report, nil)
}

// pythonBundleWith is pythonBundle with more arguments of the run.
func pythonBundleWith(t *testing.T, python, pins, report string, extra func(target string) []string) string {
	t.Helper()
	dir := t.TempDir()
	target, venv := filepath.Join(dir, "target"), filepath.Join(dir, "venv")
	put(t, filepath.Join(target, "requirements.txt"), []byte(pins))
	put(t, filepath.Join(venv, "pyvenv.cfg"), []byte("version = "+python+"\n"))
	interpreter := filepath.Join(venv, "bin", "python")
	if err := os.MkdirAll(filepath.Dir(interpreter), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("/bin/sh", interpreter); err != nil {
		t.Fatal(err)
	}
	pythonTool(t, "pip-audit", "2.10.1", "", []byte(report), strings.Count(report, `"id"`))
	tool := filepath.Join(getenv(t, "PATH"), "pip-audit")
	put(t, tool, bytes.Replace(get(t, tool), []byte("#!/bin/sh\n"), []byte("#!"+interpreter+"\n"), 1))
	var args []string
	if extra != nil {
		args = extra(target)
	}
	out := auditTarget(t, target, filepath.Join(dir, "bundle"), "composer", args...)
	if m := findings(t, out).Projects[0].Markers; m == nil || m.Version != python {
		t.Fatalf("captured markers %+v, want Python %s", m, python)
	}
	return out
}

// TestComparisonChainRuntimeStepPython: old Python → new Python with the same pins → new Python
// with the fix, from saved bundles.
func TestComparisonChainRuntimeStepPython(t *testing.T) {
	parallel(t)
	fakeTools(t)
	const pins, fixed = "flask==3.1.3\nrequests==2.32.3\n", "flask==3.1.3\nrequests==2.32.4\n"
	report := func(flask, requests, vulns string) string {
		return `{"dependencies":[{"name":"flask","version":"` + flask + `","vulns":[]},{"name":"requests","version":"` + requests + `","vulns":[` + vulns + `]}],"fixes":[]}`
	}
	const vuln = `{"id":"PYSEC-2026-1872","fix_versions":["2.32.4"],"aliases":["CVE-2024-47081"]}`
	before := pythonBundle(t, "3.8.20", pins, report("3.1.3", "2.32.3", vuln))
	parent := pythonBundle(t, "3.13.1", pins, report("3.1.3", "2.32.3", vuln))
	after := pythonBundle(t, "3.13.1", fixed, report("3.1.3", "2.32.4", ""))
	e, raw := chainEvidence(t, before, parent, after)
	if w := e.Comparisons[2].Associations.Whole; w.Cleared != 1 || w.Inconclusive != 0 || !bytes.Contains(raw[2], []byte(`"replacement+runtime_steps+before_predicate"`)) {
		t.Errorf("full stack = %+v", w)
	}
	pair, out := compareEvidence(t, before, after)
	if w := pair.Comparisons[0].Associations.Whole; w.Cleared != 0 || w.Inconclusive != 1 || !strings.Contains(out, `"environment_changed"`) {
		t.Errorf("pair without the parent = %+v", w)
	}
	for _, tc := range []struct{ name, parent, reason string }{
		{"another version of another package", pythonBundle(t, "3.13.1", "flask==3.1.2\nrequests==2.32.3\n", report("3.1.2", "2.32.3", vuln)), "first_step_packages_changed"},
		{"the advisory is only missing", pythonBundle(t, "3.13.1", pins, report("3.1.3", "2.32.3", "")), "first_step_advisories_changed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e, _ := chainEvidence(t, before, tc.parent, after)
			full := e.Comparisons[2]
			if w := full.Associations.Whole; w.Cleared != 0 || w.Inconclusive != 1 ||
				!slices.ContainsFunc(full.Inconclusive, func(g evidence.InconclusiveGroup) bool { return g.Reason == tc.reason }) {
				t.Errorf("full stack = %+v %+v, want undecided with %s", w, full.Inconclusive, tc.reason)
			}
		})
	}
}

// TestComparisonChainRuntimeStepObjective: an objective selects a clear that rests on the two steps
// like any other clear, and only in the full stack.
func TestComparisonChainRuntimeStepObjective(t *testing.T) {
	parallel(t)
	fakeTools(t)
	before := composerBundle(t, "before", 1, 1, true)
	parent := composerBundleOn(t, "before", ">=8.4", 1, 1, true)
	after := composerBundleOn(t, "after", ">=8.4", 1, 0, true)
	id := decodeSummary(t, expect(t, 0, testEnv(), compareArgs(before, after)...).stdout).BeforeID
	for _, tc := range []struct {
		kind, scope string
		extra       map[string]any
		want        compare.Transitions
		claim       []string
	}{
		{"all", "prod", nil, compare.Transitions{Cleared: 1}, []string{"before_predicate_clears", "live_feed_basis"}},
		{"all", "all", nil, compare.Transitions{Cleared: 1, Remaining: 1}, []string{"before_predicate_clears", "live_feed_basis", "remaining_transitions"}},
		{"bounded", "all", map[string]any{"targets": []any{map[string]any{"dir": ".", "ecosystem": "php", "unit": "record", "id": "acme/lib@1.1.0", "advisory": "PKSA-aaaa-bbbb-cccc"}}},
			compare.Transitions{Cleared: 1}, []string{"before_predicate_clears", "live_feed_basis"}},
	} {
		t.Run(tc.kind+" "+tc.scope, func(t *testing.T) {
			o := map[string]any{"schema": compare.ObjectiveSchema, "kind": tc.kind, "before_id": id, "scope": tc.scope,
				"projects": []map[string]any{{"dir": ".", "ecosystem": "php", "members": []string{"."}}}}
			maps.Copy(o, tc.extra)
			e, _ := chainEvidence(t, before, parent, after, "--objective", writeJSON(t, filepath.Join(t.TempDir(), "o.json"), o))
			full := e.Comparisons[2]
			if s := full.Associations.Selected; s == nil || *s != tc.want {
				t.Errorf("selected = %+v, want %+v", s, tc.want)
			}
			checkClaim(t, full, "partial", tc.claim...)
			if full.Claim.Scope != "objective" || e.Comparisons[0].Associations.Selected != nil || e.Comparisons[1].Associations.Selected != nil {
				t.Errorf("claim scope %s, steps %+v %+v", full.Claim.Scope, e.Comparisons[0].Associations, e.Comparisons[1].Associations)
			}
		})
	}
}
