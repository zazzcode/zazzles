package planpage

import (
	"strings"
	"testing"

	plan "github.com/zazzcode/zazzles/internal/remediationplan"
)

var unsettled = plan.UndecidedRelease{Package: "rope", Version: "2.0.4", Severity: "moderate", Advisory: plan.Advisory{ID: "GHSA-doubt", URL: ptr("https://advisories.example/doubt")}}

// everythingFixed is a plan that leaves nothing open.
func everythingFixed(t *testing.T) plan.Record {
	t.Helper()
	r := made(t, madeProject("harbor", madeStep("rope")))
	p := &r.Projects[0]
	p.Affected.Value = ptr(*p.Ends[0].Cleared.Value)
	p.Beside.StaysOpen = []plan.StaysOpen{}
	for i, open := range []int{*p.Affected.Value, 0} {
		p.Beside.Severity[i] = plan.SeverityRow{At: p.Beside.Severity[i].At, High: open}
	}
	return r
}

// A planned version that an advisory does not settle stands beside every count that takes it for fixed.
func TestUndecidedReleaseStandsBesideTheCounts(t *testing.T) {
	const nothing, said = "Nothing of what Audit found", "For 1 planned version Audit could not decide about an advisory: rope 2.0.4 (GHSA-doubt)."
	r := everythingFixed(t)
	page := plain(drawn(t, r))
	has(t, "without a doubt", page, nothing, nothingFound)
	lacks(t, "without a doubt", page, "not decided", "could not decide")

	r.Projects[0].Beside.Undecided = []plan.UndecidedRelease{unsettled}
	doc := drawn(t, r)
	page = plain(doc)
	has(t, "with a doubt", page, "Still open "+said, "fixed, 1 planned version not decided", "Nothing else of what Audit found",
		"The plan moves rope to 2.0.4. The text of this advisory does not settle whether it names that version, and the counts take it for fixed. Severity moderate: GHSA-doubt")
	has(t, "with a doubt", doc, `href="https://advisories.example/doubt"`)
	lacks(t, "with a doubt", page, nothing, nothingFound)

	// Beside what stays open for certain.
	r = made(t, madeProject("harbor", madeStep("rope")))
	r.Projects[0].Beside.Undecided = []plan.UndecidedRelease{unsettled}
	has(t, "with open ones", firstPart(t, r, ""), said)
}

// Of two options only the one that plans the version has the doubt.
func TestUndecidedReleaseOfOneOption(t *testing.T) {
	r := forcedOnlyInA(t)
	p := &r.Projects[0]
	p.Beside.Undecided = []plan.UndecidedRelease{{Package: "shaft", Version: "2.0.4", Severity: "low", Advisory: plan.Advisory{ID: "GHSA-doubt"}}}
	if n := strings.Count(plain(drawn(t, r)), "1 planned version not decided"); n == 0 {
		t.Error("the option that plans it does not say so")
	}
	project := &project{Project: *p}
	if project.doubtAt(plan.PlaceOptionA) == "" || project.doubtAt(plan.PlaceOptionB) != "" {
		t.Errorf("a: %q, b: %q", project.doubtAt(plan.PlaceOptionA), project.doubtAt(plan.PlaceOptionB))
	}
}

// What the best release would change stands with the reason, whatever the reason is.
func TestReleaseOfAnOpenPackageSaysWhatItChanges(t *testing.T) {
	advisory := func(id string, today, undecided bool) plan.NamedAdvisory {
		return plan.NamedAdvisory{Advisory: plan.Advisory{ID: id}, Severity: "moderate", Today: today, Undecided: undecided}
	}
	for want, effect := range map[string]*plan.ReleaseEffect{
		"3.0.0 would remove 30 of 31 advisories. This one stays: A-1 (moderate).":                                                      {Version: "3.0.0", Removes: 30, Of: 31, NamedBy: []plan.NamedAdvisory{advisory("A-1", true, false)}},
		"3.0.0 would remove all 31 advisories of today's version. It has one of its own: A-2 (moderate).":                              {Version: "3.0.0", Removes: 31, Of: 31, NamedBy: []plan.NamedAdvisory{advisory("A-2", false, false)}},
		"3.0.0 would remove the advisory of today's version. It has these of its own: A-1 (moderate) and A-2 (moderate).":              {Version: "3.0.0", Removes: 1, Of: 1, NamedBy: []plan.NamedAdvisory{advisory("A-1", false, false), advisory("A-2", false, false)}},
		"3.0.0 would remove 1 of 3 advisories. This one stays: A-1 (moderate). Audit could not decide about this one: A-2 (moderate).": {Version: "3.0.0", Removes: 1, Of: 3, NamedBy: []plan.NamedAdvisory{advisory("A-1", true, false), advisory("A-2", true, true)}},
	} {
		r := noLines(t)
		e := &r.Projects[0].Beside.StaysOpen[0]
		e.Reason, e.NoFix, e.Release = plan.Note{Code: "affected_release", Text: "affected release: A-1"}, nil, effect
		page := firstPart(t, r, "-open")
		has(t, want, page, want)
		lacks(t, want, page, "names the newer version too")

		// A release that removes some advisories is a fix for those.
		e.Reason = plan.Note{Code: "no_clearing_release", Text: "no clearing release"}
		page = firstPart(t, r, "-open")
		has(t, want, page, "No release fixes all advisories. "+want)
		lacks(t, want, page, "no release with a fix")
	}
}

// The page tells how packages that no step names can move too, when the record says it.
func TestHowTheOthersFollow(t *testing.T) {
	r := noLines(t)
	const words = "Let the others follow with `tool update`."
	lacks(t, "without it", firstPart(t, r, "-path"), "Let the others follow")
	r.Projects[0].Beside.Following = words
	has(t, "with it", firstPart(t, r, "-path"), "Let the others follow with tool update.")
}

// A set with an undecided version does not say that every new version is free of advisories.
func TestUndecidedReleaseInASet(t *testing.T) {
	const free, some = "Each new version of a listed package has none that Audit knows.", "The plan names each new version of a listed package for which this is not known."
	r := withSet(t, func(*plan.VersionSet) {})
	page := plain(drawn(t, r))
	has(t, "without a doubt", page, free)
	lacks(t, "without a doubt", page, some)
	r.Projects[0].Beside.Undecided = []plan.UndecidedRelease{{Package: "brick", Version: r.Projects[0].Steps[0].Moves[0].To, Severity: "low", Advisory: plan.Advisory{ID: "GHSA-doubt"}}}
	page = plain(drawn(t, r))
	has(t, "with a doubt", page, some)
	lacks(t, "with a doubt", page, free)
}

// A package whose fixed version has an advisory of its own has a fix. The page says what stands in the way.
func TestStaysOpenBesideAReleaseThatHasAnAdvisory(t *testing.T) {
	for code, sentence := range map[string]string{
		"affected_release":       "An advisory names the newer version too.",
		"advisory_range_unknown": "An advisory does not say clearly whether the newer version is affected.",
	} {
		r := noLines(t)
		e := &r.Projects[0].Beside.StaysOpen[0]
		e.Reason = plan.Note{Code: code, Text: "in the way: GHSA-made-up"}
		e.Way.Text, e.NoFix = "The upgrade of old-shard to 2.0.0 is blocked.", nil
		page := firstPart(t, r, "-open")
		has(t, code, page, sentence+" Audit's own words in the way: GHSA-made-up", "The upgrade of old-shard to 2.0.0 is blocked.")
		lacks(t, code, page, "no release with a fix")
	}
}
