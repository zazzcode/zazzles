package planpage

import (
	"slices"
	"strings"
	"testing"

	plan "github.com/zazzcode/zazzles/internal/remediationplan"
)

// newStatements is a piece of each statement that stands on a page only with a fact of its own.
var newStatements = []string{"</code> asks for <code>", "Without a complete fix", "is younger than the minimum age", "Audit found no release with a fix.",
	" fixes the others. ", " and could not confirm it.", ">What must move together<", "The pin of today is ", "The line of today has no exact version.",
	"Whether the pin must move is not known", "For these no other pin must move:", "Whether other pins must move with these is not known", "This is no order."}

// TestSavedPagesHaveNoNewStatement: a record without the new facts has none of their words, and no empty place for them.
func TestSavedPagesHaveNoNewStatement(t *testing.T) {
	for _, name := range sampleNames {
		doc := drawn(t, saved(t, name))
		lacks(t, name, doc, append(newStatements, "<li></li>", "<p></p>", `<p class="note"></p>`, "<tbody></tbody>")...)
	}
}

// TestPageNamesWhoAsks: a forced version names each library that keeps it out, in its pull request and in
// its step, and no other step does.
func TestPageNamesWhoAsks(t *testing.T) {
	r := made(t, madeProject("harbor", madeStep("rope"), madeStep("anchor", forced), madeStep("chain", forced)))
	before := drawn(t, r)
	// A step can be forced without a named library. Nothing stands in the place of the names.
	lacks(t, "without the fact", before, newStatements[0], "<li></li>", "<p></p>", "<br><br>", "<code></code>")
	asked := func(step, library, wants string) plan.AskedBy {
		return plan.AskedBy{Place: plan.PlaceCommon, Step: step, Library: library, Range: wants}
	}
	r = changed(t, r, func(b *plan.Beside) {
		b.AskedBy = []plan.AskedBy{asked("anchor", "@sea/winch", "^2.0.0"), asked("chain", "deck", "2.x"), asked("anchor", "hull", "~2.0.0"),
			asked("anchor", "@sea/winch", "2.0.0 - 2.4.0"), asked("anchor", "@sea/winch", "^2.0.0"), asked("anchor", "@sea/winch", "<3")}
	})
	doc := drawn(t, r)
	winch := "<code>@sea/winch</code> asks for <code>^2.0.0</code>, <code>2.0.0 - 2.4.0</code> and <code>&lt;3</code>."
	hull, deck := "<code>hull</code> asks for <code>~2.0.0</code>.", "<code>deck</code> asks for <code>2.x</code>."
	rest := doc
	for _, line := range []string{winch, hull, deck} {
		// One stands in the box of the path and one in the step of the details.
		if n := strings.Count(doc, line); n != 2 {
			t.Errorf("%q stands %d times", line, n)
		}
		rest = strings.ReplaceAll(rest, line, "")
	}
	if n := strings.Count(doc, newStatements[0]); n != 6 {
		t.Errorf("%d lines say who asks", n)
	}
	bare := func(doc string) string {
		return strings.NewReplacer("<li></li>", "", "<p></p>", "", "<br>", "", "\n", "").Replace(doc)
	}
	if bare(shown(rest)) != bare(shown(before)) {
		t.Error("the fact changes more than its lines")
	}
	for _, step := range []struct {
		name string
		has  []string
		less []string
	}{{"anchor", []string{winch, hull}, []string{deck}}, {"chain", []string{deck}, []string{winch, hull}}, {"rope", nil, []string{winch, hull, deck}}} {
		from := strings.Index(doc, `<li class="step"><strong>`+step.name+`</strong>`)
		if from < 0 {
			from = strings.Index(doc, `<li class="step"><strong><code>`+step.name+`</code></strong>`)
		}
		if from < 0 {
			t.Fatalf("the page has no step %s", step.name)
		}
		one, _, _ := strings.Cut(doc[from:], "</ul></li>")
		has(t, step.name, one, step.has...)
		lacks(t, step.name, one, step.less...)
	}
}

// TestAnOptionNamesItsOwnLibraries: a step of one option does not get the libraries of the other option.
func TestAnOptionNamesItsOwnLibraries(t *testing.T) {
	in := madeProject("mill", madeStep("wheel"), madeStep("stone", leaves), madeStep("shaft", forced))
	in.OptionA = ptr(planInput(madeStep("wheel"), madeStep("shaft", forced, leaves)))
	r := made(t, in)
	for _, place := range []string{plan.PlaceOptionA, plan.PlaceOptionB} {
		if !slices.ContainsFunc(r.Projects[0].Steps, func(s plan.Step) bool { return s.ID == "shaft" && s.Place == place }) {
			t.Fatalf("the step does not stand at %s", place)
		}
	}
	r = changed(t, r, func(b *plan.Beside) {
		b.AskedBy = []plan.AskedBy{{Place: plan.PlaceOptionA, Step: "shaft", Library: "axle", Range: "^2"}}
	})
	if n := strings.Count(plain(drawn(t, r)), "axle asks for ^2."); n != 2 {
		t.Errorf("the library stands %d times", n)
	}
}

// pinsOfToday is a project of single pins: brick and tile have a release with a fix.
func pinsOfToday(t *testing.T, affected int, change func(*plan.Beside)) string {
	t.Helper()
	in := without("oven", plan.AboutPlan, plan.NoPlanPinsWithoutOrder)
	in.Affected = count(affected, plan.BasisEvaluated)
	return drawn(t, changed(t, made(t, in), func(b *plan.Beside) {
		b.Pins = []plan.Pin{{Package: "brick", Today: "2.2.5", Fixed: "3.1.3"}, {Package: "tile", Today: "3.0.6", Fixed: "3.1.6"}}
		change(b)
	}))
}

// TestPageNamesOpenPins: a package without a complete fix has a row with what is known about it.
func TestPageNamesOpenPins(t *testing.T) {
	const table, more, some = "Without a complete fix", "1 more has no release with a fix in this list.", "This is not the full list."
	before := plain(pinsOfToday(t, 3, func(*plan.Beside) {}))
	has(t, "without the fact", before, more)
	lacks(t, "without the fact", before, table)
	open := func(code string, release *string, advisories ...plan.Advisory) plan.PinOpen {
		return plan.PinOpen{Package: "grate", Today: "2.4.0", Release: release, Advisories: append([]plan.Advisory{}, advisories...), Reason: plan.Note{Code: code, Text: "the reason of the record"}}
	}
	linkedOne, bare := plan.Advisory{ID: "SLATE-3", URL: ptr("https://slate.example/3")}, plan.Advisory{ID: "SLATE-4"}
	for name, tc := range map[string]struct {
		pin  plan.PinOpen
		says string
		cell string
	}{
		"too young":             {open(plan.PinFixTooYoung, nil, bare), "A release that fixes more is younger than the minimum age.", ""},
		"too young, beside one": {open(plan.PinFixTooYoung, ptr("2.15.0"), bare), "A release that fixes more is younger than the minimum age.", ""},
		"nothing found":         {open(plan.PinNoFixFound, nil, bare), "Audit found no release with a fix.", ""},
		"incomplete": {open(plan.PinFixIncomplete, ptr("2.15.0"), linkedOne, bare), "grate 2.15.0 fixes the others. It is not known to fix: SLATE-3 SLATE-4",
			`<a href="https://slate.example/3"><code>SLATE-3</code></a> <code>SLATE-4</code></td>`},
		"not confirmed": {open(plan.PinFixNotConfirmed, ptr("2.15.0")), "Audit names grate 2.15.0 as the fix and could not confirm it.", ""},
	} {
		doc := pinsOfToday(t, 3, func(b *plan.Beside) { b.PinsOpen = []plan.PinOpen{tc.pin} })
		text := plain(doc)
		has(t, name, text, table+" Package Pinned today What is known grate 2.4.0 "+tc.says)
		has(t, name, doc, tc.cell)
		// The row says it, so the note that something is missing goes away.
		lacks(t, name, text, more, some, "the reason of the record")
		for _, other := range []string{"is younger than", "found no release with a fix.", "fixes the others.", "could not confirm it."} {
			if strings.Contains(tc.says, other) != strings.Contains(text, other) {
				t.Errorf("%s: the page has %q: %v", name, other, !strings.Contains(tc.says, other))
			}
		}
	}
	// What neither table names is still counted.
	has(t, "one more", plain(pinsOfToday(t, 4, func(b *plan.Beside) { b.PinsOpen = []plan.PinOpen{open(plan.PinNoFixFound, nil)} })), table, more)

	// A package without a fix is said also when no pin has one.
	doc := plain(pinsOfToday(t, 1, func(b *plan.Beside) {
		b.Pins, b.PinsOpen = []plan.Pin{}, []plan.PinOpen{open(plan.PinNoFixFound, nil)}
	}))
	has(t, "no pin with a fix", doc, table, "Audit found no release with a fix.")
	lacks(t, "no pin with a fix", doc, "Release with a fix")
}

// TestPageCountsPinsOnlyWhereTheyFit: "2 of 3" stands there only when the two tables together name no more than there
// are. Else the page gives the number of pins alone, and "not everything" only when no table names the rest.
func TestPageCountsPinsOnlyWhereTheyFit(t *testing.T) {
	const some, more = "This list is not everything.", "in this list."
	open := []plan.PinOpen{{Package: "grate", Today: "2.4.0", Advisories: []plan.Advisory{}, Reason: plan.Note{Code: plan.PinNoFixFound, Text: "t"}}}
	for name, tc := range map[string]struct {
		affected plan.Count
		open     []plan.PinOpen
		want     string
		has      []string
		lacks    []string
	}{
		"one is without a name":               {count(4, plan.BasisEvaluated), open, "2 of 4 vulnerable packages", []string{"1 more has no release"}, []string{some}},
		"all are named":                       {count(3, plan.BasisEvaluated), open, "2 of 3 vulnerable packages", nil, []string{some, more}},
		"the tables name one too many":        {count(2, plan.BasisEvaluated), open, "2 pinned packages", nil, []string{" of 2 ", some, more}},
		"the pins alone are one too many":     {count(1, plan.BasisEvaluated), nil, "2 pinned packages", []string{some}, []string{" of 1 ", more}},
		"every pin has a release":             {count(2, plan.BasisEvaluated), nil, "2 of 2 vulnerable packages", nil, []string{some, more}},
		"copies are counted, and one is open": {plan.Count{Value: ptr(9), Of: plan.OfAffectedCopies, Basis: plan.BasisEvaluated}, open, "2 pinned packages", nil, []string{" of 9 ", some, more}},
		"copies are counted":                  {plan.Count{Value: ptr(9), Of: plan.OfAffectedCopies, Basis: plan.BasisEvaluated}, nil, "2 pinned packages", []string{some}, []string{" of 9 ", more}},
	} {
		in := without("oven", plan.AboutPlan, plan.NoPlanPinsWithoutOrder)
		in.Affected = tc.affected
		text := plain(drawn(t, changed(t, made(t, in), func(b *plan.Beside) {
			b.Pins = []plan.Pin{{Package: "brick", Today: "2.2.5", Fixed: "3.1.3"}, {Package: "tile", Today: "3.0.6", Fixed: "3.1.6"}}
			b.PinsOpen = tc.open
		})))
		has(t, name, text, append(tc.has, "A release with a fix for "+tc.want)...)
		lacks(t, name, text, tc.lacks...)
	}
}

// TestPageSaysWhatMustMoveTogether: each answer has its sentence, and the text on the order follows from it.
func TestPageSaysWhatMustMoveTogether(t *testing.T) {
	const (
		heading = "What must move together"
		longer  = "What must move together is not known."
		noOrder = "This is no order. Audit did not ask what the moved packages need in turn, or whether the other pins accept the new releases."
	)
	before := pinsOfToday(t, 3, func(*plan.Beside) {})
	lacks(t, "without the fact", before, "<h3>"+heading, noOrder)
	has(t, "without the fact", before, longer)
	needs := func(name, today, release string, moves []plan.PinMove, open ...plan.Note) plan.PinNeeds {
		return plan.PinNeeds{Package: name, Today: today, Release: release, Moves: append([]plan.PinMove{}, moves...), Open: append([]plan.Note{}, open...)}
	}
	brick := func(moves ...plan.PinMove) plan.PinNeeds { return needs("brick", "2.2.5", "3.1.3", moves) }
	tile := needs("tile", "3.0.6", "3.1.6", nil)
	for name, tc := range map[string]struct {
		needs []plan.PinNeeds
		want  []string
	}{
		"a pin must move":          {[]plan.PinNeeds{brick(plan.PinMove{Package: "tile", Today: ptr("3.0.6"), Range: ">=3.1.0"})}, []string{"brick 3.1.3 needs tile >=3.1.0. The pin of today is 3.0.6."}},
		"a line without a version": {[]plan.PinNeeds{brick(plan.PinMove{Package: "clay", Range: ">=2", Open: &plan.Note{Code: "no_exact_version", Text: "t"}})}, []string{"brick 3.1.3 asks for clay >=2. The line of today has no exact version."}},
		"a move that is not decided": {[]plan.PinNeeds{brick(plan.PinMove{Package: "sand", Today: ptr("1.0"), Range: "<1", Open: &plan.Note{Code: "c", Text: "the condition was not read"}})},
			[]string{"brick 3.1.3 asks for sand <1. Whether the pin must move is not known: the condition was not read."}},
		"a reason without a text": {[]plan.PinNeeds{brick(plan.PinMove{Package: "sand", Today: ptr("1.0"), Range: "<1", Open: &plan.Note{Code: "condition_unknown"}})},
			[]string{"Whether the pin must move is not known: condition_unknown."}},
		"nothing must move":      {[]plan.PinNeeds{brick(), tile}, []string{"For these no other pin must move: brick 3.1.3, tile 3.1.6"}},
		"an answer is not known": {[]plan.PinNeeds{needs("brick", "2.2.5", "3.1.3", nil, plan.Note{Code: "c", Text: "the registry did not answer"})}, []string{"Whether other pins must move with these is not known, because the registry did not answer: brick 3.1.3"}},
		"one line for each reason": {[]plan.PinNeeds{needs("brick", "2.2.5", "3.1.3", []plan.PinMove{{Package: "tile", Today: ptr("3.0.6"), Range: ">=3.1.0"}}, plan.Note{Code: "c", Text: "a line was not read"}),
			needs("grate", "1", "2", nil, plan.Note{Code: "d", Text: "it is gone"}), needs("tile", "3.0.6", "3.1.6", nil, plan.Note{Code: "c", Text: "a line was not read"})},
			[]string{"The pin of today is 3.0.6. Whether other pins must move with these is not known, because a line was not read: brick 3.1.3, tile 3.1.6 " +
				"Whether other pins must move with these is not known, because it is gone: grate 2 This is no order."}},
		"the three, in their order": {[]plan.PinNeeds{needs("grate", "1", "2", nil, plan.Note{Code: "c", Text: "it is gone"}), tile, brick(plan.PinMove{Package: "tile", Today: ptr("3.0.6"), Range: ">=3.1.0"})},
			[]string{"brick 3.1.3 needs tile >=3.1.0. The pin of today is 3.0.6. For these no other pin must move: tile 3.1.6 Whether other pins must move with these is not known, because it is gone: grate 2"}},
	} {
		text := plain(pinsOfToday(t, 3, func(b *plan.Beside) { b.PinNeeds = tc.needs }))
		has(t, name, text, append(tc.want, "single pinned packages and no order for them. Where to look:", heading, noOrder)...)
		lacks(t, name, text, longer)
		for _, other := range []string{"The pin of today is", "The line of today has", "asks for", "For these no other", "Whether other pins must move with these"} {
			if strings.Contains(strings.Join(tc.want, " "), other) != strings.Contains(text, other) && !(other == "asks for" && name == "a reason without a text") {
				t.Errorf("%s: %q is there: %v", name, other, strings.Contains(text, other))
			}
		}
	}
}

// TestNewFactsAreInert: no text of the new facts can be active on the page.
func TestNewFactsAreInert(t *testing.T) {
	r, long := hostile(t)
	attack, note := *r.Identity.Revision, plan.Note{}
	address := ptr("javascript:alert(1)//" + attack)
	note.Code, note.Text = attack, attack
	for i, p := range r.Projects {
		b := *p.Beside
		for _, s := range p.Steps {
			if s.Forced == plan.ForcedYes {
				b.AskedBy = append(b.AskedBy, plan.AskedBy{Place: s.Place, Step: s.ID, Library: attack, Range: attack})
			}
		}
		if p.NoPlan != nil {
			b.PinsOpen = []plan.PinOpen{{Package: attack, Today: attack + "2", Release: &attack, Advisories: []plan.Advisory{{ID: attack, URL: address}}, Reason: plan.Note{Code: plan.PinFixIncomplete, Text: attack}}}
			b.PinNeeds = []plan.PinNeeds{{Package: attack, Today: attack, Release: attack, Open: []plan.Note{note},
				Moves: []plan.PinMove{{Package: attack, Range: attack}, {Package: attack, Today: &attack, Range: attack}, {Package: attack, Today: &attack, Range: attack, Open: &note}}}}
		}
		if r.Projects[i] = p.WithBeside(b); r.Projects[i].Beside == nil {
			t.Fatal(r.Projects[i].Open)
		}
	}
	doc := drawn(t, r)
	inert(t, "the page", strings.ReplaceAll(doc, long, "z"))
	lacks(t, "the page", doc, "\u202e", "\u2066", "\u3164", "\ufe0f", "<img", "ZgotmplZ", `href="javascript`)
	lacks(t, "the page", shown(doc), "<script")
	for _, statement := range []string{" asks for <code>", "Without a complete fix", " fixes the others. ", " needs <code>", "Whether the pin must move is not known", "Whether other pins must move with these is not known"} {
		has(t, "the page", strings.ReplaceAll(doc, long, "z"), statement)
	}
}
