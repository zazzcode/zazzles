package planpage

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"

	plan "github.com/zazzcode/zazzles/internal/remediationplan"
)

func TestStepShowsWhatItMoves(t *testing.T) {
	r := saved(t, "vuln-nextjs")
	has(t, "the row", rowsOf(t, r, 0)[1], "Moves: next 15.0.4 to 15.5.31, sharp 0.33.5 to 0.35.5, across a version line")
	has(t, "the warnings", warningsOf(t, r, "p1"), "Phase 1: 1 package moves across a version line as part of a step: sharp 0.33.5 to 0.35.5 (by next)",
		"Phase 2: 1 package moves across a version line as part of a step: mongodb-memory-server-core 11.4.0 to 12.0.0 (by mongodb-memory-server)")

	// The same with other names: a step inside its line that moves another package across one, and a step
	// whose moves are not known.
	carries := func(s *plan.Step) {
		s.Moves = append(s.Moves, plan.Move{Name: "clapper", From: "1.4", To: "2.0", Line: plan.LineLeaves})
	}
	open := func(s *plan.Step) {
		s.Moves = nil
		s.Open = append(s.Open, plan.Open{About: "moves", Reason: plan.ReasonPackageManagerDecides, Look: "the lockfile"})
	}
	bell := made(t, madeProject("tower", madeStep("bell", carries), madeStep("rope", open)))
	if shape := bell.Projects[0].Shape; shape != plan.ShapeOneStack {
		t.Fatalf("a move changed the shape to %s", shape)
	}
	row := rowsOf(t, bell, 0)[1]
	has(t, "the row", row, "Pull request 2 of 2 2 updates", "Moves: bell 2.0.0 to 2.0.4, clapper 1.4 to 2.0, across a version line",
		"What it moves: not known before the package manager runs. Where to look: the lockfile",
		"For 1 of 2 steps: Not known before the package manager runs. This concerns what else moves. rope Where to look: the lockfile")
	lacks(t, "the row", row, "leaves its line")
	has(t, "the warnings", warningsOf(t, bell, "p1"), "1 package moves across a version line as part of a step: clapper 1.4 to 2.0 (by bell)")
}

func TestRuntimeShowsLineAndPublisher(t *testing.T) {
	has(t, "M2", rowsOf(t, saved(t, "M2"), 0)[1], "New build of Engine 8 On pull request 1 of 3 Change the build, keep the line: line 8 of Engine, supported. Its build today is from Old Harbor builds, no longer supported. The new build is from North Pier builds.")
	for _, name := range []string{"juice-shop", "vuln-symfony", "python-eol-plan"} {
		has(t, name, warningsOf(t, saved(t, name), "p1"), "The publisher of the build is not read. Where to look: the images and setup steps of project")
	}
	symfony := saved(t, "vuln-symfony")
	has(t, "vuln-symfony", warningsOf(t, symfony, "p1"), "Runtime PHP 8.1.x → 8.6.x. Today: 8.1.x, no longer supported (end of support: 2025-12-31). Suggested: 8.6.x, supported (end of support: 2030-12-31).")
	const twice = "2 parts of this page raise it. Whether that is one change is not in the saved data."
	shop := saved(t, "juice-shop")
	has(t, "juice-shop, the first project", warningsOf(t, shop, "p1"), twice)
	has(t, "juice-shop, the second project", warningsOf(t, shop, "p2"), twice)
	lacks(t, "vuln-symfony", plain(drawn(t, symfony)), twice)
	has(t, "a runtime that is not stated", warningsOf(t, saved(t, "capital"), "p1"),
		"Which line of Python the project uses today is not in the saved data. 4 files name Python: .github/workflows/conduit.yml, ")
}

// TestARuntimeHasOneName: the page writes a runtime as a person does, wherever it names one.
func TestARuntimeHasOneName(t *testing.T) {
	saved := regexp.MustCompile(`\b(support of|line of|build of|name|names|on|Stays on|for) (node|python|php|kiln|forge)\b`)
	for _, at := range chosenPages(t) {
		if found := saved.FindString(plain(at.doc)); found != "" {
			t.Errorf("%s says %q", at.name, found)
		}
	}
}

func TestReleaseAgeHasThreeResults(t *testing.T) {
	with := func(age plan.ReleaseAge) string {
		if age.PassedOver == nil {
			age.PassedOver = []plan.PackageRelease{}
		}
		return warningsOf(t, changed(t, noLines(t), func(b *plan.Beside) { b.ReleaseAge = age }), "p1")
	}
	const none, nobody = "No release was passed over as too young.", "Audit applies no minimum age here. Nobody checked the age of a target."
	passed := with(plan.ReleaseAge{State: plan.AgeApplied, Minutes: ptr(2880), Source: ptr("oven.toml"), PassedOver: []plan.PackageRelease{{Package: "crust", Version: "1.9"}}})
	has(t, "a release that was passed over", passed, "The minimum age of a release is 2880 minutes (48 hours). Its source: oven.toml.", "1 release was passed over as too young: crust 1.9")
	lacks(t, "a release that was passed over", passed, none, nobody)
	applied := with(plan.ReleaseAge{State: plan.AgeApplied, Minutes: ptr(90), Source: ptr("oven.toml"), NewUnchecked: true})
	has(t, "none", applied, "90 minutes. Its source: oven.toml.", none, "Nobody checked the age of the packages that an upgrade newly brings in.")
	has(t, "no minimum age", with(plan.ReleaseAge{State: plan.AgeNotApplied}), nobody)
	unknown := with(plan.ReleaseAge{State: plan.AgeNotKnown})
	has(t, "a state that is not known", unknown, "Whether Audit applied a minimum age is not known: nothing is saved about it. Where to look: remediation.json, the release age of project bakery")
	lacks(t, "a state that is not known", unknown, none, nobody)
	has(t, "juice-shop", warningsOf(t, saved(t, "juice-shop"), "p1"), "3 releases were passed over as too young: @ai-sdk/openai-compatible 3.0.111, ai 7.1.17, typescript-eslint 8.77.0")
}

func TestFitIsNotAddedUp(t *testing.T) {
	doc := drawn(t, saved(t, "vuln-symfony"))
	fit := saved(t, "vuln-symfony").Projects[0].Beside.Fit
	warnings := plain(fold(t, doc, "p1", foldWarnings))
	if n := strings.Count(plain(doc), "Other versions than asked for"); n != 1 || len(fit) == 0 {
		t.Errorf("the label stands %d times for %d facts", n, len(fit))
	}
	for _, note := range fit {
		has(t, "the facts", warnings, note.Text)
	}

	two := made(t, madeProject("east", madeStep("axle", forced), madeStep("hub", forced)), madeProject("west", madeStep("spoke", notRead), madeStep("rim", forced), madeStep("tyre", forced)))
	doc = drawn(t, two)
	has(t, "the first project", plain(fold(t, doc, "p1", foldWarnings)), "2 forced versions. Each gives at least one library another version than it asks for.")
	has(t, "the second project", plain(fold(t, doc, "p2", foldWarnings)), "2 forced versions. Each gives at least one library another version than it asks for.",
		"Whether a library accepts 1 forced version is not known, because its range could not be read.")
	has(t, "the row", rowsOf(t, two, 1)[1], "Whether a library accepts this version is not known: its range could not be read.")
	lacks(t, "the page", plain(doc), "4 forced versions", "5 forced versions")
}

func TestWarningsSayWhatIsNotKnown(t *testing.T) {
	for _, at := range allPages(t) {
		for i, p := range at.record.Projects {
			if p.NoPlan != nil {
				continue
			}
			warnings := plain(fold(t, at.doc, fmt.Sprintf("p%d", i+1), foldWarnings))
			has(t, at.name, warnings, "New advisories Not known at this stage.", "Tests Audit did not look for tests.", "What the plan cannot see", "The size of each pull request is not known at this stage.")
			if got, want := strings.Contains(warnings, "A does not lead to B Not checked"), p.Shape == plan.ShapeFork; got != want {
				t.Errorf("%s %s: \"Not checked\" stands: %v, want %v", at.name, p.Dir, got, want)
			}
		}
	}
}

func TestChecksAreThePlannersWords(t *testing.T) {
	r := saved(t, "capital")
	for i, p := range r.Projects {
		is(t, p.Dir, plain(fold(t, drawn(t, r), fmt.Sprintf("p%d", i+1), foldChecks)), "Checked "+strings.Join(p.Beside.Checks.Done, " ")+" Not checked "+strings.Join(p.Beside.Checks.NotDone, " "))
	}
	is(t, "a made-up planner", plain(fold(t, drawn(t, noLines(t)), "p1", foldChecks)), "Checked The kiln was looked at. Not checked The glaze was not looked at.")
	is(t, "a hand record", plain(fold(t, drawn(t, saved(t, "F2")), "p1", foldChecks)), "Not in this record.")
}

func TestJudgedOnNamesTheRuntime(t *testing.T) {
	on := func(j plan.JudgedOn) string {
		return firstPart(t, changed(t, noLines(t), func(b *plan.Beside) { b.JudgedOn = &j }), "-open")
	}
	has(t, "another runtime", on(plan.JudgedOn{Name: "oven", Line: ptr("5"), IsToday: plan.IsTodayNo}), "Audit worked these numbers out for Oven 5, and not for the version that the project states today.")
	lacks(t, "today's runtime", on(plan.JudgedOn{Name: "oven", Line: ptr("5"), IsToday: plan.IsTodayYes}), "worked these numbers out")
	has(t, "a runtime of today that is not known", on(plan.JudgedOn{Name: "oven", Line: ptr("5"), IsToday: plan.IsTodayNotKnown}),
		"Audit worked these numbers out for Oven 5. Which version the project uses today is not known. Where to look: remediation.json, the runtime of project bakery")
	has(t, "a line that is not known", on(plan.JudgedOn{Name: "oven", IsToday: plan.IsTodayNotKnown}),
		"Audit worked these numbers out for Oven, on a line that is not known: Audit saved no version for it. Where to look: remediation.json, the runtime of project bakery")
}

func TestExploitedSaysWhatBecomesOfIt(t *testing.T) {
	entry := func(state string) plan.Record {
		return changed(t, noLines(t), func(b *plan.Beside) {
			b.Exploited.Entries = []plan.ExploitedEntry{{ID: "SLATE-4", Package: "crumb", Version: "1.1", At: []plan.StateAt{{Place: plan.PlaceCommon, State: state}}}}
		})
	}
	const unknown = "Where the state is not known, the saved data does not say whether that version stays open. Where to look: dependencies.jsonl, the rows of crumb"
	for state, want := range map[string][2]string{plan.ExploitedCleared: {"The plan fixes it.", "cleared"}, plan.ExploitedOpen: {"The plan does not fix it.", "still open"},
		plan.ExploitedNotKnown: {"Whether the plan fixes it is not known.", "not known"}} {
		r := entry(state)
		has(t, state, firstPart(t, r, ""), "Attackers already use this one: crumb 1.1 (SLATE-4). "+want[0]+" One plan.")
		warnings := warningsOf(t, r, "p1")
		has(t, state, warnings, "crumb 1.1, after the plan: "+want[1]+". SLATE-4")
		if got := strings.Contains(warnings, unknown); got != (state == plan.ExploitedNotKnown) {
			t.Errorf("%s: the page says where to look: %v", state, got)
		}
	}
	lacks(t, "none", firstPart(t, noLines(t), ""), "Attackers already")
	has(t, "none", warningsOf(t, noLines(t), "p1"), "None of the advisories that Audit found for this project is on the list.")
	unread := changed(t, noLines(t), func(b *plan.Beside) { b.Exploited.List = plan.ListNotRead })
	has(t, "a list that was not read", warningsOf(t, unread, "p1"), "The list of known-exploited advisories is not known to have answered for every advisory of this project, so one that is not named here can still be on it.")
}

// TestExploitedNamesThePhaseOfItsFix: a package can be installed in two versions, and each has its fix in another phase.
func TestExploitedNamesThePhaseOfItsFix(t *testing.T) {
	next := saved(t, "vuln-nextjs")
	text := firstPart(t, next, "")
	for _, want := range []string{"The fix is in Phase 1: next 15.0.4 → 15.5.31.", "The fix is in Phase 2: next 13.4.19 → 15.5.31."} {
		version := strings.Fields(want)[7]
		if !regexp.MustCompile(`Attackers already use this one: next ` + regexp.QuoteMeta(version) + ` \( GHSA-\S+ \)\. ` + regexp.QuoteMeta(want)).MatchString(text) {
			t.Errorf("the alarm of %s does not say %q", version, want)
		}
	}
	has(t, "vuln-nextjs", warningsOf(t, next, "p1"), "next 15.0.4, after Phase 2: cleared.", "After Phase 1: not worked out for this part alone.")

	at := func(r plan.Record, a, b string) string {
		return firstPart(t, changed(t, r, func(beside *plan.Beside) {
			beside.Exploited.Entries = []plan.ExploitedEntry{{ID: "SLATE-4", Package: "stone", Version: "2.0.0", At: []plan.StateAt{{Place: plan.PlaceOptionA, State: a}, {Place: plan.PlaceOptionB, State: b}}}}
		}), "")
	}
	has(t, "a fork", at(forkWithValues(t), plan.ExploitedOpen, plan.ExploitedCleared), "Option A: still open. Option B: cleared.")
	// Both ends of this plan were judged, so it is known that Phase 1 leaves it open and that Phase 2 fixes it.
	mill := at(forcedOnlyInA(t), plan.ExploitedOpen, plan.ExploitedCleared)
	alarm, _, _ := strings.Cut(mill, " One plan,")
	lacks(t, "a phase that leaves it open", alarm, "not known")
	has(t, "a phase that leaves it open", alarm, "Phase 2")

	// A phase is named only for the one step that moves the version, and only when the whole plan has that step.
	carries := func(s *plan.Step) {
		s.Moves = append(s.Moves, plan.Move{Name: "stone", From: "2.0.0", To: "2.0.4", Line: plan.LineInside})
	}
	cleared := func(in plan.ProjectInput) string {
		return firstPart(t, changed(t, made(t, in), func(b *plan.Beside) {
			b.Exploited.Entries = []plan.ExploitedEntry{{ID: "SLATE-4", Package: "stone", Version: "2.0.0"}}
			for _, end := range b.Severity[1:] {
				b.Exploited.Entries[0].At = append(b.Exploited.Entries[0].At, plan.StateAt{Place: end.At, State: plan.ExploitedCleared})
			}
		}), "")
	}
	has(t, "one step", cleared(madeProject("mill", madeStep("wheel", carries), madeStep("belt", leaves))), "(SLATE-4). The fix is in Phase 1: stone 2.0.0 → 2.0.4.")
	has(t, "two steps", cleared(madeProject("mill", madeStep("wheel", carries), madeStep("stone", leaves))), "(SLATE-4). The plan fixes it.")
	stop := madeProject("mill", madeStep("wheel"), madeStep("belt", leaves))
	stop.OptionA = ptr(planInput(madeStep("wheel"), madeStep("stone", forced)))
	has(t, "a step that is left out later", cleared(stop), "(SLATE-4). The plan fixes it.")
}

func TestWhatStaysOpen(t *testing.T) {
	cut := noLines(t)
	cut.Projects[0].Open = append(cut.Projects[0].Open, plan.Open{About: "beside.stays_open", Reason: plan.ReasonListCut, Look: "the row of old-shard"})
	b := *cut.Projects[0].Beside
	b.StaysOpen[0].PackagesMore, b.StaysOpen[0].AdvisoriesMore = 3, 2
	has(t, "a list that was cut", firstPart(t, cut, "-open"),
		"The counts have all that Audit found, but the list does not: a package that stays open can be missing by name, or without its advisories. Where to look: the row of old-shard",
		"old-shard-common 0.4, 2 vulnerable packages and 3 more, which the saved list left out", "1 advisory, and 2 more, which the saved list left out", "No release clears it.", "Replace it.")
	lacks(t, "the warnings", warningsOf(t, cut, "p1"), "The counts have")
	const nothing = "Nothing of what Audit found, when every planned pull request is merged and holds. Run Audit again after the work to confirm."
	has(t, "vuln-nextjs", firstPart(t, saved(t, "vuln-nextjs"), "-open"), nothing)
	has(t, "vuln-nextjs", readCard(t, drawn(t, saved(t, "vuln-nextjs")), "p1", "Phase 2 · Major upgrades"), "Still open Nothing that Audit found.")
	symfony := saved(t, "vuln-symfony")
	lacks(t, "vuln-symfony", firstPart(t, symfony, "-open"), nothing)
	has(t, "vuln-symfony", readCard(t, drawn(t, symfony), "p1", "The plan"), "Still open 7 (5 high and 2 moderate).")
	// The reason stands in plain words. Audit's own words stand below it when they name what is in the way.
	has(t, "vuln-symfony", firstPart(t, symfony, "-open"), "symfony/browser-kit v6.4.19 High 2 advisories", "Another installed package does not accept the fixed version. Audit's own words conflicting dependency: symfony/http-client v6.4.19")
	fork := drawn(t, forkWithValues(t))
	has(t, "a fork", readCard(t, fork, "p1", "Option A · Updates only"), "Still open 11 (3 critical, 5 high, 2 moderate and 1 of unknown severity).")
	has(t, "a fork", readCard(t, fork, "p1", "Option B · Major upgrades"), "Still open 6 (1 critical, 3 high, 1 moderate and 1 low).")
	has(t, "a fork", plain(part(t, fork, "p1-open")), "Open only after Option A Package", "Open only after Option B Package")
	has(t, "a hand record", firstPart(t, saved(t, "F1"), "-open"), "Which packages stay open, and why: not in this record.")
}

func TestSumsThatDidNotHoldAreSaid(t *testing.T) {
	r := noLines(t)
	b := *r.Projects[0].Beside
	b.Severity = []plan.SeverityRow{{At: plan.AtToday, High: 1}, {At: plan.PlaceCommon, High: 2}}
	r.Projects[0].Beside = nil
	r.Projects[0] = r.Projects[0].WithBeside(b)
	const sentence = "Severity, open entries and dates are left out for this project: their sums did not hold. Where to look: project bakery, severity: "
	doc := drawn(t, r)
	for name, text := range map[string]string{"what stays open": part(t, doc, "p1-open"), "the warnings": fold(t, doc, "p1", foldWarnings), "the checks": fold(t, doc, "p1", foldChecks), "the references": fold(t, doc, "p1", "References")} {
		has(t, name, strings.ToLower(plain(text)), strings.ToLower(sentence))
	}
	lacks(t, "the page", plain(doc), "Not in this record.")
}

// A plan whose numbers did not add up claims no number of fixes, wherever the page has one.
func TestNoNumberIsFixedWhenTheSumsDidNotHold(t *testing.T) {
	claims := regexp.MustCompile(`(?i)fixes (all|every|\d+|none)\b|\b\d+( of \d+)?( vulnerable)?( packages?| copy| copies)? (are )?fixed\b|nothing that audit found`)
	for name, r := range everyPage(t) {
		if found := claims.FindAllString(plain(drawn(t, withoutSums(r))), -1); len(found) > 0 {
			t.Errorf("%s claims %q", name, found)
		}
	}
}

func TestRecommendationSaysWhatItIsAbout(t *testing.T) {
	const ofPhases = " A fixed rule makes this sentence. It compares what fixes advisories, without the forced versions. It does not know how much work a major upgrade is."
	const ofFork = " A fixed rule makes this sentence. It compares what stays open at the end of each plan, the worst severity first. It does not know how much work a major upgrade is."
	free := credited(0)
	fork := func(a, b int) plan.Record {
		var stepsA, stepsB []plan.Step
		for i := range a {
			stepsA = append(stepsA, madeStep(fmt.Sprintf("sail-%d", i)))
		}
		for i := range b {
			stepsB = append(stepsB, madeStep(fmt.Sprintf("oar-%d", i), leaves))
		}
		in := madeProject("bay", stepsB...)
		in.Affected, in.OptionA = count(9, plan.BasisEvaluated), ptr(planInput(stepsA...))
		in.Plan.Cleared.Basis, in.OptionA.Cleared.Basis = plan.BasisEvaluated, plan.BasisEvaluated
		return made(t, in)
	}
	notCompared := fork(1, 2)
	notCompared.Projects[0].Beside = nil
	const noNumbers = "No recommendation yet. The rule for two plans compares the severities of what stays open at the end of each, and this record does not hold them."
	const notBoth = "No recommendation yet. The rule for two plans compares two ends that were each judged with all their steps in place, and here at least one was not."
	oneCredited := madeProject("bay", madeStep("oar", leaves))
	oneCredited.Affected, oneCredited.OptionA = count(9, plan.BasisEvaluated), ptr(planInput(madeStep("sail")))
	const dearer = " Option B costs likely code changes. For Option A no code change is expected."
	for _, c := range []struct {
		rule   int
		record plan.Record
		want   string // all that stands below the cards
	}{
		{plan.RuleOneStack, noLines(t), "Recommended: merge the plan in the order below, as far as its tests pass."},
		{plan.RuleGoUp, saved(t, "vuln-nextjs"), "Recommended: merge Phase 1 first. Then go on with Phase 2 as far as its tests pass. The trade: Phase 2 fixes 4 more, and costs likely code changes." + ofPhases},
		{plan.RuleStopFirst, made(t, madeProject("bay", madeStep("mast"), madeStep("keel", leaves, free))), "Recommended: stop after Phase 1. Audit credits Phase 2 with no fix. The trade: Phase 2 fixes 0 more, and costs likely code changes." + ofPhases},
		{plan.RuleMigrationAlone, saved(t, "M2"), "Recommended: merge the major upgrade, if its tests pass." + ofPhases},
		{plan.RuleMigrationAlone, made(t, madeProject("bay", madeStep("keel", leaves, free))), "Recommended: do not merge the major upgrade. Audit credits it with no fix." + ofPhases},
		{plan.RuleFork, fork(1, 2), "Recommended: Option B, if its tests pass. Option A if they do not. The trade: Option B fixes 1 more." + dearer + ofFork},
		{plan.RuleFork, fork(2, 2), "Recommended: Option A, if its tests pass. The trade: Both fix the same number." + dearer + ofFork},
		{plan.RuleNothingCompared, made(t, madeProject("bay", madeStep("mast"), madeStep("keel", leaves, notCredited))),
			"No recommendation yet. The rule compares what the parts fix, and Audit has not worked that out. The trade: How much Phase 2 fixes was not worked out. Phase 2 costs likely code changes."},
		{plan.RuleNothingCompared, notCompared, noNumbers + " The trade: Option B fixes 1 more." + dearer},
		{plan.RuleNothingCompared, made(t, oneCredited), notBoth + " The trade: Both fix the same number." + dearer},
		{plan.RuleNothingCompared, saved(t, "F1"), noNumbers + " The trade: Option B fixes 5 more. Option B costs likely code changes and a new Engine version. For Option A no code change is expected."},
	} {
		if got := plan.Recommend(c.record.Projects[0]).Rule; got != c.rule {
			t.Fatalf("the record gives rule %d, want %d", got, c.rule)
		}
		doc := part(t, drawn(t, c.record), "p1")
		_, note, _ := strings.Cut(doc, `<div class="note">`)
		note, _, _ = strings.Cut(note, "</div>")
		is(t, fmt.Sprintf("rule %d", c.rule), plain(note), c.want)
	}
	lacks(t, "no plan", firstPart(t, saved(t, "N"), ""), "A fixed rule", "Recommended", "No recommendation")
}

// unmarked gives a text of the view as a person reads it.
func unmarked(text string) string { return strings.ReplaceAll(text, identifierMark, "") }

// TestEditsReadAsSentences has one edit of each form that the record knows.
func TestEditsReadAsSentences(t *testing.T) {
	for want, e := range map[string]plan.Edit{
		"glue in shop.cfg: 1 to 2":                                                               {File: "shop.cfg", Value: "glue", Before: "1", After: "2", Target: "2"},
		"glue in shop.cfg: ^1 to ^2 (release 2.3)":                                               {File: "shop.cfg", Value: "glue", Before: "^1", After: "^2", Target: "2.3"},
		"glue in shop.cfg: 1 to release 2; the package manager writes the text":                  {File: "shop.cfg", Value: "glue", Before: "1", Target: "2"},
		"Adds glue to shop.cfg: 2":                                                               {File: "shop.cfg", Value: "glue", Absent: true, After: "2"},
		"Removes glue (today 1) from shop.cfg":                                                   {File: "shop.cfg", Value: "glue", Removes: true, Before: "1"},
		"Removes the entry that forces glue from shop.cfg":                                       {File: "shop.cfg", Value: "glue", Removes: true, Forces: true},
		"The entry that forces glue in a file that is not known: to a release that is not known": {Value: "glue", Forces: true},
	} {
		if got := unmarked(editText(e)); got != want {
			t.Errorf("%+v reads %q, want %q", e, got, want)
		}
	}
	same := plan.Edit{Value: "glue", Forces: true, Target: "2"}
	if got := editTexts([]plan.Edit{same, same, {File: "shop.cfg", Value: "tape", Removes: true}}); len(got) != 2 || !strings.HasSuffix(got[0], " (2 entries)") || strings.HasSuffix(got[1], "entries)") {
		t.Errorf("equal edits read %q", got)
	}
}

// TestOnlyPlannedRaisesAreCounted: a change of the build is no raise, and a project without a plan plans none.
func TestOnlyPlannedRaisesAreCounted(t *testing.T) {
	raise := func(dir string) plan.ProjectInput {
		in := madeProject(dir, madeStep("rope"))
		in.Runtimes = []plan.Runtime{kiln()}
		return in
	}
	build := raise("b")
	build.Runtimes[0].Change, build.Runtimes[0].TargetLine, build.Runtimes[0].Publisher, build.Runtimes[0].TargetPublisher = plan.ChangeBuild, "7", "Old Clay", "New Clay"
	none := without("b", plan.CheckUnits, plan.NoPlanNotPlaced)
	none.Runtimes = []plan.Runtime{kiln()}
	parts := regexp.MustCompile(`(\d+) parts of this page raise it`)
	for name, c := range map[string]struct {
		record plan.Record
		want   []string
	}{
		"three raises":          {made(t, raise("a"), raise("b"), raise("c")), []string{"3", "3", "3"}},
		"a raise and a build":   {made(t, raise("a"), build), nil},
		"a raise and no plan":   {made(t, raise("a"), none), nil},
		"two raises and a rest": {made(t, raise("a"), build, raise("c")), []string{"2", "2"}},
	} {
		var got []string
		doc := plain(drawn(t, c.record))
		for _, found := range parts.FindAllStringSubmatch(doc, -1) {
			got = append(got, found[1])
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s: the page counts %v, want %v", name, got, c.want)
		}
	}
	text := warningsOf(t, made(t, raise("a"), none), "p2")
	has(t, "a part without a plan", text, "Kiln 7 → 9: in no plan, so no pull request is planned for it. Today: 7, no longer supported.")
}

// TestAnExploitedPackageUnderAnotherName: the advisory's report can name a package by its alias, and what
// stays open has the name of the installed copy. The record does not link the two.
func TestAnExploitedPackageUnderAnotherName(t *testing.T) {
	const other = "The list of what stays open has no package of this name and version. It can stand there under the name of the installed copy."
	entry := func(name, version, state string) string {
		return warningsOf(t, changed(t, noLines(t), func(b *plan.Beside) {
			b.Exploited.Entries = []plan.ExploitedEntry{{ID: "SLATE-4", Package: name, Version: version, At: []plan.StateAt{{Place: plan.PlaceCommon, State: state}}}}
		}), "p1")
	}
	has(t, "an alias that stays open", entry("shard-alias", "0.4", plan.ExploitedOpen), "shard-alias 0.4, after the plan: still open. SLATE-4 "+other)
	lacks(t, "the name of the copy", entry("old-shard-common", "0.4", plan.ExploitedOpen), other)
	lacks(t, "an alias that is cleared", entry("shard-alias", "0.4", plan.ExploitedCleared), other)

	cut := noLines(t)
	cut.Projects[0].Open = append(cut.Projects[0].Open, plan.Open{About: "beside.stays_open", Reason: plan.ReasonListCut, Look: "findings.json, project bakery: no single finding for shard 0.4"})
	cut = changed(t, cut, func(b *plan.Beside) {
		b.Exploited = plan.Exploited{List: plan.ListNotRead, Entries: []plan.ExploitedEntry{{ID: "SLATE-4", Package: "shard-alias", Version: "0.4", At: []plan.StateAt{{Place: plan.PlaceCommon, State: plan.ExploitedNotKnown}}}}}
	})
	has(t, "an entry beside a list that did not answer for all", warningsOf(t, cut, "p1"), "shard-alias 0.4, after the plan: not known. SLATE-4 "+
		"Where the state is not known, the saved data does not say whether that version stays open. Where to look: findings.json, project bakery: no single finding for shard 0.4 "+
		"The list of known-exploited advisories is not known to have answered for every advisory of this project, so one that is not named here can still be on it.")
}

// TestWhatStaysOpenBeforeARuntime: a package that stays open can have a step that waits for a runtime.
func TestWhatStaysOpenBeforeARuntime(t *testing.T) {
	has(t, "python-eol-plan", firstPart(t, saved(t, "python-eol-plan"), "-open"), "What stays open was worked out for Python 3.9.x, the version of today. "+
		"For these the plan also has a step that waits for the change of Python: zz-tool 1.0.0, zz-web 1.0.0")
	lowest := changed(t, saved(t, "python-eol-plan"), func(b *plan.Beside) {
		b.JudgedOn.IsToday, b.Support[0].LowerBound = plan.IsTodayNotKnown, true
	})
	has(t, "only a lowest version", firstPart(t, lowest, "-open"), "What stays open was worked out for Python 3.9.x, the lowest version that the project allows. "+
		"For these the plan also has a step that waits for the change of Python: zz-tool 1.0.0, zz-web 1.0.0")

	lacks(t, "worked out for another line", firstPart(t, changed(t, lowest, func(b *plan.Beside) { b.JudgedOn.Line = ptr("3.13") }), "-open"), "the lowest version that the project allows")

	// In a fork a package that is open after Option B only is not that of a step of Option A. Another
	// version and another runtime are not those of the step either.
	step := func(id string, change ...func(*plan.Step)) plan.Step { return madeStep(id, append(change, waits)...) }
	in := madeProject("barge", madeStep("mast", leaves))
	in.OptionA, in.Runtimes = ptr(planInput(step("sail"))), []plan.Runtime{kiln()}
	for _, c := range []struct {
		place, version, runtime string
		want                    bool
	}{{plan.PlaceOptionA, "2.0.0", "kiln", true}, {plan.PlaceOptionB, "2.0.0", "kiln", false}, {plan.PlaceOptionA, "1.9", "kiln", false}, {plan.PlaceOptionA, "2.0.0", "forge", false}} {
		r := changed(t, made(t, in), func(b *plan.Beside) {
			b.JudgedOn = &plan.JudgedOn{Name: c.runtime, Line: ptr("7"), IsToday: plan.IsTodayYes}
			for i, e := range b.StaysOpen {
				if e.OpenAt[0] == c.place {
					b.StaysOpen[i].Packages[0].Name, b.StaysOpen[i].Packages[0].Version = "sail", c.version
				}
			}
		})
		if got := strings.Contains(firstPart(t, r, "-open"), "a step that waits for the change of"); got != c.want {
			t.Errorf("%+v: the page names the step: %v", c, got)
		}
	}
	for _, name := range []string{"juice-shop", "vuln-symfony"} { // worked out on another runtime than today's
		lacks(t, name, plain(drawn(t, saved(t, name))), "For these the plan also has a step")
	}
}

// TestReleasesThatAreNotListed: whether a step writes a release is read off the steps.
func TestReleasesThatAreNotListed(t *testing.T) {
	const none = "No step writes a release."
	for _, r := range []plan.Record{forkWithValues(t), forcedOnlyInA(t)} {
		text := plain(fold(t, drawn(t, r), "p1", "References"))
		lacks(t, "steps that write", text, none)
		has(t, "steps that write", text, "Steps that write a release which the list of this record does not have: ")
	}
	has(t, "a removal", plain(fold(t, drawn(t, made(t, madeProject("shed", madeStep("weed", taking("ledger.toml"))))), "p1", "References")), none)
	lacks(t, "no plan", firstPart(t, made(t, without("quarry", plan.AboutPlan, plan.NoPlanNoStepFound)), ""), none, "References")
}
