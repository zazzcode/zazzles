package mavenplan

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"example.test/resolver/maven"
	"example.test/resolver/mavenproject"
)

// The tests of this file are for the rule "a step must fit" and for what was built with it:
// companions, forced routes, the readers of a value, the aims, the best plan and the rows.

// advised is a table whose advisories for some versions are written by hand.
type advised struct {
	*table
	ids map[string][]string // name@version to its advisories
}

func (a advised) Affecting(ctx context.Context, name, version string) ([]string, bool, error) {
	if ids, ok := a.ids[name+"@"+version]; ok {
		a.asked++
		return ids, true, nil
	}
	return a.table.Affecting(ctx, name, version)
}

// planWith makes the plan with other advisory facts than the table's.
func (s *setup) planWith(t *testing.T, advisories AdvisoryFacts) Result {
	t.Helper()
	r, err := Plan(t.Context(), s.registry, s.files, s.project(t), Facts{s.facts, advisories}, s.policy, s.budget)
	if err != nil {
		t.Fatal(err)
	}
	s.holds(t, r)
	return r
}

// unversioned is a declaration without a version.
func unversioned(names ...string) string {
	text := "<dependencies>"
	for _, name := range names {
		text += dependency(name)
	}
	return text + "</dependencies>"
}

// An edge fits when the library gets what it asks for, or a higher version of the same major
// line. The kinds of a misfit, and what is not judged.
func TestMisfitsOfALook(t *testing.T) {
	edge := func(from, to, asked string) maven.Edge {
		return maven.Edge{From: from, To: to, Requirement: asked, Asked: asked}
	}
	graph := maven.Graph{Edges: []maven.Edge{
		edge("", "g.a:a@1.0", "1.0"),                    // a declaration of the module that gets what it asks for
		edge("g.top:top@1.0", "g.a:a@1.0", "1.0"),       // the same
		edge("g.top:top@1.0", "g.b:b@1.4", "1.2"),       // higher inside the major line
		edge("g.top:top@1.0", "g.c:c@1.0.1", "1.0.3"),   // below, patch
		edge("g.top:top@1.0", "g.d:d@1.0", "1.2"),       // below, minor
		edge("g.top:top@1.0", "g.e:e@1.9", "2.0"),       // below, major
		edge("g.top:top@1.0", "g.f:f@3.0", "2.5"),       // across
		edge("fam:one@1.2", "fam:two@1.3", "1.2"),       // apart, also where it is higher
		edge("fam:one@1.2", "fam:three@1.1", "1.2"),     // apart and below is apart
		edge("fam:one@1.2", "fam:four@1.2", "1.2"),      // its own version, and gets it
		edge("fam:one@1.2", "fam:five@2.0", "1.0"),      // of its group, not at its own version: across
		edge("g.top:top@1.0", "g.r:r@1.5", "[1.0,2.0)"), // a range is not judged
		edge("g.top:top@1.0", "g.s:s@1.5", "RELEASE"),   // nor a text that is no version
	}}
	got := misfitsOf(graph)
	want := []Misfit{
		{From: "g.top:top@1.0", To: "g.c:c", Kind: MisfitBelow, Size: "patch", Asked: "1.0.3", Gets: "1.0.1"},
		{From: "g.top:top@1.0", To: "g.d:d", Kind: MisfitBelow, Size: "minor", Asked: "1.2", Gets: "1.0"},
		{From: "g.top:top@1.0", To: "g.e:e", Kind: MisfitBelow, Size: "major", Asked: "2.0", Gets: "1.9"},
		{From: "g.top:top@1.0", To: "g.f:f", Kind: MisfitAcross, Asked: "2.5", Gets: "3.0"},
		{From: "fam:one@1.2", To: "fam:two", Kind: MisfitApart, Size: "minor", Asked: "1.2", Gets: "1.3"},
		{From: "fam:one@1.2", To: "fam:three", Kind: MisfitApart, Size: "minor", Asked: "1.2", Gets: "1.1"},
		{From: "fam:one@1.2", To: "fam:five", Kind: MisfitAcross, Asked: "1.0", Gets: "2.0"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("misfits\n%+v\nand not\n%+v", got, want)
	}
	// The order of sizes: patch, minor, then major, with across among the last. A look adds a
	// misfit when it has one that the look before did not have, or had smaller, of any kind.
	patch, minor, major, across, apart := want[0], want[1], want[2], want[3], want[4]
	sameEdge := func(m Misfit) Misfit { m.From, m.To = patch.From, patch.To; return m }
	apartBy := func(size string) Misfit { m := sameEdge(apart); m.Size = size; return m }
	for _, c := range []struct {
		before, after []Misfit
		adds          int
	}{
		{nil, []Misfit{patch}, 1}, {[]Misfit{patch}, []Misfit{patch}, 0}, {[]Misfit{patch}, []Misfit{sameEdge(minor)}, 1},
		{[]Misfit{sameEdge(minor)}, []Misfit{patch}, 0}, {[]Misfit{sameEdge(major)}, []Misfit{sameEdge(across)}, 0},
		{[]Misfit{sameEdge(minor)}, []Misfit{sameEdge(across)}, 1}, {[]Misfit{patch}, nil, 0},
		{[]Misfit{apartBy("patch")}, []Misfit{apartBy("major")}, 1}, {[]Misfit{apartBy("patch")}, []Misfit{apartBy("minor")}, 1},
		{[]Misfit{apartBy("major")}, []Misfit{apartBy("patch")}, 0}, {[]Misfit{apartBy("minor")}, []Misfit{apartBy("minor")}, 0},
		{[]Misfit{apartBy("patch")}, []Misfit{sameEdge(minor)}, 1}, {[]Misfit{sameEdge(minor)}, []Misfit{apartBy("major")}, 1},
		{[]Misfit{apartBy("major")}, []Misfit{sameEdge(across)}, 0}, {[]Misfit{sameEdge(across)}, []Misfit{apartBy("major")}, 0},
	} {
		if more := added(c.before, c.after); len(more) != c.adds {
			t.Errorf("%+v then %+v adds %+v", c.before, c.after, more)
		}
	}
	// The record of a look holds its misfits by module, and a replay reads them: holds checks it.
	held := library(map[string]string{"g.top:top:1.0": "g.d:d:1.2", "g.d:d:1.0": "", "g.d:d:1.2": ""})
	r := newSetup(app(manages("g.d:d:1.0"), needs("g.top:top:1.0")), held, &table{releases: map[string]string{}}).plan(t)
	if found := r.Asked.Looks[0].Misfits; len(found) != 1 || found[0] != (Misfit{Module: ".", From: "g.top:top@1.0", To: "g.d:d", Kind: MisfitBelow, Size: "minor", Asked: "1.2", Gets: "1.0"}) ||
		r.Inside.Misfits != (FitCount{1, 1}) {
		t.Errorf("%+v %+v", found, r.Inside.Misfits)
	}
}

// The rules of a step, one project for each. top brings in the affected a, or is affected itself.
func TestRules(t *testing.T) {
	releases := func(names ...string) map[string]string {
		list := map[string]string{}
		for _, name := range names {
			list[name] = "1.0 1.1 1.2 1.3 2.0"
		}
		return list
	}
	const raiseTop = "raise pom.xml dependencies g.top:top 1.0 > "
	fit := "open . top: " + ReasonFixDoesNotFit
	for _, c := range []struct {
		title    string
		held     map[string]string
		project  map[string][]byte
		affected map[string]string
		only     map[string]string // replaces lists of releases
		absent   string            // a release that Maven Central does not hold
		want     []string
		forced   []string // the plan with Policy.Forced, when it differs
		check    func(t *testing.T, r Result)
	}{
		{title: "fit, below across the line",
			held:     map[string]string{"g.top:top:1.0": "", "g.top:top:1.1": "g.b:b:2.0", "g.b:b:1.0": "", "g.b:b:2.0": ""},
			project:  app(needs("g.top:top:1.0", "g.b:b:1.0")),
			affected: map[string]string{"g.top:top": "<1.1"}, only: map[string]string{"g.top:top": "1.0 1.1"},
			want: []string{fit}, forced: []string{"forced raise dependencies g.top:top > 1.1: 1 misfits"},
			check: func(t *testing.T, r Result) {
				// The copy that is left names its forced route: the change, the version and each misfit.
				route := r.Inside.Open[0].Forced
				want := Misfit{Module: ".", From: "g.top:top@1.1", To: "g.b:b", Kind: MisfitBelow, Size: "major", Asked: "2.0", Gets: "1.0"}
				if route == nil || len(route.Changes) != 1 || route.Changes[0].To != "1.1" || !slices.Equal(route.Misfits, []Misfit{want}) ||
					!strings.Contains(r.Inside.Open[0].Detail, "holds g.b:b at 1.0 where g.top:top@1.1 asks for 2.0") {
					t.Errorf("%+v", r.Inside.Open[0])
				}
				if a := r.Tried[0]; a.Refused != ReasonDoesNotFit || a.Clears != 1 {
					t.Errorf("%+v", r.Tried)
				}
			}},
		{title: "across",
			held:     map[string]string{"g.top:top:1.0": "g.c:c:1.0", "g.top:top:1.1": "g.c:c:2.0", "g.other:other:1.0": "g.c:c:1.0", "g.c:c:1.0": "", "g.c:c:2.0": ""},
			project:  app(needs("g.top:top:1.0", "g.other:other:1.0")),
			affected: map[string]string{"g.top:top": "<1.1"}, only: map[string]string{"g.top:top": "1.0 1.1"},
			want: []string{fit}, forced: []string{"forced raise dependencies g.top:top > 1.1: 1 misfits"},
			check: func(t *testing.T, r Result) {
				if m := r.Inside.Open[0].Forced.Misfits; len(m) != 1 || m[0].Kind != MisfitAcross || m[0].From != "g.other:other@1.0" {
					t.Errorf("%+v", m)
				}
			}},
		{title: "apart",
			// one and two are released together. two has no release 1.1, so nothing completes the step.
			held:     map[string]string{"fam:one:1.0": "fam:two:1.0", "fam:one:1.1": "fam:two:1.1", "fam:two:1.0": ""},
			project:  app(needs("fam:two:1.0", "fam:one:1.0")),
			affected: map[string]string{"fam:one": "<1.1"}, only: map[string]string{"fam:one": "1.0 1.1", "fam:two": "1.0"}, absent: "fam:two:1.1",
			want: []string{"open . one: " + ReasonFixDoesNotFit}, forced: []string{"forced raise dependencies fam:one > 1.1: 1 misfits"},
			check: func(t *testing.T, r Result) {
				if m := r.Inside.Open[0].Forced.Misfits; len(m) != 1 || m[0].Kind != MisfitApart || m[0].Asked != "1.1" || m[0].Gets != "1.0" {
					t.Errorf("%+v", m)
				}
			}},
		{title: "fit is relative",
			// b is held one patch below what top asks for, before any change. A release of top that
			// asks for one more patch adds nothing; one that asks for the next major line does.
			held: map[string]string{"g.top:top:1.0": "g.b:b:1.0.1", "g.top:top:1.1": "g.b:b:1.0.2", "g.top:top:1.2": "g.b:b:2.0",
				"g.b:b:1.0.0": "", "g.b:b:1.0.1": "", "g.b:b:1.0.2": "", "g.b:b:2.0": ""},
			project:  app(needs("g.b:b:1.0.0", "g.top:top:1.0")),
			affected: map[string]string{"g.top:top": "<1.1"}, only: map[string]string{"g.top:top": "1.0 1.1 1.2"},
			want: []string{raiseTop + "1.1: . top"},
			check: func(t *testing.T, r Result) {
				// The newest release is tried first and passed.
				if r.Inside.Misfits != (FitCount{1, 1}) || len(r.Tried) != 2 || r.Tried[0].Refused != ReasonDoesNotFit {
					t.Errorf("%+v %+v", r.Inside.Misfits, r.Tried)
				}
			}},
		{title: "the family of the review",
			// A pin of auto at 4.0 beside boot at 3.0, as the first search accepted it: auto 4.0 asks
			// for boot 4.0. Neither pin fits, because top asks for the line 1 of both.
			held: map[string]string{"g.top:top:1.0": "fam:auto:1.0 fam:boot:1.0", "fam:auto:1.0": "fam:boot:1.0", "fam:auto:4.0": "fam:boot:4.0",
				"fam:boot:1.0": "", "fam:boot:3.0": "", "fam:boot:4.0": ""},
			project:  app(needs("g.top:top:1.0")),
			affected: map[string]string{"fam:auto": "<4.0", "fam:boot": "<3.0"},
			only:     map[string]string{"g.top:top": "1.0", "fam:auto": "1.0 3.0 4.0", "fam:boot": "1.0 3.0 4.0"},
			want:     []string{"open . auto: " + ReasonFixDoesNotFit, "open . boot: " + ReasonFixDoesNotFit},
			forced:   []string{"forced pin dependencyManagement fam:auto > 4.0: 2 misfits"},
			check: func(t *testing.T, r Result) {
				// The forced route of auto takes boot with it: the one that stayed behind follows.
				route := r.Inside.Open[0].Forced
				if len(route.Changes) != 2 || route.Changes[1].Value.Name != "fam:boot" || route.Changes[1].To != "4.0" || route.Changes[1].Companion != CompanionApart {
					t.Errorf("%+v", route)
				}
			}},
		{title: "no release fits",
			// Every release of top asks for the next major line of b. The search tries the newest and
			// the lowest, and then goes down from the newest in steps that double. The copy says
			// how far it looked.
			held: map[string]string{"g.top:top:1.0": "", "g.top:top:1.1": "g.b:b:2.0", "g.top:top:1.2": "g.b:b:2.0", "g.top:top:1.3": "g.b:b:2.0",
				"g.top:top:1.4": "g.b:b:2.0", "g.top:top:1.5": "g.b:b:2.0", "g.b:b:1.0": "", "g.b:b:2.0": ""},
			project:  app(needs("g.top:top:1.0", "g.b:b:1.0")),
			affected: map[string]string{"g.top:top": "<1.1"}, only: map[string]string{"g.top:top": "1.0 1.1 1.2 1.3 1.4 1.5"},
			want: []string{fit}, forced: []string{"forced raise dependencies g.top:top > 1.1: 1 misfits"},
			check: func(t *testing.T, r Result) {
				route := r.Inside.Open[0].Forced
				if want := (Looked{Releases: 5, Tried: 4, Lowest: "1.1", Newest: "1.5"}); route.Looked != want || len(r.Tried) != 4 || r.Tried[1].To != "1.1" {
					t.Errorf("looked %+v, tried %+v", route.Looked, r.Tried)
				}
				// The route is the lowest of those that add the fewest misfits, with what it clears.
				if route.Changes[0].To != "1.1" || !slices.Equal(route.Clears, []Copy{{".", "g.top:top"}}) || r.Asked.Looks[route.Look].Changes[0].To != "1.1" {
					t.Errorf("%+v", route)
				}
			}},
		{title: "a companion for a package held below",
			held:     map[string]string{"g.top:top:1.0": "g.b:b:1.0", "g.top:top:1.1": "g.b:b:1.2", "g.b:b:1.0": "", "g.b:b:1.2": ""},
			project:  app(needs("g.b:b:1.0", "g.top:top:1.0")),
			affected: map[string]string{"g.top:top": "<1.1"}, only: map[string]string{"g.top:top": "1.0 1.1"},
			want: []string{raiseTop + "1.1 with g.b:b > 1.2 (held_below): . top"},
			check: func(t *testing.T, r Result) {
				c := r.Inside.Changes[0]
				if len(r.Asked.Looks[c.Look].Changes) != 2 || c.Companions[0].From != "1.0" || c.Companions[0].Section != maven.SectionDependencies {
					t.Errorf("%+v", c)
				}
			}},
		{title: "a companion that is a pin",
			// b is brought in and held by the management of the project: the companion raises that entry.
			held:     map[string]string{"g.top:top:1.0": "", "g.top:top:1.1": "g.b:b:1.2", "g.mid:mid:1.0": "g.b:b:1.0", "g.b:b:1.0": "", "g.b:b:1.2": ""},
			project:  app(manages("g.b:b:1.0"), needs("g.mid:mid:1.0", "g.top:top:1.0")),
			affected: map[string]string{"g.top:top": "<1.1"}, only: map[string]string{"g.top:top": "1.0 1.1"},
			want: []string{raiseTop + "1.1 with g.b:b > 1.2 (held_below): . top"},
			check: func(t *testing.T, r Result) {
				if e := r.Inside.Changes[0].Companions[0]; e.Section != maven.SectionManagement || e.From != "1.0" {
					t.Errorf("%+v", e)
				}
			}},
		{title: "a companion for an apart pair",
			held:     map[string]string{"fam:one:1.0": "fam:two:1.0", "fam:one:1.1": "fam:two:1.1", "fam:two:1.0": "", "fam:two:1.1": ""},
			project:  app(needs("fam:two:1.0", "fam:one:1.0")),
			affected: map[string]string{"fam:one": "<1.1"}, only: map[string]string{"fam:one": "1.0 1.1", "fam:two": "1.0 1.1"},
			want: []string{"raise pom.xml dependencies fam:one 1.0 > 1.1 with fam:two > 1.1 (apart): . one"}},
		{title: "a companion for a lost version",
			// The parent manages x and a. Its next release manages a clear a and no x any more.
			held:     map[string]string{"g.up:up:1.0!": "g.x:x:1.5 g.a:a:1.0", "g.up:up:1.1!": "g.a:a:1.1", "g.x:x:1.5": "", "g.a:a:1.0": "", "g.a:a:1.1": ""},
			project:  app(parent("g.up:up:1.0"), unversioned("g.x:x", "g.a:a")),
			affected: map[string]string{"g.a:a": "<1.1"}, only: map[string]string{"g.up:up": "1.0 1.1", "g.a:a": "1.0"},
			want: []string{"raise pom.xml parent g.up:up 1.0 > 1.1 with g.x:x > 1.5 (lost_version): . a"},
			check: func(t *testing.T, r Result) {
				if e := r.Inside.Changes[0].Companions[0]; e.From != "" || e.Section != maven.SectionDependencies {
					t.Errorf("%+v", e)
				}
				if first := r.Asked.Looks[1]; len(first.Lost) != 1 || first.Lost[0].Value.Name != "g.x:x" {
					t.Errorf("the look of the candidate alone: %+v", first)
				}
			}},
		{title: "companions end",
			// Each release that a companion brings asks for one more: four rounds would be needed.
			held: map[string]string{"g.top:top:1.0": "", "g.top:top:1.1": "g.b1:b1:1.1", "g.b1:b1:1.0": "", "g.b1:b1:1.1": "g.b2:b2:1.1", "g.b2:b2:1.0": "",
				"g.b2:b2:1.1": "g.b3:b3:1.1", "g.b3:b3:1.0": "", "g.b3:b3:1.1": "g.b4:b4:1.1", "g.b4:b4:1.0": "", "g.b4:b4:1.1": ""},
			project:  app(needs("g.b1:b1:1.0", "g.b2:b2:1.0", "g.b3:b3:1.0", "g.b4:b4:1.0", "g.top:top:1.0")),
			affected: map[string]string{"g.top:top": "<1.1"}, only: map[string]string{"g.top:top": "1.0 1.1"},
			want: []string{fit}, forced: []string{"forced raise dependencies g.top:top > 1.1: 1 misfits"},
			check: func(t *testing.T, r Result) {
				route := r.Inside.Open[0].Forced
				if len(route.Changes) != 4 || route.Misfits[0].To != "g.b4:b4" || r.Spent.Trials != 4 {
					t.Errorf("%d trials, %+v", r.Spent.Trials, route)
				}
			}},
		{title: "every reader's releases",
			// One property is the version of core and of em. em ends at 1.3, core goes on to 1.40.
			held:     discontinued(),
			project:  app("<properties><v>1.0</v></properties>", needs("g.core:core:${v}", "g.em:em:${v}")),
			affected: map[string]string{"g.core:core": "<1.1"}, only: map[string]string{"g.core:core": discontinuedReleases, "g.em:em": "1.0 1.1 1.2 1.3"},
			want: []string{"raise pom.xml properties v 1.0 > 1.1: . core"},
			check: func(t *testing.T, r Result) {
				// The newest release that both have, then the lowest, and the whole.
				if len(r.Tried) != 2 || r.Tried[0].To != "1.3" || r.Spent.Trials != 3 {
					t.Errorf("%d trials: %+v", r.Spent.Trials, r.Tried)
				}
			}},
		{title: "a value that is own for one aim and leads to another",
			// The property is the version of em, which brings core in. No release of em clears both em
			// and core, so the lowest one that is clear for em itself is taken.
			held:     map[string]string{"g.em:em:1.0": "g.core:core:1.0", "g.em:em:1.1": "g.core:core:1.0", "g.em:em:1.2": "g.core:core:1.0", "g.core:core:1.0": ""},
			project:  app("<properties><v>1.0</v></properties>", needs("g.em:em:${v}")),
			affected: map[string]string{"g.em:em": "<1.1", "g.core:core": "<2.0"}, only: map[string]string{"g.em:em": "1.0 1.1 1.2", "g.core:core": "1.0"},
			want: []string{"raise pom.xml properties v 1.0 > 1.1: . em", "open . core: " + ReasonNoClearRelease}},
	} {
		t.Run(c.title, func(t *testing.T) {
			facts := &table{releases: releases(), affected: c.affected}
			for name := range c.held {
				p := strings.Split(strings.TrimSuffix(name, "!"), ":")
				facts.releases[p[0]+":"+p[1]] = strings.TrimSpace(facts.releases[p[0]+":"+p[1]] + " " + p[2])
			}
			for name, list := range c.only {
				facts.releases[name] = list
			}
			registry := library(c.held)
			if c.absent != "" {
				p := strings.Split(c.absent, ":")
				registry[maven.ReleaseDocument(p[0]+":"+p[1], p[2])] = nil
			}
			s := newSetup(c.project, registry, facts)
			r := s.plan(t)
			wantLines(t, r, c.want...)
			if c.check != nil && !t.Failed() {
				c.check(t, r)
			}
			if c.forced == nil {
				return
			}
			// With the switch, the forced routes are a second part. It is counted apart, each row
			// names its misfits, and the look at the whole covers them.
			s.policy.Forced = true
			forced := s.plan(t)
			wantLines(t, forced, c.forced...)
			if len(forced.Inside.Changes) != len(r.Inside.Changes) || forced.Inside.Misfits.End <= forced.Inside.Misfits.Start {
				t.Errorf("changes %d, misfits %+v", len(forced.Inside.Changes), forced.Inside.Misfits)
			}
			for _, change := range forced.Inside.Forced {
				if len(change.Misfits) == 0 || len(change.Clears) == 0 {
					t.Errorf("%+v", change)
				}
			}
		})
	}
}

const discontinuedReleases = "1.0 1.1 1.2 1.3 1.4 1.5 1.6 1.7 1.8 1.9 1.10 1.11 1.12 1.13 1.14 1.15 1.16 1.17 1.18 1.19 1.20 " +
	"1.21 1.22 1.23 1.24 1.25 1.26 1.27 1.28 1.29 1.30 1.31 1.32 1.33 1.34 1.35 1.36 1.37 1.38 1.39 1.40"

// discontinued is a registry in which core has forty releases above the first and em has three.
func discontinued() map[string]string {
	held := map[string]string{"g.core:core:1.0": "", "g.em:em:1.0": "g.core:core:1.0"}
	for i, version := range strings.Fields(discontinuedReleases)[1:] {
		held["g.core:core:"+version] = ""
		if i < 3 {
			held["g.em:em:"+version] = "g.core:core:" + version
		}
	}
	return held
}

// An open aim that a step moves to another affected version is named with the advisories that it
// did not have at the start: on the step, and on the copy that is left. The step is not refused.
func TestNewAdvisoriesOnAnOpenAimAreNamed(t *testing.T) {
	held := library(map[string]string{"g.top:top:1.0": "g.a:a:1.0 g.b:b:1.0", "g.top:top:1.1": "g.a:a:1.1 g.b:b:1.1", "g.a:a:1.0": "", "g.a:a:1.1": "", "g.b:b:1.0": "", "g.b:b:1.1": ""})
	facts := &table{releases: map[string]string{"g.top:top": "1.0 1.1", "g.a:a": "1.0 1.1", "g.b:b": "1.0 1.1"}, affected: map[string]string{"g.a:a": "<1.1"}}
	advisories := advised{facts, map[string][]string{"g.b:b@1.0": {"LOW-1"}, "g.b:b@1.1": {"CRIT-2", "CRIT-3", "LOW-1"}}}
	r := newSetup(app(needs("g.top:top:1.0")), held, facts).planWith(t, advisories)
	wantLines(t, r, "raise pom.xml dependencies g.top:top 1.0 > 1.1: . a", "open . b: "+ReasonNoClearRelease)
	b := Copy{".", "g.b:b"}
	if adds := r.Inside.Changes[0].AddsAdvisories; !reflect.DeepEqual(adds, []Worse{{b, []string{"CRIT-2", "CRIT-3"}}}) {
		t.Errorf("the step adds %+v", adds)
	}
	if open := r.Inside.Open[0]; !slices.Equal(open.NewAdvisories, []string{"CRIT-2", "CRIT-3"}) || !slices.Equal(open.Advisories, []string{"CRIT-2", "CRIT-3", "LOW-1"}) ||
		!slices.Equal(open.Installed, []string{"1.0"}) || !slices.Equal(open.Planned, []string{"1.1"}) {
		t.Errorf("%+v", open)
	}
}

// The aims come from outside: the copies that the scanner marks, in the scope that was asked for.
func TestAims(t *testing.T) {
	held := library(map[string]string{"g.a:a:1.0": "", "g.a:a:1.1": "", "g.b:b:1.0": "", "g.b:b:1.1": "", "g.c:c:1.0": "",
		"g.top:top:1.0": "", "g.top:top:1.1": "g.d:d:1.0", "g.d:d:1.0": ""})
	facts := &table{releases: map[string]string{"g.a:a": "1.0 1.1", "g.b:b": "1.0 1.1", "g.c:c": "1.0", "g.top:top": "1.0 1.1", "g.d:d": "1.0"},
		affected: map[string]string{"g.a:a": "<1.1", "g.b:b": "<1.1"}}
	a, b, c := Copy{".", "g.a:a"}, Copy{".", "g.b:b"}, Copy{".", "g.c:c"}
	s := newSetup(app(needs("g.a:a:1.0", "g.b:b:1.0", "g.c:c:1.0", "g.top:top:1.0")), held, facts)
	t.Run("scope", func(t *testing.T) {
		// b is affected and no aim, as a test dependency in a run for production is: it is not
		// raised, not left, and counted.
		s.policy.Aims = []Copy{a}
		r := s.plan(t)
		wantLines(t, r, "raise pom.xml dependencies g.a:a 1.0 > 1.1: . a")
		if r.NotAimed != 1 || len(r.Inside.Open) != 0 {
			t.Errorf("%d not aimed, open %+v", r.NotAimed, r.Inside.Open)
		}
	})
	t.Run("sources_disagree", func(t *testing.T) {
		// The scanner marks c, and the facts name no advisory for its version: it is left, and no
		// trial is run for it.
		s.policy.Aims = []Copy{a, c}
		r := s.plan(t)
		wantLines(t, r, "raise pom.xml dependencies g.a:a 1.0 > 1.1: . a", "open . c: "+ReasonSourcesDisagree)
		if r.Spent.Trials != 2 {
			t.Errorf("%d trials", r.Spent.Trials)
		}
	})
	t.Run("harm is judged for every copy", func(t *testing.T) {
		// top is the aim, and its clear release brings d, which the facts call affected. That d is
		// no aim does not make it harmless.
		facts.affected["g.top:top"], facts.affected["g.d:d"] = "<1.1", "<2.0"
		s.policy.Aims = []Copy{{".", "g.top:top"}}
		r := s.plan(t)
		wantLines(t, r, "open . top: "+ReasonBringsAffected)
		delete(facts.affected, "g.top:top")
		delete(facts.affected, "g.d:d")
	})
	_ = b
}

// A project that was not read whole gets no plan, and nobody is asked about any of its packages:
// a name that Maven Central does not hold is no public name. The project's own modules are never
// asked about either.
func TestSearchAsksOnlyAboutPublicPackages(t *testing.T) {
	held := library(map[string]string{"g.a:a:1.0": "", "g.a:a:1.1": ""})
	held[maven.ReleaseDocument("corp.private:private", "1.0")] = nil
	facts := &asking{table: &table{releases: map[string]string{"g.a:a": "1.0 1.1"}, affected: map[string]string{"g.a:a": "<1.1"}}}
	s := newSetup(app(needs("g.a:a:1.0", "corp.private:private:1.0")), held, facts.table)
	_, err := Plan(t.Context(), s.registry, s.files, s.project(t), Facts{facts, facts}, s.policy, s.budget)
	if !errors.Is(err, ErrIncomplete) || !strings.Contains(err.Error(), "corp.private:private") || len(facts.names) != 0 {
		t.Errorf("%v, asked about %v", err, facts.names)
	}
	// Two modules, one needs the other: only the public package is asked about.
	facts.names = nil
	modules := project("", map[string]string{"lib": needs("g.a:a:1.0"), "use": needs("t:lib:1")})
	s = newSetup(modules, held, facts.table)
	r, err := Plan(t.Context(), s.registry, s.files, s.project(t), Facts{facts, facts}, s.policy, s.budget)
	if err != nil || len(r.Inside.Changes) != 1 {
		t.Fatalf("%v %+v", err, r.Inside.Changes)
	}
	if asked := slices.Compact(slices.Sorted(slices.Values(facts.names))); !slices.Equal(asked, []string{"g.a:a"}) {
		t.Errorf("asked about %v", asked)
	}
}

// asking is a table that keeps the names that it was asked about.
type asking struct {
	*table
	names []string
}

func (a *asking) Releases(ctx context.Context, name string) ([]string, error) {
	a.names = append(a.names, name)
	return a.table.Releases(ctx, name)
}

func (a *asking) Published(ctx context.Context, name, version string) (time.Time, bool, error) {
	a.names = append(a.names, name)
	return a.table.Published(ctx, name, version)
}

func (a *asking) Affecting(ctx context.Context, name, version string) ([]string, bool, error) {
	a.names = append(a.names, name)
	return a.table.Affecting(ctx, name, version)
}

// The three bounds of a search, and the plan that a stopped search gives: what the first part
// reached or, when it stopped in the second part, the whole first part and no second one.
func TestBudget(t *testing.T) {
	// one is raised inside the line and clears a, and a pin clears c. The raise of two across the
	// line clears b: that is the second part, which has the other two steps again.
	held := library(map[string]string{
		"g.one:one:1.0": "g.a:a:1.0", "g.one:one:1.1": "g.a:a:1.1", "g.two:two:1.0": "g.b:b:1.0 g.c:c:1.0", "g.two:two:2.0": "g.b:b:2.0 g.c:c:1.0",
		"g.a:a:1.0": "", "g.a:a:1.1": "", "g.b:b:1.0": "", "g.b:b:2.0": "", "g.c:c:1.0": "", "g.c:c:1.1": "",
	})
	facts := &table{releases: map[string]string{"g.one:one": "1.0 1.1", "g.two:two": "1.0 2.0", "g.a:a": "1.0", "g.b:b": "1.0", "g.c:c": "1.0 1.1"},
		affected: map[string]string{"g.a:a": "<1.1", "g.b:b": "<2.0", "g.c:c": "<1.1"}}
	s := newSetup(app(needs("g.one:one:1.0", "g.two:two:1.0")), held, facts)
	whole := s.plan(t)
	first := []string{"raise pom.xml dependencies g.one:one 1.0 > 1.1: . a", "pin pom.xml dependencyManagement g.c:c > 1.1: . c", "open . b: " + ReasonNoClearRelease}
	wantLines(t, whole, append(slices.Clone(first), "across: raise pom.xml dependencies g.two:two 1.0 > 2.0: . b",
		"across: raise pom.xml dependencies g.one:one 1.0 > 1.1: . a", "across: pin pom.xml dependencyManagement g.c:c > 1.1: . c")...)
	if whole.Spent.Stopped != "" || whole.Spent.StoppedIn != "" || whole.Counts != (Counts{Aims: 3, Inside: 2, OnlyAcross: 1}) {
		t.Errorf("%+v, %+v", whole.Spent, whole.Counts)
	}
	t.Run("trials", func(t *testing.T) {
		stages := map[string]bool{}
		for trials := range whole.Spent.Trials {
			s.budget.Trials = trials
			r := s.plan(t)
			if r.Spent.Stopped != StoppedByTrials || r.Spent.StoppedIn == "" || r.Across != nil {
				t.Errorf("%d trials: %+v", trials, r.Spent)
			}
			stages[r.Spent.StoppedIn] = true
			if strings.HasPrefix(r.Spent.StoppedIn, "second part") {
				// The first part is whole, and its copies say why they are left.
				wantLines(t, r, first...)
				continue
			}
			for _, open := range r.Inside.Open {
				if open.Reason != ReasonTrialLimit {
					t.Errorf("%+v", open)
				}
			}
		}
		if !stages[stageRaises] || !stages[stagePins] || !stages[stageRaisesAcross] || !stages[stagePinsAfter] {
			t.Errorf("stopped in %v", stages)
		}
		s.budget.Trials = 200
	})
	t.Run("documents", func(t *testing.T) {
		// The first look reads five documents, and each trial reads more.
		s.budget.Documents = 6
		r := s.plan(t)
		if r.Spent.Stopped != StoppedByDocuments || r.Spent.Documents < 6 || len(r.Inside.Open) == 0 || r.Inside.Open[0].Reason != ReasonTrialLimit {
			t.Errorf("%+v %v", r.Spent, lines(r))
		}
		s.budget.Documents = 0
	})
	t.Run("new advisories on an aim that stays", func(t *testing.T) {
		// The raise of top clears a and moves the open c to a version with one more advisory. The
		// copy that is left names it.
		held := library(map[string]string{"g.top:top:1.0": "g.a:a:1.0 g.c:c:1.0", "g.top:top:1.1": "g.a:a:1.1 g.c:c:1.1", "g.a:a:1.0": "", "g.a:a:1.1": "", "g.c:c:1.0": "", "g.c:c:1.1": ""})
		facts := &table{releases: map[string]string{"g.top:top": "1.0 1.1", "g.a:a": "1.0", "g.c:c": "1.0 1.1"}, affected: map[string]string{"g.a:a": "<1.1"}}
		advisories := advised{facts, map[string][]string{"g.c:c@1.0": {"OLD-1"}, "g.c:c@1.1": {"NEW-2", "OLD-1"}}}
		r := newSetup(app(needs("g.top:top:1.0")), held, facts).planWith(t, advisories)
		wantLines(t, r, "raise pom.xml dependencies g.top:top 1.0 > 1.1: . a", "open . c: "+ReasonNoClearRelease)
		if !slices.Equal(r.Inside.Open[0].NewAdvisories, []string{"NEW-2"}) {
			t.Errorf("%+v", r.Inside.Open[0])
		}
	})
}

// The copies that a plan leaves, with what each one carries.
func TestLeftCopies(t *testing.T) {
	t.Run(ReasonTooNew, func(t *testing.T) {
		// The clear release is two hours old. The copy carries its time, so that a reader knows
		// when the wait ends.
		facts := &table{releases: map[string]string{"g.a:a": "1.0 1.1"}, affected: map[string]string{"g.a:a": "<1.1"}}
		s := newSetup(app(needs("g.a:a:1.0")), library(map[string]string{"g.a:a:1.0": "", "g.a:a:1.1": ""}), facts)
		s.policy.Now = firstDay.AddDate(0, 0, 1).Add(2 * time.Hour)
		r := s.plan(t)
		wantLines(t, r, "open . a: "+ReasonTooNew)
		if at := r.Inside.Open[0].Published; at == nil || !at.Equal(firstDay.AddDate(0, 0, 1)) {
			t.Errorf("%+v", r.Inside.Open[0])
		}
	})
	t.Run(ReasonLosesVersion, func(t *testing.T) {
		// The parent manages x by a property, and one module sets that property to another version.
		// The parent's next release manages x no more. The declaration of the root's file then has
		// no version, and it had two: none of them is "the version it had".
		up := func(version, managed string) *string {
			text := `<project><modelVersion>4.0.0</modelVersion>` + coordinates("g.up:up:"+version) + `<packaging>pom</packaging><properties><x.version>1.5</x.version></properties>` +
				`<dependencyManagement><dependencies>` + managed + `</dependencies></dependencyManagement></project>`
			return &text
		}
		held := library(map[string]string{"g.x:x:1.5": "", "g.x:x:1.6": "", "g.a:a:1.0": "", "g.a:a:1.1": ""})
		held[maven.ReleaseDocument("g.up:up", "1.0")] = up("1.0", dependency("g.x:x:${x.version}")+dependency("g.a:a:1.0"))
		held[maven.ReleaseDocument("g.up:up", "1.1")] = up("1.1", dependency("g.a:a:1.1"))
		facts := &table{releases: map[string]string{"g.up:up": "1.0 1.1", "g.a:a": "1.0 1.1", "g.x:x": "1.5 1.6"}, affected: map[string]string{"g.a:a": "<1.1"}}
		root := `<project><modelVersion>4.0.0</modelVersion>` + parent("g.up:up:1.0") + `<groupId>t</groupId><artifactId>root</artifactId><version>1</version><packaging>pom</packaging>` +
			`<modules><module>m1</module><module>m2</module></modules>` + unversioned("g.x:x", "g.a:a") + `</project>`
		module := func(name, body string) []byte {
			return []byte(`<project><modelVersion>4.0.0</modelVersion><parent><groupId>t</groupId><artifactId>root</artifactId><version>1</version></parent><artifactId>` + name + `</artifactId>` + body + `</project>`)
		}
		files := map[string][]byte{"pom.xml": []byte(root), "m1/pom.xml": module("m1", ""), "m2/pom.xml": module("m2", "<properties><x.version>1.6</x.version></properties>")}
		r := newSetup(files, held, facts).plan(t)
		// The raise of the parent is refused for it, and the pin of a is the plan.
		wantLines(t, r, "pin pom.xml dependencyManagement g.a:a > 1.1: . a, m1 a, m2 a")
		if first := r.Tried[0]; first.Name != "g.up:up" || first.Refused != ReasonLosesVersion || !strings.Contains(first.Detail, "the declaration of g.x:x has no version any more") {
			t.Errorf("%+v", r.Tried)
		}
	})
}

// A row alone says how to make the change: the edits of an encoded plan, applied to the files in
// their order, give the project that the search saw last. The plan here has a pin with a
// classifier that keeps a scope, and a step with a companion.
func TestRowAloneRebuildsTheTrial(t *testing.T) {
	linux := `<dependency>` + coordinates("g.n:n:1.0") + `<classifier>linux</classifier></dependency>`
	top := `<project><modelVersion>4.0.0</modelVersion>` + coordinates("g.top:top:1.0") + `<dependencies>` + linux + `</dependencies></project>`
	bom := `<project><modelVersion>4.0.0</modelVersion>` + coordinates("g.bom:bom:1.0") + `<packaging>pom</packaging><dependencyManagement><dependencies>` +
		strings.Replace(linux, "</dependency>", "<scope>runtime</scope></dependency>", 1) + `</dependencies></dependencyManagement></project>`
	held := library(map[string]string{"g.n:n:1.0": "", "g.n:n:1.1": "", "g.lib:lib:1.0": "g.b:b:1.0", "g.lib:lib:1.1": "g.b:b:1.2", "g.b:b:1.0": "", "g.b:b:1.2": ""})
	held[maven.ReleaseDocument("g.top:top", "1.0")], held[maven.ReleaseDocument("g.bom:bom", "1.0")] = &top, &bom
	facts := &table{releases: map[string]string{"g.top:top": "1.0", "g.n:n": "1.0 1.1", "g.lib:lib": "1.0 1.1", "g.b:b": "1.0 1.2", "g.bom:bom": "1.0"},
		affected: map[string]string{"g.n:n": "<1.1", "g.lib:lib": "<1.1"}}
	imports := `<dependencyManagement><dependencies><dependency>` + coordinates("g.bom:bom:1.0") + `<type>pom</type><scope>import</scope></dependency></dependencies></dependencyManagement>`
	s := newSetup(app(imports, needs("g.b:b:1.0", "g.lib:lib:1.0", "g.top:top:1.0")), held, facts)
	r := s.plan(t)
	wantLines(t, r, "raise pom.xml dependencies g.lib:lib 1.0 > 1.1 with g.b:b > 1.2 (held_below): . lib", "pin pom.xml dependencyManagement g.n:n > 1.1: . n")
	// Type and classifier are part of what a row names, and the kept scope is written flat.
	if pin := r.Inside.Changes[1]; pin.Classifier != "linux" || pin.Type != "" || pin.Scope != "runtime" || pin.From != "" {
		t.Errorf("%+v", pin.Edit)
	}
	var decoded struct {
		Inside struct {
			Changes []struct {
				Edit
				Companions []Edit `json:"companions"`
			} `json:"changes"`
		} `json:"inside_line"`
	}
	if err := json.Unmarshal(encoded(t, r), &decoded); err != nil {
		t.Fatal(err)
	}
	var edits []Edit
	for _, change := range decoded.Inside.Changes {
		edits = append(append(edits, change.Edit), change.Companions...)
	}
	if len(edits) != 3 {
		t.Fatalf("%+v", edits)
	}
	files, err := ApplyEdits(s.files, edits...)
	if err != nil {
		t.Fatal(err)
	}
	inventory, outcome := mavenproject.Resolve(t.Context(), s.registry, files, s.project(t))
	if outcome.Reason != "" {
		t.Fatal(outcome.Reason)
	}
	rebuilt := map[string]string{}
	for _, module := range inventory.Modules {
		for _, held := range module.Packages {
			rebuilt[module.Path+" "+held.Name+"@"+held.Version] = held.Scope
		}
	}
	last := map[string]string{}
	saved, err := observe(r.Asked, nil)
	if err != nil {
		t.Fatal(err)
	}
	for copied, held := range saved.seen[r.Inside.Look].copies {
		for _, version := range held.versions {
			last[copied.Module+" "+copied.Package+"@"+version] = held.scope
		}
	}
	if !reflect.DeepEqual(rebuilt, last) || len(last) == 0 {
		t.Errorf("the rows give\n%v\nand the last look\n%v", rebuilt, last)
	}
	if text := string(files["pom.xml"]); !strings.Contains(text, "<classifier>linux</classifier>") || !strings.Contains(text, "<scope>runtime</scope>") {
		t.Errorf("%s", text)
	}
}

// Alternatives come from what the search tried, with no new trial.
func TestAlternatives(t *testing.T) {
	t.Run("within the line", func(t *testing.T) {
		// top is raised inside the line for a: the first part. Across it, it clears b too: the
		// second. Each row names the other.
		held := library(map[string]string{
			"g.top:top:1.0": "g.a:a:1.0 g.b:b:1.0", "g.top:top:1.1": "g.a:a:1.1 g.b:b:1.0", "g.top:top:2.0": "g.a:a:1.1 g.b:b:3.0",
			"g.a:a:1.0": "", "g.a:a:1.1": "", "g.b:b:1.0": "", "g.b:b:3.0": "",
		})
		facts := &table{releases: map[string]string{"g.top:top": "1.0 1.1 2.0", "g.a:a": "1.0 1.1", "g.b:b": "1.0"}, affected: map[string]string{"g.a:a": "<1.1", "g.b:b": "<3.0"}}
		r := newSetup(app(needs("g.top:top:1.0")), held, facts).plan(t)
		wantLines(t, r, "raise pom.xml dependencies g.top:top 1.0 > 1.1: . a", "open . b: "+ReasonNoClearRelease,
			"across: raise pom.xml dependencies g.top:top 1.0 > 2.0: . a, . b")
		a, b := Copy{".", "g.a:a"}, Copy{".", "g.b:b"}
		want := &Alternatives{WithinLine: &Alternative{To: "1.1", Clears: 1, Covered: []Copy{a}}}
		if !reflect.DeepEqual(r.Across.Changes[0].Alternatives, want) {
			t.Errorf("%+v", r.Across.Changes[0].Alternatives)
		}
		want = &Alternatives{FullCoverage: &Alternative{To: "2.0", Clears: 2, Covered: []Copy{a, b}}}
		if !reflect.DeepEqual(r.Inside.Changes[0].Alternatives, want) {
			t.Errorf("%+v", r.Inside.Changes[0].Alternatives)
		}
	})
	t.Run("full coverage", func(t *testing.T) {
		// top is raised inside the line for a. Its release across the line would clear b too, and
		// brings an affected package.
		held := library(map[string]string{
			"g.top:top:1.0": "g.a:a:1.0 g.b:b:1.0", "g.top:top:1.1": "g.a:a:1.1 g.b:b:1.0", "g.top:top:2.0": "g.a:a:1.1 g.b:b:3.0 g.bad:bad:1.0",
			"g.a:a:1.0": "", "g.a:a:1.1": "", "g.b:b:1.0": "", "g.b:b:3.0": "", "g.bad:bad:1.0": "",
		})
		facts := &table{releases: map[string]string{"g.top:top": "1.0 1.1 2.0", "g.a:a": "1.0 1.1", "g.b:b": "1.0 3.0", "g.bad:bad": "1.0"},
			affected: map[string]string{"g.a:a": "<1.1", "g.b:b": "<3.0", "g.bad:bad": "<2.0"}}
		r := newSetup(app(needs("g.top:top:1.0")), held, facts).plan(t)
		// A pin of b alone across its line does not fit top, which asks for the line 1.
		wantLines(t, r, "raise pom.xml dependencies g.top:top 1.0 > 1.1: . a", "open . b: "+ReasonFixDoesNotFit)
		full := r.Inside.Changes[0].Alternatives
		if full == nil || full.WithinLine != nil || full.FullCoverage == nil || full.FullCoverage.To != "2.0" || full.FullCoverage.Refused != ReasonBringsAffected ||
			!strings.Contains(full.FullCoverage.Detail, "g.bad:bad@1.0") {
			t.Errorf("%+v", full)
		}
	})
}

// The plan is resolved as a whole at its end, every module this time. It must give what the steps
// gave and add no misfit.
func TestPlanIsResolvedAsAWhole(t *testing.T) {
	held := library(map[string]string{"g.top:top:1.0": "g.b:b:1.0", "g.top:top:1.1": "g.b:b:1.2", "g.b:b:1.0": "", "g.b:b:1.2": "", "g.z:z:1.0": ""})
	facts := &table{releases: map[string]string{"g.top:top": "1.0 1.1", "g.b:b": "1.0 1.2", "g.z:z": "1.0"}, affected: map[string]string{"g.top:top": "<1.1"}}
	s := newSetup(project("", map[string]string{"x": needs("g.b:b:1.0", "g.top:top:1.0"), "y": needs("g.z:z:1.0")}), held, facts)
	r := s.plan(t)
	wantLines(t, r, "raise x/pom.xml dependencies g.top:top 1.0 > 1.1 with g.b:b > 1.2 (held_below): x top")
	looks := r.Asked.Looks
	whole := looks[len(looks)-1]
	if !whole.Whole || len(whole.Changes) != 0 || len(whole.Moved) != 0 || len(whole.Misfits) != 0 || r.Inside.Misfits != (FitCount{0, 0}) {
		t.Errorf("%+v", whole)
	}
	// The candidate, the candidate with its companion, the companion alone, and the whole.
	if r.Inside.Changes[0].Look != 2 || r.Inside.Look != 4 || len(looks) != 5 {
		t.Errorf("look %d of %d looks", r.Inside.Changes[0].Look, len(looks))
	}
}

// A row names the text that stands in the file when the row is made. Here the forced route of top
// was found before the step of z was accepted, and both write the managed version of b: the row
// of the forced step changes the text that the step of z wrote.
func TestRowNamesTheTextThatAnEarlierRowWrote(t *testing.T) {
	held := library(map[string]string{
		"g.mid:mid:1.0": "g.b:b:1.0 g.c:c:1.0", "g.top:top:1.0": "", "g.top:top:1.1": "g.b:b:1.2 g.c:c:2.0", "g.z:z:1.0": "", "g.z:z:1.1": "g.b:b:1.1",
		"g.b:b:1.0": "", "g.b:b:1.1": "", "g.b:b:1.2": "", "g.c:c:1.0": "", "g.c:c:2.0": "",
	})
	facts := &table{releases: map[string]string{"g.mid:mid": "1.0", "g.top:top": "1.0 1.1", "g.z:z": "1.0 1.1", "g.b:b": "1.0 1.1 1.2", "g.c:c": "1.0 2.0"},
		affected: map[string]string{"g.top:top": "<1.1", "g.z:z": "<1.1"}}
	s := newSetup(app(needs("g.mid:mid:1.0", "g.top:top:1.0", "g.z:z:1.0")), held, facts)
	wantLines(t, s.plan(t), "raise pom.xml dependencies g.z:z 1.0 > 1.1 with g.b:b > 1.1 (held_below): . z", "open . top: "+ReasonFixDoesNotFit)
	s.policy.Forced = true
	r := s.plan(t) // holds makes the rows in their order and resolves the result
	wantLines(t, r, "raise pom.xml dependencies g.z:z 1.0 > 1.1 with g.b:b > 1.1 (held_below): . z", "forced raise dependencies g.top:top > 1.1: 1 misfits")
	first, second := r.Inside.Changes[0].Companions[0], r.Inside.Forced[0].Companions[0]
	if first.From != "" || first.To != "1.1" || second.Name != "g.b:b" || second.From != "1.1" || second.To != "1.2" || second.Section != maven.SectionManagement {
		t.Errorf("%+v then %+v", first, second)
	}
	if installed := s.installed(t, r.Inside, true); !slices.Equal(installed[Copy{".", "g.b:b"}], []string{"1.2"}) || !slices.Equal(installed[Copy{".", "g.top:top"}], []string{"1.1"}) {
		t.Errorf("%v", installed)
	}
}
