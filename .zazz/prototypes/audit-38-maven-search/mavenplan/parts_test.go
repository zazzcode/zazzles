package mavenplan

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"example.test/resolver/maven"
)

// The two parts of a plan. top brings in a and b and has a clear release only across its major
// line; that release asks for the line 2 of api. small is raised inside its line, and its clear
// release asks for api 1.1, which the project then holds with a managed version.
func partsCase(smalls string) (map[string]string, *table) {
	held := map[string]string{
		"g.top:top:1.0": "g.a:a:1.0 g.b:b:1.0 g.api:api:1.0", "g.top:top:2.0": "g.api:api:2.0",
		"g.a:a:1.0": "", "g.b:b:1.0": "", "g.api:api:1.0": "", "g.api:api:1.1": "", "g.api:api:2.0": "",
	}
	facts := &table{releases: map[string]string{"g.top:top": "1.0 2.0", "g.a:a": "1.0", "g.b:b": "1.0", "g.api:api": "1.0 1.1 2.0"},
		affected: map[string]string{"g.a:a": "<1.1", "g.b:b": "<1.1"}}
	for _, name := range strings.Fields(smalls) {
		held["g."+name+":"+name+":1.0"], held["g."+name+":"+name+":1.1"] = "", "g.api:api:1.1"
		facts.releases["g."+name+":"+name], facts.affected["g."+name+":"+name] = "1.0 1.1", "<1.1"
	}
	return held, facts
}

func TestTwoParts(t *testing.T) {
	copied := func(name string) Copy { return Copy{".", "g." + name + ":" + name} }
	t.Run("neither part takes anything from the other", func(t *testing.T) {
		// The step inside the line clears small. The step across it clears a and b, and after it
		// the step for small does not fit any more. The result has both, and says so.
		held, facts := partsCase("small")
		s := newSetup(app(needs("g.top:top:1.0", "g.small:small:1.0")), library(held), facts)
		r := s.plan(t)
		wantLines(t, r, "raise pom.xml dependencies g.small:small 1.0 > 1.1 with g.api:api > 1.1 (held_below): . small",
			"open . a: "+ReasonNoClearRelease, "open . b: "+ReasonNoClearRelease,
			"across: raise pom.xml dependencies g.top:top 1.0 > 2.0: . a, . b", "across: open . small: "+ReasonFixDoesNotFit)
		if want := (Counts{Aims: 3, Inside: 1, OnlyAcross: 2, OnlyInside: 1}); r.Counts != want {
			t.Errorf("%+v", r.Counts)
		}
		// The step of the first part is not in the second, which leaves its copy.
		if second := r.Inside.Changes[0].Second; !reflect.DeepEqual(second, &Standing{Fate: StandsNotNeeded, Left: []Copy{copied("small")}}) {
			t.Errorf("%+v", second)
		}
		// Each open copy names the step of the other part that clears it.
		if a, small := r.Inside.Open[0], r.Across.Open[0]; a.OtherPart != 1 || small.OtherPart != 1 {
			t.Errorf("%+v %+v", a, small)
		}
		// The copy that the second part leaves says what would clear it there.
		if route := r.Across.Open[0].Forced; route == nil || route.Changes[0].Value.Name != "g.small:small" || route.Misfits[0].Kind != MisfitAcross {
			t.Errorf("%+v", r.Across.Open[0])
		}
		if r.Inside.Misfits != (FitCount{0, 0}) || r.Across.Misfits != (FitCount{0, 0}) || r.Claim != Claim {
			t.Errorf("%+v %+v", r.Inside.Misfits, r.Across.Misfits)
		}
		// Each part is a look of its own, and its rows alone give that look: holds checks it.
		if r.Inside.Look == r.Across.Look || !r.Asked.Looks[r.Inside.Look].Whole || !r.Asked.Looks[r.Across.Look].Whole {
			t.Errorf("looks %d and %d", r.Inside.Look, r.Across.Look)
		}
	})
	t.Run("a pin inside the line stays when a raise across it clears more", func(t *testing.T) {
		// The parent manages a and b. A pin clears a inside the line; the next line of the parent
		// clears both. The first part keeps the pin, and says that the second does not need it.
		held := map[string]string{"p:par:1.0!": "g.a:a:1.0 g.b:b:1.0", "p:par:2.0!": "g.a:a:2.0 g.b:b:2.0", "g.a:a:1.0": "", "g.a:a:1.1": "", "g.a:a:2.0": "", "g.b:b:1.0": "", "g.b:b:2.0": ""}
		facts := &table{releases: map[string]string{"p:par": "1.0 2.0", "g.a:a": "1.0 1.1 2.0", "g.b:b": "1.0 2.0"}, affected: map[string]string{"g.a:a": "<1.1", "g.b:b": "<2"}}
		r := newSetup(app(parent("p:par:1.0"), unversioned("g.a:a", "g.b:b")), library(held), facts).plan(t)
		wantLines(t, r, "pin pom.xml dependencyManagement g.a:a > 1.1: . a", "open . b: "+ReasonNotCleared,
			"across: raise pom.xml parent p:par 1.0 > 2.0: . a, . b")
		if second := r.Inside.Changes[0].Second; !reflect.DeepEqual(second, &Standing{Fate: StandsNotNeeded}) || r.Counts != (Counts{Aims: 2, Inside: 1, OnlyAcross: 1}) {
			t.Errorf("%+v, %+v", second, r.Counts)
		}
	})
	t.Run("a search across the line that crosses nothing gives one part", func(t *testing.T) {
		// Only small can be cleared. The search across the line gives the same step again, so
		// there is no second part.
		held, facts := partsCase("small")
		facts.releases["g.top:top"] = "1.0"
		r := newSetup(app(needs("g.top:top:1.0", "g.small:small:1.0")), library(held), facts).plan(t)
		wantLines(t, r, "raise pom.xml dependencies g.small:small 1.0 > 1.1 with g.api:api > 1.1 (held_below): . small",
			"open . a: "+ReasonNoClearRelease, "open . b: "+ReasonNoClearRelease)
		if r.Across != nil || r.Inside.Changes[0].Second != nil || r.Counts != (Counts{Aims: 3, Inside: 1, Left: 2}) {
			t.Errorf("%+v, %+v", r.Across, r.Counts)
		}
	})
	t.Run("the one part knows the routes across the line", func(t *testing.T) {
		// lib brings a vulnerable g, whose only clear release is in the next line: 2.0 is affected
		// too. lib asks for the old line, so the pin does not fit: it is the copy's forced route,
		// with what it clears and how far the search looked.
		held := library(map[string]string{"g.lib:lib:1.0": "g.g:g:1.0", "g.g:g:1.0": "", "g.g:g:2.0": "", "g.g:g:2.1": ""})
		facts := &table{releases: map[string]string{"g.lib:lib": "1.0", "g.g:g": "1.0 2.0 2.1"}, affected: map[string]string{"g.g:g": "<2.1"}}
		s := newSetup(app(needs("g.lib:lib:1.0")), held, facts)
		r := s.plan(t)
		wantLines(t, r, "open . g: "+ReasonFixDoesNotFit)
		open, g := r.Inside.Open[0], Copy{".", "g.g:g"}
		want := &ForcedRoute{Changes: open.Forced.Changes, Clears: []Copy{g}, Look: 1, Looked: Looked{Releases: 2, RuledOut: 1, Tried: 1, Lowest: "2.1", Newest: "2.1"},
			Misfits: []Misfit{{Module: ".", From: "g.lib:lib@1.0", To: "g.g:g", Kind: MisfitAcross, Asked: "1.0", Gets: "2.1"}}}
		if r.Across != nil || !reflect.DeepEqual(open.Forced, want) || open.Release != "2.1" || len(open.Forced.Changes) != 1 || open.Forced.Changes[0].To != "2.1" {
			t.Errorf("%+v", open.Forced)
		}
		// With the switch it is a forced change of the part, with the misfit that it adds.
		s.policy.Forced = true
		forced := s.plan(t)
		wantLines(t, forced, "forced pin dependencyManagement g.g:g > 2.1: 1 misfits")
		if c := forced.Inside.Forced[0]; len(c.Clears) != 1 || c.Clears[0].Copy != g || !reflect.DeepEqual(c.Crosses, []Crossing{{"g.g:g", "g.g:g", "1.0", "2.1"}}) {
			t.Errorf("%+v", c)
		}
	})
	t.Run("a companion that crosses a line makes the step one of the second part", func(t *testing.T) {
		// The clear release of top asks for api 2.0. old asks for api of its own release and has a
		// release 2.0: the one that stayed behind follows, across its major line.
		held := map[string]string{
			"fam:old:1.0.0": "fam:api:1.0.0", "fam:old:2.0": "fam:api:2.0", "fam:api:1.0.0": "", "fam:api:1.0.5": "", "fam:api:2.0": "",
			"g.top:top:1.0": "fam:api:1.0.5", "g.top:top:1.1": "fam:api:2.0",
		}
		facts := &table{releases: map[string]string{"fam:old": "1.0.0 2.0", "fam:api": "1.0.0 1.0.5 2.0", "g.top:top": "1.0 1.1"}, affected: map[string]string{"g.top:top": "<1.1"}}
		r := newSetup(app(needs("g.top:top:1.0", "fam:old:1.0.0")), library(held), facts).plan(t)
		wantLines(t, r, "open . top: "+ReasonFixDoesNotFit, "across: raise pom.xml dependencies g.top:top 1.0 > 1.1 with fam:old > 2.0 (apart): . top")
		step := r.Across.Changes[0]
		if step.Breaking || !reflect.DeepEqual(step.Crosses, []Crossing{{"fam:old", "fam:old", "1.0.0", "2.0"}}) {
			t.Errorf("%+v", step)
		}
		// In the first part the candidate has no such companion, and is the copy's forced route.
		route := r.Inside.Open[0].Forced
		want := []Misfit{{Module: ".", From: "fam:old@1.0.0", To: "fam:api", Kind: MisfitApart, Size: "major", Asked: "1.0.0", Gets: "2.0"}}
		if len(route.Changes) != 1 || !reflect.DeepEqual(route.Misfits, want) || r.Inside.Misfits != (FitCount{1, 1}) || r.Across.Misfits != (FitCount{1, 0}) {
			t.Errorf("%+v, %+v, %+v", route, r.Inside.Misfits, r.Across.Misfits)
		}
	})
}

// A package that a step brings in has no version before the step, so a companion that sets its
// version crosses nothing. The BOM of the project manages n at 1.0, and nothing needs n. The clear
// release of top needs n 1.2: the step gets a managed version for n, and stays in the first part.
func TestCompanionForANewPackageCrossesNothing(t *testing.T) {
	held := library(map[string]string{"g.bom:bom:1.0!": "g.n:n:1.0", "g.top:top:1.0": "", "g.top:top:1.1": "g.n:n:1.2", "g.n:n:1.0": "", "g.n:n:1.2": ""})
	facts := &table{releases: map[string]string{"g.bom:bom": "1.0", "g.top:top": "1.0 1.1", "g.n:n": "1.0 1.2"}, affected: map[string]string{"g.top:top": "<1.1"}}
	imports := `<dependencyManagement><dependencies><dependency>` + coordinates("g.bom:bom:1.0") + `<type>pom</type><scope>import</scope></dependency></dependencies></dependencyManagement>`
	r := newSetup(app(imports, needs("g.top:top:1.0")), held, facts).plan(t)
	wantLines(t, r, "raise pom.xml dependencies g.top:top 1.0 > 1.1 with g.n:n > 1.2 (held_below): . top")
	if c := r.Inside.Changes[0]; len(c.Crosses) != 0 || c.Companions[0].From != "" || r.Across != nil {
		t.Errorf("%+v", c)
	}
}

// A misfit that a step makes larger is one that the step adds, whatever its kind. old asks for
// api of its own release, 1.0.0, and gets 1.0.5, which top brings: apart by a patch, before any
// change. The clear release of top asks for api 2.0. Then old would be apart by a major line.
func TestStepThatWidensAMisfit(t *testing.T) {
	held := map[string]string{
		"fam:old:1.0.0": "fam:api:1.0.0", "fam:api:1.0.0": "", "fam:api:1.0.5": "", "fam:api:2.0": "",
		"g.top:top:1.0": "fam:api:1.0.5", "g.top:top:1.1": "fam:api:2.0",
	}
	facts := &table{releases: map[string]string{"fam:old": "1.0.0", "fam:api": "1.0.0 1.0.5 2.0", "g.top:top": "1.0 1.1"}, affected: map[string]string{"g.top:top": "<1.1"}}
	t.Run("the step is refused when nothing completes it", func(t *testing.T) {
		// old has no release 2.0 that could follow.
		registry := library(held)
		registry[maven.ReleaseDocument("fam:old", "2.0")] = nil
		r := newSetup(app(needs("g.top:top:1.0", "fam:old:1.0.0")), registry, facts).plan(t)
		wantLines(t, r, "open . top: "+ReasonFixDoesNotFit)
		want := []Misfit{{Module: ".", From: "fam:old@1.0.0", To: "fam:api", Kind: MisfitApart, Size: "major", Asked: "1.0.0", Gets: "2.0"}}
		if got := r.Inside.Open[0].Forced.Misfits; !reflect.DeepEqual(got, want) || r.Asked.Looks[0].Misfits[0].Size != "patch" || r.Inside.Misfits != (FitCount{1, 1}) {
			t.Errorf("%+v, start %+v", got, r.Asked.Looks[0].Misfits)
		}
	})
	t.Run("as large as before is not larger", func(t *testing.T) {
		// The clear release of top asks for another patch of api: old is apart by a patch, as before.
		held["g.top:top:1.1"], held["fam:api:1.0.7"] = "fam:api:1.0.7", ""
		r := newSetup(app(needs("g.top:top:1.0", "fam:old:1.0.0")), library(held), facts).plan(t)
		wantLines(t, r, "raise pom.xml dependencies g.top:top 1.0 > 1.1: . top")
		if r.Inside.Misfits != (FitCount{1, 1}) {
			t.Errorf("%+v", r.Inside.Misfits)
		}
	})
}

// A raise across the line is judged by every aim that its value leads to, not only by those that
// the first part left. The parent manages a, b and tom. Pins clear a and tom inside the line, so
// only b is left. The parent's release 2.0 clears b and has a tom with another advisory; 2.1
// clears all three. A target that is judged by b alone is 2.0, with one more pin for tom.
func TestRaiseAcrossIsJudgedByAllItsAims(t *testing.T) {
	held := map[string]string{
		"p:par:1.0!": "g.a:a:1.0 g.b:b:1.0 g.tom:tom:1.0", "p:par:2.0!": "g.a:a:2.0 g.b:b:2.0 g.tom:tom:2.0", "p:par:2.1!": "g.a:a:2.0 g.b:b:2.0 g.tom:tom:2.1",
		"g.a:a:1.0": "", "g.a:a:1.1": "", "g.a:a:2.0": "", "g.b:b:1.0": "", "g.b:b:2.0": "", "g.tom:tom:1.0": "", "g.tom:tom:1.1": "", "g.tom:tom:2.0": "", "g.tom:tom:2.1": "",
	}
	facts := &table{releases: map[string]string{"p:par": "1.0 2.0 2.1", "g.a:a": "1.0 1.1 2.0", "g.b:b": "1.0 2.0", "g.tom:tom": "1.0 1.1 2.0 2.1"},
		affected: map[string]string{"g.a:a": "<1.1", "g.b:b": "<2", "g.tom:tom": "<1.1 || >=2.0 <2.1"}}
	for _, rule := range []string{"", TargetLowest} {
		s := newSetup(app(parent("p:par:1.0"), unversioned("g.a:a", "g.b:b", "g.tom:tom")), library(held), facts)
		s.policy.Target = rule
		r := s.plan(t)
		wantLines(t, r, "pin pom.xml dependencyManagement g.a:a > 1.1: . a", "pin pom.xml dependencyManagement g.tom:tom > 1.1: . tom", "open . b: "+ReasonNotCleared,
			"across: raise pom.xml parent p:par 1.0 > 2.1: . a, . b, . tom")
		for _, c := range r.Inside.Changes {
			if c.Second.Fate != StandsNotNeeded {
				t.Errorf("%s: %+v", c.Name, c.Second)
			}
		}
	}
}

// The target of a value: of the releases that clear and fit, the one that leaves the fewest
// advisories, then the fewest misfits, then the lowest. Policy.Target switches to the other rule,
// the lowest release that clears what the newest clears.
func TestTargetRule(t *testing.T) {
	t.Run("fewer misfits", func(t *testing.T) {
		// u asks for l 1.3. The lowest clear release of l keeps that misfit, 1.3 ends it.
		held := library(map[string]string{"g.l:l:1.0": "", "g.l:l:1.1": "", "g.l:l:1.3": "", "g.u:u:1.0": "g.l:l:1.3"})
		facts := &table{releases: map[string]string{"g.l:l": "1.0 1.1 1.3", "g.u:u": "1.0"}, affected: map[string]string{"g.l:l": "<1.1"}}
		s := newSetup(app(needs("g.l:l:1.0", "g.u:u:1.0")), held, facts)
		r := s.plan(t)
		wantLines(t, r, "raise pom.xml dependencies g.l:l 1.0 > 1.3: . l")
		if r.Inside.Misfits != (FitCount{1, 0}) {
			t.Errorf("%+v", r.Inside.Misfits)
		}
		s.policy.Target = TargetLowest
		r = s.plan(t)
		wantLines(t, r, "raise pom.xml dependencies g.l:l 1.0 > 1.1: . l")
		if r.Inside.Misfits != (FitCount{1, 1}) {
			t.Errorf("%+v", r.Inside.Misfits)
		}
	})
	t.Run("fewer advisories on what stays open", func(t *testing.T) {
		// Every release of top clears a. c stays vulnerable with each: with two advisories up to
		// 1.2, with one from 1.3 on.
		packages, releases := map[string]string{"g.a:a:1.0": "", "g.a:a:1.1": "", "g.c:c:1.0": "", "g.c:c:1.1": "", "g.c:c:1.2": ""}, "1.0"
		for i, c := range []string{"1.0", "1.1", "1.1", "1.2", "1.2"} {
			a := "1.1"
			if i == 0 {
				a = "1.0"
			}
			packages[fmt.Sprintf("g.top:top:1.%d", i)] = "g.a:a:" + a + " g.c:c:" + c
			if i > 0 {
				releases += fmt.Sprintf(" 1.%d", i)
			}
		}
		facts := &table{releases: map[string]string{"g.top:top": releases, "g.a:a": "1.0", "g.c:c": "1.0"}, affected: map[string]string{"g.a:a": "<1.1"}}
		advisories := advised{facts, map[string][]string{"g.c:c@1.0": {"C-1", "C-2"}, "g.c:c@1.1": {"C-1", "C-2"}, "g.c:c@1.2": {"C-2"}}}
		s := newSetup(app(needs("g.top:top:1.0")), library(packages), facts)
		r := s.planWith(t, advisories)
		wantLines(t, r, "raise pom.xml dependencies g.top:top 1.0 > 1.3: . a", "open . c: "+ReasonNoClearRelease)
		s.policy.Target = TargetLowest
		wantLines(t, s.planWith(t, advisories), "raise pom.xml dependencies g.top:top 1.0 > 1.1: . a", "open . c: "+ReasonNoClearRelease)
	})
	t.Run("the lowest of those that leave the same", func(t *testing.T) {
		// Four clear releases, and nothing tells them apart: the newest and the lowest are tried.
		held := library(map[string]string{"g.l:l:1.0": "", "g.l:l:1.1": "", "g.l:l:1.2": "", "g.l:l:1.3": "", "g.l:l:1.4": ""})
		facts := &table{releases: map[string]string{"g.l:l": "1.0 1.1 1.2 1.3 1.4"}, affected: map[string]string{"g.l:l": "<1.1"}}
		r := newSetup(app(needs("g.l:l:1.0")), held, facts).plan(t)
		wantLines(t, r, "raise pom.xml dependencies g.l:l 1.0 > 1.1: . l")
		if len(r.Tried) != 2 || r.Tried[0].To != "1.4" {
			t.Errorf("%+v", r.Tried)
		}
	})
}

// A release that does not fit is passed, and the search goes on below it. Releases 1.1 and 1.2 of
// top clear and fit; 1.3 and 1.4 ask for the next line of api, which z holds back.
func TestSearchGoesOnBelowAMisfit(t *testing.T) {
	held := map[string]string{
		"g.top:top:1.0": "g.a:a:1.0 g.api:api:1.0", "g.top:top:1.1": "g.api:api:1.0", "g.top:top:1.2": "g.api:api:1.0",
		"g.top:top:1.3": "g.api:api:2.0", "g.top:top:1.4": "g.api:api:2.0",
		"g.z:z:1.0": "g.api:api:1.0", "g.a:a:1.0": "", "g.api:api:1.0": "", "g.api:api:2.0": "",
	}
	facts := &table{releases: map[string]string{"g.top:top": "1.0 1.1 1.2 1.3 1.4", "g.a:a": "1.0", "g.api:api": "1.0 2.0", "g.z:z": "1.0"},
		affected: map[string]string{"g.a:a": "<1.1"}}
	tried := func(r Result) (list []string) {
		for _, a := range r.Tried {
			list = append(list, strings.TrimSpace(a.To+" "+a.Refused))
		}
		return list
	}
	r := newSetup(app(needs("g.top:top:1.0", "g.z:z:1.0")), library(held), facts).plan(t)
	wantLines(t, r, "raise pom.xml dependencies g.top:top 1.0 > 1.1: . a")
	// The newest, the lowest, and between them the newest that fits.
	if got := tried(r); !slices.Equal(got, []string{"1.4 " + ReasonDoesNotFit, "1.1", "1.3 " + ReasonDoesNotFit, "1.2"}) {
		t.Errorf("tried %v", got)
	}
	// One release more or less changes nothing.
	facts.releases["g.top:top"] = "1.0 1.1 1.2 1.3"
	wantLines(t, newSetup(app(needs("g.top:top:1.0", "g.z:z:1.0")), library(held), facts).plan(t), "raise pom.xml dependencies g.top:top 1.0 > 1.1: . a")

	t.Run("the forced route is the release that adds the fewest misfits", func(t *testing.T) {
		// Neither release fits: 1.2 asks for the next line of api and of web, 1.1 of api only.
		held := map[string]string{"g.top:top:1.0": "g.a:a:1.0 g.api:api:1.0 g.web:web:1.0", "g.top:top:1.1": "g.api:api:2.0 g.web:web:1.0", "g.top:top:1.2": "g.api:api:2.0 g.web:web:2.0",
			"g.z:z:1.0": "g.api:api:1.0 g.web:web:1.0", "g.a:a:1.0": "", "g.api:api:1.0": "", "g.api:api:2.0": "", "g.web:web:1.0": "", "g.web:web:2.0": ""}
		facts := &table{releases: map[string]string{"g.top:top": "1.0 1.1 1.2", "g.a:a": "1.0", "g.api:api": "1.0 2.0", "g.web:web": "1.0 2.0", "g.z:z": "1.0"}, affected: map[string]string{"g.a:a": "<1.1"}}
		r := newSetup(app(needs("g.top:top:1.0", "g.z:z:1.0")), library(held), facts).plan(t)
		wantLines(t, r, "open . a: "+ReasonFixDoesNotFit)
		if route := r.Inside.Open[0].Forced; route.Changes[0].To != "1.1" || len(route.Misfits) != 1 || r.Tried[0].To != "1.2" {
			t.Errorf("%+v, tried %v", route, tried(r))
		}
	})
	t.Run("how far the search looked", func(t *testing.T) {
		// Forty releases, and none fits. The search tries six of them, and the copy says which.
		held := map[string]string{"g.top:top:1.0": "g.a:a:1.0 g.api:api:1.0", "g.z:z:1.0": "g.api:api:1.0", "g.a:a:1.0": "", "g.api:api:1.0": "", "g.api:api:2.0": ""}
		releases := "1.0"
		for i := 1; i <= 40; i++ {
			held[fmt.Sprintf("g.top:top:1.%d", i)] = "g.api:api:2.0"
			releases += fmt.Sprintf(" 1.%d", i)
		}
		facts := &table{releases: map[string]string{"g.top:top": releases, "g.a:a": "1.0", "g.api:api": "1.0 2.0", "g.z:z": "1.0"}, affected: map[string]string{"g.a:a": "<1.1"}}
		r := newSetup(app(needs("g.top:top:1.0", "g.z:z:1.0")), library(held), facts).plan(t)
		wantLines(t, r, "open . a: "+ReasonFixDoesNotFit)
		if got, want := r.Inside.Open[0].Forced.Looked, (Looked{Releases: 40, Tried: maxRefused, Lowest: "1.1", Newest: "1.40"}); got != want {
			t.Errorf("%+v, tried %v", got, tried(r))
		}
		if got := tried(r); len(got) != maxRefused || got[2] != "1.39 "+ReasonDoesNotFit || got[5] != "1.25 "+ReasonDoesNotFit {
			t.Errorf("tried %v", got)
		}
	})
}

// A family of n members that one top brings in, with no BOM and no property: a pin of the
// vulnerable one, and every other member follows. Up to the bound that is a step. Above it, it
// is the copy's forced route, with a reason of its own and every companion.
func TestCompanionBound(t *testing.T) {
	family := func(n int) *setup {
		held := map[string]string{}
		facts := &table{releases: map[string]string{"g.top:top": "1.0"}, affected: map[string]string{"io.fam:m0": "<4.2"}}
		var all []string
		for i := range n {
			m := fmt.Sprintf("io.fam:m%d", i)
			all = append(all, m)
			facts.releases[m] = "4.1 4.2"
			for _, v := range []string{"4.1", "4.2"} {
				held[m+":"+v] = ""
				if i > 0 {
					held[m+":"+v] = "io.fam:m0:" + v
				}
			}
		}
		held["g.top:top:1.0"] = strings.Join(all, ":4.1 ") + ":4.1"
		return newSetup(app(needs("g.top:top:1.0")), library(held), facts)
	}
	for _, n := range []int{8, 10, maxCompanions + 1} {
		r := family(n).plan(t)
		if len(r.Inside.Changes) != 1 || len(r.Inside.Changes[0].Companions) != n-1 || len(r.Inside.Open) != 0 {
			t.Errorf("%d members: %v", n, lines(r))
		}
	}
	s := family(maxCompanions + 2)
	r := s.plan(t)
	wantLines(t, r, "open . m0: "+ReasonFixManyCompanions)
	open := r.Inside.Open[0]
	if route := open.Forced; len(route.Changes) != maxCompanions+2 || len(route.Misfits) != 0 || !slices.Equal(route.Clears, []Copy{{".", "io.fam:m0"}}) ||
		!strings.Contains(open.Detail, fmt.Sprintf("with %d companions, and a step has at most %d", maxCompanions+1, maxCompanions)) {
		t.Errorf("%+v", open)
	}
	if a := r.Tried[0]; a.Refused != ReasonManyCompanions || !strings.Contains(a.Detail, "io.fam:m17 4.2") {
		t.Errorf("%+v", a)
	}
	// As a forced change it is whole: every member follows, and no misfit is added.
	s.policy.Forced = true
	forced := s.plan(t)
	if c := forced.Inside.Forced; len(c) != 1 || len(c[0].Companions) != maxCompanions+1 || len(c[0].Misfits) != 0 || forced.Inside.Misfits != (FitCount{0, 0}) {
		t.Errorf("%v", lines(forced))
	}

	t.Run("a step is counted as it is written", func(t *testing.T) {
		// top brings seventeen members, and each of them brings the vulnerable m0. The pin of m0
		// gets seventeen companions, one more than a step may have. With them the pin itself
		// changes nothing: the members bring m0 at their own version. Without it, it is a step.
		held := map[string]string{"io.fam:m0:4.1": "", "io.fam:m0:4.2": ""}
		facts := &table{releases: map[string]string{"g.top:top": "1.0", "io.fam:m0": "4.1 4.2"}, affected: map[string]string{"io.fam:m0": "<4.2"}}
		var all []string
		for i := 1; i <= maxCompanions+1; i++ {
			m := fmt.Sprintf("io.fam:m%d", i)
			all = append(all, m)
			facts.releases[m] = "4.1 4.2"
			held[m+":4.1"], held[m+":4.2"] = "io.fam:m0:4.1", "io.fam:m0:4.2"
		}
		held["g.top:top:1.0"] = strings.Join(all, ":4.1 ") + ":4.1"
		r := newSetup(app(needs("g.top:top:1.0")), library(held), facts).plan(t)
		if len(r.Inside.Changes) != 1 || len(r.Inside.Open) != 0 {
			t.Fatalf("%v", lines(r))
		}
		c := r.Inside.Changes[0]
		if c.Name != "io.fam:m1" || c.Action != Pin || c.Companion != "" || len(c.Companions) != maxCompanions || len(c.Clears) != 1 || c.Clears[0].Package != "io.fam:m0" {
			t.Errorf("%+v", c)
		}
	})
}

// A value that is the version of several aims is tried for those that it can clear. One property
// is the version of cls and of core. Release 1.3 clears both and asks for the next line of api;
// 1.2 clears cls only and fits.
func TestValueOfSeveralAims(t *testing.T) {
	held := map[string]string{"g.z:z:1.0": "g.api:api:1.0", "g.api:api:1.0": "", "g.api:api:2.0": ""}
	for _, v := range []string{"1.0", "1.1", "1.2", "1.3"} {
		api := "1.0"
		if v == "1.3" {
			api = "2.0"
		}
		held["fam:cls:"+v], held["fam:core:"+v] = "g.api:api:"+api, ""
	}
	facts := &table{releases: map[string]string{"fam:cls": "1.0 1.1 1.2 1.3", "fam:core": "1.0 1.1 1.2 1.3", "g.z:z": "1.0", "g.api:api": "1.0 2.0"},
		affected: map[string]string{"fam:cls": "<1.2", "fam:core": "<1.3"}}
	r := newSetup(app("<properties><v>1.0</v></properties>", needs("fam:cls:${v}", "fam:core:${v}", "g.z:z:1.0")), library(held), facts).plan(t)
	wantLines(t, r, "raise pom.xml properties v 1.0 > 1.2: . cls", "open . core: "+ReasonFixDoesNotFit)
	// The release that clears both is the forced route of the copy that is left.
	if route := r.Inside.Open[0].Forced; route.Changes[0].To != "1.3" || len(route.Clears) != 2 {
		t.Errorf("%+v", route)
	}

	t.Run("a release that the facts say leaves more is not tried", func(t *testing.T) {
		// Every release fits. 1.4 and 1.5 clear both; 1.2 and 1.3 clear cls only, and the facts
		// say so without a trial.
		held := map[string]string{}
		for _, v := range []string{"1.0", "1.1", "1.2", "1.3", "1.4", "1.5"} {
			held["fam:cls:"+v], held["fam:core:"+v] = "", ""
		}
		facts := &table{releases: map[string]string{"fam:cls": "1.0 1.1 1.2 1.3 1.4 1.5", "fam:core": "1.0 1.1 1.2 1.3 1.4 1.5"},
			affected: map[string]string{"fam:cls": "<1.2", "fam:core": "<1.4"}}
		r := newSetup(app("<properties><v>1.0</v></properties>", needs("fam:cls:${v}", "fam:core:${v}")), library(held), facts).plan(t)
		wantLines(t, r, "raise pom.xml properties v 1.0 > 1.4: . cls, . core")
		if len(r.Tried) != 2 || r.Tried[0].To != "1.5" || r.Tried[1].To != "1.4" {
			t.Errorf("%+v", r.Tried)
		}
	})
}

// No row of a plan changes nothing in the look that it stands on. The parent sets the version of
// cls and core with one property. A pin of cls gets a companion: core follows, by that property in
// the project's file. The property alone then moves both, so the pin is dropped and the property
// is the change of the step.
//
// The search tries the property before the pin, and then there is no such step. So this asks for
// the step directly.
func TestRowThatChangesNothingIsDropped(t *testing.T) {
	up := `<project><modelVersion>4.0.0</modelVersion>` + coordinates("g.up:up:1.0") + `<packaging>pom</packaging><properties><fam.version>1.0</fam.version></properties>` +
		`<dependencyManagement><dependencies>` + dependency("fam:cls:${fam.version}") + dependency("fam:core:${fam.version}") + `</dependencies></dependencyManagement></project>`
	held := library(map[string]string{"fam:cls:1.0": "fam:core:1.0", "fam:cls:1.2": "fam:core:1.2", "fam:core:1.0": "", "fam:core:1.2": ""})
	held[maven.ReleaseDocument("g.up:up", "1.0")] = &up
	facts := &table{releases: map[string]string{"g.up:up": "1.0", "fam:cls": "1.0 1.2", "fam:core": "1.0 1.2"}, affected: map[string]string{"fam:cls": "<1.2"}}
	s := newSetup(app(parent("g.up:up:1.0"), unversioned("fam:cls", "fam:core")), held, facts)
	wantLines(t, s.plan(t), "pin pom.xml properties fam.version > 1.2: . cls")

	ask, err := observe(newRecord(s.policy, s.budget), newLive(s.registry, s.files, s.project(t), Facts{s.facts, s.facts}))
	if err != nil {
		t.Fatal(err)
	}
	p := &planner{ask: ask, policy: s.policy, first: map[string]bool{}}
	if err := p.begin(t.Context()); err != nil {
		t.Fatal(err)
	}
	cls := Copy{".", "fam:cls"}
	sources, err := ask.sources(t.Context(), 0, []Copy{cls})
	if err != nil {
		t.Fatal(err)
	}
	pins := sources[cls].Pins
	if len(pins) != 2 || pins[0].Section != maven.SectionProperties || pins[1].Section != maven.SectionManagement {
		t.Fatalf("%+v", pins)
	}
	o := offer{value: pins[1], copies: []Copy{cls}, own: []Copy{cls}, pin: true}
	look, err := ask.look(t.Context(), 0, []Setting{{Value: o.value, To: "1.2"}}, false)
	if err != nil {
		t.Fatal(err)
	}
	// The look of the pin alone names the companion.
	look, changes, err := p.complete(t.Context(), look, []Setting{{Value: o.value, To: "1.2"}})
	if err != nil || len(changes) != 2 || changes[1].Value.Name != "fam.version" || changes[1].Companion != CompanionApart {
		t.Fatalf("%v: %+v", err, changes)
	}
	found, no, err := p.judged(t.Context(), o, changes, look, false)
	if err != nil || found == nil {
		t.Fatalf("%v %+v", err, no)
	}
	trimmed, err := p.trim(t.Context(), found)
	if err != nil || trimmed.offer.value.Name != "fam.version" || !trimmed.offer.pin || trimmed.to != "1.2" || len(trimmed.with) != 0 || !slices.Equal(trimmed.cleared, []Copy{cls}) {
		t.Errorf("%v: %+v", err, trimmed)
	}
	if !p.sameProject(look, trimmed.state.look) || look == trimmed.state.look {
		t.Errorf("looks %d and %d", look, trimmed.state.look)
	}
}
