package plansteps

import (
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

// Two planned releases that do not go together are named at the step.
func TestReleasesThatRefuseEachOtherAreNamed(t *testing.T) {
	s := &made{}
	(&planner{}).unconfirmed(s, digest.Record{Clears: &digest.Cleared{Unconfirmed: []digest.Doubt{{Package: "deep", Reason: facts.ReasonReleasesRefuse}}}})
	if !slices.Contains(s.Open, remediationplan.Open{About: "clears", Reason: remediationplan.ReasonClearsUnconfirmed, Look: "deep, whose planned release and this one refuse each other"}) {
		t.Errorf("open %+v", s.Open)
	}
}

// A row has only the code of a reason. What the reason names comes from the copies, when they agree.
func TestNamedReasonOfAnOpenEntry(t *testing.T) {
	blocked := func(name, reason string) facts.RecommendationCopy {
		c := leftWith(name, "at "+name, "blocked")
		c.NextSteps[0].Reason = reason
		return c
	}
	const code = "affected_release"
	for name, tc := range map[string]struct {
		copies []facts.RecommendationCopy
		want   string
	}{
		"one copy":         {[]facts.RecommendationCopy{blocked("a", code+":A-9"), blocked("b", code+":A-8")}, "affected release: A-9"},
		"two that agree":   {[]facts.RecommendationCopy{blocked("a", code+":A-9"), blocked("a", code+":A-9")}, "affected release: A-9"},
		"two that do not":  {[]facts.RecommendationCopy{blocked("a", code+":A-9"), blocked("a", code+":A-8")}, "affected release"},
		"another reason":   {[]facts.RecommendationCopy{blocked("a", "runtime_unbound:php")}, "affected release"},
		"nothing is named": {[]facts.RecommendationCopy{blocked("a", code)}, "affected release"},
		"no step":          {[]facts.RecommendationCopy{leftWith("a", "at a", "")}, "affected release"},
		"no copy":          {nil, "affected release"},
	} {
		b := &shown{Source: Source{Candidates: &facts.ProjectCandidates{Plan: &facts.ConsolidatedPlan{Remaining: tc.copies}}}}
		packages := []digest.PackageCount{{Name: "a", Version: "1.0.0", Copies: 1}}
		e := b.entry("row", packages, 0, 1, "high", digest.Route{Class: digest.ClassNone, Package: "a", Target: "2.0.0"}, code)
		if e.Reason.Code != code || e.Reason.Text != tc.want || e.Way.Text != "The upgrade of a to 2.0.0 is blocked." {
			t.Errorf("%s: %+v, %+v", name, e.Reason, e.Way)
		}
	}
}
