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
	// The same copy, moved by a next step.
	stepped := &project{}
	stepped.leave("refresh", "x", "1.0.0@x", "3.0.0", facts.Edge{To: "1.0.0@x", Manifest: "wanted.json", Name: "x", Range: ">=1"})
	later := member("x", "3.0.0", "1.0.0@x")
	later.Action.Change = "major"
	stepped.set(digest.ClassRefresh, later)
	// One version that goes to two releases has the higher line of the two.
	apart := &project{}
	apart.leave("override", "x", "1.0.0@x", "2.0.0", library("y", "1.0.0"))
	apart.leave("override", "x", "1.0.0@y", "1.2.0", library("y", "1.0.0"))
	two := member("x", "", "1.0.0@x", "1.0.0@y")
	two.Package.Moves = []digest.Move{{From: "1.0.0", To: "2.0.0", Locations: 1}, {From: "1.0.0", To: "1.2.0", Locations: 1}}
	apart.set(digest.ClassOverride, two)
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
		{name: "own copy, moved by a next step", p: stepped, id: "pkg:app:x", line: leaves, move: leaves},
		{name: "one version to two releases", p: apart, id: "pkg:app:x", line: leaves, move: leaves},
		{name: "a saved size needs no scheme", p: pressed("3.0.0", "1.0.0@x"), id: "pkg:app:x", line: leaves, move: leaves, noVersion: true},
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

	// Each declaration that an action edits is an edit.
	p := &project{}
	wide := upgrade("wide", "1.2.0", "r")
	wide.ManifestEdits = append(wide.ManifestEdits, facts.Edge{To: wide.Location, Manifest: "other/wanted.json", Name: "wide", Range: "1.0.0"})
	p.do(wide)
	if s := stepOf(t, planned(t, p.withoutRows()), "direct-upgrade:1.0.0@wide"); s.Kind != remediationplan.KindChange || !slices.Equal(s.Edits, []remediationplan.Edit{
		{File: "app/wanted.json", Value: "wide", Before: "~1.0.0", Target: "1.2.0"},
		{File: "app/other/wanted.json", Value: "wide", Before: "1.0.0", Target: "1.2.0"}}) {
		t.Errorf("%+v", s)
	}
	// What such a project has open stands in the plan. It has no rows to look at.
	p = &project{}
	unsized := upgrade("unsized", "1.2.0", "r")
	unsized.ChangeSize = "unknown"
	p.do(unsized)
	if s := stepOf(t, planned(t, p.withoutRows()), "direct-upgrade:1.0.0@unsized"); !slices.Contains(s.Open, remediationplan.Open{
		About: "line", Reason: remediationplan.ReasonLineNotStated, Look: "the version texts in remediation.json, plan.actions[0]"}) {
		t.Errorf("open %+v", s.Open)
	}

	// The actions of a plan without rows follow the same table.
	p = &project{}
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
		if above := tc.reason == remediationplan.ReasonRuntimeAboveTarget; above != slices.Contains(s.Open, remediationplan.Open{
			About: "runtime", Reason: tc.reason, Look: "release x 1.2.0 in its registry; dependencies.jsonl, rt:app:engine"}) {
			t.Errorf("%s: open %+v", tc.status, s.Open)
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
	// One version at two locations: the step waits when one of them does, whichever stands first.
	for _, first := range []bool{true, false} {
		p = &project{}
		p.raise("11.0.0", "exact")
		a, b := refresh("x", "1.0.0@a", "1.2.0", "r"), refresh("x", "1.0.0@b", "1.2.0", "r")
		if first {
			a.Prerequisite = "runtime-upgrade"
		} else {
			b.Prerequisite = "runtime-upgrade"
		}
		p.do(a, b)
		p.set(digest.ClassRefresh, member("x", "1.2.0", "1.0.0@a", "1.0.0@b"))
		plan := planned(t, p.source())
		check(fmt.Sprint("one of two locations waits, the first: ", first), stepOf(t, plan, "pkg:app:x"), needed, "")
		if u := unitOf(t, plan, "pkg:app:x"); u.Parent != "runtime:engine" {
			t.Errorf("stands on %s", u.Parent)
		}
	}
	// A location that neither the plan nor a next step names. Its row says that it comes from a next step.
	p = &project{}
	p.raise("11.0.0", "exact")
	p.do(upgrade("big", "2.0.0", "r"))
	p.add(row("big", digest.ClassMajor, "2.0.0", "major"))
	m := member("x", "1.2.0", "1.0.0@x")
	m.Basis = "step"
	cut := member("y", "1.2.0", "1.0.0@y")
	cut.Basis, cut.EcosystemDetail = "step", nil
	p.set(digest.ClassRefresh, m, cut)
	plan := planned(t, p.source())
	check("a location that nothing names", stepOf(t, plan, "pkg:app:x"), open, remediationplan.ReasonRuntimeRequirementNotSaved)
	for _, id := range []string{"pkg:app:x", "pkg:app:y"} {
		if s := stepOf(t, plan, id); !says(s, "clears", remediationplan.ReasonJudgedWithWholePlan) {
			t.Errorf("%s: open %+v", id, s.Open)
		}
	}
	// A plan with the raise and without a baseline: the action names the runtime, and what it runs on is not known.
	p = &project{}
	p.raise("11.0.0", "exact")
	p.runtime = nil
	p.add(row("x", digest.ClassBump, "1.2.0", "minor"))
	if r := planned(t, p.source()).Runtimes[0]; r.ID != "engine" || r.Line != "" || r.LineStatus != remediationplan.StatusUnknown {
		t.Errorf("%+v", r)
	}
	// So a row that needs the raise is not known to wait for it.
	p.records[len(p.records)-1].Target.RuntimeStatus = "needs_recommended"
	check("a raise without a baseline", stepOf(t, planned(t, p.source()), "dep:app/wanted.json:x"), open, remediationplan.ReasonRuntimeNotStated)
}

func TestForcedIsReadOrOpen(t *testing.T) {
	of := func(name, action string, ranges ...string) Source {
		p := &project{}
		var selectors []facts.Edge
		for i, rng := range ranges {
			selectors = append(selectors, library(fmt.Sprint("library ", i), rng))
		}
		p.leave(action, name, "1.0.0@x", "2.0.0", selectors...)
		m := member(name, "2.0.0", "1.0.0@x")
		m.ID = "pkg:app:x"
		p.set(digest.ClassOverride, m)
		p.add(row("plain", digest.ClassBump, "1.0.1", "patch"))
		return p.source()
	}
	with := func(ranges ...string) Source { return of("x", "override", ranges...) }
	for _, tc := range []struct {
		name   string
		s      Source
		forced string
	}{
		{"a range that nobody can read", with("latest or so"), remediationplan.ForcedNotKnown},
		{"no range is saved", with(), remediationplan.ForcedNotKnown},
		{"a range without a text", with(""), remediationplan.ForcedNotKnown},
		{"a range that admits the release", with("latest or so", ">=1.0.0"), remediationplan.ForcedNotKnown},
		{"one more range excludes it", with("latest or so", "^1.0.0"), remediationplan.ForcedYes},
		{"a version that an owner forces", of("x", "owner-override", "^1.0.0"), remediationplan.ForcedYes},
		{"an alias that excludes it", with("npm:x@^1.0.0"), remediationplan.ForcedYes},
		{"an alias with a scope", of("@scope/x", "override", "npm:@scope/x@ ^1.0.0"), remediationplan.ForcedYes},
		{"an alias that admits it", with("npm:x@>=1.0.0"), remediationplan.ForcedNotKnown},
		// Audit reads none of these: each is another form, or names no package or another one.
		{"an alias of another package", with("npm:@scope/other@^1.0.0"), remediationplan.ForcedNotKnown},
		{"an alias without a name", with("npm:^1.0.0"), remediationplan.ForcedNotKnown},
		{"an alias with an empty name", with("npm:@^1.0.0"), remediationplan.ForcedNotKnown},
		{"an alias with a name that Audit does not accept", of("X", "override", "npm:X@^1.0.0"), remediationplan.ForcedNotKnown},
		{"another registry", with("jsr:@scope/x@^1.0.0"), remediationplan.ForcedNotKnown},
		{"a workspace", with("workspace:x@^1.0.0"), remediationplan.ForcedNotKnown},
		{"a patch", with("patch:x@^1.0.0"), remediationplan.ForcedNotKnown},
		{"a repository", with("github:u/x@1.0.0"), remediationplan.ForcedNotKnown},
		{"an address", with("https://h/x@1.0.0"), remediationplan.ForcedNotKnown},
	} {
		p := planned(t, tc.s)
		s, u := stepOf(t, p, "pkg:app:x"), unitOf(t, p, "pkg:app:x")
		if s.Forced != tc.forced || says(s, "forced", remediationplan.ReasonRangeNotRead) != (tc.forced == remediationplan.ForcedNotKnown) {
			t.Errorf("%s: %s, open %+v", tc.name, s.Forced, s.Open)
		}
		if u.Kind != remediationplan.UnitForced || !slices.Equal(u.Marks, []string{remediationplan.MarkForcedVersion}) || p.Shape != remediationplan.ShapeOneStack {
			t.Errorf("%s: unit %+v in %s", tc.name, u, p.Shape)
		}
	}
	// An edge under another name asks for another package, and its range is not about this one. An alias
	// says itself what it is about.
	for rng, want := range map[string]string{"^1.0.0": remediationplan.ForcedNotKnown, "npm:x@^1.0.0": remediationplan.ForcedYes} {
		p := &project{}
		p.leave("override", "x", "1.0.0@x", "2.0.0", facts.Edge{From: "lib", Name: "other", Range: rng})
		p.set(digest.ClassOverride, member("x", "2.0.0", "1.0.0@x"))
		if s := stepOf(t, planned(t, p.source()), "pkg:app:x"); s.Forced != want || says(s, "forced", remediationplan.ReasonRangeNotRead) != (want == remediationplan.ForcedNotKnown) {
			t.Errorf("%s under another name: %s, open %+v", rng, s.Forced, s.Open)
		}
	}
	// The project's own declaration is no range that a library asks for.
	own := &project{}
	own.leave("override", "x", "1.0.0@x", "2.0.0", root("x"))
	own.set(digest.ClassOverride, member("x", "2.0.0", "1.0.0@x"))
	if s := stepOf(t, planned(t, own.source()), "pkg:app:x"); s.Forced != remediationplan.ForcedNotKnown {
		t.Errorf("only the project's declaration excludes it: %s", s.Forced)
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
		// Nobody read what stands there. The installed version is no text of a manifest.
		got := stepOf(t, planned(t, s), "pkg:app:x")
		if got.Edits[0].Before != "" || got.Edits[0].Absent || !got.Edits[0].Forces || !says(got, "edits.before", remediationplan.ReasonValueNotRead) || got.Moves[0].From != "1.0.0" {
			t.Errorf("%d commands: %+v, moves %+v, open %+v", commands, got.Edits, got.Moves, got.Open)
		}
	}

	// An action of the plan can be a forced version. Its ranges are those of today.
	p := &project{}
	a := refresh("x", "1.0.0@x", "2.0.0", "r")
	a.Action, a.Selectors = "intermediate-refresh", []facts.Edge{library("y", "^1.0.0")}
	p.do(a)
	p.set(digest.ClassOverride, member("x", "2.0.0", "1.0.0@x"))
	got := stepOf(t, planned(t, p.source()), "pkg:app:x")
	if got.Forced != remediationplan.ForcedYes || !got.Edits[0].Forces || !says(got, "forced", remediationplan.ReasonRangeJudgedBeforePlan) || len(got.Needs) != 0 {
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
