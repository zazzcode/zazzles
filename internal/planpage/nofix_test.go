package planpage

import (
	"strings"
	"testing"

	plan "github.com/zazzcode/zazzles/internal/remediationplan"
)

// TestNoFixStandsBeforeTheReason: that no release has a fix is said before the reason of the entry, and an
// entry without the fact reads as before.
func TestNoFixStandsBeforeTheReason(t *testing.T) {
	const (
		none      = "The package has no release with a fix."
		old       = "The package has no release with a fix, and it is no longer maintained."
		unsettled = "Which version the package manager then installs is not known."
	)
	at := func(reason plan.Note, nofix *plan.Note) string {
		r := changed(t, made(t, madeProject("harbor", madeStep("rope"))), func(b *plan.Beside) {
			b.StaysOpen[0].Reason, b.StaysOpen[0].NoFix = reason, nofix
		})
		return drawn(t, r)
	}
	known := plan.Note{Code: "requires_resolution", Text: "requires resolution"}
	named := plan.Note{Code: "conflicting_dependency", Text: "conflicts: sail 2 wants rope 1"}
	other := plan.Note{Code: "range_excludes, selected_again", Text: "a range excludes it; it is selected again"}
	for name, tc := range map[string]struct {
		reason    plan.Note
		nofix     *plan.Note
		has, less []string
	}{
		"without the fact":                {known, nil, []string{unsettled}, []string{none, old}},
		"with it":                         {known, &plan.Note{Code: "no_clearing_release", Text: "x"}, []string{none + " " + unsettled}, []string{old, "requires resolution"}},
		"no longer maintained":            {known, &plan.Note{Code: "no_clearing_release_deprecated", Text: "x"}, []string{old + " " + unsettled}, []string{none}},
		"the reason names what stands in": {named, &plan.Note{Code: "no_clearing_release", Text: "x"}, []string{none + " Another installed package does not accept the fixed version.", named.Text}, nil},
		"a reason without a sentence":     {other, &plan.Note{Code: "no_clearing_release", Text: "x"}, []string{none, other.Text}, []string{none + " " + other.Text}},
		"a code of a later build":         {known, &plan.Note{Code: "no_release_at_all", Text: "Nobody makes it."}, []string{"Nobody makes it. " + unsettled}, []string{none, old}},
	} {
		text := plain(at(tc.reason, tc.nofix))
		has(t, name, text, tc.has...)
		lacks(t, name, text, tc.less...)
	}

	// Nothing but the cell of the entry changes.
	with, before := at(known, &plan.Note{Code: "no_clearing_release", Text: "x"}), at(known, nil)
	if strings.Count(with, none+" ") != 1 || strings.Replace(shown(with), none+" ", "", 1) != shown(before) {
		t.Error("the fact changes more than its cell")
	}
	attack := `"><script>alert(1)</script>` + "\u202e"
	doc := at(known, &plan.Note{Code: attack, Text: attack})
	inert(t, "a hostile fact", doc)
	lacks(t, "a hostile fact", doc, "\u202e")
	lacks(t, "a hostile fact", shown(doc), "<script")
}
