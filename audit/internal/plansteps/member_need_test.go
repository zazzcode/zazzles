package plansteps

import (
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

// stating adds to a member what one of its releases needs, as its row has it.
func stating(m digest.Record, version, status, requires string) digest.Record {
	release := digest.PackageRelease{Version: version, RuntimeStatus: status}
	if requires != "" {
		release.Runtime = map[string]string{"engine": requires, "other": "3"}
	}
	m.Package.Releases = append(m.Package.Releases, release)
	return m
}

const notSaved = remediationplan.ReasonRuntimeRequirementNotSaved

func TestMemberReadsTheNeedOfItsRelease(t *testing.T) {
	const met, needed, open = remediationplan.RuntimeMet, remediationplan.RuntimeNeeded, remediationplan.RuntimeNotVerified
	for _, tc := range []struct{ status, requires, current, basis, state, reason string }{
		{"met_by_current", ">=12", "11.0.0", "exact", met, ""},
		{"met_by_current", "", "", "", met, ""},
		{"needs_recommended", ">=12", "11.0.0", "floor", needed, ""},
		{"needs_recommended", ">=12", "", "", open, remediationplan.ReasonRuntimeNotStated},
		{"needs_recommended", ">=12", "11.0.0", "unbound", open, remediationplan.ReasonRuntimeNotStated},
		{"exceeds_recommended", ">=99", "11.0.0", "exact", open, remediationplan.ReasonRuntimeAboveTarget},
		{"unknown", "newest", "11.0.0", "exact", open, remediationplan.ReasonRuntimeRequirementUnknown},
	} {
		// The same release in a declared row, in a member that the plan moves and in two that a next step moves.
		p := &project{}
		p.raise(tc.current, tc.basis)
		moved := refresh("planned", "1.0.0@planned", "1.2.0", "r")
		moved.Prerequisite, moved.PrerequisiteReason = "runtime-upgrade", "current_runtime_unknown"
		p.do(upgrade("declared", "1.2.0", "r"), moved)
		p.leave("refresh", "later", "1.0.0@later", "1.2.0", library("y", "^1.0.0"))
		p.leave("override", "forced", "1.0.0@forced", "1.2.0", library("y", "1.0.0"))
		p.add(row("declared", digest.ClassBump, "1.2.0", "minor", func(r *digest.Record) {
			r.Target.RuntimeStatus, r.Target.Runtime = tc.status, map[string]string{"engine": tc.requires}
		}))
		p.set(digest.ClassRefresh, stating(member("planned", "1.2.0", "1.0.0@planned"), "1.2.0", tc.status, tc.requires),
			stating(member("later", "1.2.0", "1.0.0@later"), "1.2.0", tc.status, tc.requires))
		p.set(digest.ClassOverride, stating(member("forced", "1.2.0", "1.0.0@forced"), "1.2.0", tc.status, tc.requires))
		plan := planned(t, p.source())
		for _, id := range []string{"dep:app/wanted.json:declared", "pkg:app:planned", "pkg:app:later", "pkg:app:forced"} {
			s := stepOf(t, plan, id)
			if s.Runtime.State != tc.state || s.Runtime.Requires != tc.requires {
				t.Errorf("%s with %s on %q %s: %+v, want %s", id, tc.status, tc.current, tc.basis, s.Runtime, tc.state)
			}
			var reasons []string
			for _, o := range s.Open {
				if o.About == "runtime" || o.About == "runtime.requires" {
					reasons = append(reasons, o.Reason)
				}
			}
			if want := slices.DeleteFunc([]string{tc.reason}, func(r string) bool { return r == "" }); !slices.Equal(reasons, want) {
				t.Errorf("%s with %s on %q %s: open %v, want %v", id, tc.status, tc.current, tc.basis, reasons, want)
			}
		}
	}
}

// A row that says nothing about the release leaves the answer that the plan or the next step gives.
func TestMemberWithoutAnEntryForItsRelease(t *testing.T) {
	for _, m := range []digest.Record{member("x", "1.2.0", "1.0.0@x"),
		stating(member("x", "1.2.0", "1.0.0@x"), "1.3.0", "met_by_current", ">=1")} {
		p := &project{}
		p.raise("11.0.0", "exact")
		p.leave("override", "x", "1.0.0@x", "1.2.0", library("y", "1.0.0"))
		p.set(digest.ClassOverride, m)
		s := stepOf(t, planned(t, p.source()), "pkg:app:x")
		if s.Runtime != (remediationplan.StepRuntime{State: remediationplan.RuntimeNotVerified}) || !says(s, "runtime", notSaved) {
			t.Errorf("%+v, open %+v", s.Runtime, s.Open)
		}
	}
}

// The values are those of a real project: its forced release needs a later patch of the runtime's line.
func TestForcedVersionStandsOnTheRuntimeThatItNeeds(t *testing.T) {
	for _, tc := range []struct{ status, state, parent string }{
		{"needs_recommended", remediationplan.RuntimeNeeded, "runtime:engine"},
		{"met_by_current", remediationplan.RuntimeMet, remediationplan.PlaceCommon},
	} {
		p := &project{}
		p.raise("22.0.0", "exact")
		p.leave("override", "vite", "8.3.0@vite", "8.4.5", library("builder", "8.3.0"))
		p.add(row("small", digest.ClassBump, "1.0.1", "patch"))
		p.set(digest.ClassOverride, stating(member("vite", "8.4.5", "8.3.0@vite"), "8.4.5", tc.status, "^20.19.0 || >=22.12.0"))
		plan := planned(t, p.source())
		s := stepOf(t, plan, "pkg:app:vite")
		if s.Forced != remediationplan.ForcedYes || s.Runtime.State != tc.state || s.Runtime.Requires != "^20.19.0 || >=22.12.0" {
			t.Errorf("%s: forced %s, %+v", tc.status, s.Forced, s.Runtime)
		}
		if u := unitOf(t, plan, s.ID); u.Parent != tc.parent {
			t.Errorf("%s: it stands on %s, want %s", tc.status, u.Parent, tc.parent)
		}
	}
}

func TestMemberWithSeveralReleases(t *testing.T) {
	// moving is a member whose copies move to two releases, of which only 2.0.0 waits for the runtime.
	moving := func(first, second string) remediationplan.Project {
		p := &project{}
		p.raise("11.0.0", "exact")
		p.leave("override", "x", first, "1.2.0", library("y", versionAt(first)))
		p.leave("override", "x", second, "2.0.0", library("y", versionAt(second)))
		m := member("x", "", first, second)
		m.Package.Moves = []digest.Move{{From: versionAt(first), To: "1.2.0", Locations: 1}, {From: versionAt(second), To: "2.0.0", Locations: 1}}
		p.set(digest.ClassOverride, stating(stating(m, "1.2.0", "met_by_current", ">=10"), "2.0.0", "needs_recommended", ">=12"))
		return planned(t, p.source())
	}
	// Two versions stand in two places, each with the need of its own release.
	plan := moving("1.0.0@x", "1.1.0@x")
	for id, want := range map[string][]string{"pkg:app:x@1.0.0": {remediationplan.RuntimeMet, ">=10"}, "pkg:app:x@1.1.0": {remediationplan.RuntimeNeeded, ">=12"}} {
		s := stepOf(t, plan, id)
		same(t, id, []string{s.Runtime.State, s.Runtime.Requires}, want)
	}
	// One version is one step. It waits, and names the requirement for which it does.
	s := stepOf(t, moving("1.0.0@x", "1.0.0@y"), "pkg:app:x")
	same(t, "one version", []string{s.Runtime.State, s.Runtime.Requires}, []string{remediationplan.RuntimeNeeded, ">=12"})
}
