package digest

import (
	"slices"
	"strings"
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

// A count that must be checked says so beside the number and in the row's entry, with the package
// and the reason in words. A doubt about one copy stands on the row that clears it, one about a
// release on the row that installs it.
func TestDigestClearsUnconfirmed(t *testing.T) {
	const hostID, set = "dep:package.json:zz-host", "set:.:refresh"
	for name, c := range map[string]struct {
		doubt  facts.PlanUnconfirmed
		usage  *usage.Result
		noted  []string
		inText string
	}{
		"a copy that can stay": {noted: []string{"pkg:.:refresh:zz-leaf", set},
			doubt:  facts.PlanUnconfirmed{Location: loc("zz-host"), Copy: loc("zz-leaf"), Package: "zz-leaf", Reason: facts.ReasonAffectedMayRemain, Recommendations: []string{"rec-host"}},
			inText: "Clears 1 is not confirmed. `zz-leaf` can still be at an affected version, by the order of the upgrades or the releases the package manager picks: check this copy after the step"},
		"a release that could not be followed": {noted: []string{hostID},
			doubt:  facts.PlanUnconfirmed{Location: loc("zz-host"), Package: "zz-new", Reason: "projection_metadata_incomplete", Recommendations: []string{"rec-host"}},
			inText: "Clears 1 is not confirmed. Audit could not follow what `zz-new` installs (projection_metadata_incomplete): check the lockfile"},
		"a set member that could not be followed": {noted: []string{"pkg:.:refresh:zz-leaf", set},
			doubt:  facts.PlanUnconfirmed{Location: loc("zz-leaf"), Package: "zz-new", Reason: "projection_metadata_incomplete", Recommendations: []string{"rec-leaf"}},
			inText: "Audit could not follow what `zz-new` installs"},
		"an upgrade that is not applied": {usage: unused("zz-host"),
			doubt: facts.PlanUnconfirmed{Location: loc("zz-host"), Package: "zz-new", Reason: "projection_metadata_incomplete", Recommendations: []string{"rec-host"}}},
	} {
		t.Run(name, func(t *testing.T) {
			f := againFixture(t)
			f.usage = c.usage
			f.node(loc("zz-host"), loc("zz-leaf"), "zz-leaf", "1.0.0", "^1.0.0")
			f.node(loc("zz-parent"), loc("zz-leaf"), "zz-leaf", "1.0.0", "^1.0.0")
			f.affected(loc("zz-leaf"), "zz-leaf", "1.0.0", "prod", "low", "zz-host")
			f.rec("rec-leaf", "zz-host", "candidate-found", loc("zz-leaf"))
			f.action("child-refresh", "zz-leaf", loc("zz-leaf"), "1.0.0", "1.0.1", "patch", "rec-leaf")
			f.cover(loc("zz-leaf"))
			f.plan.Unconfirmed = []facts.PlanUnconfirmed{c.doubt}
			out := built(t, f.input())
			data, _ := Render(out.Header, out.Records)
			markdown := string(data)
			var noted []string
			for _, r := range out.Records {
				if slices.Contains(r.Notes, NoteClearsUnconfirmed) {
					noted = append(noted, r.ID)
				}
				if slices.Contains(r.Notes, NoteClearsUnconfirmed) != (r.Clears != nil && len(r.Clears.Unconfirmed) == 1) {
					t.Errorf("%s notes %v clears %+v", r.ID, r.Notes, r.Clears)
				}
			}
			slices.Sort(noted)
			if !slices.Equal(noted, c.noted) {
				t.Fatalf("noted %q, want %q", noted, c.noted)
			}
			rows := 0
			for line := range strings.Lines(markdown) {
				if strings.HasPrefix(line, "| ") && strings.Contains(line, " | 1? | ") {
					rows++
				}
			}
			if rows != min(len(c.noted), 1) || !strings.Contains(markdown, c.inText) {
				t.Fatalf("%d rows with a marked count, want the text %q in\n%s", rows, c.inText, markdown)
			}
		})
	}
}

// Every form of a table entry, also one shortened for its row, names what to check.
func TestDigestShortEntryKeepsUnconfirmed(t *testing.T) {
	r := Record{Kind: KindDependency, ID: "dep:package.json:zz-host", Scope: "dev", Clears: &Cleared{Copies: 2,
		Unconfirmed: []Doubt{{Package: "zz-leaf", Reason: facts.ReasonAffectedMayRemain}}, UnconfirmedMore: 4}}
	if text := entryText(r, view{}, nil, true); !strings.Contains(text, "Clears 2 is not confirmed. `zz-leaf` can still be") || !strings.Contains(text, "4 more to check") {
		t.Fatalf("entry %q", text)
	}
}

// The doubt stands on the row that counts the copy, also when the order decides that: the last
// member of a joint pick and the last of two removals.
func TestDigestDoubtOnTheCountingRow(t *testing.T) {
	removals := func(t *testing.T) *fixture {
		f := newFixture(t)
		f.confirm = &allConfirmed
		for _, name := range []string{"zz-a", "zz-b", "zz-host"} {
			f.declare(name, "^1.0.0", "prod", "1.0.0")
		}
		f.node(loc("zz-a"), loc("zz-child"), "zz-child", "1.0.0", "1.0.0")
		f.node(loc("zz-b"), loc("zz-child"), "zz-child", "1.0.0", "1.0.0")
		f.affected(loc("zz-child"), "zz-child", "1.0.0", "prod", "high", "zz-a", "zz-b")
		f.rec("rec-a", "zz-a", "candidate-found", loc("zz-child"))
		f.action("parent-upgrade", "zz-a", loc("zz-a"), "1.0.0", "1.0.1", "patch", "rec-a")
		f.cover(loc("zz-child"))
		f.usage = unused("zz-a", "zz-b")
		return f
	}
	for name, c := range map[string]struct {
		fixture func(*testing.T) *fixture
		copy    string
	}{
		"joint pick":   {func(t *testing.T) *fixture { return jointFixture(t, true) }, "zz-core"},
		"two removals": {removals, "zz-child"},
	} {
		t.Run(name, func(t *testing.T) {
			f := c.fixture(t)
			f.plan.Unconfirmed = []facts.PlanUnconfirmed{{Location: loc("zz-host"), Copy: loc(c.copy), Package: c.copy, Reason: facts.ReasonAffectedMayRemain, Recommendations: []string{"rec-other"}}}
			out := built(t, f.input())
			id := ""
			for _, copy := range out.Copies {
				if copy.Location == loc(c.copy) {
					id = copy.ID
				}
			}
			counted := 0
			for _, r := range out.Records {
				if r.Clears == nil || r.Order == nil {
					continue
				}
				counts := slices.Contains(r.Clears.Refs, id)
				if counts {
					counted++
				}
				doubted := slices.ContainsFunc(r.Clears.Unconfirmed, func(d Doubt) bool { return d.Reason == facts.ReasonAffectedMayRemain })
				if counts != doubted {
					t.Errorf("%s counts the copy: %v, clears %+v", r.ID, counts, r.Clears)
				}
			}
			if counted != 1 {
				t.Fatalf("%d rows count the copy", counted)
			}
		})
	}
}
