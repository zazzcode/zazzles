package plansteps

import (
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/publisher"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

func undecidedFor(name, id, text string) model.PublisherUndecided {
	u := model.PublisherUndecided{Package: name, Version: "1.0.0", ID: id, Severity: "medium", URL: "https://advisories.example/" + id}
	u.Entries = []publisher.Entry{{Ecosystem: "npm", Package: name, Range: text}}
	return u
}

// Every advisory that does not settle a planned release stands in the record. One that says nothing of the
// planned release, or that is about a package that no step moves, does not.
func TestUndecidedReleasesOfThePlan(t *testing.T) {
	s := actionsProject()
	if _, b := besideIn(t, s); b.Undecided != nil {
		t.Errorf("without one: %+v", b.Undecided)
	}
	s.Undecided = []model.PublisherUndecided{undecidedFor("a", "GHSA-1", "all of them, perhaps"), undecidedFor("b", "GHSA-2", "all of them, perhaps"),
		undecidedFor("c", "GHSA-3", "all of them, perhaps")}
	_, b := besideIn(t, s)
	var got []string
	for _, u := range b.Undecided {
		got = append(got, u.Package+" "+u.Version+" "+u.Advisory.ID+" "+u.Severity)
	}
	if want := []string{"a 1.1.0 GHSA-1 moderate", "b 1.2.0 GHSA-2 moderate"}; !slices.Equal(got, want) {
		t.Errorf("undecided %q, want %q", got, want)
	}
}

// The advisories of today that name the release stay, the others go.
func TestEffectOfABlockedRelease(t *testing.T) {
	s := actionsProject()
	i := slices.IndexFunc(s.Packages, func(p FoundPackage) bool { return p.Name == "c" })
	s.Packages[i] = found("c", "1.0.0", "high", "A-3", "A-5")
	step := &s.Candidates.Plan.Remaining[0].NextSteps[0]
	step.Reason = "affected_release:A-6"
	step.Release = &facts.StepRelease{Version: "3.0.0", NamedBy: []facts.StepAdvisory{{ID: "A-5", Severity: "medium", Undecided: true}, {ID: "A-6"}}}
	_, b := besideIn(t, s)
	want := &remediationplan.ReleaseEffect{Version: "3.0.0", Removes: 1, Of: 2, NamedBy: []remediationplan.NamedAdvisory{
		{Advisory: s.Packages[i].Advisories[1].Advisory, Severity: "moderate", Today: true, Undecided: true},
		{Advisory: remediationplan.Advisory{ID: "A-6"}, Severity: "unknown"}}}
	same(t, "the release", b.StaysOpen[0].Release, want)
	if b.StaysOpen[1].Release != nil {
		t.Errorf("a step with a way on has %+v", b.StaysOpen[1].Release)
	}
}

// A package that has to follow is a move of the step that needs it, and a set names all its members.
func TestFollowersAndSets(t *testing.T) {
	made := &project{}
	a, b, c := refresh("a", "1.0.0@a", "1.1.0", "one"), refresh("b", "1.0.0@b", "1.2.0", "one"), refresh("c", "1.0.0@c", "1.3.0", "two")
	a.Follows = []facts.Follower{{Package: "e", Location: "1.0.0@e", Current: "1.0.0", Target: "1.1.0"}, {Package: "f", Location: "1.0.0@f", Current: "1.0.0"}}
	made.do(a, b, c)
	made.plan.Joint = []string{"one"}
	p := planned(t, made.withoutRows())
	moves, needs := map[string][]string{}, map[string]int{}
	for _, step := range p.Steps {
		needs[step.Name] = len(step.Needs)
		for _, m := range step.Moves {
			moves[step.Name] = append(moves[step.Name], m.Name+" "+m.From+" "+m.To)
		}
	}
	if want := []string{"a 1.0.0 1.1.0", "e 1.0.0 1.1.0", "f 1.0.0 "}; !slices.Equal(moves["a"], want) || len(moves["b"]) != 1 {
		t.Errorf("moves %q", moves)
	}
	if needs["a"] != 1 || needs["b"] != 1 || needs["c"] != 0 {
		t.Errorf("needs %v", needs)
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
