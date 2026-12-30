package plansteps

import (
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

func covering(after string, versions ...string) *digest.Declaration {
	return &digest.Declaration{Section: "dependencies", Before: "^1.0.0", After: after, Covers: versions}
}

// A forced version can come with the project's own declaration. Both edits are in one step, so in one pull request.
func TestAForcedVersionRaisesTheDeclaration(t *testing.T) {
	for _, own := range []bool{false, true} {
		p := &project{}
		p.leave("override", "pressed", "1.0.0@pressed", "1.4.0", library("x", "~1.0.0"))
		forced := member("pressed", "1.4.0", "1.0.0@pressed")
		forced.Action.Declaration = covering("^1.3.0", "1.0.0")
		if own {
			forced.Package.OwnMoves = []digest.OwnMove{{From: "1.0.0", To: "1.4.0", Change: "minor"}}
		}
		p.set(digest.ClassOverride, forced)
		plan := planned(t, p.source())
		s := stepOf(t, plan, "pkg:app:pressed")
		want := []remediationplan.Edit{
			{File: "app/wanted.json", Value: "pressed", Before: "^1.0.0", After: "^1.3.0", Target: "1.3.0"},
			{File: "app/wanted.json", Value: "pressed", Forces: true, Target: "1.4.0"},
		}
		if !slices.Equal(s.Edits, want) || s.Forced == remediationplan.ForcedNo || !slices.Equal(s.Commands, forced.Action.Commands) || len(s.Moves) != 1 || s.Moves[0].Own != own {
			t.Errorf("%+v", s)
		}
		if u := unitOf(t, plan, s.ID); u.Kind != remediationplan.UnitForced || len(u.Steps) != 1 {
			t.Errorf("%+v", u)
		}
	}
}

// The versions of one package can stand in two pull requests. Only what the declaration covers has to do with it.
func TestOnlyACoveredVersionRaisesTheDeclaration(t *testing.T) {
	steps := func(own string, d *digest.Declaration) (leaves, inside remediationplan.Step) {
		p := &project{}
		m := member("both", "2.3.0", "1.4.0@a", "2.1.0@b")
		p.leave("override", "both", "1.4.0@a", "2.3.0", library("x", "^1.0.0"))
		p.leave("override", "both", "2.1.0@b", "2.3.0", library("y", "2.1.0"))
		if own != "" {
			m.Package.OwnMoves = []digest.OwnMove{{From: own, To: "2.3.0", Change: "minor"}}
		}
		if m.Action.Declaration = d; d.After == "" {
			m.Action.Commands, m.Action.CommandReason = nil, digest.CommandDeclared
		}
		p.set(digest.ClassOverride, m)
		plan := planned(t, p.source())
		return stepOf(t, plan, "pkg:app:both@1.4.0"), stepOf(t, plan, "pkg:app:both@2.1.0")
	}
	writes := func(s remediationplan.Step) bool {
		return slices.ContainsFunc(s.Edits, func(e remediationplan.Edit) bool { return !e.Forces })
	}
	leaves, inside := steps("1.4.0", covering("^2.3.0", "1.4.0"))
	if !writes(leaves) || writes(inside) || len(leaves.Needs)+len(inside.Needs) != 0 || !leaves.Moves[0].Own || inside.Moves[0].Own {
		t.Errorf("one is covered: %+v and %+v", leaves, inside)
	}
	// With both covered, the step of the project's own copy writes it, and the other one needs that step.
	leaves, inside = steps("2.1.0", covering("^2.3.0", "1.4.0", "2.1.0"))
	if writes(leaves) || !writes(inside) || !slices.Equal(leaves.Needs, []string{inside.ID}) || len(inside.Needs) != 0 {
		t.Errorf("both are covered: %+v and %+v", leaves, inside)
	}
	leaves, inside = steps("", covering("", "1.4.0"))
	if writes(leaves) || writes(inside) || !says(leaves, "commands", remediationplan.ReasonDeclarationCovers) || !says(inside, "commands", remediationplan.ReasonDeclarationCovers) || leaves.Edits[0].File == "" {
		t.Errorf("Audit cannot write it: %+v and %+v", leaves, inside)
	}
}
