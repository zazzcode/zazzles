package facts

import (
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

func semverRange(events ...model.OSVRangeEvent) []model.OSVAffected {
	return []model.OSVAffected{{Ecosystem: "npm", Package: "example", Ranges: []model.OSVRange{{Type: "ECOSYSTEM", Events: events}}}}
}

// noFixCase is a direct dependency at 1.0.0, affected below 1.2.0, with the releases 1.1.0, 1.2.0 and 1.3.0.
func noFixCase(t *testing.T, advisories ...PackageAdvisory) RecommendationStep {
	t.Helper()
	snapshot := available(map[string]Release{"1.1.0": release(nil), "1.2.0": release(nil), "1.3.0": release(nil)})
	snapshot.Advisories, snapshot.AdvisoriesComplete = advisories, true
	evidence := &candidateEvidence{packages: map[string]ReleaseSnapshot{"example": snapshot}}
	steps := nextSteps(t, directCandidateGraph(">=1.0.0"), flaggedProject("example", "1.0.0", "<1.2.0"), evidence, "affected_release")["example"]
	if len(steps) != 1 {
		t.Fatalf("steps = %+v", steps)
	}
	return steps[0]
}

// A release that fixes the copy and has another advisory is a release with a fix. The step names it and
// the advisory, and never the replacement of the package.
func TestFixedReleaseWithAnotherAdvisory(t *testing.T) {
	step := noFixCase(t, PackageAdvisory{ID: "GHSA-new", Affected: semverRange(model.OSVRangeEvent{Introduced: "1.2.0"})})
	if step.Action != "upgrade-blocked" || step.Target != "1.3.0" || step.Reason != "affected_release:GHSA-new" {
		t.Errorf("step = %+v", step)
	}
	// An advisory that does not settle it for the fixed releases, and not for the installed one.
	step = noFixCase(t, PackageAdvisory{ID: "GHSA-doubt", Undecided: semverRange(model.OSVRangeEvent{Introduced: "1.1.0"})})
	if step.Action != "upgrade-blocked" || step.Target != "1.3.0" || step.Reason != "advisory_range_unknown:GHSA-doubt" {
		t.Errorf("step = %+v", step)
	}
	// Only the first ones are named.
	var many []PackageAdvisory
	for _, id := range []string{"GHSA-5", "GHSA-3", "GHSA-1", "GHSA-4", "GHSA-2"} {
		many = append(many, PackageAdvisory{ID: id, Affected: semverRange(model.OSVRangeEvent{Introduced: "1.2.0"})})
	}
	if step = noFixCase(t, many...); step.Reason != "affected_release:GHSA-1, GHSA-2, GHSA-3 and 2 more" {
		t.Errorf("reason = %q", step.Reason)
	}
}

// Where no release is free of the copy's own advisories, no release has a fix.
func TestNoReleaseHasAFix(t *testing.T) {
	step := noFixCase(t, PackageAdvisory{ID: "npm-advisory:101", Affected: semverRange(model.OSVRangeEvent{Introduced: "0"})})
	if step.Action != "replace" || step.Reason != "no_clearing_release" {
		t.Errorf("step = %+v", step)
	}
	// Whether a release has the fix is not settled: nothing is said of all releases.
	step = noFixCase(t, PackageAdvisory{ID: "npm-advisory:101", Undecided: semverRange(model.OSVRangeEvent{Introduced: "1.2.0"})})
	if step.Action != "upgrade-blocked" || step.Target != "1.3.0" || step.Reason != "advisory_range_unknown:npm-advisory:101" {
		t.Errorf("step = %+v", step)
	}
}

// A doubt that the installed copy has too, and that no newer release ends, is no reason to stay.
func TestDoubtThatNoReleaseEnds(t *testing.T) {
	doubt := func(events ...model.OSVRangeEvent) PackageAdvisory {
		return PackageAdvisory{ID: "GHSA-doubt", Undecided: semverRange(events...)}
	}
	if step := noFixCase(t, doubt(model.OSVRangeEvent{Introduced: "0"})); step.Action != "refresh" || step.Target != "1.3.0" {
		t.Errorf("step = %+v", step)
	}
	// 1.3.0 ends the doubt, so 1.2.0 is not named.
	ends := doubt(model.OSVRangeEvent{Introduced: "0"}, model.OSVRangeEvent{Fixed: "1.3.0"})
	if step := noFixCase(t, ends); step.Action != "refresh" || step.Target != "1.3.0" {
		t.Errorf("step = %+v", step)
	}
	search := &candidateSearch{policy: new(fixturePolicy()), match: candidateMatch}
	snapshot := available(map[string]Release{"1.2.0": release(nil), "1.3.0": release(nil)})
	snapshot.Advisories = []PackageAdvisory{ends}
	search.mergeAdvisories("example", snapshot)
	if status, _ := search.proposedAdvisories(Node{Name: "example"}, "1.2.0"); status != rejected {
		t.Errorf("1.2.0 is %s: a doubt counts for a package that is not installed", status)
	}
	// What is certain stays, whatever is in doubt.
	mixed := doubt(model.OSVRangeEvent{Introduced: "0"})
	mixed.Affected = semverRange(model.OSVRangeEvent{Introduced: "1.3.0"})
	if step := noFixCase(t, mixed); step.Target != "1.2.0" || strings.Contains(step.Action, "blocked") {
		t.Errorf("step = %+v", step)
	}
}
