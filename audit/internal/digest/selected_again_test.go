package digest

import (
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/usage"
)

// againFixture is a plan whose upgrade of zz-parent drops zz-child, which the upgrade of zz-host
// selects again. zz-host clears its own copy.
func againFixture(t *testing.T) *fixture {
	f := newFixture(t)
	f.confirm = &allConfirmed
	f.declare("zz-parent", "^1.0.0", "prod", "1.0.0")
	f.declare("zz-host", "^1.0.0", "prod", "1.0.0")
	f.node(loc("zz-parent"), loc("zz-child"), "zz-child", "1.0.0", "1.0.0")
	f.affected(loc("zz-child"), "zz-child", "1.0.0", "prod", "high", "zz-parent")
	f.affected(loc("zz-host"), "zz-host", "1.0.0", "prod", "high", "zz-host")
	f.rec("rec-parent", "zz-parent", "candidate-found", loc("zz-child"))
	f.rec("rec-host", "zz-host", "candidate-found", loc("zz-host"))
	f.action("parent-upgrade", "zz-parent", loc("zz-parent"), "1.0.0", "1.0.1", "patch", "rec-parent")
	f.action("direct-upgrade", "zz-host", loc("zz-host"), "1.0.0", "1.0.1", "patch", "rec-host")
	f.cover(loc("zz-host"))
	f.remain(loc("zz-child"), facts.ReasonSelectedAgain)
	f.plan.Reconciled = []facts.PlanReconciliation{{Location: loc("zz-child"), Name: "zz-child", Version: "1.0.0",
		Change: "uncovered", Reason: facts.ReasonSelectedAgain, Recommendations: []string{"rec-host"}}}
	return f
}

func unused(names ...string) *usage.Result {
	u := &usage.Result{Schema: usage.Schema, Confidence: usage.Confidence, Complete: true, Files: 1, Categories: usage.Categories,
		Dependencies: map[string]usage.DependencyResult{}}
	for _, name := range names {
		u.Dependencies[name] = usage.DependencyResult{Status: usage.StatusNotFound}
	}
	return u
}

// A copy the plan selects again is in no row's clears, stays open, and names why.
func TestDigestCopySelectedAgain(t *testing.T) {
	for name, c := range map[string]struct {
		usage *usage.Result
		clear int // the copies zz-parent clears
	}{
		"upgrade of the parent": {},
		"removal of the parent": {usage: unused("zz-parent")},
		// The upgrade that would select the copy again is not applied.
		"removal of the host": {usage: unused("zz-host"), clear: 1},
		// With both removed nothing selects the copy any more.
		"removal of both": {usage: unused("zz-parent", "zz-host"), clear: 1},
	} {
		t.Run(name, func(t *testing.T) {
			f := againFixture(t)
			f.usage = c.usage
			records := byID(built(t, f.input()).Records)
			parent, host := records["dep:package.json:zz-parent"], records["dep:package.json:zz-host"]
			if parent.Clears.Copies != c.clear || host.Clears.Copies != 1 || parent.Leaves.Copies != 1-c.clear ||
				parent.Leaves.ByReason[facts.ReasonSelectedAgain] != 1-c.clear {
				t.Fatalf("parent clears %+v leaves %+v, host clears %+v", parent.Clears, parent.Leaves, host.Clears)
			}
		})
	}
}

// A row whose upgrade Audit could not follow to the end says that its clears are not confirmed.
func TestDigestClearsUnconfirmed(t *testing.T) {
	f := againFixture(t)
	f.node(loc("zz-host"), loc("zz-leaf"), "zz-leaf", "1.0.0", "^1.0.0")
	f.affected(loc("zz-leaf"), "zz-leaf", "1.0.0", "prod", "low", "zz-host")
	f.rec("rec-leaf", "zz-host", "candidate-found", loc("zz-leaf"))
	f.action("child-refresh", "zz-leaf", loc("zz-leaf"), "1.0.0", "1.0.1", "patch", "rec-leaf")
	f.cover(loc("zz-leaf"))
	for _, u := range []struct{ location, rec string }{{loc("zz-host"), "rec-host"}, {loc("zz-leaf"), "rec-leaf"}} {
		f.plan.Unconfirmed = append(f.plan.Unconfirmed, facts.PlanUnconfirmed{Location: u.location, Package: "zz-new",
			Reason: "projection_metadata_incomplete", Recommendations: []string{u.rec}})
	}
	var noted []string
	for _, r := range built(t, f.input()).Records {
		if slices.Contains(r.Notes, NoteClearsUnconfirmed) {
			noted = append(noted, r.ID)
		}
	}
	slices.Sort(noted)
	if want := []string{"dep:package.json:zz-host", "pkg:.:refresh:zz-leaf", "set:.:refresh"}; !slices.Equal(noted, want) {
		t.Fatalf("noted %q, want %q", noted, want)
	}
}
