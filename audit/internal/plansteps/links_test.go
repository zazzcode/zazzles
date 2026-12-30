package plansteps

import (
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

// saved are the releases of a run, by name and version, with what each needs beside it.
type saved map[string]map[string]string

func (s saved) peers(name, version string) (map[string]string, bool) {
	peers, known := s[name+"@"+version]
	return peers, known
}

const dep = "dep:app/wanted.json:"

// Two major upgrades share a planned pull request when a saved fact says that one needs the other. When
// the fact was not saved or cannot be read, they do not, and the later one names the earlier one.
func TestReleasesLinkUpgrades(t *testing.T) {
	const one, two = "1.0.0", "2.0.0"
	none := map[string]string{}
	of := func(name, rng string) map[string]string { return map[string]string{name: rng} }
	for _, tc := range []struct {
		name               string
		aToday, aNew       map[string]string
		bToday, bNew       map[string]string
		needsA, needsB, on []string // of a, of b, and what b does not know
	}{
		{name: "nothing names the other", aToday: none, aNew: none, bToday: none, bNew: of("c", "^9")},
		{name: "the new release needs the new one", aToday: none, aNew: of("b", "^2"), bToday: none, bNew: none, needsA: []string{dep + "b"}},
		{name: "the same from the other side", aToday: none, aNew: none, bToday: none, bNew: of("a", ">=2"), needsB: []string{dep + "a"}},
		{name: "it takes today's release too", aToday: none, aNew: of("b", "^1 || ^2"), bToday: none, bNew: none},
		{name: "it takes neither", aToday: none, aNew: of("b", "^3"), bToday: none, bNew: none},
		{name: "each needs the new release of the other", aToday: none, aNew: none, bToday: of("a", "^1"), bNew: of("a", "^2"),
			needsA: []string{dep + "b"}, needsB: []string{dep + "a"}},
		{name: "today's release keeps it out, and the new one names nothing", aToday: of("b", "^1"), aNew: none, bToday: none, bNew: none, needsB: []string{dep + "a"}},
		{name: "a release was not saved", aToday: none, aNew: nil, bToday: none, bNew: none, on: []string{dep + "a"}},
		{name: "today's release was not saved", aToday: none, aNew: none, bToday: nil, bNew: none, on: []string{dep + "a"}},
		{name: "a range cannot be read", aToday: none, aNew: of("b", "a text"), bToday: none, bNew: none, on: []string{dep + "a"}},
		{name: "a need is known, and another release is not", aToday: nil, aNew: of("b", "^2"), bToday: none, bNew: none, needsA: []string{dep + "b"}},
	} {
		t.Log(tc.name)
		p := &project{}
		p.add(row("a", digest.ClassMajor, two, "major"), row("b", digest.ClassMajor, two, "major"))
		p.do(upgrade("a", two, "ra"), upgrade("b", two, "rb"))
		releases := saved{}
		for release, peers := range map[string]map[string]string{"a@" + one: tc.aToday, "a@" + two: tc.aNew, "b@" + one: tc.bToday, "b@" + two: tc.bNew} {
			if peers != nil {
				releases[release] = peers
			}
		}
		s := p.source()
		s.Peers = releases.peers
		plan := planned(t, s)
		a, b := stepOf(t, plan, dep+"a"), stepOf(t, plan, dep+"b")
		if !slices.Equal(a.Needs, tc.needsA) || !slices.Equal(b.Needs, tc.needsB) || !slices.Equal(b.OrderUnknown, tc.on) || a.OrderUnknown != nil {
			t.Errorf("a needs %v and does not know %v, b needs %v and does not know %v", a.Needs, a.OrderUnknown, b.Needs, b.OrderUnknown)
		}
		ua, ub := unitOf(t, plan, a.ID), unitOf(t, plan, b.ID)
		if joined := len(tc.needsA)+len(tc.needsB) > 0; joined != (ua.ID == ub.ID) || !joined && (ub.Parent == ua.ID) != (len(tc.on) > 0) {
			t.Errorf("a in %s, b in %s on %s", ua.ID, ub.ID, ub.Parent)
		}
		// Without saved releases nobody was asked, and nothing is said.
		if without := planned(t, p.source()); len(stepOf(t, without, dep+"a").Needs)+len(stepOf(t, without, dep+"b").Needs)+len(stepOf(t, without, dep+"b").OrderUnknown) > 0 {
			t.Error("a run without saved releases links the two")
		}
	}
}

// An order that nobody knows matters between two major upgrades only: the updates stand below each of them
// in any case. A need takes an update along.
func TestUpdatesHaveNoPrecaution(t *testing.T) {
	p := &project{}
	p.add(row("a", digest.ClassMajor, "2.0.0", "major"), row("b", digest.ClassBump, "1.2.0", "minor"), row("c", digest.ClassBump, "1.2.0", "minor"))
	p.do(upgrade("a", "2.0.0", "ra"), upgrade("b", "1.2.0", "rb"), upgrade("c", "1.2.0", "rc"))
	s := p.source()
	s.Peers = saved{"a@1.0.0": {"b": "1.0.0"}, "b@1.0.0": {}, "b@1.2.0": {}, "a@2.0.0": {}}.peers
	plan := planned(t, s)
	b, c := stepOf(t, plan, dep+"b"), stepOf(t, plan, dep+"c")
	if !slices.Equal(b.Needs, []string{dep + "a"}) || unitOf(t, plan, b.ID).ID != unitOf(t, plan, dep+"a").ID {
		t.Errorf("b needs %v and stands in %s", b.Needs, unitOf(t, plan, b.ID).ID)
	}
	if c.OrderUnknown != nil || unitOf(t, plan, c.ID).ID != "common" {
		t.Errorf("c does not know %v and stands in %s", c.OrderUnknown, unitOf(t, plan, c.ID).ID)
	}
}

// Two steps that write one value cannot be taken apart.
func TestOneValueLinksUpgrades(t *testing.T) {
	p := &project{}
	both := func(r *digest.Record) { r.Action.Edits = []string{dep + "shared"} }
	p.add(row("a", digest.ClassMajor, "2.0.0", "major", both), row("b", digest.ClassMajor, "2.0.0", "major", both), row("c", digest.ClassMajor, "2.0.0", "major"))
	p.do(upgrade("a", "2.0.0", "ra"), upgrade("b", "2.0.0", "rb"), upgrade("c", "2.0.0", "rc"))
	plan := planned(t, p.source())
	if a, b := unitOf(t, plan, dep+"a"), unitOf(t, plan, dep+"b"); a.ID != b.ID || a.ID == unitOf(t, plan, dep+"c").ID {
		t.Errorf("a in %s and b in %s", a.ID, b.ID)
	}
}

// Where the copies are not known, the plan has actions and no rows. Those of one joint recommendation move together.
func TestJointActionsAreLinked(t *testing.T) {
	joint := func(name string) facts.PlanAction {
		a := upgrade(name, "2.0.0", "joint-1")
		a.Joint, a.ChangeSize = "joint-1", "major"
		return a
	}
	alone := upgrade("c", "2.0.0", "rc")
	alone.ChangeSize = "major"
	p := &project{}
	p.do(joint("a"), alone, joint("b"))
	plan := planned(t, p.withoutRows())
	a, b, c := "direct-upgrade:1.0.0@a", "direct-upgrade:1.0.0@b", "direct-upgrade:1.0.0@c"
	if got := stepOf(t, plan, a).Needs; !slices.Equal(got, []string{b}) {
		t.Errorf("a needs %v", got)
	}
	if u := unitOf(t, plan, a); u.ID != unitOf(t, plan, b).ID || u.ID == unitOf(t, plan, c).ID || len(stepOf(t, plan, c).Needs) > 0 {
		t.Errorf("a stands in %+v, c in %+v", u, unitOf(t, plan, c))
	}
}

// A project cannot declare one range of a package and force the copies in that range to a release outside it. So a forced
// version comes after the step that writes the declaration anew, and is not in a plan that lacks that step.
func TestAForcedVersionComesAfterItsDeclaration(t *testing.T) {
	const x, forced = dep + "x", "pkg:app:x"
	for _, tc := range []struct {
		name, declared, change string
		target                 string // of the forced copies
		needs                  []string
		parent                 string
	}{
		{"a major upgrade of the package", "^1.0.0", "major", "2.0.0", []string{x}, "option_b"},
		{"the forced release is in today's major version", "^1.0.0", "major", "1.9.0", []string{x}, "option_b"},
		{"an update of the package", "^1.0.0", "minor", "2.0.0", []string{x}, "common"},
		{"the declaration never covered the copies", "^0.9.0", "major", "2.0.0", nil, "tests"},
		{"a declaration that cannot be read", "a text", "major", "2.0.0", []string{x}, "option_b"},
		{"a declaration that was not saved", "", "major", "2.0.0", []string{x}, "option_b"},
	} {
		p := &project{}
		p.leave("override", "x", "1.0.0@x", tc.target, facts.Edge{From: "old@2.0.0", Name: "x", Range: "~1.0.0"})
		p.set(digest.ClassOverride, member("x", tc.target, "1.0.0@x"))
		p.add(row("x", digest.ClassMajor, "2.0.0", tc.change, func(r *digest.Record) { r.Declared = tc.declared }))
		p.do(upgrade("x", "2.0.0", "rx"))
		plan := planned(t, p.source())
		s, u := stepOf(t, plan, forced), unitOf(t, plan, forced)
		if s.Forced != remediationplan.ForcedYes || !slices.Equal(s.Needs, tc.needs) || u.Parent != tc.parent {
			t.Errorf("%s: forced %s, needs %v, stands on %s", tc.name, s.Forced, s.Needs, u.Parent)
		}
	}
	// A refresh writes no declaration, and another package says nothing about this one.
	p := &project{}
	p.leave("override", "x", "1.0.0@x", "2.0.0", facts.Edge{From: "old@2.0.0", Name: "x", Range: "~1.0.0"})
	p.set(digest.ClassOverride, member("x", "2.0.0", "1.0.0@x"))
	refreshed := member("x", "1.2.0", "1.1.0@x")
	refreshed.ID += ":refresh"
	p.set(digest.ClassRefresh, refreshed)
	p.add(row("y", digest.ClassMajor, "2.0.0", "major"))
	p.do(upgrade("y", "2.0.0", "ry"))
	if s := stepOf(t, planned(t, p.source()), forced); len(s.Needs) > 0 {
		t.Errorf("a forced version beside a refresh needs %v", s.Needs)
	}
}
