package plansteps

import (
	"os"
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

// leftWith is a copy that is left open, with the advisories A-1 and A-2 and the next step that a reason names.
func leftWith(name, location, reason string) facts.RecommendationCopy {
	c := facts.RecommendationCopy{Location: location, Name: name, Version: "1.0.0", AdvisoryIDs: []string{"A-1", "A-2"}, Reason: "requires_resolution"}
	switch reason {
	case "":
	case "a release":
		c.NextSteps = []facts.RecommendationStep{{Action: "override", Package: name, Target: "2.0.0"}}
	case "blocked":
		c.NextSteps = []facts.RecommendationStep{{Action: "upgrade-blocked", Package: name, Target: "2.0.0", Reason: "engine_unsupported"}}
	default:
		c.NextSteps = []facts.RecommendationStep{{Action: "replace", Package: name, Reason: reason}}
	}
	return c
}

// That no release has a fix is said only when it is known at each place where the plan leaves each package.
func TestNoReleaseWithAFix(t *testing.T) {
	const none, old = "no_clearing_release", "no_clearing_release_deprecated"
	open := func(names ...string) (out []digest.PackageCount) {
		for _, name := range names {
			out = append(out, digest.PackageCount{Name: name, Version: "1.0.0", Copies: 1})
		}
		return out
	}
	unlike := func(change func(*facts.RecommendationCopy)) facts.RecommendationCopy {
		c := leftWith("a", "at a", none)
		change(&c)
		return c
	}
	type copies = []facts.RecommendationCopy
	for name, tc := range map[string]struct {
		packages    []digest.PackageCount
		more        int
		reason      string
		plan, other copies
		want        string
	}{
		"the plan says it":                                {open("a"), 0, "requires_resolution", copies{leftWith("a", "at a", none)}, nil, none},
		"another recommendation says it":                  {open("a"), 0, "requires_resolution", copies{leftWith("a", "at a", "")}, copies{leftWith("a", "at a", ""), leftWith("a", "at a", none)}, none},
		"it is no longer maintained":                      {open("a"), 0, "requires_resolution", copies{leftWith("a", "at a", "")}, copies{leftWith("a", "at a", old)}, old},
		"the advisories stand in another order":           {open("a"), 0, "x", copies{leftWith("a", "at a", "")}, copies{unlike(func(c *facts.RecommendationCopy) { c.AdvisoryIDs = []string{"A-2", "A-1"} })}, none},
		"nobody looked":                                   {open("a"), 0, "requires_resolution", copies{leftWith("a", "at a", "")}, copies{leftWith("a", "at a", "")}, ""},
		"the plan does not name it":                       {open("a"), 0, "requires_resolution", nil, copies{leftWith("a", "at a", none)}, ""},
		"it was asked for another place":                  {open("a"), 0, "x", copies{leftWith("a", "at a", "")}, copies{unlike(func(c *facts.RecommendationCopy) { c.Location = "at b" })}, ""},
		"it was asked for another version":                {open("a"), 0, "x", copies{leftWith("a", "at a", "")}, copies{unlike(func(c *facts.RecommendationCopy) { c.Version = "1.0.1" })}, ""},
		"it was asked for fewer advisories":               {open("a"), 0, "x", copies{leftWith("a", "at a", "")}, copies{unlike(func(c *facts.RecommendationCopy) { c.AdvisoryIDs = []string{"A-1"} })}, ""},
		"the plan has a release":                          {open("a"), 0, "x", copies{leftWith("a", "at a", "a release")}, copies{leftWith("a", "at a", none)}, ""},
		"another recommendation has a release":            {open("a"), 0, "x", copies{leftWith("a", "at a", "")}, copies{leftWith("a", "at a", none), leftWith("a", "at a", "a release")}, ""},
		"a release that cannot be installed is a release": {open("a"), 0, "x", copies{leftWith("a", "at a", "")}, copies{leftWith("a", "at a", "blocked")}, ""},
		"one of two places has no answer":                 {open("a"), 0, "x", copies{leftWith("a", "at a", none), leftWith("a", "at b", "")}, nil, ""},
		"both places have it":                             {open("a"), 0, "x", copies{leftWith("a", "at a", none), leftWith("a", "at b", "")}, copies{leftWith("a", "at b", none)}, none},
		"one of two packages has no answer":               {open("a", "b"), 0, "x", copies{leftWith("a", "at a", none), leftWith("b", "at b", "")}, nil, ""},
		"both packages have it":                           {open("a", "b"), 0, "x", copies{leftWith("a", "at a", old), leftWith("b", "at b", old)}, nil, old},
		"what holds for both is said":                     {open("a", "b"), 0, "x", copies{leftWith("a", "at a", old), leftWith("b", "at b", none)}, nil, none},
		"the list is cut":                                 {open("a"), 1, "x", copies{leftWith("a", "at a", none)}, nil, ""},
		"the list is empty":                               {nil, 0, "x", copies{leftWith("a", "at a", none)}, nil, ""},
		"the reason says it":                              {open("a"), 0, none, copies{leftWith("a", "at a", none)}, nil, ""},
		"one of the reasons says it":                      {open("a"), 0, old + ", requires_resolution", copies{leftWith("a", "at a", none)}, nil, ""},
	} {
		s := Source{Candidates: &facts.ProjectCandidates{Plan: &facts.ConsolidatedPlan{Remaining: tc.plan}}}
		if tc.other != nil {
			var all []facts.Recommendation
			for _, c := range tc.other {
				all = append(all, facts.Recommendation{Remaining: copies{leftWith("z", "at z", "a release"), c}})
			}
			s.Candidates.Recommendations = &all
		}
		var want *remediationplan.Note
		if tc.want != "" {
			want = &remediationplan.Note{Code: tc.want, Text: model.ReasonText(tc.want)}
		}
		same(t, name, (&shown{Source: s}).noFix(tc.packages, tc.more, tc.reason), want)
	}
}

// An entry of the rows, and one of a plan without rows, both carry the fact beside their own reason.
func TestEntryCarriesThatNothingFixesIt(t *testing.T) {
	want := &remediationplan.Note{Code: "no_clearing_release", Text: "no clearing release"}
	s := rowsProject()
	group := &s.Records[len(s.Records)-1]
	group.Group.PackagesMore = 0
	s.Candidates.Plan.Remaining = append(slices.Clone(s.Candidates.Plan.Remaining), leftWith("odd", "at odd", "no_clearing_release"))
	_, b := besideIn(t, s)
	same(t, "of the rows", b.StaysOpen[1].NoFix, want)
	same(t, "whose reason says it", b.StaysOpen[0].NoFix, (*remediationplan.Note)(nil))
	same(t, "the reason stays", b.StaysOpen[1].Reason.Code, "range_excludes, selected_again")

	s = actionsProject()
	last := &s.Candidates.Plan.Remaining[1]
	last.NextSteps, last.Reason = nil, "requires_resolution"
	answer := *last
	answer.NextSteps = []facts.RecommendationStep{{Action: "replace", Package: "d", Reason: "no_clearing_release"}}
	s.Candidates.Recommendations = &[]facts.Recommendation{{Remaining: []facts.RecommendationCopy{answer}}}
	_, b = besideIn(t, s)
	same(t, "of the plan", b.StaysOpen[1].NoFix, want)
	same(t, "with a release", b.StaysOpen[0].NoFix, (*remediationplan.Note)(nil))
}

// The saved runs have one package of which the plan did not say it: elliptic in the frontend of juice-shop. The
// cut samples have no recommendations, so this needs the bundles.
func TestSamplesSayWhatNoReleaseFixes(t *testing.T) {
	if os.Getenv(bundlesVariable) == "" {
		t.Skip(bundlesVariable + " is not set")
	}
	var got []string
	for _, name := range sampleNames {
		r, err := remediationplan.Decode(recordFrom(t, name))
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range r.Projects {
			for _, e := range p.Beside.StaysOpen {
				if e.NoFix != nil {
					got = append(got, name+" "+p.Dir+": "+e.Packages[0].Name+" "+e.Packages[0].Version+", "+e.Reason.Code+", "+e.NoFix.Code)
				}
			}
		}
	}
	same(t, "what no release fixes", got, []string{"juice-shop frontend: elliptic 6.6.1, requires_resolution, no_clearing_release"})
}
