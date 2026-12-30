package planpage

import (
	"slices"
	"strings"
	"testing"

	plan "github.com/zazzcode/zazzles/internal/remediationplan"
)

func brickOf(version string) plan.SetPart { return plan.SetPart{Package: "brick", Version: version} }

// withSet is a project with a set of two steps for the kiln 7.2, and two packages that stay open.
func withSet(t *testing.T, change func(*plan.VersionSet), runtimes ...plan.Runtime) plan.Record {
	t.Helper()
	in := madeProject("oven", madeStep("brick", noLine), madeStep("tile", noLine))
	in.VersionsStateLines = false
	in.Runtimes = runtimes
	return changed(t, made(t, in), func(b *plan.Beside) {
		b.StaysOpen[0].Packages[0] = plan.PackageCount{Name: "grate", Version: "1", Count: 2}
		b.Set = &plan.VersionSet{Runtime: "kiln", Line: "7.2", LeftOut: []plan.SetLeftOut{}, NotChecked: []plan.SetUnproven{},
			Moves: []plan.SetMove{{Step: "brick", Fixes: true, Hashes: []string{}, Because: []plan.SetCause{}}, {Step: "tile", Hashes: []string{}, Because: []plan.SetCause{}}}}
		change(b.Set)
	})
}

// noSetIn is a project with two pins and no set.
func noSetIn(t *testing.T, set plan.VersionSet) string {
	t.Helper()
	set.Runtime, set.Line, set.Moves, set.NotChecked = "kiln", "7.2", []plan.SetMove{}, []plan.SetUnproven{}
	return plain(pinsOfToday(t, 3, func(b *plan.Beside) {
		b.Set, b.PinNeeds = &set, []plan.PinNeeds{{Package: "brick", Today: "1", Release: "2", Moves: []plan.PinMove{{Package: "tile", Range: ">=2"}}, Open: []plan.Note{}}}
	}))
}

// Each statement about a set stands on the page of its own case, and on no other one.
func TestWhatThePageSaysOfASet(t *testing.T) {
	note := func(text string) *plan.Note { return &plan.Note{Code: "c", Text: text} }
	left := func(l plan.SetLeftOut) func(*plan.VersionSet) {
		l.Package, l.Today, l.Release, l.Advisories = "grate", "1", "2", []plan.Advisory{}
		return func(s *plan.VersionSet) { s.LeftOut = []plan.SetLeftOut{l} }
	}
	out := func(name string, open *plan.Note, because ...plan.SetCause) plan.SetLeftOut {
		return plan.SetLeftOut{Package: name, Today: "1", Release: "2", Advisories: []plan.Advisory{}, Open: open, Because: append([]plan.SetCause{}, because...)}
	}
	wheel := plan.Note{Code: "w", Text: "it has no wheel"}
	line := plan.SetPart{File: "pins.txt", Line: 4}
	needs := plan.SetCause{By: brickOf("3"), Needs: "tile", Range: ">=2"}
	grate := plan.SetPart{Package: "grate", Version: "2"}
	newer := plan.SetCause{By: grate, Runtime: true, Range: ">=8"}
	draw := func(change func(*plan.VersionSet), runtimes ...plan.Runtime) string {
		return plain(drawn(t, withSet(t, change, runtimes...)))
	}
	const together = "Take them together or not at all."
	pages := map[string]string{
		"a set":  draw(func(*plan.VersionSet) {}),
		"a move": draw(func(s *plan.VersionSet) { s.Moves[1].Because = []plan.SetCause{needs} }),
		"a later fix": draw(func(s *plan.VersionSet) {
			s.Moves[0].Because = []plan.SetCause{{By: line, Needs: "brick", Range: ">2"}}
		}),
		"hashes":              draw(func(s *plan.VersionSet) { s.Moves[0].Hashes = []string{"pins.txt"} }),
		"hashes in two files": draw(func(s *plan.VersionSet) { s.Moves[0].Hashes = []string{"pins.txt", "more.txt"} }),
		"not compared":        draw(func(s *plan.VersionSet) { s.Moves[0].Open = note("nothing answered") }),
		"a large step":        draw(func(s *plan.VersionSet) { s.Moves[0].Large = true }),
		"two large steps":     draw(func(s *plan.VersionSet) { s.Moves[0].Large, s.Moves[1].Large = true, true }),
		"one not checked":     draw(func(s *plan.VersionSet) { s.NotChecked = []plan.SetUnproven{{Part: brickOf("9"), Reason: wheel}} }),
		"a line, not checked": draw(func(s *plan.VersionSet) {
			s.NotChecked = []plan.SetUnproven{{Part: line, Reason: *note("a line installs it from an address")}}
		}),
		"two not checked": draw(func(s *plan.VersionSet) {
			s.NotChecked = []plan.SetUnproven{{Part: brickOf("9"), Reason: wheel}, {Part: plan.SetPart{Package: "sand"}, Reason: wheel}}
		}),
		"left out":                     draw(left(plan.SetLeftOut{Because: []plan.SetCause{needs}})),
		"left out without a cause":     draw(left(plan.SetLeftOut{Because: []plan.SetCause{}})),
		"left out for the runtime":     draw(left(plan.SetLeftOut{Because: []plan.SetCause{newer}})),
		"it can fit on the new one":    draw(left(plan.SetLeftOut{Later: true, Because: []plan.SetCause{newer}}), kiln()),
		"the new one is not enough":    draw(left(plan.SetLeftOut{Because: []plan.SetCause{newer}}), kiln()),
		"left out for its own need":    draw(left(plan.SetLeftOut{Because: []plan.SetCause{{By: grate, Needs: "tile", Range: "<2"}}})),
		"left out for its own problem": draw(left(plan.SetLeftOut{Because: []plan.SetCause{{By: grate, Problem: &wheel}}})),
		"left out for two causes":      draw(left(plan.SetLeftOut{Because: []plan.SetCause{{By: line, Needs: "tile", Range: "<2"}, {By: grate, Needs: "tile", Range: ">=2"}}})),
		"left out for a problem":       draw(left(plan.SetLeftOut{Because: []plan.SetCause{{By: brickOf("3"), Problem: &wheel}}})),
		"left out under a condition":   draw(left(plan.SetLeftOut{Because: []plan.SetCause{{By: brickOf("3"), Needs: "tile", Range: ">=2", Condition: "os == 'x'"}}})),
		"not known for the limit":      draw(left(plan.SetLeftOut{Open: note("the search reached its limit"), Because: []plan.SetCause{}})),
		"not known, with what blocked": draw(left(plan.SetLeftOut{Open: note("the search reached its limit"), Because: []plan.SetCause{needs}})),
		"no search":                    plain(pinsOfToday(t, 3, func(*plan.Beside) {})),
		"none": noSetIn(t, plan.VersionSet{None: true, Reason: note("no fix fits"),
			LeftOut: []plan.SetLeftOut{out("brick", nil, needs), out("tile", nil, newer)}}),
		"not known": noSetIn(t, plan.VersionSet{Reason: note("a file was not read"), At: &line, LeftOut: []plan.SetLeftOut{}}),
		"not known for two fixes": noSetIn(t, plan.VersionSet{Reason: note("nothing answered"),
			LeftOut: []plan.SetLeftOut{out("brick", note("nothing answered")), out("tile", note("the search reached its limit"))}}),
		"not known, and one does not fit": noSetIn(t, plan.VersionSet{Reason: note("nothing answered"),
			LeftOut: []plan.SetLeftOut{out("brick", nil, needs), out("tile", note("the search reached its limit"))}}),
	}
	sets := []string{"a set", "a move", "a later fix", "hashes", "hashes in two files", "not compared", "a large step", "two large steps", "one not checked", "a line, not checked", "two not checked", "left out",
		"left out without a cause", "left out for the runtime", "it can fit on the new one", "the new one is not enough", "left out for its own need", "left out for its own problem",
		"left out for two causes", "left out for a problem", "left out under a condition", "not known for the limit", "not known, with what blocked"}
	used := map[string]bool{}
	for statement, on := range map[string][]string{
		"These versions fit together on Kiln 7.2. " + together:                                                                            sets,
		"The package manager chooses the packages that no file lists on the day of the install. Audit did not check them for advisories.": sets,
		"It moves because brick 3 needs tile >=2.":                                                                                        {"a move"},
		"Audit names an earlier release as the fix. The set has a later one, because line 4 of pins.txt needs brick >2.":                  {"a later fix"},
		"pins.txt has the hashes of today's version. Write those of the new one.":                                                         {"hashes"},
		"pins.txt and more.txt have the hashes of today's version. Write those of the new one.":                                           {"hashes in two files"},
		"Whether brick 2.0.4 has advisories of its own is not known: nothing answered.":                                                   {"not compared"},
		"grate 2 is not in the set: it needs tile <2.":                                                                                    {"left out for its own need"},
		"grate 2 is not in the set: it has no wheel. Audit found no later release that can be taken.":                                     {"left out for its own problem"},
		"grate 2 is not in the set: line 4 of pins.txt needs tile <2 and grate 2 needs tile >=2.":                                         {"left out for two causes"},
		"large step": {"a large step", "two large steps"},
		"The first version number of one changes, so code can need changes: brick 2.0.0 → 2.0.4.":                          {"a large step"},
		"The first version number of these changes, so code can need changes: brick 2.0.0 → 2.0.4 and tile 2.0.0 → 2.0.4.": {"two large steps"},
		"Whether brick 9 fits is not known: it has no wheel.":                                                              {"one not checked"},
		"Whether line 4 of pins.txt fits is not known: a line installs it from an address.":                                {"a line, not checked"},
		"Whether each of these fits is not known, because it has no wheel: brick 9 and sand.":                              {"two not checked"},
		"grate 2 is not in the set: brick 3 needs tile >=2.":                                                               {"left out"},
		"grate 2 is not in the set: it does not fit the other versions.":                                                   {"left out without a cause"},
		"grate 2 is not in the set: it needs Kiln >=8, and Audit looked for a set on Kiln 7.2.":                            {"left out for the runtime", "it can fit on the new one", "the new one is not enough"},
		"It can fit after the change to Kiln 9. Run Audit again then.":                                                     {"it can fit on the new one"},
		"grate 2 is not in the set: brick 3 cannot be taken: it has no wheel.":                                             {"left out for a problem"},
		"grate 2 is not in the set: brick 3 needs tile >=2 under the condition os == 'x', which Audit could not decide.":   {"left out under a condition"},
		"Audit does not know whether grate 2 fits: the search reached its limit.":                                          {"not known for the limit", "not known, with what blocked"},
		"In its way: brick 3 needs tile >=2.":                                                                              {"not known, with what blocked"},
		"No set of versions fits together with any of the fixes.":                                                          {"none"},
		"With brick 2 no set fits together: brick 3 needs tile >=2.":                                                       {"none", "not known, and one does not fit"},
		"With tile 2 no set fits together: grate 2 needs Kiln >=8, and Audit looked for a set on Kiln 7.2.":                {"none"},
		"Audit does not know whether a set fits together: a file was not read (line 4 of pins.txt).":                       {"not known"},
		"Audit does not know whether a set fits together: nothing answered.":                                               {"not known for two fixes", "not known, and one does not fit"},
		"Audit does not know whether tile 2 fits: the search reached its limit.":                                           {"not known for two fixes", "not known, and one does not fit"},
		"This is no order.": {"not known", "not known for two fixes", "not known, and one does not fit"},
	} {
		for _, name := range on {
			used[name] = true
			has(t, name, pages[name], statement)
		}
		for name, text := range pages {
			if strings.Contains(text, statement) != slices.Contains(on, name) {
				t.Errorf("%s: the page says %q", name, statement)
			}
		}
	}
	for name, text := range pages {
		if !used[name] && name != "no search" {
			t.Errorf("no statement is the one of %q", name)
		}
		if strings.Contains(text, "%!") || strings.Contains(text, "``") {
			t.Errorf("%s: a place is not filled", name)
		}
	}
}

// A page without a set says one thing: each fix that was tried stands once, with its advisories and what is in its
// way, and the card counts it. What single pins say of the same packages is left out. When Audit does not know
// whether a set fits, what must move together is still what it knows.
func TestAPageWithoutASetSaysOneThing(t *testing.T) {
	left := plan.SetLeftOut{Package: "brick", Today: "1", Release: "2", Advisories: []plan.Advisory{{ID: "A-1"}},
		Because: []plan.SetCause{{By: plan.SetPart{Package: "brick", Version: "2"}, Runtime: true, Range: ">=8"}}}
	page := noSetIn(t, plan.VersionSet{None: true, Reason: &plan.Note{Code: "c", Text: "t"}, LeftOut: []plan.SetLeftOut{left}})
	has(t, "none", page, "No set of versions fits together with any of the fixes.", "What is in the way of each fix", "A-1", "With brick 2 no set fits together: it needs Kiln >=8, and Audit looked for a set on Kiln 7.2.")
	lacks(t, "none", page, pinsNone, "no order for them", "What must move together", "confirm it")
	if n := strings.Count(page, "With brick 2") + strings.Count(page, "brick 2.2.5"); n != 1 {
		t.Errorf("the fix stands %d times: %s", n, page)
	}
	open := noSetIn(t, plan.VersionSet{Reason: &plan.Note{Code: "c", Text: "t"}, LeftOut: []plan.SetLeftOut{left}})
	has(t, "not known", open, "What is in the way of each fix", "What must move together")
}

// A step of a set says what it changes once, and the page explains no lockfile where there is none.
func TestAStepOfASetRepeatsNothing(t *testing.T) {
	r := withSet(t, func(s *plan.VersionSet) {
		s.Moves[1].Because = []plan.SetCause{{By: brickOf("3"), Needs: "tile", Range: ">=2"}}
	}, kiln())
	none, both := 0, 2
	r.Projects[0].Steps[0].Clears.Value, r.Projects[0].Steps[1].Clears.Value = &both, &none
	page := plain(drawn(t, r))
	has(t, "a set", page, "What stacked means", "It moves because brick 3 needs tile >=2.")
	lacks(t, "a set", page, "Moves: ", "0 vulnerable packages fixed", "One lockfile")
}

// A set is one planned pull request, and its runtime is said to come early only when it comes first.
func TestASetIsOnePullRequest(t *testing.T) {
	const early = "It comes early"
	after := withSet(t, func(*plan.VersionSet) {}, kiln())
	if units := after.Projects[0].Units; len(units) != 3 || len(units[1].Steps) != 2 || units[2].Kind != plan.UnitRuntime {
		t.Fatalf("units %+v", units)
	}
	lacks(t, "after the set", plain(drawn(t, after)), early)
	in := madeProject("oven", madeStep("brick", noLine, waits), madeStep("tile", noLine, waits))
	in.VersionsStateLines, in.Runtimes = false, []plan.Runtime{kiln()}
	first := changed(t, made(t, in), func(b *plan.Beside) {
		b.Set = &plan.VersionSet{Runtime: "kiln", Line: "9", LeftOut: []plan.SetLeftOut{}, NotChecked: []plan.SetUnproven{},
			Moves: []plan.SetMove{{Step: "brick", Hashes: []string{}, Because: []plan.SetCause{}}, {Step: "tile", Hashes: []string{}, Because: []plan.SetCause{}}}}
	})
	has(t, "before the set", plain(drawn(t, first)), early, "These versions fit together on Kiln 9.")
}
