package plansteps

import (
	"fmt"
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

func TestLineOfAStep(t *testing.T) {
	const leaves, inside, open, none = remediationplan.LineLeaves, remediationplan.LineInside, remediationplan.LineNotStated, remediationplan.LineNoValue
	declared := func(from, change string) *project {
		p := &project{}
		p.add(row("x", digest.ClassBump, "9.0.0", change, func(r *digest.Record) { r.Installed = from }))
		return p
	}
	// A declared dependency's own copy that a refresh moves, or a child's.
	refreshed := func(own bool, to, change string) *project {
		p := &project{}
		a := refresh("x", "1.0.0@x", to, "r")
		a.ChangeSize = change
		if own {
			a.Selectors = append(a.Selectors, facts.Edge{To: a.Location, Manifest: "wanted.json", Name: "x", Range: ">=1"})
		}
		p.do(a)
		m := member("x", to, "1.0.0@x")
		m.Action.Change = change
		p.set(digest.ClassRefresh, m)
		return p
	}
	pressed := func(to string, locations ...string) *project {
		p := &project{}
		for _, l := range locations {
			p.leave("override", "x", l, to, library("y", versionAt(l)))
		}
		m := member("x", to, locations...)
		m.Action.Change = "major"
		p.set(digest.ClassOverride, m)
		return p
	}
	removed := &project{}
	removed.add(row("x", digest.ClassRemove, "", ""))
	for _, tc := range []struct {
		name      string
		p         *project
		id        string
		line      string
		noLines   string // the line where versions state none
		move      string
		noVersion bool
	}{
		{name: "major", p: declared("1.0.0", "major"), line: leaves, move: leaves},
		{name: "minor", p: declared("1.0.0", "minor"), line: inside, move: inside},
		{name: "minor below 1.0", p: declared("0.79.0", "minor"), line: leaves, move: leaves},
		{name: "minor below 1.0 with a v", p: declared("v0.79.0", "minor"), line: leaves, move: leaves},
		{name: "patch below 1.0", p: declared("0.79.0", "patch"), line: inside, move: inside},
		{name: "a fourth number", p: declared("1.0.0", "revision"), line: inside, move: inside},
		{name: "size not known", p: declared("1.0.0", "unknown"), line: open, move: open},
		{name: "size not saved", p: declared("1.0.0", ""), line: open, move: open},
		{name: "own copy, no manifest changes", p: refreshed(true, "3.0.0", "major"), id: "pkg:app:x", line: leaves, move: leaves},
		{name: "own copy inside", p: refreshed(true, "1.2.0", "minor"), id: "pkg:app:x", line: inside, move: inside},
		{name: "a child", p: refreshed(false, "3.0.0", "major"), id: "pkg:app:x", line: none, noLines: none, move: leaves},
		{name: "a forced version", p: pressed("3.0.0", "1.0.0@x"), id: "pkg:app:x", line: leaves, move: leaves},
		{name: "a forced version, measured for each pair", p: pressed("2.3.0", "2.0.0@x", "2.1.0@y"), id: "pkg:app:x", line: inside, move: inside},
		{name: "no scheme to measure with", p: pressed("2.3.0", "2.0.0@x", "2.1.0@y"), id: "pkg:app:x", line: open, move: open, noVersion: true},
		{name: "a removal", p: removed, line: none, noLines: none},
	} {
		if tc.id == "" {
			tc.id = "dep:app/wanted.json:x"
		}
		source := tc.p.source()
		if tc.noVersion {
			source.Versions = nil
		}
		s := stepOf(t, planned(t, source), tc.id)
		if s.Line != tc.line || says(s, "line", remediationplan.ReasonLineNotStated) != (tc.line == open) {
			t.Errorf("%s: line %s, want %s, open %+v", tc.name, s.Line, tc.line, s.Open)
		}
		if tc.move != "" && s.Moves[0].Line != tc.move {
			t.Errorf("%s: move %+v, want %s", tc.name, s.Moves[0], tc.move)
		}
		source.VersionsStateLines = false
		want := tc.noLines
		if want == "" {
			want = open
		}
		if s := stepOf(t, planned(t, source), tc.id); s.Line != want || says(s, "line", remediationplan.ReasonLineNotStated) {
			t.Errorf("%s, where versions state no line: %s, want %s, open %+v", tc.name, s.Line, want, s.Open)
		}
	}

	// The actions of a plan without rows follow the same table.
	p := &project{}
	own, child := upgrade("own", "2.0.0", "r"), refresh("child", "1.0.0@child", "3.0.0", "r")
	own.ChangeSize, child.ChangeSize = "major", "major"
	own.ManifestEdit, own.ManifestEdits = false, nil
	p.do(own, child)
	plan := planned(t, p.withoutRows())
	if s := stepOf(t, plan, "direct-upgrade:1.0.0@own"); s.Line != leaves || s.Kind != remediationplan.KindRefresh || s.Edits[0].File != "app/installed.lock" {
		t.Errorf("%+v", s)
	}
	if s := stepOf(t, plan, "child-refresh:1.0.0@child"); s.Line != none || s.Moves[0].Line != leaves || s.Place != remediationplan.PlaceOptionB {
		t.Errorf("%+v", s)
	}
}

func TestRuntimeOfAStep(t *testing.T) {
	const met, needed, open = remediationplan.RuntimeMet, remediationplan.RuntimeNeeded, remediationplan.RuntimeNotVerified
	check := func(name string, s remediationplan.Step, state, reason string) {
		t.Helper()
		if s.Runtime.State != state || (s.Runtime.Runtime == "engine") != (state == needed) {
			t.Errorf("%s: %+v, want %s", name, s.Runtime, state)
		}
		for _, r := range []string{remediationplan.ReasonRuntimeNotStated, remediationplan.ReasonRuntimeRequirementUnknown,
			remediationplan.ReasonRuntimeRequirementNotSaved, remediationplan.ReasonRuntimeAboveTarget} {
			if says(s, "runtime", r) != (r == reason) {
				t.Errorf("%s: open %+v, want %q", name, s.Open, reason)
			}
		}
	}
	// A declared row. Its action always says that the release waits, so the row is asked first.
	for _, tc := range []struct{ status, current, basis, state, reason string }{
		{"met_by_current", "11.0.0", "exact", met, ""},
		{"needs_recommended", "11.0.0", "floor", needed, ""},
		{"needs_recommended", "", "", open, remediationplan.ReasonRuntimeNotStated},
		{"needs_recommended", "11.0.0", "unbound", open, remediationplan.ReasonRuntimeNotStated},
		{"exceeds_recommended", "11.0.0", "exact", open, remediationplan.ReasonRuntimeAboveTarget},
		{"unknown", "11.0.0", "exact", open, remediationplan.ReasonRuntimeRequirementUnknown},
	} {
		p := &project{}
		p.raise(tc.current, tc.basis)
		a := upgrade("x", "1.2.0", "r")
		a.Prerequisite = "runtime-upgrade"
		p.do(a)
		p.add(row("x", digest.ClassBump, "1.2.0", "minor", func(r *digest.Record) {
			r.Target.RuntimeStatus, r.Target.Runtime = tc.status, map[string]string{"engine": ">=12", "other": "3"}
		}))
		plan := planned(t, p.source())
		s := stepOf(t, plan, "dep:app/wanted.json:x")
		check("row with "+tc.status+" on "+tc.current+" "+tc.basis, s, tc.state, tc.reason)
		if s.Runtime.Requires != ">=12" || says(s, "runtime.requires", remediationplan.ReasonRuntimeRequirementNotSaved) {
			t.Errorf("requires %q, open %+v", s.Runtime.Requires, s.Open)
		}
		r := plan.Runtimes[0]
		if line := map[string]string{"11.0.0": "11.x"}[tc.current]; r.Line != line || r.TargetLine != "17.x" || r.LineStatus != remediationplan.StatusEOL ||
			r.Change != remediationplan.ChangeRaise || r.Source != "rt:app:engine" || r.PublisherStatus != remediationplan.StatusUnknown {
			t.Errorf("%+v", r)
		}
	}
	// The first line of the table: without a runtime action everything was judged on the current runtime,
	// whatever the row compared.
	for _, status := range []string{"needs_recommended", "exceeds_recommended", "unknown"} {
		p := &project{runtime: &facts.RuntimeBaseline{Runtime: "engine", Current: "11.0.0", CurrentBasis: "exact"}}
		p.do(upgrade("x", "1.2.0", "r"))
		p.add(row("x", digest.ClassBump, "1.2.0", "minor", func(r *digest.Record) { r.Target.RuntimeStatus = status }))
		check("no runtime action, row with "+status, stepOf(t, planned(t, p.source()), "dep:app/wanted.json:x"), met, "")
	}
	// An action, as a member of a set and as a step of its own.
	for _, tc := range []struct {
		name, prerequisite, why string
		raise                   bool
		state, reason           string
	}{
		{"no runtime action", "runtime-upgrade", "", false, met, ""},
		{"no prerequisite", "", "", true, met, ""},
		{"a prerequisite", "runtime-upgrade", "", true, needed, ""},
		{"the runtime is not known", "runtime-upgrade", "current_runtime_unknown", true, open, remediationplan.ReasonRuntimeNotStated},
		{"the requirement is not known", "runtime-upgrade", "release_requirement_unknown", true, open, remediationplan.ReasonRuntimeRequirementUnknown},
	} {
		p := &project{}
		if tc.raise {
			p.raise("11.0.0", "exact")
		}
		a := refresh("x", "1.0.0@x", "1.2.0", "r")
		a.Prerequisite, a.PrerequisiteReason = tc.prerequisite, tc.why
		p.do(a)
		p.set(digest.ClassRefresh, member("x", "1.2.0", "1.0.0@x"))
		for _, s := range []remediationplan.Step{stepOf(t, planned(t, p.source()), "pkg:app:x"),
			stepOf(t, planned(t, p.withoutRows()), "child-refresh:1.0.0@x")} {
			check(tc.name+", "+s.ID, s, tc.state, tc.reason)
			if says(s, "runtime.requires", remediationplan.ReasonRuntimeRequirementNotSaved) != (tc.state == needed) {
				t.Errorf("%s: open %+v", tc.name, s.Open)
			}
		}
	}
	// A next step that is a refresh or a forced version.
	for _, raise := range []bool{true, false} {
		for class, action := range map[string]string{digest.ClassRefresh: "refresh", digest.ClassOverride: "override"} {
			p := &project{}
			state, reason := met, ""
			if raise {
				p.raise("11.0.0", "exact")
				state, reason = open, remediationplan.ReasonRuntimeRequirementNotSaved
			}
			p.leave(action, "x", "1.0.0@x", "1.2.0", library("y", "1.0.0"))
			p.set(class, member("x", "1.2.0", "1.0.0@x"))
			check("next step "+action, stepOf(t, planned(t, p.source()), "pkg:app:x"), state, reason)
		}
	}
	// A package that a step moves on the side can wait for the runtime, and the step then does.
	p := &project{}
	p.raise("11.0.0", "exact")
	side := refresh("side", "1.0.0@side", "1.2.0", "r")
	side.Prerequisite = "runtime-upgrade"
	p.do(upgrade("x", "1.2.0", "r"), side)
	p.add(row("x", digest.ClassBump, "1.2.0", "minor"))
	check("a move that waits", stepOf(t, planned(t, p.source()), "dep:app/wanted.json:x"), needed, "")
}

func TestForcedIsReadOrOpen(t *testing.T) {
	with := func(ranges ...string) Source {
		p := &project{}
		var selectors []facts.Edge
		for i, rng := range ranges {
			selectors = append(selectors, library(fmt.Sprint("library ", i), rng))
		}
		p.leave("override", "x", "1.0.0@x", "2.0.0", selectors...)
		p.set(digest.ClassOverride, member("x", "2.0.0", "1.0.0@x"))
		p.add(row("plain", digest.ClassBump, "1.0.1", "patch"))
		return p.source()
	}
	for _, tc := range []struct {
		name   string
		s      Source
		forced string
	}{
		{"a range that nobody can read", with("latest or so"), remediationplan.ForcedNotKnown},
		{"no range is saved", with(), remediationplan.ForcedNotKnown},
		{"a range that admits the release", with("latest or so", ">=1.0.0"), remediationplan.ForcedNotKnown},
		{"one more range excludes it", with("latest or so", "^1.0.0"), remediationplan.ForcedYes},
		{"an alias that excludes it", with("npm:@scope/other@^1.0.0"), remediationplan.ForcedYes},
		{"an alias that admits it", with("npm:other@>=1.0.0"), remediationplan.ForcedNotKnown},
	} {
		p := planned(t, tc.s)
		s, u := stepOf(t, p, "pkg:app:x"), unitOf(t, p, "pkg:app:x")
		if s.Forced != tc.forced || says(s, "forced", remediationplan.ReasonRangeNotRead) != (tc.forced == remediationplan.ForcedNotKnown) {
			t.Errorf("%s: %s, open %+v", tc.name, s.Forced, s.Open)
		}
		if u.Kind != remediationplan.UnitForced || !slices.Equal(u.NeedsWord, []string{remediationplan.WordForcedVersion}) || p.Shape != remediationplan.ShapeOneStack {
			t.Errorf("%s: unit %+v in %s", tc.name, u, p.Shape)
		}
	}
	s := with("^1.0.0")
	s.Ranges = nil
	if got := stepOf(t, planned(t, s), "pkg:app:x"); got.Forced != remediationplan.ForcedNotKnown {
		t.Errorf("without a matcher: %s", got.Forced)
	}

	// The file is known only where Audit printed the command that writes it.
	for commands, file := range map[int]string{0: "", 1: "app/wanted.json"} {
		s := with("^1.0.0")
		for i := range s.Records {
			if s.Records[i].Kind == digest.KindPackage {
				s.Records[i].Action.Commands = s.Records[i].Action.Commands[:commands]
			}
		}
		if got := stepOf(t, planned(t, s), "pkg:app:x"); got.Edits[0].File != file || says(got, "edits.file", remediationplan.ReasonValueNotRead) != (file == "") {
			t.Errorf("%d commands: %+v, open %+v", commands, got.Edits, got.Open)
		}
	}

	// An action of the plan can be a forced version. Its ranges are those of today.
	p := &project{}
	a := refresh("x", "1.0.0@x", "2.0.0", "r")
	a.Action, a.Selectors = "intermediate-refresh", []facts.Edge{library("y", "^1.0.0")}
	p.do(a)
	p.set(digest.ClassOverride, member("x", "2.0.0", "1.0.0@x"))
	got := stepOf(t, planned(t, p.source()), "pkg:app:x")
	if got.Forced != remediationplan.ForcedYes || !says(got, "forced", remediationplan.ReasonRangeJudgedBeforePlan) || len(got.Needs) != 0 {
		t.Errorf("%s, needs %v, open %+v", got.Forced, got.Needs, got.Open)
	}
	// Where the plan moves the copy first, the next step forces it, and both are steps.
	p = &project{}
	p.do(refresh("x", "1.0.0@x", "1.2.0", "r"))
	p.leave("override", "x", "1.0.0@x", "2.0.0", library("y", "^1.0.0"))
	first, second := member("x", "1.2.0", "1.0.0@x"), member("x", "2.0.0", "1.0.0@x")
	second.ID, second.Clears = "pkg:app:x again", &digest.Cleared{}
	p.set(digest.ClassRefresh, first)
	p.set(digest.ClassOverride, second)
	plan := planned(t, p.source())
	if got := stepOf(t, plan, "pkg:app:x again"); got.Forced != remediationplan.ForcedYes || says(got, "forced", remediationplan.ReasonRangeJudgedBeforePlan) {
		t.Errorf("%s, open %+v", got.Forced, got.Open)
	}
}
