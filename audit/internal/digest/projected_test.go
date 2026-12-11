package digest

import (
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
)

// projectedFixture is the plan evaluator 7 writes for a test runner whose 2.x line drops its
// affected HTTP client, zz-oldhttp, and a tool whose projected newest line would introduce an
// affected version. unmet adds an unmet peer to the runner's projection.
func projectedFixture(t *testing.T, unmet bool) *fixture {
	f := newFixture(t)
	f.confirm = &allConfirmed
	f.declare("zz-runner", "^1.0.0", "dev", "1.0.0")
	f.declare("zz-tool", "^1.0.0", "dev", "1.0.0")
	f.node(loc("zz-runner"), loc("zz-oldhttp"), "zz-oldhttp", "1.0.0", "^1.0.0")
	f.node(loc("zz-runner"), loc("zz-kept"), "zz-kept", "1.0.0", "1.0.0")
	f.node(loc("zz-tool"), loc("zz-legacy"), "zz-legacy", "1.0.0", "1.0.0")
	f.affected(loc("zz-oldhttp"), "zz-oldhttp", "1.0.0", "dev", "high", "zz-runner")
	f.affected(loc("zz-kept"), "zz-kept", "1.0.0", "dev", "moderate", "zz-runner")
	f.affected(loc("zz-legacy"), "zz-legacy", "1.0.0", "dev", "high", "zz-tool")
	runner := f.rec("rec-runner", "zz-runner", "candidate-found", loc("zz-oldhttp"))
	runner.Covered[0].Reason = "removed_by_target"
	runner.Projection = &facts.RecommendationProjection{Target: "3.0.0", Packages: 4, Reused: 1, Fetched: 3, Introduces: []facts.Introduced{}}
	runner.Alternatives = []facts.RecommendationAlternative{
		{Kind: "minimum", Target: "2.0.0", ChangeSize: "major", Coverage: "partial", Covered: 1},
		{Kind: "full_coverage", Target: "4.0.0", ChangeSize: "major", Coverage: "partial", Covered: 1},
		{Kind: "full_coverage", Target: "5.0.0", ChangeSize: "major", Coverage: "partial", Covered: 1},
		{Kind: "within_line", Target: "1.5.0", ChangeSize: "minor", Coverage: "partial", Covered: 0, Reason: "requires_resolution", Projected: true},
		{Kind: "full_coverage", Target: "4.0.0", ChangeSize: "major", Coverage: "complete", Covered: 2, Projected: true},
	}
	f.action("parent-upgrade", "zz-runner", loc("zz-runner"), "1.0.0", "3.0.0", "major", "rec-runner")
	if unmet {
		peers := []string{"zz-newhttp 1.2.0 → zz-framework ^2.0.0 (installed 1.0.0)"}
		runner.Projection.UnmetPeers = peers
		f.plan.Actions[len(f.plan.Actions)-1].UnmetPeers = peers
	}
	f.cover(loc("zz-oldhttp"))
	f.remain(loc("zz-kept"), "range_excludes")
	tool := f.rec("rec-tool", "zz-tool", "unknown")
	tool.Alternatives = []facts.RecommendationAlternative{
		{Kind: "full_coverage", Target: "2.0.0", ChangeSize: "major", Coverage: "partial", Covered: 1, Reason: "introduces_affected", Projected: true},
	}
	f.remain(loc("zz-legacy"), "changed_dependency_route")
	f.trial = func(_ int, controller, target string) ([]string, bool) {
		switch controller + "@" + target {
		case loc("zz-runner") + "@4.0.0":
			return []string{loc("zz-oldhttp"), loc("zz-kept")}, true
		case loc("zz-runner") + "@1.5.0", loc("zz-runner") + "@2.0.0":
			return []string{}, true
		case loc("zz-tool") + "@2.0.0":
			return []string{loc("zz-legacy")}, true
		}
		return nil, false
	}
	return f
}

// AC11: the digest of a controller whose recommendation rests on a projection.
func TestDigestProjectedController(t *testing.T) {
	res := built(t, projectedFixture(t, false).input())
	records := byID(res.Records)
	runner := records["dep:package.json:zz-runner"]
	if runner.Action == nil || runner.Action.Target != "3.0.0" || runner.Action.Class != ClassMajor || runner.Basis != basisPlan ||
		!slices.Contains(runner.Notes, NoteProjectedTree) || runner.Clears == nil || runner.Clears.Copies != 1 {
		t.Fatalf("projected row: %+v", runner)
	}
	if slices.Contains(Flags(runner, nil), "peers") {
		t.Fatalf("a projection without unmet peers flags peers: %v", Flags(runner, nil))
	}
	var kinds, targets []string
	for _, a := range runner.Alternatives {
		kinds, targets = append(kinds, a.Kind), append(targets, a.Target)
	}
	if !slices.Equal(kinds, []string{alternativeWithin, alternativeFull, alternativeMinimum}) || !slices.Equal(targets, []string{"1.5.0", "4.0.0", "2.0.0"}) {
		t.Fatalf("alternative order: %v %v", kinds, targets)
	}
	full := runner.Alternatives[1]
	if full.Clears != 2 || full.Leaves == nil || *full.Leaves != 0 || full.Status != "complete" {
		t.Fatalf("projected full-coverage alternative does not come from its trial: %+v", full)
	}
	tool := records["dep:package.json:zz-tool"]
	if !slices.Contains(tool.Notes, NoteIntroducesAffected) || len(tool.Alternatives) != 1 || tool.Alternatives[0].Reason != "introduces_affected" {
		t.Fatalf("introducing alternative: %+v", tool)
	}
	if slices.Contains(runner.Notes, NoteIntroducesAffected) || slices.Contains(tool.Notes, NoteProjectedTree) {
		t.Fatalf("notes on the wrong rows: %v %v", runner.Notes, tool.Notes)
	}
	// Each row's leaves equals its subject's copies in ## Left open: its residual lines and the
	// residual groups it names.
	for _, id := range []string{"dep:package.json:zz-runner", "dep:package.json:zz-tool"} {
		r := records[id]
		open := 0
		for _, cause := range r.Residual {
			open += cause.Copies
		}
		for _, group := range r.Leaves.Groups {
			open += records[group].Affected.Copies
		}
		if r.Leaves == nil || r.Leaves.Copies != open || r.Leaves.Copies != 1 {
			t.Fatalf("%s leaves %+v, Left open %d", id, r.Leaves, open)
		}
	}
	if markdown, _ := Render(res.Header, res.Records); !strings.Contains(string(markdown), "## Left open") {
		t.Fatalf("digest without Left open:\n%s", markdown)
	}

	stepped := built(t, projectedFixture(t, true).input())
	runner = byID(stepped.Records)["dep:package.json:zz-runner"]
	if runner.Basis != basisStep || !slices.Contains(Flags(runner, nil), "peers") || !slices.Contains(runner.Notes, NoteProjectedTree) {
		t.Fatalf("projection with an unmet peer: basis %s flags %v", runner.Basis, Flags(runner, nil))
	}
}

// The 4,096-byte cap holds on a projected row that carries every note code, three alternatives
// and a residual at its caps.
func TestDigestProjectedRecordCap(t *testing.T) {
	res := built(t, projectedFixture(t, true).input())
	r := byID(res.Records)["dep:package.json:zz-runner"]
	r.Notes = slices.Clone(noteOrder)
	long := strings.Repeat("zz-projected-package-name-", 8)
	for i := 0; i < capResidual; i++ {
		cause := ResidualCause{ID: r.ID + "#reason_" + strings.Repeat("x", i+1), Reason: "projected_affected", Copies: 20, Scope: "dev",
			WorstBand: "high", Route: Route{Class: ClassNone, Package: long, Change: changeNone}}
		for j := 0; j < capPackages; j++ {
			cause.Packages = append(cause.Packages, PackageCount{Name: long + strings.Repeat("y", j), Version: "1.0.0", Copies: 1})
			cause.Refs = append(cause.Refs, "c-0123456789")
		}
		r.Residual = append(r.Residual, cause)
	}
	if !fitRecord(&r) {
		t.Fatal("projected record does not fit after every cap")
	}
	line, err := EncodeRecord(r)
	if err != nil || len(line) > RecordLimit || !slices.Contains(r.Notes, NoteProjectedTree) || !slices.Contains(r.Notes, NoteIntroducesAffected) {
		t.Fatalf("projected record: %d bytes, notes %v, err %v", len(line), r.Notes, err)
	}
}

func altSummary(alts []Alternative) []string {
	var out []string
	for _, a := range alts {
		out = append(out, a.Kind+" "+a.Target+" "+a.Reason)
	}
	return out
}

// Alternatives a planner cannot act on (introduces_affected, advisory_scope_partial) rank after
// every clean one, and of two full-coverage alternatives that clear as much the nearer stays.
func TestDigestProjectedAlternativeOrder(t *testing.T) {
	f := projectedFixture(t, false)
	f.recs[0].Alternatives = []facts.RecommendationAlternative{
		{Kind: "minimum", Target: "2.0.0", ChangeSize: "major", Coverage: "partial", Covered: 1},
		{Kind: "within_line", Target: "1.5.0", ChangeSize: "minor", Coverage: "partial", Covered: 1, Projected: true},
		{Kind: "full_coverage", Target: "4.0.0", ChangeSize: "major", Coverage: "partial", Covered: 2, Reason: "introduces_affected", Projected: true},
		{Kind: "full_coverage", Target: "5.0.0", ChangeSize: "major", Coverage: "partial", Covered: 2, Reason: "introduces_affected", Projected: true},
	}
	trial := f.trial
	f.trial = func(i int, controller, target string) ([]string, bool) {
		if target == "5.0.0" {
			return trial(i, controller, "4.0.0")
		}
		return trial(i, controller, target)
	}
	runner := byID(built(t, f.input()).Records)["dep:package.json:zz-runner"]
	want := []string{"within-line 1.5.0 ", "minimum 2.0.0 ", "full-coverage 4.0.0 introduces_affected"}
	if got := altSummary(runner.Alternatives); !slices.Equal(got, want) {
		t.Fatalf("alternatives %v, want %v", got, want)
	}

	// A row without its own action keeps its recommendation's clean minimum beside the
	// projected alternatives.
	f = projectedFixture(t, false)
	f.recs[1].Alternatives = append([]facts.RecommendationAlternative{
		{Kind: "minimum", Target: "1.5.0", ChangeSize: "minor", Coverage: "partial", Covered: 1}}, f.recs[1].Alternatives...)
	toolTrial := f.trial
	f.trial = func(i int, controller, target string) ([]string, bool) {
		if target == "1.5.0" && controller == loc("zz-tool") {
			return []string{loc("zz-legacy")}, true
		}
		return toolTrial(i, controller, target)
	}
	tool := byID(built(t, f.input()).Records)["dep:package.json:zz-tool"]
	if got := altSummary(tool.Alternatives); !slices.Equal(got, []string{"minimum 1.5.0 ", "full-coverage 2.0.0 introduces_affected"}) {
		t.Fatalf("row without its own action lost its clean minimum: %v", got)
	}

	f = projectedFixture(t, false)
	f.recs[0].Alternatives = []facts.RecommendationAlternative{
		{Kind: "full_coverage", Target: "5.0.0", ChangeSize: "major", Coverage: "partial", Covered: 2},
		{Kind: "full_coverage", Target: "4.0.0", ChangeSize: "major", Coverage: "complete", Covered: 2, Projected: true},
	}
	f.trial = func(i int, controller, target string) ([]string, bool) {
		if target == "5.0.0" {
			return trial(i, controller, "4.0.0")
		}
		return trial(i, controller, target)
	}
	runner = byID(built(t, f.input()).Records)["dep:package.json:zz-runner"]
	if got := altSummary(runner.Alternatives); !slices.Equal(got, []string{"full-coverage 4.0.0 "}) {
		t.Fatalf("equal full-coverage alternatives were not reduced to the nearest: %v", got)
	}
}

// The introduces_affected note appears only on a record that lists such an alternative.
func TestDigestIntroducesNoteNeedsAlternative(t *testing.T) {
	f := newFixture(t)
	f.confirm = &allConfirmed
	f.declare("zz-lib", "^1.0.0", "prod", "1.0.0")
	f.affected(loc("zz-lib"), "zz-lib", "1.0.0", "prod", "moderate", "zz-lib")
	rec := f.rec("rec-lib", "zz-lib", "candidate-found", loc("zz-lib"))
	rec.Alternatives = []facts.RecommendationAlternative{
		{Kind: "full_coverage", Target: "2.0.0", ChangeSize: "major", Coverage: "partial", Covered: 1, Reason: "introduces_affected", Projected: true},
	}
	f.action("direct-upgrade", "zz-lib", loc("zz-lib"), "1.0.0", "1.0.1", "patch", "rec-lib")
	f.cover(loc("zz-lib"))
	lib := byID(built(t, f.input()).Records)["dep:package.json:zz-lib"]
	if len(lib.Alternatives) == 0 && slices.Contains(lib.Notes, NoteIntroducesAffected) {
		t.Fatalf("note without the alternative it refers to: notes %v alternatives %v", lib.Notes, lib.Alternatives)
	}
}

func TestDigestHoldsAlternativeThatIntroducesAffectedChild(t *testing.T) {
	f := newFixture(t)
	f.confirm = &allConfirmed
	f.declare("zz-lib", "1.0.0", "prod", "1.0.0")
	f.affected(loc("zz-lib"), "zz-lib", "1.0.0", "prod", "high", "zz-lib")
	rec := f.rec("rec-lib", "zz-lib", "candidate-found", loc("zz-lib"))
	rec.Alternatives = []facts.RecommendationAlternative{
		{Kind: "minimum", Target: "1.0.1", ChangeSize: "patch", Coverage: "complete", Covered: 1},
	}
	const blocker = "1.0.1 introduces zz-child@1.0.2 (GHSA-test-child)"
	rec.Evaluated = []facts.RecommendationTrial{{
		Target: "1.0.1", Status: "none-available", Coverage: "unknown", Eligibility: "eligible",
		Held: []string{reasonIntroducesAffected}, Blockers: []string{blocker},
	}}
	f.action("direct-upgrade", "zz-lib", loc("zz-lib"), "1.0.0", "1.0.2", "patch", "rec-lib")
	f.cover(loc("zz-lib"))
	lib := byID(built(t, f.input()).Records)["dep:package.json:zz-lib"]
	if len(lib.Alternatives) != 1 || lib.Alternatives[0].Target != "1.0.1" ||
		lib.Alternatives[0].Reason != reasonIntroducesAffected || lib.Alternatives[0].Clears != 0 ||
		!slices.Equal(lib.Alternatives[0].Blockers, []string{blocker}) || !strings.Contains(entryText(lib, view{}, nil, false), blocker) {
		t.Fatalf("held alternative lost its warning: %+v", lib.Alternatives)
	}
}
