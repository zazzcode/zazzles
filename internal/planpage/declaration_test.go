package planpage

import (
	"slices"
	"testing"

	plan "github.com/zazzcode/zazzles/internal/remediationplan"
)

// A forced version whose step also writes the project's own declaration says both, and why.
func TestAForcedVersionSaysWhyItWritesTheDeclaration(t *testing.T) {
	const why = "Your own declaration changes too, because the package manager does not force a version on copies that the declaration covers."
	raises := func(s *plan.Step) {
		s.Edits = slices.Insert(s.Edits, 0, plan.Edit{File: "ledger.toml", Value: s.Name, Before: "^2.0.0", After: "^2.9.0", Target: "2.9.0"})
	}
	doc := plain(drawn(t, made(t, madeProject("west", madeStep("spoke"), madeStep("rim", forced, raises)))))
	has(t, "both edits", doc, "rim in ledger.toml: ^2.0.0 to ^2.9.0 (release 2.9.0) The entry that forces rim in ledger.toml: 2.0.0 to 2.0.4 "+why)
	lacks(t, "the entry alone", plain(drawn(t, made(t, madeProject("west", madeStep("spoke"), madeStep("rim", forced))))), why)
}

// A forced version can also move the project's own dependency. The decision says so, with its versions.
func TestTheDecisionNamesTheProjectsOwnUpgrade(t *testing.T) {
	const says = "No pull request if the tests fail. This also upgrades your own dependency: "
	own := func(s *plan.Step) { s.Moves[0].Own = true }
	for name, tc := range map[string]struct {
		steps []plan.Step
		want  string
	}{
		"inside its line":  {[]plan.Step{madeStep("rim", forced, own)}, says + "rim 2.0.0 to 2.0.4."},
		"to the next line": {[]plan.Step{madeStep("rim", leaves, forced, own)}, says + "rim 2.0.0 to 3.0.0, across a version line."},
		"one of two":       {[]plan.Step{madeStep("rim", forced), madeStep("hub", forced, own)}, says + "hub 2.0.0 to 2.0.4."},
		"both of two":      {[]plan.Step{madeStep("rim", forced, own), madeStep("hub", forced, own)}, says + "rim 2.0.0 to 2.0.4 and hub 2.0.0 to 2.0.4."},
	} {
		has(t, name, plain(drawn(t, made(t, madeProject("west", append([]plan.Step{madeStep("spoke")}, tc.steps...)...)))), tc.want)
	}
	lacks(t, "a library's copy", plain(drawn(t, made(t, madeProject("west", madeStep("spoke"), madeStep("rim", forced))))), "your own dependency")
}

// Where a forced version has no command, the page says so, why, and what to do.
func TestAForcedVersionSaysWhyItHasNoCommand(t *testing.T) {
	for reason, want := range map[string]string{
		plan.ReasonDeclarationCovers: "There is no command: the package manager refuses to force a version on copies that your own declaration covers, " +
			"and Audit does not write that declaration. Change it by hand, so that it no longer covers the old version.",
	} {
		without := func(s *plan.Step) {
			s.Commands = nil
			s.Open = append(s.Open, plan.Open{About: "commands", Reason: reason, Look: "the row"})
		}
		has(t, reason, plain(drawn(t, made(t, madeProject("west", madeStep("spoke"), madeStep("rim", forced, without))))), want)
	}
}
