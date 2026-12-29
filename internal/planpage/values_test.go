package planpage

import (
	"fmt"
	"strings"
	"testing"

	plan "github.com/zazzcode/zazzles/internal/remediationplan"
)

func TestStepShowsWhatItMoves(t *testing.T) {
	r := saved(t, "vuln-nextjs")
	rows := rowsOf(t, r, 0)
	has(t, "the row of PR 2", rows[1], "Moves: next 15.0.4 to 15.5.31, sharp 0.33.5 to 0.35.5, across a version line")
	has(t, "the warnings", firstPart(t, r, "-warnings"), "2 packages move across a version line as part of a step: sharp 0.33.5 to 0.35.5 (by next), mongodb-memory-server-core 11.4.0 to 12.0.0 (by mongodb-memory-server)")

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
	has(t, "the row", row, "PR 2 Upgrades inside their line", "Moves: bell 2.0.0 to 2.0.4, clapper 1.4 to 2.0, across a version line",
		"What it moves: not known before the package manager runs. Where to look: the lockfile",
		"For 1 of 2 steps: Not known before the package manager runs. This concerns what else moves. rope Where to look: the lockfile")
	lacks(t, "the row", row, "leaves its line")
	has(t, "the warnings", firstPart(t, bell, "-warnings"), "1 package moves across a version line as part of a step: clapper 1.4 to 2.0 (by bell)")
}

func TestRuntimeShowsLineAndPublisher(t *testing.T) {
	row := rowsOf(t, saved(t, "M2"), 0)[1]
	has(t, "M2", row, "Change the build, keep the line: line 8 of engine is supported.", "Its build today is from Old Harbor builds, no longer supported.", "The planned build is from North Pier builds.")
	for _, name := range []string{"juice-shop", "vuln-symfony", "python-eol-plan"} {
		has(t, name, firstPart(t, saved(t, name), "-warnings"), "The publisher of the build is not read. Where to look: the images and setup steps of project")
	}
	symfony := saved(t, "vuln-symfony")
	has(t, "vuln-symfony", firstPart(t, symfony, "-decide"), "Raise php from 8.1.x to 8.6.x", "Today: 8.1.x, no longer supported (end of support: 2025-12-31).", "Suggested: 8.6.x, supported (end of support: 2030-12-31).")
	const twice = "Two parts of this plan raise it. Whether that is one change is not in the saved data."
	shop := drawn(t, saved(t, "juice-shop"))
	has(t, "juice-shop, the first project", plain(part(t, shop, "p1-warnings")), twice)
	has(t, "juice-shop, the second project", plain(part(t, shop, "p2-warnings")), twice)
	lacks(t, "vuln-symfony", plain(drawn(t, symfony)), twice)
	has(t, "a runtime that is not stated", plain(part(t, drawn(t, saved(t, "capital")), "p1-warnings")),
		"Which line of python the project uses today is not in the saved data. 4 files name python: .github/workflows/conduit.yml, ")
}

func TestReleaseAgeHasThreeResults(t *testing.T) {
	with := func(age plan.ReleaseAge) string {
		if age.PassedOver == nil {
			age.PassedOver = []plan.PackageRelease{}
		}
		return firstPart(t, changed(t, noLines(t), func(b *plan.Beside) { b.ReleaseAge = age }), "-warnings")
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
	has(t, "juice-shop", firstPart(t, saved(t, "juice-shop"), "-warnings"), "3 releases were passed over as too young: @ai-sdk/openai-compatible 3.0.111, ai 7.1.17, typescript-eslint 8.77.0")
}

func TestFitIsNotAddedUp(t *testing.T) {
	doc := drawn(t, saved(t, "vuln-symfony"))
	fit := saved(t, "vuln-symfony").Projects[0].Beside.Fit
	warnings := plain(part(t, doc, "p1-warnings"))
	if n := strings.Count(plain(doc), "Other versions than asked for"); n != 1 || len(fit) == 0 {
		t.Errorf("the label stands %d times for %d facts", n, len(fit))
	}
	for _, note := range fit {
		has(t, "the facts", warnings, note.Text)
	}

	two := made(t, madeProject("east", madeStep("axle", forced), madeStep("hub", forced)), madeProject("west", madeStep("spoke", notRead), madeStep("rim", forced), madeStep("tyre", forced)))
	doc = drawn(t, two)
	has(t, "the first project", plain(part(t, doc, "p1-warnings")), "2 forced versions. Each gives at least one library another version than it asks for.")
	has(t, "the second project", plain(part(t, doc, "p2-warnings")), "2 forced versions. Each gives at least one library another version than it asks for.",
		"For 1 forced version this is not known, because a library's range could not be read.")
	has(t, "the row", rowsOf(t, two, 1)[1], "Whether a library accepts this version is not known: its range could not be read.")
	lacks(t, "the page", plain(doc), "4 forced versions", "5 forced versions")
}

func TestStageOneSaysWhatIsNotKnown(t *testing.T) {
	for name, r := range everyPage(t) {
		doc := drawn(t, r)
		for i, p := range r.Projects {
			if p.NoPlan != nil {
				continue
			}
			warnings := plain(part(t, doc, fmt.Sprintf("p%d-warnings", i+1)))
			has(t, name, warnings, "New advisories Not known at this stage.", "Tests Audit did not look for tests.", "What the plan cannot see", "The size of each pull request is not known at this stage.")
			if got, want := strings.Contains(warnings, "A does not lead to B Not checked"), p.Shape == plan.ShapeFork; got != want {
				t.Errorf("%s %s: \"Not checked\" stands: %v, want %v", name, p.Dir, got, want)
			}
		}
	}
}

func TestChecksAreThePlannersWords(t *testing.T) {
	r := saved(t, "capital")
	source := plain(part(t, drawn(t, r), "source"))
	for _, p := range r.Projects {
		has(t, p.Dir, source, "What was checked "+strings.Join(p.Beside.Checks.Done, " ")+" What was not checked "+strings.Join(p.Beside.Checks.NotDone, " "))
	}
	has(t, "a made-up planner", plain(part(t, drawn(t, noLines(t)), "source")), "What was checked The kiln was looked at. What was not checked The glaze was not looked at.")
	has(t, "a hand record", plain(part(t, drawn(t, saved(t, "F2")), "source")), "Not in this record.")
}

func TestJudgedOnNamesTheRuntime(t *testing.T) {
	on := func(j plan.JudgedOn) string {
		return firstPart(t, changed(t, noLines(t), func(b *plan.Beside) { b.JudgedOn = &j }), "-decide")
	}
	has(t, "another runtime", on(plan.JudgedOn{Name: "oven", Line: ptr("5"), IsToday: plan.IsTodayNo}), "Worked out on oven 5, not on the runtime that the project states today. "+
		"What the plan clears was worked out on that line only. It was not worked out for the runtime of today.")
	lacks(t, "today's runtime", on(plan.JudgedOn{Name: "oven", Line: ptr("5"), IsToday: plan.IsTodayYes}), "Worked out on")
	has(t, "a runtime of today that is not known", on(plan.JudgedOn{Name: "oven", Line: ptr("5"), IsToday: plan.IsTodayNotKnown}),
		"Worked out on oven 5. Whether that is the runtime that the project uses today is not known: which line it uses today is not in the saved data. "+
			"What the plan clears was worked out on that line only. Where to look: remediation.json, the runtime of project bakery")
	has(t, "a line that is not known", on(plan.JudgedOn{Name: "oven", IsToday: plan.IsTodayNotKnown}),
		"Worked out on oven, on a line that is not known: Audit saved no version for it. Where to look: remediation.json, the runtime of project bakery")
}

func TestExploitedSaysWhatBecomesOfIt(t *testing.T) {
	entry := func(state string) string {
		return firstPart(t, changed(t, noLines(t), func(b *plan.Beside) {
			b.Exploited.Entries = []plan.ExploitedEntry{{ID: "SLATE-4", Package: "crumb", Version: "1.1", At: []plan.StateAt{{Place: plan.PlaceCommon, State: state}}}}
		}), "-warnings")
	}
	const unknown = "Whether it is cleared is not known: the saved lists do not say whether this version stays open. Where to look: dependencies.jsonl, the rows of crumb"
	has(t, "cleared", entry(plan.ExploitedCleared), "crumb 1.1, after everything: cleared. SLATE-4")
	has(t, "open", entry(plan.ExploitedOpen), "crumb 1.1, after everything: still open. SLATE-4")
	lacks(t, "open", entry(plan.ExploitedOpen), unknown)
	has(t, "not known", entry(plan.ExploitedNotKnown), "crumb 1.1, after everything: not known. SLATE-4", unknown)
	has(t, "none", firstPart(t, noLines(t), "-warnings"), "None of this project's advisories is on the list.")
	unread := firstPart(t, changed(t, noLines(t), func(b *plan.Beside) { b.Exploited.List = plan.ListNotRead }), "-warnings")
	has(t, "a list that was not read", unread, "The list of known-exploited advisories was not read, so whether an advisory of this project is on it is not known.")
	lacks(t, "a list that was not read", unread, "None of this project's advisories")
	has(t, "two places to stop", firstPart(t, saved(t, "vuln-nextjs"), "-warnings"), "next 15.0.4, after the second place to stop: cleared.", "After the first place to stop: not worked out for this part alone.")
}

func TestWhatStaysOpen(t *testing.T) {
	cut := noLines(t)
	cut.Projects[0].Open = append(cut.Projects[0].Open, plan.Open{About: "beside.stays_open", Reason: plan.ReasonListCut, Look: "the row of old-shard"})
	b := *cut.Projects[0].Beside
	b.StaysOpen[0].PackagesMore, b.StaysOpen[0].AdvisoriesMore = 3, 2
	has(t, "a list that was cut", firstPart(t, cut, "-open"), "After everything, 2 affected packages stay open.",
		"The saved list of packages is cut. The counts are complete, but a package that stays open can be missing by name, with its advisories. Where to look: the row of old-shard",
		"old-shard-common 0.4 and 3 more, which the saved list left out", "1 advisory, and 2 more, which the saved list left out", "No release clears it.", "Replace it.")
	lacks(t, "the warnings", firstPart(t, cut, "-warnings"), "The saved list")
	const nothing = "Nothing, when every planned pull request is merged and holds. Run Audit again after the work to confirm."
	has(t, "vuln-nextjs", firstPart(t, saved(t, "vuln-nextjs"), "-open"), nothing)
	lacks(t, "vuln-symfony", firstPart(t, saved(t, "vuln-symfony"), "-open"), nothing)
	has(t, "vuln-symfony", firstPart(t, saved(t, "vuln-symfony"), "-open"), "After everything, 7 affected packages stay open.", "symfony/browser-kit v6.4.19 1 High 2 advisories")
	fork := firstPart(t, forkWithValues(t), "-open")
	has(t, "a fork", fork, "After Option A, 11 affected packages stay open.", "After Option B, 6 affected packages stay open.", "Open only after Option A.", "Open only after Option B.")
	has(t, "a hand record", firstPart(t, saved(t, "F1"), "-open"), "Which they are, and why: not in this record.")
}

func TestSumsThatDidNotHoldAreSaid(t *testing.T) {
	r := noLines(t)
	b := *r.Projects[0].Beside
	b.Severity = []plan.SeverityRow{{At: plan.AtToday, High: 1}, {At: plan.PlaceCommon, High: 2}}
	r.Projects[0].Beside = nil
	r.Projects[0] = r.Projects[0].WithBeside(b)
	const sentence = "Severity, open entries and dates are left out for this project: their sums did not hold. Where to look: project bakery, severity: "
	doc := drawn(t, r)
	for _, section := range []string{"-picture", "-warnings", "-open"} {
		has(t, section, strings.ToLower(plain(part(t, doc, "p1"+section))), strings.ToLower(sentence))
	}
	lacks(t, "the page", plain(doc), "Not in this record.")
}

func TestRecommendationSaysWhatItIsAbout(t *testing.T) {
	const ofClears = "A fixed rule makes this sentence from the plan's numbers. It compares what clears advisories. It does not count being on a newer version as a benefit, " +
		"it counts no forced version, and it does not know how much work a major upgrade is."
	const ofFork = "A fixed rule makes this sentence from the plan's numbers. It compares what stays open at the end of each plan, forced versions included. " +
		"It does not count being on a newer version as a benefit, and it does not know how much work a major upgrade is."
	free := func(s *plan.Step) { s.Clears = count(0, plan.BasisCredited) }
	evaluated := func(in plan.ProjectInput) plan.Record {
		in.Plan.Cleared.Basis, in.OptionA.Cleared.Basis = plan.BasisEvaluated, plan.BasisEvaluated
		return made(t, in)
	}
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
		return evaluated(in)
	}
	notCompared := fork(1, 2)
	notCompared.Projects[0].Beside = nil
	const noNumbers = "No recommendation at this stage. The rule for two plans compares the severities of what stays open at the end of each, and this record does not hold them."
	credited := madeProject("bay", madeStep("oar", leaves))
	credited.Affected, credited.OptionA = count(9, plan.BasisEvaluated), ptr(planInput(madeStep("sail")))
	oneCredited := made(t, credited)
	openCredit := func(s *plan.Step) {
		s.Clears = plan.Count{Of: plan.OfPackages, Basis: plan.BasisNotKnown, Open: &plan.Open{About: "clears", Reason: plan.ReasonCountNotWorkedOut, Look: "the plan"}}
	}
	notCredited := madeProject("bay", madeStep("mast"), madeStep("keel", leaves, openCredit))
	alone := madeProject("bay", madeStep("keel", leaves, free))
	for _, c := range []struct {
		rule     int
		record   plan.Record
		sentence string
		numbers  string
		about    string
	}{
		{plan.RuleOneStack, noLines(t), "Merge the stack from the bottom, as far as its trials hold.", "", ofClears},
		{plan.RuleGoUp, saved(t, "vuln-nextjs"), "Go up as far as the trials hold: first the upgrades inside their line, then the major upgrade.", "Audit credits the major upgrade with 3 affected copies, in Audit's own order.", ofClears},
		{plan.RuleStopFirst, made(t, madeProject("bay", madeStep("mast"), madeStep("keel", leaves, free))), "Stop at the first place, if its trial holds. Audit credits the major upgrade with nothing.", "", ofClears},
		{plan.RuleMigrationAlone, saved(t, "M2"), "Merge the major upgrade, if its trial holds.", "The major upgrade: 5 affected packages cleared, judged with all steps of the plan in place.", ofClears},
		{plan.RuleMigrationAlone, made(t, alone), "Do not merge the major upgrade. Audit credits it with nothing.", "", ofClears},
		{plan.RuleFork, fork(1, 2), "Option B, if its trial holds. Option A if it does not.", "Option A leaves open 8 affected packages: 8 high. Option B leaves open 7 affected packages: 7 high.", ofFork},
		{plan.RuleFork, fork(2, 2), "Option A, if its trial holds.", "Option A leaves open 7 affected packages: 7 high. Option B leaves open 7 affected packages: 7 high.", ofFork},
		{plan.RuleNothingCompared, made(t, notCredited), "No recommendation at this stage. The rule compares what the parts clear, and Audit has not worked that out.", "", ofClears},
		{plan.RuleNothingCompared, notCompared, noNumbers, "", ofFork},
		{plan.RuleNothingCompared, oneCredited, "No recommendation at this stage. The rule compares what the parts clear, and Audit has not worked that out.", "", ofFork},
		{plan.RuleNothingCompared, saved(t, "F1"), noNumbers, "", ofFork},
		{plan.RuleNothingCompared, saved(t, "F2"), noNumbers, "", ofFork},
	} {
		if got := plan.Recommend(c.record.Projects[0]).Rule; got != c.rule {
			t.Fatalf("the record gives rule %d, want %d", got, c.rule)
		}
		want := "Recommendation at this stage " + c.sentence + " "
		if c.numbers != "" {
			want += c.numbers + " "
		}
		has(t, fmt.Sprintf("rule %d", c.rule), firstPart(t, c.record, "-decide"), want+c.about)
	}
	lacks(t, "no plan", firstPart(t, saved(t, "N"), "-decide"), "A fixed rule")
}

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
		if got := editText(e); got != want {
			t.Errorf("%+v reads %q, want %q", e, got, want)
		}
	}
	same := plan.Edit{Value: "glue", Forces: true, Target: "2"}
	if got := editTexts([]plan.Edit{same, same, {File: "shop.cfg", Value: "tape", Removes: true}}); len(got) != 2 || !strings.HasSuffix(got[0], " (2 entries)") || strings.HasSuffix(got[1], "entries)") {
		t.Errorf("equal edits read %q", got)
	}
}
