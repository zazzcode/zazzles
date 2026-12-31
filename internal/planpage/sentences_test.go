package planpage

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"

	plan "github.com/zazzcode/zazzles/internal/remediationplan"
)

// phasesWithEnds is a plan in two phases of which each has an end of its own.
func phasesWithEnds(t *testing.T) plan.Record {
	t.Helper()
	in := madeProject("mill", madeStep("wheel"), madeStep("stone", leaves))
	in.OptionA = ptr(planInput(madeStep("wheel"), madeStep("shaft", forced), madeStep("cog", forced)))
	r := made(t, in)
	if p := r.Projects[0]; len(p.Ends) != 2 || !twoPhases(p) {
		t.Fatalf("the plan has the shape %s and %d ends", p.Shape, len(p.Ends))
	}
	return r
}

// unitsBy gives the IDs of the planned pull requests of a kind and place, "" for any.
func unitsBy(p plan.Project, kind, place string) []string {
	var out []string
	for _, u := range p.Units {
		if (kind == "" || u.Kind == kind) && (place == "" || u.Place == place) {
			out = append(out, u.ID)
		}
	}
	return out
}

// each gives some pull requests one state.
func each(state string, ids ...string) map[string]string {
	out := map[string]string{}
	for _, id := range ids {
		out[id] = state
	}
	return out
}

// TestSentencesAfterTheWork has a row for each sentence that the work changes: a case in which it stands, and the
// sentences that do not stand then.
func TestSentencesAfterTheWork(t *testing.T) {
	java, _ := worked(t, "verademo")
	phases, stack := phasesWithEnds(t), noLines(t)
	forcedPlan := saved(t, "juice-shop")
	p := forcedPlan.Projects[0]
	forcedFirst := unitsBy(p, plan.UnitForced, plan.PlaceCommon)
	n := 0
	for _, of := range forcedPlan.Projects {
		n += len(of.Units)
	}
	failing := func(ids ...string) func(plan.Project, plan.Unit) *plan.Request {
		return func(_ plan.Project, u plan.Unit) *plan.Request {
			if slices.Contains(ids, u.ID) {
				return &plan.Request{State: plan.WorkMerged, Tests: plan.TestsFailed}
			}
			return became(plan.WorkReady)
		}
	}
	const (
		worksOn, allTested, finished = "The remediation still works on this plan: ", "Every pull request of this plan was made and tested.", "The work on this plan is finished: "
		youDecide, eachDecided       = "You decide which ones to merge.", "Each of them is decided."
		prepared, notPrepared        = "Phase 2 builds on Phase 1. All pull requests are prepared.", "Phase 2 builds on Phase 1. You decide how far to merge."
		bothPrepared, mergeOne       = "Two separate plans. Both are prepared, and you merge one of them.", "Two separate plans. You merge one of them."
		required, nothingLeft        = "Decision required", "Nothing left to decide"
		fewer                        = "closed or not made, so fewer can be fixed."
		seeBox                       = "Merge: the forced version is in place. Its box shows the result of its tests."
	)
	for name, c := range map[string]struct {
		r          plan.Record
		of         func(plan.Project, plan.Unit) *plan.Request
		has, lacks []string
	}{
		"nothing begun":       {forcedPlan, but("", nil), []string{fmt.Sprintf("%s0 of %d pull requests are finished.", worksOn, n), notPrepared, required}, []string{allTested, finished, youDecide, eachDecided, prepared, nothingLeft, "PR #"}},
		"one finished":        {stack, but("", each(plan.WorkMerged, "tests")), []string{worksOn + "1 of 2 pull requests is finished."}, []string{youDecide}},
		"one open":            {stack, but(plan.WorkMerged, each(plan.WorkOpen, "tests")), []string{worksOn + "1 of 2"}, []string{allTested, eachDecided}},
		"all made and tested": {forcedPlan, but(plan.WorkReady, nil), []string{allTested + " " + youDecide, prepared, "Recommended:", required, "Merge: fixed, and the tests passed."}, []string{worksOn, finished, eachDecided, notPrepared, nothingLeft, fewer, seeBox}},
		"all decided":         {forcedPlan, but(plan.WorkMerged, nil), []string{allTested + " " + eachDecided, nothingLeft}, []string{youDecide, required, "Recommended:", "The trade:", "No recommendation yet."}},
		"one not made":        {stack, but(plan.WorkReady, each(plan.WorkNotMade, "tests")), []string{finished + "1 of 2 pull requests were made. The box of the other one says why. " + youDecide}, []string{allTested}},
		"none made":           {stack, but(plan.WorkNotMade, nil), []string{"No pull request of this plan was made. The boxes say why. The states"}, []string{allTested, finished, youDecide, eachDecided, "Recommended:"}},
		"tests of one not run": {stack, func(plan.Project, plan.Unit) *plan.Request {
			return &plan.Request{State: plan.WorkMerged, Tests: plan.TestsNotRun}
		}, []string{finished + "2 of 2 pull requests were made. " + eachDecided}, []string{allTested, "say why"}},
		"phases, one not made":     {phases, but(plan.WorkReady, each(plan.WorkNotMade, unitsBy(phases.Projects[0], "", plan.PlaceOptionB)[0])), []string{notPrepared}, []string{prepared}},
		"phases with two ends":     {phases, but(plan.WorkReady, nil), []string{prepared, "You can stop here: 3 of 4 planned to be fixed", "End of the plan: 2 of 4 planned to be fixed"}, []string{fewer}},
		"Phase 1 lacks one":        {phases, but(plan.WorkReady, each(plan.WorkClosed, unitsBy(phases.Projects[0], plan.UnitForced, plan.PlaceOptionA)[0])), []string{"You can stop here: 3 of 4 planned to be fixed. 1 of its pull requests was " + fewer}, []string{"End of the plan: 2 of 4 planned to be fixed. 1"}},
		"options":                  {java, but(plan.WorkReady, nil), []string{bothPrepared, "End of Option A: 17 of 33 planned to be fixed", "End of Option B: 31 of 33 planned to be fixed"}, []string{mergeOne, fewer}},
		"options, one not made":    {java, but(plan.WorkReady, each(plan.WorkNotMade, "option_a")), []string{mergeOne, "17 of 33 planned to be fixed. 1 of its pull requests was " + fewer}, []string{bothPrepared, "31 of 33 planned to be fixed."}},
		"two of a common closed":   {java, but(plan.WorkReady, each(plan.WorkClosed, unitsBy(java.Projects[0], plan.UnitForced, plan.PlaceCommon)...)), []string{"17 of 33 planned to be fixed. 2 of its pull requests were " + fewer, "31 of 33 planned to be fixed. 2 of its pull requests were " + fewer}, nil},
		"options half done":        {java, but("", nil), []string{mergeOne, "Choose one option. Merge its pull requests, and close those of the other."}, []string{bothPrepared, "Which option do you choose?"}},
		"an option not made":       {java, but(plan.WorkReady, each(plan.WorkNotMade, unitsBy(java.Projects[0], "", plan.PlaceOptionB)...)), []string{"Option B has no pull request, so there is nothing to choose.", youDecide}, []string{"Recommended:", "The trade:", "No recommendation yet."}},
		"no forced one made":       {java, but(plan.WorkReady, each(plan.WorkNotMade, unitsBy(java.Projects[0], plan.UnitForced, "")...)), []string{"Merge or close? Your builds", nothingLeft}, []string{"Merge: fixed", "Merge: the forced", "Merge or close? Another"}},
		"all forced ones closed":   {java, but(plan.WorkReady, each(plan.WorkClosed, unitsBy(java.Projects[0], plan.UnitForced, "")...)), []string{"Merge: fixed, and the tests passed.", nothingLeft}, nil},
		"a runtime not made":       {java, but(plan.WorkReady, each(plan.WorkNotMade, "runtime:java")), []string{"Merge or close? Another"}, []string{"Merge or close? Your builds"}},
		"a forced one that failed": {forcedPlan, failing(forcedFirst[0]), []string{seeBox, "Merge: fixed, and the tests passed."}, nil},
		"one of Phase 1 closed":    {forcedPlan, but(plan.WorkReady, each(plan.WorkClosed, forcedFirst[0])), []string{"You can stop here: 36 of the plan's 51 fixes. 1 of its pull requests was " + fewer, "End of the plan: 51 of 58 planned to be fixed. 1 of its pull requests was " + fewer}, nil},
		"one step decided":         {forcedPlan, but(plan.WorkReady, each(plan.WorkClosed, forcedFirst...)), []string{required, nothingLeft, "Recommended:"}, nil},
	} {
		text := plain(drawnWork(t, c.r, workOf(c.r, c.of)))
		has(t, name, text, append(c.has, "The states were read on 2026-12-29 10:59 UTC, and this page does not follow the pull requests by itself.",
			"This is the plan as Audit wrote it before the work. The pull requests show what became of it.",
			"Audit's saved data alone. Audit itself installed, built and tested nothing.", "remediation-work.json, read on 2026-12-29 10:59 UTC.")...)
		lacks(t, name, text, append(c.lacks, "no pull request exists yet", "Nothing was installed, built or tested.")...)
	}

	// The card follows its decisions: Phase 1 has none left, and Phase 2 has.
	doc := drawnWork(t, forcedPlan, workOf(forcedPlan, func(_ plan.Project, u plan.Unit) *plan.Request {
		if u.Kind == plan.UnitForced && u.Place == plan.PlaceCommon {
			return became(plan.WorkMerged)
		}
		return became(plan.WorkReady)
	}))
	cards := strings.Split(doc, `<section class="card`)
	has(t, "the card of Phase 1", cards[1], nothingLeft)
	has(t, "the card of Phase 2", cards[2], required)
}

// TestExploitedAfterTheWork: a red line that names a fix says when a pull request on the way to it is missing.
func TestExploitedAfterTheWork(t *testing.T) {
	java, _ := worked(t, "verademo")
	npm, _ := worked(t, "juice-shop")
	front := npm.Projects[1]
	say := func(name string) string {
		return "At least one pull request of " + name + " was closed or not made, so it may not be fixed there."
	}
	for name, c := range map[string]struct {
		r    plan.Record
		gone map[string]string
		want string // what follows the fix on each red line
	}{
		"nothing missing":    {java, nil, ""},
		"the tests":          {java, each(plan.WorkClosed, "tests"), ""},
		"both options":       {java, each(plan.WorkNotMade, "common", "option_b"), " " + say("Option A") + " " + say("Option B")},
		"only Option B":      {java, each(plan.WorkClosed, "runtime:java"), " " + say("Option B")},
		"nothing of npm":     {npm, nil, ""},
		"Phase 1 of npm":     {npm, each(plan.WorkClosed, unitsBy(front, plan.UnitForced, plan.PlaceCommon)...), " " + say("Phase 1")},
		"only Phase 2 of it": {npm, each(plan.WorkClosed, unitsBy(front, "", plan.PlaceOptionB)...), ""},
	} {
		doc := drawnWork(t, c.r, workOf(c.r, but(plan.WorkReady, c.gone)))
		lines := slices.DeleteFunc(look(t, doc, "none").all(), func(l string) bool { return !strings.HasPrefix(l, "Attackers already use this one:") })
		plain := slices.DeleteFunc(look(t, drawn(t, c.r), "none").all(), func(l string) bool { return !strings.HasPrefix(l, "Attackers already use this one:") })
		if len(lines) == 0 || len(lines) != len(plain) {
			t.Fatalf("%s: %d red lines, and the plan has %d", name, len(lines), len(plain))
		}
		for i, line := range lines {
			if line != plain[i]+c.want {
				t.Errorf("%s: %q, want %q", name, line, plain[i]+c.want)
			}
		}
	}
}

// TestNothingIsFixedAfterTheWork: "fixed" stands on no page as a result, and "merged" as a state only in a box.
func TestNothingIsFixedAfterTheWork(t *testing.T) {
	result := regexp.MustCompile(`\d+ fixed\b`)
	for _, at := range randomWorked(t) {
		for _, chosen := range []string{"none", "a", "b"} {
			page := look(t, at.doc, chosen)
			for _, line := range page.all() {
				// The details are the plan as Audit wrote it, and its credits are named as such there.
				if result.MatchString(line) && !strings.Contains(line, " fixed, judged with all steps of the plan in place.") {
					t.Fatalf("%s says %q", at.name, line)
				}
				if line == "merged" {
					t.Fatalf("%s says merged outside a box", at.name)
				}
			}
		}
		lacks(t, at.name, plain(at.doc), "was merged", "were merged", "%!")
	}
}

// TestWorkOfAnotherLabel: the ecosystem of a project only finds its entries. The list and its index name it, as TestListHasEveryPullRequest asks.
func TestWorkOfAnotherLabel(t *testing.T) {
	for _, name := range workedNames {
		r, w := worked(t, name)
		r.Run.Limits = []string{} // Audit's own texts can name an ecosystem in the same form
		want := drawnWork(t, r, w)
		for i, p := range r.Projects {
			label := fmt.Sprintf("label-%d", i)
			want = strings.NewReplacer("<small>"+p.Ecosystem+" · ", "<small>"+label+" · ", "("+p.Ecosystem+")", "("+label+")").Replace(want)
			r.Projects[i].Ecosystem, w.Projects[i].Ecosystem = label, label
		}
		if got := shown(drawnWork(t, r, w)); !sameLabels(got, shown(want)) {
			t.Errorf("%s: another label changes more than the label", name)
		}
	}
}
