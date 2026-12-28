package mavenplan

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"math/rand/v2"
	"reflect"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"example.test/resolver/maven"
	"example.test/resolver/mavenproject"
)

// Which release may be a target. The project declares the affected g.a:a itself.
func TestTargets(t *testing.T) {
	const day = 24 * time.Hour
	for _, c := range []struct {
		title, releases, affected string // the first release is installed
		dates                     map[string]string
		now                       time.Duration // after the first day; zero is five years
		target, reason            string
		trials                    int // when not two: the target and the whole
	}{
		// With two clear releases, the newest is tried first: it says what a target can leave.
		{title: "the lowest that is clear", releases: "1.0 1.1 1.2 1.3", affected: "<1.2", target: "1.2", trials: 3},
		{title: "a list in another order", releases: "1.0 1.3 1.1 1.2", affected: "<1.2", target: "1.2", trials: 3},
		{title: "affected again later", releases: "1.0 1.1 1.2 1.3", affected: "<1.1 || >=1.2 <1.3", target: "1.1", trials: 3},
		{title: "no pre-release", releases: "1.0 1.1-rc-1 1.1-M2 1.1", affected: "<1.1-M1", target: "1.1"},
		{title: "only a pre-release", releases: "1.0 1.1-rc-1", affected: "<1.1-M1", reason: ReasonOtherQualifier},
		{title: "the flavour stays", releases: "1.0-jre 1.1-android 1.1-jre", affected: "<1.0.1", target: "1.1-jre"},
		{title: "another flavour", releases: "1.0 1.1-jre", affected: "<1.0.1", reason: ReasonOtherQualifier},
		{title: "a word that says nothing", releases: "1.0.RELEASE 1.1.RELEASE", affected: "<1.1", target: "1.1.RELEASE"},
		// The dates are those of dom4j: a number that is a date, from the time before 1.6.1.
		{title: "published before the installed one", releases: "1.6.1 20040902.021138", affected: "<=1.6.1",
			dates: map[string]string{"g.a:a@1.6.1": "2005-05-16", "g.a:a@20040902.021138": "2004-09-02"}, reason: ReasonPublishedBefore},
		{title: "a later one beside it", releases: "1.6.1 20040902.021138 1.6.2", affected: "<=1.6.1",
			dates: map[string]string{"g.a:a@1.6.1": "2005-05-16", "g.a:a@20040902.021138": "2004-09-02", "g.a:a@1.6.2": "2006-01-01"}, target: "1.6.2"},
		{title: "too new", releases: "1.0 1.1", affected: "<1.1", now: day + 23*time.Hour, reason: ReasonTooNew},
		{title: "old enough", releases: "1.0 1.1", affected: "<1.1", now: 2 * day, target: "1.1"},
		{title: "no known time", releases: "1.0 1.1", affected: "<1.1", dates: map[string]string{"g.a:a@1.1": "?"}, reason: ReasonTimeUnknown},
		{title: "every release is affected", releases: "1.0 1.1", affected: "*", reason: ReasonNoClearRelease},
		{title: "no other release", releases: "1.0", affected: "*", reason: ReasonNoClearRelease},
		{title: "no list", releases: "unreadable", affected: "*", reason: ReasonRegistryUnreadable},
	} {
		t.Run(c.title, func(t *testing.T) {
			installed := strings.Fields(c.releases)[0]
			if installed == "unreadable" {
				installed = "1.0"
			}
			held := map[string]string{"g.a:a:" + installed: ""}
			for release := range strings.FieldsSeq(c.releases) {
				held["g.a:a:"+release] = ""
			}
			facts := &table{releases: map[string]string{"g.a:a": c.releases}, affected: map[string]string{"g.a:a": c.affected}, dates: c.dates}
			s := newSetup(app(needs("g.a:a:"+installed)), library(held), facts)
			if c.now != 0 {
				s.policy.Now = firstDay.Add(c.now)
			}
			r := s.plan(t)
			if c.target == "" {
				wantLines(t, r, "open . a: "+c.reason)
				if r.Spent.Trials != 0 {
					t.Errorf("%d trials", r.Spent.Trials)
				}
				return
			}
			wantLines(t, r, "raise pom.xml dependencies g.a:a "+installed+" > "+c.target+": . a")
			if r.Spent.Trials != max(c.trials, 2) {
				t.Errorf("%d trials", r.Spent.Trials)
			}
		})
	}
}

func TestUnknownIsNeverClear(t *testing.T) {
	facts := &table{releases: map[string]string{"g.a:a": "1.0 1.1 1.2"}, affected: map[string]string{"g.a:a": "<1.1"},
		unread: map[string]bool{"g.a:a@1.1": true, "g.c:c": true}}
	s := newSetup(app(needs("g.a:a:1.0", "g.c:c:1.0")), library(map[string]string{"g.a:a:1.0": "", "g.a:a:1.2": "", "g.c:c:1.0": ""}), facts)
	r := s.plan(t)
	wantLines(t, r, "raise pom.xml dependencies g.a:a 1.0 > 1.2: . a")
	if !slices.Equal(r.Unknown, []Copy{{".", "g.c:c"}}) {
		t.Errorf("unknown %v", r.Unknown)
	}
	facts.releases["g.a:a"] = "1.0 1.1"
	wantLines(t, s.plan(t), "open . a: "+ReasonAdvisoriesUnknown)
}

// The order of routes. g.top:top brings in the affected g.a:a; its releases decide what a raise can do.
func TestRoutes(t *testing.T) {
	held := library(map[string]string{
		"g.top:top:1.0": "g.a:a:1.0", "g.top:top:1.1": "g.a:a:1.1", "g.top:top:1.2": "g.a:a:1.0", "g.top:top:2.0": "g.a:a:1.1", "g.top:top:2.1": "g.a:a:2.0",
		"g.a:a:1.0": "", "g.a:a:1.1": "", "g.a:a:2.0": "",
	})
	const raise, pin = "raise pom.xml dependencies g.top:top 1.0 > ", "pin pom.xml dependencyManagement g.a:a > "
	for _, c := range []struct{ title, top, a, want string }{
		{"a raise inside the line", "1.0 1.1 2.0", "1.0 1.1 2.0", raise + "1.1: . a"},
		{"a pin inside the line", "1.0 1.2 2.0", "1.0 1.1 2.0", pin + "1.1: . a"},
		{"a raise across the line", "1.0 1.2 2.0", "1.0 2.0", "across: " + raise + "2.0: . a"},
		// A package that moves alone across a major line leaves the library that asks for the old
		// one: the pin does not fit, and is the copy's forced route.
		{"a pin across the line", "1.0 1.2", "1.0 2.0", "open . a: " + ReasonFixDoesNotFit},
		{"nothing", "1.0 1.2", "1.0", "open . a: " + ReasonNoClearRelease},
	} {
		t.Run(c.title, func(t *testing.T) {
			facts := &table{releases: map[string]string{"g.top:top": c.top, "g.a:a": c.a}, affected: map[string]string{"g.a:a": "<1.1"}}
			r := newSetup(app(needs("g.top:top:1.0")), held, facts).plan(t)
			if across, ok := strings.CutPrefix(c.want, "across: "); ok {
				// The first part leaves the copy, and says which step of the second clears it.
				wantLines(t, r, "open . a: "+ReasonNotCleared, "across: "+across)
				if step := r.Across.Changes[0]; !step.Breaking || len(step.Crosses) != 1 || r.Inside.Open[0].OtherPart != 1 {
					t.Errorf("%+v, %+v", step, r.Inside.Open[0])
				}
				return
			}
			wantLines(t, r, c.want)
			if r.Across != nil {
				t.Errorf("%+v", r.Across)
			}
		})
	}
}

// A value that is raised inside the line in the first part and across it in the second is one row
// in each. The row of the first part says what the second does with it.
func TestOneValueInBothParts(t *testing.T) {
	held := library(map[string]string{
		"g.top:top:1.0": "g.a:a:1.0 g.b:b:1.0 g.c:c:1.0", "g.top:top:1.1": "g.a:a:1.1 g.b:b:1.0 g.c:c:1.1", "g.top:top:2.0": "g.a:a:1.1 g.b:b:3.0 g.c:c:2.0",
		"g.a:a:1.0": "", "g.a:a:1.1": "", "g.b:b:1.0": "", "g.b:b:3.0": "", "g.c:c:1.0": "", "g.c:c:1.1": "", "g.c:c:2.0": "",
	})
	facts := &table{releases: map[string]string{"g.top:top": "1.0 1.1 2.0", "g.a:a": "1.0 1.1", "g.b:b": "1.0 3.0", "g.c:c": "1.0 1.1 2.0"},
		affected: map[string]string{"g.a:a": "<1.1", "g.b:b": "<3.0"}}
	r := newSetup(app(needs("g.top:top:1.0")), held, facts).plan(t)
	wantLines(t, r, "raise pom.xml dependencies g.top:top 1.0 > 1.1: . a", "open . b: "+ReasonNotCleared,
		"across: raise pom.xml dependencies g.top:top 1.0 > 2.0: . a, . b")
	c := r.Across.Changes[0]
	if c.InUse != "1.0" || c.Size != "major" || c.From != "1.0" || !reflect.DeepEqual(c.Crosses, []Crossing{{"g.top:top", "g.top:top", "1.0", "2.0"}}) {
		t.Errorf("%+v", c)
	}
	// The raise moves c across its line without writing its version: the moves name it.
	if !slices.ContainsFunc(c.Moves.Breaking, func(m Move) bool { return m.Package == "g.c:c" }) {
		t.Errorf("%+v", c.Moves)
	}
	if second := r.Inside.Changes[0].Second; !reflect.DeepEqual(second, &Standing{Fate: StandsWithOtherText, Step: 1, To: "2.0"}) {
		t.Errorf("%+v", second)
	}
}

// Halving names the lowest release that does what the newest does, and tried it.
func TestHalving(t *testing.T) {
	packages, releases := map[string]string{"g.a:a:1.0": "", "g.a:a:1.1": ""}, ""
	for i := range 64 {
		a := "1.0"
		if i >= 40 {
			a = "1.1"
		}
		packages[fmt.Sprintf("g.top:top:1.%d", i)] = "g.a:a:" + a
		releases += fmt.Sprintf("1.%d ", i)
	}
	facts := &table{releases: map[string]string{"g.top:top": releases, "g.a:a": "1.0 1.1"}, affected: map[string]string{"g.a:a": "<1.1"}}
	s := newSetup(app(needs("g.top:top:1.0")), library(packages), facts)
	r := s.plan(t)
	wantLines(t, r, "raise pom.xml dependencies g.top:top 1.0 > 1.40: . a")
	if !slices.ContainsFunc(r.Tried, func(a Attempt) bool { return a.To == "1.39" && a.Refused == ReasonNotCleared }) || r.Spent.Trials > 9 {
		t.Errorf("%d trials: %+v", r.Spent.Trials, r.Tried)
	}

	// When the newest clears nothing, no other is tried.
	facts.releases["g.top:top"] = "1.0 1.1 1.2 1.3 1.4 1.5"
	r = s.plan(t)
	wantLines(t, r, "pin pom.xml dependencyManagement g.a:a > 1.1: . a")
	if len(r.Tried) != 2 || r.Tried[0].To != "1.5" {
		t.Errorf("%+v", r.Tried)
	}
	facts.releases["g.top:top"] = releases

	// Releases in the middle that may be no target do not hide the lower ones that may.
	facts.affected["g.top:top"] = ">=1.41 <1.63"
	facts.dates = map[string]string{"g.top:top@1.20": "2019-01-01"}
	wantLines(t, s.plan(t), "raise pom.xml dependencies g.top:top 1.0 > 1.40: . a")
}

// When the newest release does harm, the search goes on below it.
func TestNewestReleaseHarms(t *testing.T) {
	packages, releases := map[string]string{"g.a:a:1.0": "", "g.a:a:1.1": "", "g.bad:bad:1.0": ""}, ""
	for i := range 30 {
		needs := "g.a:a:1.1"
		if i == 0 {
			needs = "g.a:a:1.0"
		} else if i >= 15 {
			needs += " g.bad:bad:1.0"
		}
		packages[fmt.Sprintf("g.top:top:1.%d", i)] = needs
		releases += fmt.Sprintf("1.%d ", i)
	}
	facts := &table{releases: map[string]string{"g.top:top": releases, "g.a:a": "1.0 1.1", "g.bad:bad": "1.0"},
		affected: map[string]string{"g.a:a": "<1.1", "g.bad:bad": "*"}}
	r := newSetup(app(needs("g.top:top:1.0")), library(packages), facts).plan(t)
	wantLines(t, r, "raise pom.xml dependencies g.top:top 1.0 > 1.1: . a")
	if r.Tried[0].To != "1.29" || r.Tried[0].Refused != ReasonBringsAffected {
		t.Errorf("%+v", r.Tried[0])
	}

	// The bound ends it when every release does harm.
	for id := range packages {
		if strings.HasPrefix(id, "g.top:top:") && id != "g.top:top:1.0" {
			packages[id] = "g.a:a:1.1 g.bad:bad:1.0"
		}
	}
	for i := range 300 {
		packages[fmt.Sprintf("g.top:top:1.%d", 30+i)] = "g.a:a:1.1 g.bad:bad:1.0"
		facts.releases["g.top:top"] += fmt.Sprintf("1.%d ", 30+i)
	}
	r = newSetup(app(needs("g.top:top:1.0")), library(packages), facts).plan(t)
	wantLines(t, r, "pin pom.xml dependencyManagement g.a:a > 1.1: . a")
	if refused := len(r.Tried) - 1; refused != maxRefused {
		t.Errorf("%d refused", refused)
	}
}

// Each kind of harm refuses the raise. The pin is not there to take, because no release of g.a:a is.
func TestHarm(t *testing.T) {
	for _, c := range []struct {
		title, brings string
		change        func(*table, maven.SavedRegistry)
		reason        string
	}{
		{"an affected package", "g.a:a:1.1 g.x:x:1.0", func(f *table, _ maven.SavedRegistry) { f.affected["g.x:x"] = "*" }, ReasonBringsAffected},
		{"a package that nothing is known of", "g.a:a:1.1 g.x:x:1.0", func(f *table, _ maven.SavedRegistry) { f.unread["g.x:x"] = true }, ReasonAdvisoriesUnknown},
		{"a pre-release", "g.a:a:1.1 g.x:x:1.0-rc-1", nil, ReasonBringsIneligible},
		{"a release that is too new", "g.a:a:1.1 g.x:x:1.0", func(f *table, _ maven.SavedRegistry) { f.dates["g.x:x@1.0"] = "2024-12-30" }, ReasonBringsIneligible},
		{"a release without a time", "g.a:a:1.1 g.x:x:1.0", func(f *table, _ maven.SavedRegistry) { f.dates["g.x:x@1.0"] = "?" }, ReasonBringsIneligible},
		{"a package that is not held", "g.a:a:1.1 g.x:x:1.0", func(_ *table, s maven.SavedRegistry) { s[maven.ReleaseDocument("g.x:x", "1.0")] = nil }, ReasonIncomplete},
		{"a document that cannot be read", "g.a:a:1.1 g.x:x:1.0", func(_ *table, s maven.SavedRegistry) { delete(s, maven.ReleaseDocument("g.x:x", "1.0")) }, ReasonRegistryUnreadable},
	} {
		t.Run(c.title, func(t *testing.T) {
			held := library(map[string]string{"g.top:top:1.0": "g.a:a:1.0", "g.top:top:1.1": c.brings, "g.a:a:1.0": "", "g.a:a:1.1": "", "g.x:x:1.0": "", "g.x:x:1.0-rc-1": ""})
			facts := &table{releases: map[string]string{"g.top:top": "1.0 1.1", "g.a:a": "1.0"}, affected: map[string]string{"g.a:a": "<1.1"},
				unread: map[string]bool{}, dates: map[string]string{}}
			if c.change != nil {
				c.change(facts, held)
			}
			s := newSetup(app(needs("g.top:top:1.0")), held, facts)
			s.policy.Now = time.Date(2024, 12, 30, 12, 0, 0, 0, time.UTC)
			r := s.plan(t)
			wantLines(t, r, "open . a: "+ReasonNoClearRelease)
			if len(r.Tried) != 1 || r.Tried[0].Refused != c.reason || r.Tried[0].Detail == "" {
				t.Errorf("tried %+v", r.Tried)
			}
			// With a release of g.a:a that a pin could take, the harm of the raise is no obstacle.
			facts.releases["g.a:a"] = "1.0 1.1"
			wantLines(t, s.plan(t), "pin pom.xml dependencyManagement g.a:a > 1.1: . a")
		})
	}
}

// A change that cannot be resolved is no candidate: here every release of the parent is gone.
func TestTrialFails(t *testing.T) {
	held := library(map[string]string{"g.p:p:1.0!": "g.a:a:1.0", "g.a:a:1.0": "", "g.a:a:1.1": ""})
	held[maven.ReleaseDocument("g.p:p", "1.1")] = nil
	facts := &table{releases: map[string]string{"g.p:p": "1.0 1.1", "g.a:a": "1.0 1.1"}, affected: map[string]string{"g.a:a": "<1.1"}}
	r := newSetup(app(parent("g.p:p:1.0"), "<dependencies>"+dependency("g.a:a")+"</dependencies>"), held, facts).plan(t)
	wantLines(t, r, "pin pom.xml dependencyManagement g.a:a > 1.1: . a")
	if r.Tried[0].Refused != ReasonFailed || !strings.Contains(r.Tried[0].Detail, "g.p:p:1.1") {
		t.Errorf("%+v", r.Tried)
	}
}

// Pins are chosen on the raised project. The raise of g.one:one brings g.a:a to 1.5, which is affected
// again. A pin that was chosen before would hold 1.1, the lowest clear release above 1.0.
func TestPinsComeAfterTheRaises(t *testing.T) {
	held := library(map[string]string{
		"g.one:one:1.0": "g.a:a:1.0 g.b:b:1.0", "g.one:one:1.1": "g.a:a:1.5 g.b:b:1.1",
		"g.a:a:1.0": "", "g.a:a:1.1": "", "g.a:a:1.5": "", "g.a:a:1.6": "", "g.b:b:1.0": "", "g.b:b:1.1": "",
	})
	facts := &table{releases: map[string]string{"g.one:one": "1.0 1.1", "g.a:a": "1.0 1.1 1.5 1.6", "g.b:b": "1.0 1.1"},
		affected: map[string]string{"g.a:a": "<1.1 || >=1.5 <1.6", "g.b:b": "<1.1"}}
	r := newSetup(app(needs("g.one:one:1.0")), held, facts).plan(t)
	wantLines(t, r, "raise pom.xml dependencies g.one:one 1.0 > 1.1: . b", "pin pom.xml dependencyManagement g.a:a > 1.6: . a")
	if got := r.Inside.Changes[1].InUse; got != "1.5" {
		t.Errorf("the pin starts from %s", got)
	}
}

// project has a root and modules below it that take the root as their parent.
func project(root string, modules map[string]string) map[string][]byte {
	names, files := "", map[string][]byte{}
	for _, name := range slices.Sorted(maps.Keys(modules)) {
		names += "<module>" + name + "</module>"
		files[name+"/pom.xml"] = []byte("<project><modelVersion>4.0.0</modelVersion><parent>" + coordinates("t:app:1") +
			"</parent><artifactId>" + name + "</artifactId>\n" + modules[name] + "\n</project>")
	}
	maps.Copy(files, app("<packaging>pom</packaging><modules>"+names+"</modules>", root))
	return files
}

// A pin in the root reaches every module. It must not take back the version that one of them has.
func TestPinLowersNothing(t *testing.T) {
	held := library(map[string]string{
		"g.old:old:1.0": "g.a:a:1.0", "g.new:new:1.0": "g.a:a:1.3", "g.a:a:1.0": "", "g.a:a:1.1": "", "g.a:a:1.2": "", "g.a:a:1.3": "", "g.a:a:1.4": "",
	})
	facts := &table{releases: map[string]string{"g.old:old": "1.0", "g.new:new": "1.0", "g.a:a": "1.0 1.1 1.2 1.3 1.4"}, affected: map[string]string{"g.a:a": "<1.1"}}
	r := newSetup(project("", map[string]string{"x": needs("g.old:old:1.0"), "y": needs("g.new:new:1.0")}), held, facts).plan(t)
	wantLines(t, r, "pin pom.xml dependencyManagement g.a:a > 1.3: x a")
	// The newest, the lowest, which lowers what y has, and then nothing below the version of y.
	if len(r.Tried) != 3 || r.Tried[1].Refused != ReasonLowers || r.Tried[2].To != "1.3" {
		t.Errorf("%+v", r.Tried)
	}
}

// What a change does beside what it clears: counts, and the names of what a person should see.
func TestMoves(t *testing.T) {
	held := library(map[string]string{
		"g.top:top:1.0": "g.a:a:1.0 g.same:same:1.0 g.up:up:1.0 g.far:far:1.0 g.down:down:1.5 g.gone:gone:1.0",
		"g.top:top:1.1": "g.a:a:1.1 g.same:same:1.0 g.up:up:1.1 g.far:far:2.0 g.down:down:1.4 g.new:new:1.0",
		"g.a:a:1.0":     "", "g.a:a:1.1": "", "g.same:same:1.0": "", "g.up:up:1.0": "", "g.up:up:1.1": "", "g.far:far:1.0": "", "g.far:far:2.0": "",
		"g.down:down:1.5": "", "g.down:down:1.4": "", "g.gone:gone:1.0": "", "g.new:new:1.0": "",
	})
	facts := &table{releases: map[string]string{"g.top:top": "1.0 1.1", "g.a:a": "1.0 1.1"}, affected: map[string]string{"g.a:a": "<1.1", "g.gone:gone": "*"}}
	r := newSetup(app(needs("g.top:top:1.0")), held, facts).plan(t)
	wantLines(t, r, "raise pom.xml dependencies g.top:top 1.0 > 1.1: . a, . gone")
	c := r.Inside.Changes[0]
	if gone := c.Clears[1]; len(gone.To) != 0 || !slices.Equal(gone.Advisories, []string{"CVE-gone"}) {
		t.Errorf("%+v", gone)
	}
	m := c.Moves
	if m.Moved != 4 || m.Added != 1 || m.Removed != 0 || len(m.Scopes) != 0 || // g.top:top, g.up:up, g.far:far and g.down:down
		len(m.Breaking) != 1 || m.Breaking[0].Package != "g.far:far" || len(m.Down) != 1 || m.Down[0].Package != "g.down:down" {
		t.Errorf("%+v", m)
	}
	if c.Artifact != "g.top:top" || c.InUse != "1.0" || c.Size != "minor" || c.Line == 0 {
		t.Errorf("%+v", c)
	}
}

// Two rows can name one package: each says which copies it clears.
func TestMemberWithSeveralChanges(t *testing.T) {
	facts := &table{releases: map[string]string{codec: "1.11 1.15", client: "4.5.13 4.5.14"}, affected: map[string]string{codec: "<1.15"}}
	r := mavenCase(t, "modules", facts).plan(t)
	manifests := map[string]int{}
	for _, c := range r.Inside.Changes {
		if c.Name != codec || c.To != "1.15" {
			t.Errorf("%+v", c)
		}
		manifests[c.Manifest] = len(c.Clears)
	}
	if !maps.Equal(manifests, map[string]int{"pom.xml": 3, "c/pom.xml": 1, "e/pom.xml": 1}) {
		t.Errorf("%v", manifests)
	}
}

// When no trial is left, what was accepted stays and the rest is open for that reason. The last
// trial is kept for the whole plan.
func TestTrialBudget(t *testing.T) {
	facts := &table{releases: map[string]string{"g.a:a": "1.0 1.1", "g.b:b": "1.0 1.1", "g.c:c": "1.0 1.1"},
		affected: map[string]string{"g.a:a": "<1.1", "g.b:b": "<1.1", "g.c:c": "<1.1"}}
	held := library(map[string]string{"g.a:a:1.0": "", "g.a:a:1.1": "", "g.b:b:1.0": "", "g.b:b:1.1": "", "g.c:c:1.0": "", "g.c:c:1.1": ""})
	s := newSetup(app(needs("g.a:a:1.0", "g.b:b:1.0", "g.c:c:1.0")), held, facts)
	a, b, c := "raise pom.xml dependencies g.a:a 1.0 > 1.1: . a", "raise pom.xml dependencies g.b:b 1.0 > 1.1: . b", "raise pom.xml dependencies g.c:c 1.0 > 1.1: . c"
	left := func(names ...string) (texts []string) {
		for _, name := range names {
			texts = append(texts, "open . "+name+": "+ReasonTrialLimit)
		}
		return texts
	}
	for trials, want := range map[int][]string{
		0: left("a", "b", "c"), 1: left("a", "b", "c"), 2: append([]string{a}, left("b", "c")...), 3: {a, b, left("c")[0]}, 4: {a, b, c},
	} {
		s.budget.Trials = trials
		r := s.plan(t)
		wantLines(t, r, want...)
		if stopped := r.Spent.Stopped == StoppedByTrials; stopped != (trials < 4) {
			t.Errorf("%d trials: %+v", trials, r.Spent)
		}
		// The record holds the values of the copies that were asked about in a look: the open ones.
		if values := r.Asked.Looks[0].Values; trials == 4 && (len(values) != 3 || len(r.Asked.Looks[1].Values) != 2) {
			t.Errorf("%+v", r.Asked.Looks)
		}
	}
}

// slow is a registry that takes a second for each document that it did not give before.
type slow struct {
	maven.Registry
	seen map[string]bool
}

func (s slow) Document(ctx context.Context, path string) ([]byte, bool, error) {
	if !s.seen[path] {
		select {
		case <-time.After(time.Second):
			s.seen[path] = true
		case <-ctx.Done():
			return nil, false, ctx.Err()
		}
	}
	return s.Registry.Document(ctx, path)
}

func TestTimeBudget(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		held := library(map[string]string{"g.a:a:1.0": "", "g.a:a:1.1": "", "g.b:b:1.0": "", "g.b:b:1.1": ""})
		facts := &table{releases: map[string]string{"g.a:a": "1.0 1.1", "g.b:b": "1.0 1.1"}, affected: map[string]string{"g.a:a": "<1.1", "g.b:b": "<1.1"}}
		s := newSetup(app(needs("g.a:a:1.0", "g.b:b:1.0")), slow{held, map[string]bool{}}, facts)
		s.budget.Time = 3500 * time.Millisecond // two documents for the project, one for g.a:a 1.1, half of the next
		r := s.plan(t)
		wantLines(t, r, "raise pom.xml dependencies g.a:a 1.0 > 1.1: . a", "open . b: "+ReasonTrialLimit)
		if r.Spent.Stopped != StoppedByTime || r.Spent.Time != s.budget.Time || r.Spent.Documents != 4 {
			t.Errorf("%+v", r.Spent)
		}
	})
}

// The end of the caller's context is an error and no plan.
func TestCancelled(t *testing.T) {
	facts := &table{releases: map[string]string{"g.a:a": "1.0"}}
	s := newSetup(app(needs("g.a:a:1.0")), library(map[string]string{"g.a:a:1.0": ""}), facts)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := Plan(ctx, s.registry, s.files, s.project(t), Facts{facts, facts}, s.policy, s.budget); err != context.Canceled {
		t.Errorf("error %v", err)
	}
}

func TestProjectThatDoesNotResolve(t *testing.T) {
	facts := &table{}
	s := newSetup(app(parent("g.p:p:1.0")), maven.SavedRegistry{maven.ReleaseDocument("g.p:p", "1.0"): nil}, facts)
	if _, err := Plan(t.Context(), s.registry, s.files, s.project(t), Facts{facts, facts}, s.policy, s.budget); err == nil || !strings.Contains(err.Error(), "g.p:p:1.0") {
		t.Errorf("error %v", err)
	}
	if _, err := Plan(t.Context(), s.registry, s.files, mavenproject.Project{Failure: "why"}, Facts{facts, facts}, s.policy, s.budget); err == nil || err.Error() != "why" {
		t.Errorf("error %v", err)
	}
}

// Nobody is asked about the project's own modules.
func TestModulesAreNotAskedAbout(t *testing.T) {
	facts := &table{releases: map[string]string{"g.a:a": "1.0 1.1"}, affected: map[string]string{"g.a:a": "<1.1", "t:x": "*"}}
	r := newSetup(project("", map[string]string{"x": needs("g.a:a:1.0"), "y": needs("t:x:1")}), library(map[string]string{"g.a:a:1.0": "", "g.a:a:1.1": ""}), facts).plan(t)
	wantLines(t, r, "raise x/pom.xml dependencies g.a:a 1.0 > 1.1: x a, y a")
	if _, asked := r.Asked.Versions["t:x"]; asked {
		t.Error("asked about t:x")
	}
}

// A property that two packages read has a target that is clear for both.
func TestPropertyOfTwoPackages(t *testing.T) {
	packages := map[string]string{}
	for _, v := range []string{"1.0", "1.1", "1.2", "1.3"} {
		packages["g.a:a:"+v], packages["g.b:b:"+v] = "", ""
	}
	facts := &table{releases: map[string]string{"g.a:a": "1.0 1.1 1.2 1.3", "g.b:b": "1.0 1.1 1.2 1.3"}, affected: map[string]string{"g.a:a": "<1.1", "g.b:b": "<1.2"}}
	files := app("<properties><v>1.0</v></properties>", needs("g.a:a:${v}", "g.b:b:${v}"))
	r := newSetup(files, library(packages), facts).plan(t)
	wantLines(t, r, "raise pom.xml properties v 1.0 > 1.2: . a, . b")
	// Where none is clear for both, the value gets what the newest gives.
	facts.affected["g.b:b"] = "*"
	r = newSetup(files, library(packages), facts).plan(t)
	wantLines(t, r, "raise pom.xml properties v 1.0 > 1.1: . a", "open . b: "+ReasonNoClearRelease)
}

// changing answers for a document in another way once it was read a number of times.
type changing struct {
	maven.SavedRegistry
	path  string
	reads *int
	after int
}

func (c changing) Document(ctx context.Context, path string) ([]byte, bool, error) {
	if path == c.path {
		if *c.reads++; *c.reads > c.after {
			return nil, false, nil
		}
	}
	return c.SavedRegistry.Document(ctx, path)
}

// The whole plan must resolve as its steps did. If it does not, there is no plan.
func TestPlanIsConfirmed(t *testing.T) {
	facts := &table{releases: map[string]string{"g.a:a": "1.0 1.1"}, affected: map[string]string{"g.a:a": "<1.1"}}
	held := library(map[string]string{"g.a:a:1.0": "", "g.a:a:1.1": ""})
	s := newSetup(app(needs("g.a:a:1.0")), changing{held, maven.ReleaseDocument("g.a:a", "1.1"), new(int), 1}, facts)
	wantLines(t, s.plan(t), "open . a: "+ReasonNotConfirmed)
}

func TestSameInputsGiveSameBytes(t *testing.T) {
	facts := &table{releases: map[string]string{starter: "2.3.1.RELEASE", core: "9.0.36 9.0.37 9.0.46"}, affected: map[string]string{core: "<9.0.37", socket: "<9.0.37"}}
	var first []byte
	for range 5 {
		data := encoded(t, mavenCase(t, "parent-property", facts).plan(t))
		if first == nil {
			first = data
		}
		if !bytes.Equal(first, data) {
			t.Fatal("two runs differ")
		}
	}
}

// batched counts the answers that were not prepared.
type batched struct {
	*table
	prepared map[string]bool
	alone    int
}

func (b *batched) Prepare(_ context.Context, versions map[string][]string) {
	for name, list := range versions {
		for _, version := range list {
			b.prepared[name+"@"+version] = true
		}
	}
}

func (b *batched) Affecting(ctx context.Context, name, version string) ([]string, bool, error) {
	if !b.prepared[name+"@"+version] {
		b.alone++
	}
	return b.table.Affecting(ctx, name, version)
}

func TestAdvisoriesAreAskedForTogether(t *testing.T) {
	facts := &table{releases: map[string]string{codec: "1.11 1.12-rc-1 1.13 1.15", client: "4.5.13 4.5.14"}, affected: map[string]string{codec: "<1.15"}}
	s := mavenCase(t, "modules", facts)
	want := s.plan(t)
	together := &batched{table: facts, prepared: map[string]bool{}}
	got, err := Plan(t.Context(), s.registry, s.files, s.project(t), Facts{facts, together}, s.policy, s.budget)
	if err != nil || !bytes.Equal(encoded(t, got), encoded(t, want)) {
		t.Errorf("another plan, error %v", err)
	}
	if together.alone > 0 {
		t.Errorf("%d advisories were asked for alone", together.alone)
	}
}

// A replay does not guess what the record does not hold.
func TestReplayOfAnIncompleteRecord(t *testing.T) {
	facts := &table{releases: map[string]string{"g.a:a": "1.0 1.1"}, affected: map[string]string{"g.a:a": "<1.1"}}
	s := newSetup(app(needs("g.a:a:1.0")), library(map[string]string{"g.a:a:1.0": "", "g.a:a:1.1": ""}), facts)
	r := s.plan(t)
	r.Asked.Releases = nil
	if _, err := Replay(t.Context(), r.Asked); err == nil || !strings.Contains(err.Error(), "g.a:a") {
		t.Errorf("error %v", err)
	}
}

// A raise across the line is not taken for a copy that a pin inside it clears, and a longer search
// never gives a worse plan than a shorter one.
func TestRaiseAcrossIsForWhatIsLeft(t *testing.T) {
	held := library(map[string]string{
		"g.one:one:1.0": "g.a:a:1.0", "g.one:one:2.0": "g.a:a:1.1", "g.two:two:1.0": "g.b:b:1.0 g.c:c:1.0", "g.two:two:2.0": "g.b:b:2.0 g.c:c:1.0",
		"g.a:a:1.0": "", "g.a:a:1.1": "", "g.b:b:1.0": "", "g.b:b:2.0": "", "g.c:c:1.0": "", "g.c:c:1.1": "",
	})
	facts := &table{releases: map[string]string{"g.one:one": "1.0 2.0", "g.two:two": "1.0 2.0", "g.a:a": "1.0 1.1", "g.b:b": "1.0 2.0", "g.c:c": "1.0 1.1"},
		affected: map[string]string{"g.a:a": "<1.1", "g.b:b": "<2.0", "g.c:c": "<1.1"}}
	s := newSetup(app(needs("g.one:one:1.0", "g.two:two:1.0")), held, facts)
	r := s.plan(t)
	wantLines(t, r, "pin pom.xml dependencyManagement g.a:a > 1.1: . a", "pin pom.xml dependencyManagement g.c:c > 1.1: . c", "open . b: "+ReasonNotCleared,
		"across: raise pom.xml dependencies g.two:two 1.0 > 2.0: . b",
		"across: pin pom.xml dependencyManagement g.a:a > 1.1: . a", "across: pin pom.xml dependencyManagement g.c:c > 1.1: . c")
	// Both steps of the first part are in the second, unchanged.
	if a, c := r.Inside.Changes[0].Second, r.Inside.Changes[1].Second; !reflect.DeepEqual(a, &Standing{Fate: StandsSame, Step: 2}) || !reflect.DeepEqual(c, &Standing{Fate: StandsSame, Step: 3}) {
		t.Errorf("%+v %+v", a, c)
	}
	open := 3
	for trials := range r.Spent.Trials + 2 {
		s.budget.Trials = trials
		left := s.plan(t).Counts.Left
		if left > open {
			t.Errorf("%d trials leave %d open, and fewer left %d", trials, left, open)
		}
		open = left
	}
	if open != 0 {
		t.Errorf("%d open", open)
	}
}

func TestRaiseThatLeadsToMostGoesFirst(t *testing.T) {
	held := library(map[string]string{"g.a:a:1.0": "", "g.a:a:1.1": "", "g.two:two:1.0": "g.b:b:1.0 g.c:c:1.0", "g.two:two:1.1": "",
		"g.b:b:1.0": "", "g.c:c:1.0": ""})
	facts := &table{releases: map[string]string{"g.a:a": "1.0 1.1", "g.two:two": "1.0 1.1"}, affected: map[string]string{"g.a:a": "<1.1", "g.b:b": "*", "g.c:c": "*"}}
	r := newSetup(app(needs("g.a:a:1.0", "g.two:two:1.0")), held, facts).plan(t)
	wantLines(t, r, "raise pom.xml dependencies g.two:two 1.0 > 1.1: . b, . c", "raise pom.xml dependencies g.a:a 1.0 > 1.1: . a")
}

// What one module of the project has already may come to another one.
func TestVersionThatTheProjectHas(t *testing.T) {
	held := library(map[string]string{"g.top:top:1.0": "g.a:a:1.0", "g.top:top:1.1": "g.a:a:1.1 g.x:x:1.0-rc-1", "g.a:a:1.0": "", "g.a:a:1.1": "", "g.x:x:1.0-rc-1": ""})
	facts := &table{releases: map[string]string{"g.top:top": "1.0 1.1", "g.a:a": "1.0 1.1"}, affected: map[string]string{"g.a:a": "<1.1"}}
	r := newSetup(project("", map[string]string{"x": needs("g.top:top:1.0"), "y": needs("g.x:x:1.0-rc-1")}), held, facts).plan(t)
	wantLines(t, r, "raise x/pom.xml dependencies g.top:top 1.0 > 1.1: x a")
}

// A pin keeps what the managed entry whose place it takes sets beside the version. Here a BOM of
// the registry gives g.a:a the scope runtime and excludes g.b:b from it. The plan pins g.a:a; with a
// version only, Maven would bring g.b:b back and make g.a:a a compile dependency.
func TestPinKeepsScopeAndExclusions(t *testing.T) {
	held := library(map[string]string{"g.top:top:1.0": "g.a:a:1.0", "g.a:a:1.0": "g.b:b:1.0", "g.a:a:1.1": "g.b:b:1.0", "g.b:b:1.0": ""})
	bom := `<project><modelVersion>4.0.0</modelVersion>` + coordinates("g.bom:bom:1.0") + `<packaging>pom</packaging><dependencyManagement><dependencies>` +
		`<dependency>` + coordinates("g.a:a:1.0") + `<scope>runtime</scope><exclusions><exclusion><groupId>g.b</groupId><artifactId>b</artifactId></exclusion></exclusions></dependency>` +
		`</dependencies></dependencyManagement></project>`
	held[maven.ReleaseDocument("g.bom:bom", "1.0")] = &bom
	facts := &table{releases: map[string]string{"g.top:top": "1.0", "g.a:a": "1.0 1.1", "g.bom:bom": "1.0"}, affected: map[string]string{"g.a:a": "<1.1"}}
	imports := `<dependencyManagement><dependencies><dependency>` + coordinates("g.bom:bom:1.0") + `<type>pom</type><scope>import</scope></dependency></dependencies></dependencyManagement>`
	s := newSetup(app(imports, needs("g.top:top:1.0")), held, facts)
	r := s.plan(t)
	wantLines(t, r, "pin pom.xml dependencyManagement g.a:a > 1.1: . a")
	want := []string{"g.b:b"}
	if c := r.Inside.Changes[0]; c.Scope != "runtime" || !slices.Equal(c.Exclusions, want) || len(c.Moves.Scopes) != 0 || c.Moves.Added != 0 {
		t.Errorf("%+v", c)
	}
	if installed := s.installed(t, r.Inside, true); !reflect.DeepEqual(installed, map[Copy][]string{{".", "g.top:top"}: {"1.0"}, {".", "g.a:a"}: {"1.1"}}) {
		t.Errorf("after the plan: %v", installed)
	}
	again, err := Replay(t.Context(), r.Asked)
	if err != nil || again.Inside.Changes[0].Scope != "runtime" || !slices.Equal(again.Inside.Changes[0].Exclusions, want) {
		t.Errorf("%v %+v", err, again.Inside.Changes)
	}
}

func TestMovesCountPackages(t *testing.T) {
	move := func(module, name, from, to string) Move {
		return Move{Copy: Copy{module, name}, From: strings.Fields(from), To: strings.Fields(to)}
	}
	var m Moves
	m.add([]Move{move("x", "g.both:both", "1.0", ""), move("y", "g.both:both", "", "1.0"), move("x", "g.gone:gone", "1.0", ""), move("y", "g.gone:gone", "1.0", ""),
		move("x", "g.clear:clear", "1.0", "2.0"), {Copy: Copy{"x", "g.scope:scope"}, From: []string{"1.0"}, To: []string{"1.0"}, FromScope: "test", ToScope: "compile"}},
		[]Cleared{{Copy: Copy{"x", "g.clear:clear"}}})
	if m.Moved != 1 || m.Added != 0 || m.Removed != 1 || len(m.Breaking) != 1 || len(m.Scopes) != 1 {
		t.Errorf("%+v", m)
	}
}

// reading counts how often a document is asked for.
type reading struct {
	maven.Registry
	path  string
	times *int
}

func (r reading) Document(ctx context.Context, path string) ([]byte, bool, error) {
	if path == r.path {
		*r.times++
	}
	return r.Registry.Document(ctx, path)
}

// A trial resolves the modules that read the changed file. Only the whole plan resolves all.
func TestTrialResolvesWhatAChangeReaches(t *testing.T) {
	held := library(map[string]string{"g.a:a:1.0": "", "g.a:a:1.1": "", "g.y:y:1.0": ""})
	facts := &table{releases: map[string]string{"g.a:a": "1.0 1.1"}, affected: map[string]string{"g.a:a": "<1.1"}}
	registry := reading{held, maven.ReleaseDocument("g.y:y", "1.0"), new(int)}
	s := newSetup(project("", map[string]string{"x": needs("g.a:a:1.0"), "y": needs("g.y:y:1.0")}), registry, facts)
	if _, err := Plan(t.Context(), registry, s.files, s.project(t), Facts{facts, facts}, s.policy, s.budget); err != nil {
		t.Fatal(err)
	}
	if *registry.times != 2 { // the project, which one Explain resolves and explains, and the whole plan
		t.Errorf("read %d times", *registry.times)
	}
}

// A record comes from a file. A damaged one gives an error or another plan, and never a panic.
func TestDamagedRecord(t *testing.T) {
	facts := &table{releases: map[string]string{codec: "1.11 1.15", client: "4.5.13 4.5.14"}, affected: map[string]string{codec: "<1.15"}}
	data, err := json.Marshal(mavenCase(t, "modules", facts).plan(t).Asked)
	if err != nil {
		t.Fatal(err)
	}
	random := rand.New(rand.NewPCG(1, 2))
	var damage func(any) any
	damage = func(v any) any {
		if random.IntN(500) == 0 {
			return []any{nil, "", "x", 7.0, -1.0, []any{}, map[string]any{}}[random.IntN(7)]
		}
		switch v := v.(type) {
		case map[string]any:
			for _, key := range slices.Sorted(maps.Keys(v)) {
				v[key] = damage(v[key])
			}
		case []any:
			for i := range v {
				v[i] = damage(v[i])
			}
		}
		return v
	}
	replayed := 0
	for range 3000 {
		var tree any
		if err := json.Unmarshal(data, &tree); err != nil {
			t.Fatal(err)
		}
		damaged, _ := json.Marshal(damage(tree))
		var record Record
		if json.Unmarshal(damaged, &record) == nil {
			replayed++
			_, _ = Replay(t.Context(), &record)
		}
	}
	if replayed < 100 {
		t.Errorf("only %d records could be read", replayed)
	}
}

// After a change, another value can lead to a copy.
func TestValuesAreThoseOfTheChangedProject(t *testing.T) {
	held := library(map[string]string{"g.top:top:1.0": "g.a:a:1.0 g.b:b:1.0", "g.top:top:1.1": "g.b:b:1.1", "g.two:two:1.0": "g.mid:mid:1.0", "g.two:two:1.1": "",
		"g.mid:mid:1.0": "g.a:a:1.0", "g.a:a:1.0": "", "g.a:a:1.1": "", "g.b:b:1.0": "", "g.b:b:1.1": ""})
	facts := &table{releases: map[string]string{"g.top:top": "1.0 1.1", "g.two:two": "1.0 1.1", "g.a:a": "1.0 1.1", "g.b:b": "1.0 1.1"},
		affected: map[string]string{"g.a:a": "<1.1", "g.b:b": "<1.1"}}
	r := newSetup(app(needs("g.top:top:1.0", "g.two:two:1.0")), held, facts).plan(t)
	wantLines(t, r, "raise pom.xml dependencies g.top:top 1.0 > 1.1: . b", "raise pom.xml dependencies g.two:two 1.0 > 1.1: . a")
}
