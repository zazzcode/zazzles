package facts

import (
	"fmt"
	"slices"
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
	if step.Action != "upgrade-blocked" || step.Target != "1.3.0" || step.Reason != "advisory_range_unknown:tool-advisory" {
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

func named(r *StepRelease) string {
	if r == nil {
		return ""
	}
	out := r.Version
	for _, a := range r.NamedBy {
		out += " " + a.ID + "/" + a.Severity
		if a.Undecided {
			out += "?"
		}
	}
	return out
}

// "No release has a fix" needs every newer release to be named for certain by the copy's own advisories. The
// best release is named in each case, unless it removes nothing.
func TestBestReleaseWhenNoneIsFree(t *testing.T) {
	const own = "npm-advisory:101"
	for name, tc := range map[string]struct {
		advisories             []PackageAdvisory
		action, target, reason string
		release                string
	}{
		"the own one is in doubt and another one is certain": {[]PackageAdvisory{
			{ID: own, Undecided: semverRange(model.OSVRangeEvent{Introduced: "1.2.0"})},
			{ID: "GHSA-new", Severity: "medium", Affected: semverRange(model.OSVRangeEvent{Introduced: "1.2.0"})}},
			"upgrade-blocked", "1.3.0", "affected_release:GHSA-new", "1.3.0 GHSA-new/moderate tool-advisory/?"},
		"the one with fewer advisories, not the highest": {[]PackageAdvisory{
			{ID: "GHSA-a", Affected: semverRange(model.OSVRangeEvent{Introduced: "1.2.0"})},
			{ID: "GHSA-b", Affected: semverRange(model.OSVRangeEvent{Introduced: "1.3.0"})}},
			"upgrade-blocked", "1.2.0", "affected_release:GHSA-a", "1.2.0 GHSA-a/"},
		"a doubt before a certain one": {[]PackageAdvisory{
			{ID: "GHSA-a", Affected: semverRange(model.OSVRangeEvent{Introduced: "1.3.0"})},
			{ID: "GHSA-b", Undecided: semverRange(model.OSVRangeEvent{Introduced: "1.1.0"})}},
			"upgrade-blocked", "1.2.0", "advisory_range_unknown:GHSA-b", "1.2.0 GHSA-b/?"},
		"every release has the own one": {[]PackageAdvisory{
			{ID: own, Affected: semverRange(model.OSVRangeEvent{Introduced: "0"})}},
			"replace", "", "no_clearing_release", ""},
	} {
		step := noFixCase(t, tc.advisories...)
		if step.Action != tc.action || step.Target != tc.target || step.Reason != tc.reason || named(step.Release) != tc.release {
			t.Errorf("%s: %+v, release %s", name, step, named(step.Release))
		}
	}
}

// Of two advisories one stays in every release. The package has no release with a fix, and the best one
// removes the other advisory.
func TestReleaseThatFixesInPart(t *testing.T) {
	project := flaggedProject("example", "1.0.0", "<1.2.0")
	project.Libraries[0].Advisories = append(project.Libraries[0].Advisories, model.Advisory{IDs: []string{"GHSA-stays"}, Affected: "<9.0.0", Severity: "low"})
	evidence := &candidateEvidence{packages: map[string]ReleaseSnapshot{"example": available(map[string]Release{"1.1.0": release(nil), "1.2.0": release(nil), "1.3.0": release(nil)})}}
	step := nextSteps(t, directCandidateGraph(">=1.0.0"), project, evidence, "affected_release")["example"][0]
	if step.Action != "replace" || step.Reason != "no_clearing_release" || named(step.Release) != "1.3.0 GHSA-stays/low" {
		t.Errorf("%+v, release %s", step, named(step.Release))
	}
}

// An advisory names a fixed release that the list of releases lacks, because the list is older.
func TestFixThatTheListLacks(t *testing.T) {
	evidence := func(events ...model.OSVRangeEvent) *candidateEvidence {
		s := available(map[string]Release{"1.1.0": release(nil)})
		s.Fetched, s.AdvisoriesComplete = "2026-01-02T03:04:05Z", true
		s.Advisories = []PackageAdvisory{{ID: "GHSA-x", Affected: semverRange(events...)}}
		return &candidateEvidence{packages: map[string]ReleaseSnapshot{"example": s}}
	}
	run := func(e *candidateEvidence) RecommendationStep {
		return nextSteps(t, directCandidateGraph(">=1.0.0"), flaggedProject("example", "1.0.0", "<1.2.0"), e, "affected_release")["example"][0]
	}
	if step := run(evidence(model.OSVRangeEvent{Introduced: "0"}, model.OSVRangeEvent{Fixed: "1.2.0"})); step.Action != "upgrade-blocked" || step.Target != "1.2.0" ||
		step.Reason != "release_not_listed:2026-01-02T03:04:05Z" {
		t.Errorf("%+v", step)
	}
	// The next advisory names that release too.
	again := evidence(model.OSVRangeEvent{Introduced: "0"}, model.OSVRangeEvent{Fixed: "1.2.0"}, model.OSVRangeEvent{Introduced: "1.2.0"})
	if step := run(again); step.Action != "replace" {
		t.Errorf("%+v", step)
	}
}

// The limit counts for each set, and the one that reaches it says so.
func TestLimitOfTriesIsForEachSet(t *testing.T) {
	defer func(visits int) { togetherVisits = visits }(togetherVisits)
	togetherVisits = 3
	f := flat{names: []string{"acme/a", "acme/a-old", "acme/z", "acme/z-old"}, bad: []string{"acme/a", "acme/z"}, releases: map[string]map[string]Release{
		"acme/a": {"1.4.0": at(nil, map[string]string{"acme/a-old": "<1.9.0"})}, "acme/a-old": {},
		"acme/z": {"1.4.0": at(nil, map[string]string{"acme/z-old": "<1.2.0"})}, "acme/z-old": {"1.2.0": release(nil)},
	}}
	for i := range 6 { // None of them fits.
		f.releases["acme/a-old"][fmt.Sprintf("1.%d.0", i+1)] = at(nil, map[string]string{"acme/a": ">=1.4.0"})
	}
	plan, result := f.plan(t, composerPolicy())
	if targets(plan) != "z 1.4.0, z-old 1.2.0" || open(plan) != "a" {
		t.Fatalf("moves %q, stays open %q", targets(plan), open(plan))
	}
	if step := plan.Remaining[0].NextSteps[0]; step.Reason != "set_search_limit:acme/a-old 1.0.0 (<1.9.0)" || !slices.Contains(result.Reasons, reasonSetLimit) {
		t.Errorf("step %+v, reasons %v", step, result.Reasons)
	}
	togetherVisits = 2000
	plan, result = f.plan(t, composerPolicy())
	if step := plan.Remaining[0].NextSteps[0]; step.Reason != "conflicting_dependency:acme/a-old 1.0.0 (<1.9.0)" || slices.Contains(result.Reasons, reasonSetLimit) {
		t.Errorf("with enough tries: step %+v, reasons %v", step, result.Reasons)
	}
}

// A release that needs another version of an installed package, which the plan does not move, names it.
func TestPackageThatHasToFollow(t *testing.T) {
	f := flat{names: []string{"acme/core", "acme/part", "acme/still"}, bad: []string{"acme/core"},
		under: map[string]string{"acme/part": "acme/core", "acme/still": "acme/core"},
		releases: map[string]map[string]Release{
			"acme/core": {"1.0.0": at(map[string]string{"acme/part": "1.0.0", "acme/still": "^1.0"}, nil), "1.4.0": at(map[string]string{"acme/part": "1.4.0", "acme/still": "^1.0"}, nil)},
			"acme/part": {"1.4.0": release(nil)},
		}}
	plan, _ := f.plan(t, composerPolicy())
	i := slices.IndexFunc(plan.Actions, func(a PlanAction) bool { return a.Package == "acme/core" })
	if i < 0 || targets(plan) != "core 1.4.0" {
		t.Fatalf("actions %+v, open %+v", plan.Actions, plan.Remaining)
	}
	if want := []Follower{{Package: "acme/part", Location: "acme/part", Current: "1.0.0", Target: "1.4.0"}}; !slices.Equal(plan.Actions[i].Follows, want) {
		t.Errorf("follows %+v", plan.Actions[i].Follows)
	}
}

// A later set can move a package of an earlier one further. Then the earlier one has the new release too.
func TestLaterSetMovesAPackageOfAnEarlierOne(t *testing.T) {
	f := flat{names: []string{"acme/a", "acme/b", "acme/shared"}, bad: []string{"acme/a", "acme/b"}, releases: map[string]map[string]Release{
		"acme/a":      {"1.4.0": at(nil, map[string]string{"acme/shared": "<1.2.0"})},
		"acme/b":      {"1.4.0": at(nil, map[string]string{"acme/shared": "<1.3.0"})},
		"acme/shared": {"1.2.0": release(nil), "1.3.0": at(nil, map[string]string{"acme/b": "<1.4.0"})},
	}}
	plan, result := f.plan(t, composerPolicy())
	if targets(plan) != "a 1.4.0, b 1.4.0, shared 1.3.0" {
		t.Fatalf("moves %q, stays open %q", targets(plan), open(plan))
	}
	for _, j := range result.Joint {
		for n, c := range j.Controllers {
			if c.Name == "acme/shared" && (c.Target != "1.3.0" || j.ReleaseEvidence[n].Version != "1.3.0") {
				t.Errorf("%s has %+v with the evidence of %s", j.ID, c, j.ReleaseEvidence[n].Version)
			}
		}
		for _, a := range j.Actions {
			if a.Package == "acme/shared" && a.Target != "1.3.0" {
				t.Errorf("%s has %+v", j.ID, a)
			}
		}
	}
}
