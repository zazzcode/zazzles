package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/evidence"
	"github.com/zazzcode/zazzles/audit/internal/schema"
)

// The answer keys of these tests are the "Comparison evidence answer keys" table of
// audit/testdata/compare/README.md, written by hand before any evidence output existed.

// compareEvidence runs audit compare --format evidence, validates the object against the
// published schema and decodes it strictly.
func compareEvidence(t *testing.T, before, after string, extra ...string) (evidence.ComparisonEvidence, string) {
	t.Helper()
	got := expect(t, 0, testEnv(), compareArgs(before, after, append([]string{"--format", "evidence"}, extra...)...)...)
	if !strings.HasSuffix(got.stdout, "}\n") || strings.Count(got.stdout, "\n") != 1 {
		t.Fatalf("evidence output is not one JSON line: %q", truncateText(got.stdout, 200))
	}
	if err := schema.Validate(schema.ComparisonEvidence, []byte(got.stdout), schema.Current); err != nil {
		t.Fatalf("evidence does not match its schema: %v", err)
	}
	var e evidence.ComparisonEvidence
	dec := json.NewDecoder(strings.NewReader(got.stdout))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&e); err != nil {
		t.Fatalf("decode evidence: %v", err)
	}
	if e.Schema != evidence.ComparisonSchema || e.Kind != "pair" || len(e.Comparisons) != 1 || e.Comparisons[0].Role != evidence.RolePair {
		t.Fatalf("header = %s %s %d comparisons", e.Schema, e.Kind, len(e.Comparisons))
	}
	return e, got.stdout
}

// evidencePair audits a before and after fixture with the named contexts and returns the pair's
// one comparison.
func evidencePair(t *testing.T, before, after, beforeContext, afterContext string) evidence.ComparisonView {
	t.Helper()
	e, _ := compareEvidence(t, auditFixture(t, before, beforeContext), auditFixture(t, after, afterContext))
	return e.Comparisons[0]
}

func categoryCounts(categories map[string]evidence.Category) map[string]int {
	out := map[string]int{}
	for name, c := range categories {
		if c.Count != 0 {
			out[name] = c.Count
		}
	}
	return out
}

func equalCounts(got, want map[string]int) bool {
	if len(got) != len(want) {
		return false
	}
	for k, v := range want {
		if got[k] != v {
			return false
		}
	}
	return true
}

func examples(categories map[string]evidence.Category, name string) []string {
	return categories[name].Examples
}

func TestComparisonEvidenceGraphDelta(t *testing.T) {
	parallel(t)
	fakeTools(t, "npm", "pnpm")
	v := evidencePair(t, "npm/evidence-moves/before", "npm/evidence-moves/after", "npm", "npm")
	if len(v.GraphDelta) != 1 || v.GraphDelta[0].Project != "npm:." {
		t.Fatalf("graph delta = %+v", v.GraphDelta)
	}
	d := v.GraphDelta[0]
	if d.WholeLock == nil || d.WholeLock.Basis != "placement" {
		t.Fatalf("whole lock = %+v %v", d.WholeLock, d.WholeLockReason)
	}
	whole := d.WholeLock.Categories
	if got, want := categoryCounts(whole), map[string]int{"added": 1, "replaced": 3, "unchanged": 1, "moved": 1, "parent_changed": 1}; !equalCounts(got, want) {
		t.Errorf("whole_lock counts = %v, want %v", got, want)
	}
	for name, want := range map[string][]string{
		"added": {"node_modules/newbad"}, "replaced": {"node_modules/a", "node_modules/b", "node_modules/rep"},
		"unchanged": {"node_modules/ctl"}, "moved": {"node_modules/a/node_modules/mv -> node_modules/mv"}, "parent_changed": {"node_modules/pc"},
	} {
		if got := examples(whole, name); !slices.Equal(got, want) {
			t.Errorf("whole_lock %s = %v, want %v", name, got, want)
		}
	}
	if d.AdvisoryUnits == nil || d.AdvisoryUnits.Basis != "lineage" || d.AdvisoryUnits.Precision != "copy" {
		t.Fatalf("advisory units = %+v", d.AdvisoryUnits)
	}
	if got, want := categoryCounts(d.AdvisoryUnits.Categories), map[string]int{"added": 1, "replaced": 1}; !equalCounts(got, want) {
		t.Errorf("advisory_units counts = %v, want %v", got, want)
	}
	if v.MovementCountsUnit != "package_name" || v.MovementCounts.PackagesAdded != 1 {
		t.Errorf("movement counts = %s %+v", v.MovementCountsUnit, v.MovementCounts)
	}
	if v.BasisCounts.Counts["+before_predicate"] != 1 || v.Associations.Whole.New != 1 || v.Associations.Whole.Cleared != 1 {
		t.Errorf("basis %v associations %+v", v.BasisCounts.Counts, v.Associations)
	}
	if len(v.Units) != 1 || v.Units[0].BeforeUnit.Name != "rep" || v.Units[0].UnitResult != "fully_cleared" {
		t.Errorf("units = %+v", v.Units)
	}
	checkClaim(t, v, "partial", "before_predicate_clears", "live_feed_basis", "new_transitions")

	// fix-one: a's vuln and clean are replaced, b's vuln is unchanged.
	fix := evidencePair(t, "npm/base", "npm/fix-one", "npm", "npm")
	if got, want := categoryCounts(fix.GraphDelta[0].AdvisoryUnits.Categories), map[string]int{"replaced": 2, "unchanged": 1}; !equalCounts(got, want) {
		t.Errorf("fix-one advisory_units = %v, want %v", got, want)
	}

	// Composer record precision gives record categories.
	before := composerBundle(t, "before", 1, 1, false)
	after := composerBundle(t, "after", 1, 0, false)
	e, _ := compareEvidence(t, before, after)
	record := e.Comparisons[0].GraphDelta[0].AdvisoryUnits
	if record == nil || record.Precision != "record" {
		t.Fatalf("composer advisory units = %+v", record)
	}
	if got, want := categoryCounts(record.Categories), map[string]int{"changed": 1, "unchanged": 1}; !equalCounts(got, want) {
		t.Errorf("composer advisory_units = %v, want %v", got, want)
	}
	if _, ok := record.Categories["moved"]; ok {
		t.Error("record precision has a moved category")
	}

	// workspace-oracle: the peer whose host moves is a moved copy, never a new one.
	ws := evidencePair(t, "pnpm/workspace-oracle/before", "pnpm/workspace-oracle/after", "pnpm", "pnpm")
	if got, want := categoryCounts(ws.GraphDelta[0].AdvisoryUnits.Categories), map[string]int{"replaced": 2, "moved": 1, "unchanged": 4}; !equalCounts(got, want) {
		t.Errorf("workspace-oracle advisory_units = %v, want %v", got, want)
	}
}

func checkClaim(t *testing.T, v evidence.ComparisonView, value string, reasons ...string) {
	t.Helper()
	if reasons == nil {
		reasons = []string{}
	}
	if v.Claim.Value != value || !slices.Equal(v.Claim.Reasons, reasons) {
		t.Errorf("claim = %s %v, want %s %v", v.Claim.Value, v.Claim.Reasons, value, reasons)
	}
}

func TestComparisonEvidenceClearanceClaims(t *testing.T) {
	parallel(t)
	fakeTools(t, "npm", "pnpm")
	claims := "npm/evidence-claims/"
	t.Run("zero to zero is no baseline association", func(t *testing.T) {
		v := evidencePair(t, claims+"zero/before", claims+"zero/after", "npm", "npm")
		checkClaim(t, v, "no_baseline_association")
		if v.Claim.Statement == nil || *v.Claim.Statement != "no original association available to verify" {
			t.Errorf("statement = %v", v.Claim.Statement)
		}
		if whole := v.GraphDelta[0].WholeLock; whole == nil || whole.Categories["replaced"].Count != 1 || len(v.Units) != 0 {
			t.Errorf("movement is not listed: %+v, units %d", whole, len(v.Units))
		}
	})
	t.Run("one cleared and one inconclusive is partial", func(t *testing.T) {
		v := evidencePair(t, claims+"mixed/before", claims+"mixed/after", "npm", "npm")
		checkClaim(t, v, "partial", "before_predicate_clears", "inconclusive_transitions", "live_feed_basis", "status_partial")
		results := map[string]string{}
		for _, u := range v.Units {
			results[u.BeforeUnit.Name] = u.UnitResult
		}
		if results["p"] != "fully_cleared" || results["q"] != "inconclusive" {
			t.Errorf("unit results = %v", results)
		}
	})
	t.Run("two inconclusive and no clear is none with graph change", func(t *testing.T) {
		v := evidencePair(t, claims+"unresolved/before", claims+"unresolved/after", "npm", "npm")
		checkClaim(t, v, "none", "graph_change_only")
	})
	t.Run("a live-feed fix is partial", func(t *testing.T) {
		v := evidencePair(t, claims+"fix/before", claims+"fix/after", "npm", "npm")
		checkClaim(t, v, "partial", "before_predicate_clears", "live_feed_basis")
		if v.BasisCounts.Counts["+before_predicate"] != 1 {
			t.Errorf("basis counts = %v", v.BasisCounts.Counts)
		}
	})
	t.Run("the same fix on one frozen feed is complete", func(t *testing.T) {
		dir := t.TempDir()
		reports := func(side string) []string {
			base := "../testdata/compare/" + claims + "fix/" + side
			return []string{base + "/all.json", base + "/prod.json"}
		}
		before := auditFixture(t, claims+"fix/before", frozenContext(t, dir, "npm", "before", nil, reports("before")...))
		after := auditFixture(t, claims+"fix/after", frozenContext(t, dir, "npm", "after", nil, reports("after")...))
		e, _ := compareEvidence(t, before, after)
		v := e.Comparisons[0]
		checkClaim(t, v, "complete_for_scope")
		if v.BasisCounts.Counts["+frozen_source"] != 1 || v.Sides.Before.FeedFixture == nil || !v.Sides.After.FeedFixture.Observed {
			t.Errorf("frozen basis %v fixtures %+v %+v", v.BasisCounts.Counts, v.Sides.Before.FeedFixture, v.Sides.After.FeedFixture)
		}
	})
	t.Run("a two-sided predicate clear beside a remaining row is partial", func(t *testing.T) {
		v := evidencePair(t, claims+"common/before", claims+"common/after", "npm", "npm")
		checkClaim(t, v, "partial", "live_feed_basis", "remaining_transitions")
		if v.BasisCounts.Counts["+common_predicate"] != 1 {
			t.Errorf("basis counts = %v", v.BasisCounts.Counts)
		}
	})
}

// TestComparisonEvidenceInconclusiveFixtures checks the inconclusive groups of saved pairs; the
// full reason table is TestComparisonEvidenceInconclusiveNeeds in audit/internal/evidence.
func TestComparisonEvidenceInconclusiveFixtures(t *testing.T) {
	parallel(t)
	fakeTools(t, "npm", "pnpm")
	claims := "npm/evidence-claims/"
	for _, tc := range []struct {
		name, before, after string
		groups              map[string][2]string
	}{
		{"feed omission", "npm/base", "npm/feed-drop", map[string][2]string{
			"feed_omission_same_version": {"frozen_feed_replay", "Audit both states against one frozen feed fixture"}}},
		{"prerelease successor", claims + "unresolved/before", claims + "unresolved/after", map[string][2]string{
			"feed_omission_same_version": {"frozen_feed_replay", "Audit both states against one frozen feed fixture"},
			"prerelease_successor":       {"stable_successor_or_frozen_feed", "Choose a stable successor, or replay on a frozen feed"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := evidencePair(t, tc.before, tc.after, "npm", "npm")
			got := map[string][2]string{}
			for _, g := range v.Inconclusive {
				got[g.Reason] = [2]string{g.EvidenceNeeded, g.NextStep}
				if g.Count != len(g.RowIDs) {
					t.Errorf("%s count %d, %d row IDs", g.Reason, g.Count, len(g.RowIDs))
				}
			}
			if len(got) != len(tc.groups) {
				t.Errorf("groups = %v, want %v", got, tc.groups)
			}
			for reason, want := range tc.groups {
				if got[reason] != want {
					t.Errorf("%s = %v, want %v", reason, got[reason], want)
				}
			}
			if v.InconclusiveRowsTotal != v.Associations.Whole.Inconclusive {
				t.Errorf("rows_total %d, inconclusive transitions %d", v.InconclusiveRowsTotal, v.Associations.Whole.Inconclusive)
			}
		})
	}
}

func TestComparisonEvidenceSourceDisagreement(t *testing.T) {
	parallel(t)
	fakeTools(t, "npm", "pnpm")
	for _, tc := range []struct {
		name, beforeContext string
		recovery            string
		sides               []evidence.FrozenSide
	}{
		{"two live feeds", "npm", "preserve_both_observations", []evidence.FrozenSide{}},
		{"frozen on one side", "frozen-one-side", "replay_on_frozen_snapshot", []evidence.FrozenSide{{Side: "before",
			Fixture: "fixture-one-side", FixtureSHA256: "a0e1daad194bee320991949581d66692ffa755cbc4613766d82a3805d8b3a7bf"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := evidencePair(t, "npm/base", "npm/feed-drop", tc.beforeContext, "npm")
			sd := v.SourceDisagreement
			if !slices.Equal(sd.IdenticalLockProjects, []string{"npm:."}) {
				t.Errorf("identical lock projects = %v", sd.IdenticalLockProjects)
			}
			var units []string
			for _, r := range sd.Rows {
				units = append(units, r.Package+" "+r.BeforeClaim+">"+r.AfterClaim)
				if r.Reason != "same_lock_claims_differ" || r.Advisory != "GHSA-aaaa-aaaa-aaaa@npm/vuln" || r.RowID == nil {
					t.Errorf("row = %+v", r)
				}
			}
			if !slices.Equal(units, []string{"vuln affected>not_reported", "vuln affected>not_reported"}) {
				t.Errorf("rows = %v", units)
			}
			if sd.Recovery == nil || sd.Recovery.Value != tc.recovery || !slices.Equal(sd.Recovery.Sides, tc.sides) {
				t.Errorf("recovery = %+v", sd.Recovery)
			}
			if len(sd.SourcesDiffer) != 1 || len(sd.SourcesDiffer[0].Before.Receipts) != 2 || len(sd.SourcesDiffer[0].After.Receipts) != 2 {
				t.Errorf("sources differ = %+v", sd.SourcesDiffer)
			}
			if v.Associations.Whole.Cleared != 0 || v.BasisCounts.Counts["+frozen_source"] != 0 {
				t.Errorf("a clear was credited over identical locks: %+v", v.Associations)
			}
			checkClaim(t, v, "none")
		})
	}
}

func TestComparisonEvidencePartialRepair(t *testing.T) {
	parallel(t)
	fakeTools(t, "npm", "pnpm")
	before := auditFixture(t, "npm/evidence-partial-repair/before", "npm")
	after := auditFixture(t, "npm/evidence-partial-repair/after", "npm")
	e, out := compareEvidence(t, before, after)
	v := e.Comparisons[0]
	if len(v.Units) != 1 {
		t.Fatalf("units = %+v", v.Units)
	}
	u := v.Units[0]
	if u.UnitResult != "partially_cleared" || u.BeforeUnit.Version != "2.1.0" || len(u.AfterUnits) != 1 || u.AfterUnits[0].Version != "2.4.0" {
		t.Errorf("unit = %+v", u)
	}
	outcomes := map[string]string{}
	for _, a := range u.Advisories {
		outcomes[a.ID] = a.Outcome
		if a.SuccessorOnly || a.RowID == "" {
			t.Errorf("advisory %+v", a)
		}
	}
	if want := map[string]string{"GHSA-xxx1-xxx1-xxx1": "cleared", "GHSA-xxx2-xxx2-xxx2": "remaining", "GHSA-xxx3-xxx3-xxx3": "remaining"}; len(outcomes) != 3 ||
		outcomes["GHSA-xxx1-xxx1-xxx1"] != want["GHSA-xxx1-xxx1-xxx1"] || outcomes["GHSA-xxx2-xxx2-xxx2"] != want["GHSA-xxx2-xxx2-xxx2"] ||
		outcomes["GHSA-xxx3-xxx3-xxx3"] != want["GHSA-xxx3-xxx3-xxx3"] {
		t.Errorf("advisories = %v, want %v", outcomes, want)
	}
	if u.RuntimeFloor != nil || u.RuntimeFloorReason == nil || *u.RuntimeFloorReason != "engine_constraint_unavailable" {
		t.Errorf("runtime floor = %+v %v", u.RuntimeFloor, u.RuntimeFloorReason)
	}
	for _, side := range []evidence.SideView{v.Sides.Before, v.Sides.After} {
		var scopes []string
		for _, r := range side.Receipts {
			scopes = append(scopes, r.Scope)
		}
		if !slices.Equal(scopes, []string{"all", "prod"}) || side.Receipts[0].ResponseSHA256 == nil ||
			*side.Receipts[0].ResponseSHA256 != *side.Receipts[1].ResponseSHA256 {
			t.Errorf("receipts = %+v", side.Receipts)
		}
	}
	// Determinism and disclosure: the same bundles relocated give the same bytes, and no host
	// path enters the object.
	moved := filepath.Join(t.TempDir(), "elsewhere")
	copyTree(t, after, moved)
	if _, again := compareEvidence(t, before, moved); again != out {
		t.Error("relocated bundles changed the evidence bytes")
	}
	for _, dir := range []string{before, after, t.TempDir()} {
		if strings.Contains(out, filepath.Dir(dir)) {
			t.Errorf("evidence discloses a host path: %s", filepath.Dir(dir))
		}
	}
}

// TestComparisonEvidenceCompatibility checks, through the built binary, that the evidence and
// html formats leave every other output unchanged and keep their usage rules.
func TestComparisonEvidenceCompatibility(t *testing.T) {
	parallel(t)
	bin := filepath.Join(t.TempDir(), "audit")
	// Build before the fake tools replace PATH.
	if out, err := exec.Command("go", "build", "-o", bin, "../cmd/audit").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	fakeTools(t, "npm", "pnpm")
	base := auditFixture(t, "npm/base", "npm")
	run := func(want int, args ...string) (string, string) {
		t.Helper()
		cmd := exec.Command(bin, args...)
		cmd.Env = testVarsOf(t).Environ()
		var stdout, stderr bytes.Buffer
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		code := 0
		var exit *exec.ExitError
		if err := cmd.Run(); errors.As(err, &exit) {
			code = exit.ExitCode()
		} else if err != nil {
			t.Fatal(err)
		}
		if code != want || (code != 0) != (stdout.Len() == 0) {
			t.Errorf("audit %v: exit %d, want %d; stdout %d bytes; stderr %q", args[5:], code, want, stdout.Len(), truncateText(stderr.String(), 300))
		}
		return stdout.String(), stderr.String()
	}
	for _, tc := range []struct{ golden, after string }{{"node-exact-clear", "npm/fix-one"}, {"node-feed-omission", "npm/feed-drop"}} {
		after := auditFixture(t, tc.after, "npm")
		golden := string(get(t, filepath.Join("../testdata/compare/golden", tc.golden+".jsonl")))
		jsonl, _ := run(0, compareArgs(base, after, "--format", "jsonl")...)
		run(0, compareArgs(base, after, "--format", "evidence")...)
		run(0, compareArgs(base, after, "--format", "html")...)
		summary, _ := run(0, compareArgs(base, after)...)
		lines := strings.SplitAfter(jsonl, "\n")
		if jsonl != golden || summary != lines[0] {
			t.Errorf("%s: the jsonl or summary output differs from its golden", tc.golden)
		}
		for _, line := range lines[1 : len(lines)-1] {
			var row struct{ ID string }
			if err := json.Unmarshal([]byte(line), &row); err != nil {
				t.Fatal(err)
			}
			if got, _ := run(0, compareArgs(base, after, "--row", row.ID)...); got != line {
				t.Errorf("%s: row %s differs from its jsonl line", tc.golden, row.ID)
			}
		}
	}
	fix := auditFixture(t, "npm/fix-one", "npm")
	for _, args := range [][]string{
		{"--format", "evidence", "--row", "r-x"},
		{"--parent", fix},
		{"--parent", fix, "--format", "summary"},
		{"--parent", fix, "--format", "jsonl"},
		{"--parent", fix, "--row", "r-x"},
		{"--parent", fix, "--format", "evidence", "--row", "r-x"},
		{"--format", "xml"},
	} {
		if _, stderr := run(2, compareArgs(base, fix, args...)...); !strings.Contains(stderr, `"usage"`) {
			t.Errorf("%v: stderr %q", args, stderr)
		}
	}
	if _, stderr := run(3, compareArgs(base, fix, "--parent", t.TempDir(), "--format", "evidence")...); !strings.Contains(stderr, `"side":"parent"`) {
		t.Errorf("invalid parent: stderr %q", stderr)
	}
}
