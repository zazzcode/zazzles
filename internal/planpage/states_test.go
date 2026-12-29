package planpage

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	plan "github.com/zazzcode/zazzles/internal/remediationplan"
)

// firstPart gives the text of a section of the first project.
func firstPart(t *testing.T, r plan.Record, section string) string {
	t.Helper()
	return plain(part(t, drawn(t, r), "p1"+section))
}

// unitOf is written out here a second time, so that the words of the page are not asked about themselves.
func unitOf(p plan.Project) string {
	if p.Affected.Of == plan.OfAffectedCopies {
		return "affected copies"
	}
	return "affected packages"
}

// sumWhere adds the credits of the steps that fit.
func sumWhere(p plan.Project, fits func(plan.Step) bool) (sum, steps int) {
	for _, s := range p.Steps {
		if fits(s) {
			steps++
			if s.Clears.Value != nil {
				sum += *s.Clears.Value
			}
		}
	}
	return sum, steps
}

func TestCreditIsNeverAResult(t *testing.T) {
	for _, name := range []string{"vuln-nextjs", "juice-shop", "M1"} {
		r := saved(t, name)
		at := slices.IndexFunc(r.Projects, func(p plan.Project) bool { return p.Shape == plan.ShapeMigrationOnTop })
		p := r.Projects[at]
		doc := part(t, drawn(t, r), fmt.Sprintf("p%d-decide", at+1))
		first, second, found := strings.Cut(doc, "Second place to stop · Option B")
		if !found {
			t.Fatalf("%s has no second column", name)
		}
		credit, _ := sumWhere(p, func(s plan.Step) bool { return s.Place == plan.PlaceCommon && s.Forced == plan.ForcedNo })
		text := plain(first)
		has(t, name+", the first column", text, "Not worked out for this part alone.",
			fmt.Sprintf("Audit credits these steps with %d %s, in Audit's own order.", credit, unitOf(p)))
		lacks(t, name+", the first column", text, "cleared", " of "+strconv.Itoa(*p.Affected.Value))
		lacks(t, name+", the first column", first, `class="big"`)
		if n := strings.Count(second, `class="big"`); n != 1 {
			t.Errorf("%s: the second column has %d large numbers", name, n)
		}
		// Below the columns a credit is a credit too, in the row of each pull request.
		for _, row := range rowsOf(t, r, at) {
			lacks(t, name+", a row", row, unitOf(p)+" cleared")
		}
	}
}

func TestStateTwoStops(t *testing.T) {
	for _, c := range []struct {
		record  string
		project int
	}{{"vuln-nextjs", 0}, {"juice-shop", 0}, {"juice-shop", 1}, {"capital", 1}, {"M1", 1}} {
		r := saved(t, c.record)
		p := r.Projects[c.project]
		id := fmt.Sprintf("p%d", c.project+1)
		doc := drawn(t, r)
		decide := part(t, doc, id+"-decide")
		if n := strings.Count(decide, `<section class="opt`); n != 2 {
			t.Errorf("%s: %d columns", c.record, n)
		}
		has(t, c.record, plain(decide), "No option to choose: you decide how far up to merge.", "First place to stop · Option A (derived)",
			"Audit did not search again with that limit, so a smaller or a forced step inside a line can be missing.",
			fmt.Sprintf("%d of %d %s cleared when every planned pull request is merged", *p.Ends[0].Cleared.Value, *p.Affected.Value, unitOf(p)))
		has(t, c.record, plain(part(t, doc, id+"-picture")), "First place to stop", "Second place to stop:")
		if p.Beside != nil {
			has(t, c.record, plain(part(t, doc, id+"-picture")), "After the first place to stop: not worked out for this part alone.")
			if n := strings.Count(part(t, doc, id+"-picture"), `class="label" x="218"`); n != 2 {
				t.Errorf("%s: %d bars", c.record, n)
			}
		}
		has(t, c.record, plain(part(t, doc, id+"-open")), "What stays open after the first place to stop: not worked out for this part alone.")
	}
}

func TestStateOneStack(t *testing.T) {
	for name, r := range map[string]plan.Record{"vuln-symfony": saved(t, "vuln-symfony"), "vuln-yarn-berry": saved(t, "vuln-yarn-berry"),
		"vuln-yarn-classic": saved(t, "vuln-yarn-classic"), "python-eol-plan": saved(t, "python-eol-plan"), "made-up": noLines(t),
		"made-up, one line": made(t, madeProject("pier", madeStep("plank")))} {
		doc := drawn(t, r)
		text := plain(part(t, doc, "p1"))
		if n := strings.Count(part(t, doc, "p1-decide"), `<section class="opt`); n != 1 {
			t.Errorf("%s: %d columns", name, n)
		}
		lacks(t, name, text, "Option A", "Option B", "place to stop", "Major upgrade")
		const noLine = "The versions of this project state no line, so the plan cannot say which step is likely to need a code change"
		if stated := r.Projects[0].VersionsStateLines; stated == strings.Contains(text, noLine) {
			t.Errorf("%s: versions state lines: %v, and the page says otherwise", name, stated)
		}
		pictureStands(t, name, r)
	}
	quiet := firstPart(t, made(t, madeProject("pier", madeStep("plank"))), "-decide")
	has(t, "a stack without marks", quiet, "Nothing to decide: there is one stack.")
	lacks(t, "a stack without marks", quiet, "Needs your word")
	has(t, "a stack with marks", firstPart(t, saved(t, "vuln-yarn-berry"), "-decide"), "No option to choose: there is one stack.")
}

// pictureStands says that the tree of the first project has a box for each pull request of the trunk,
// and one for each group beside it.
func pictureStands(t *testing.T, name string, r plan.Record) {
	t.Helper()
	picture := part(t, drawn(t, r), "p1-picture")
	type group struct{ place, parent string }
	groups, boxes := map[group]bool{}, 0
	for _, u := range r.Projects[0].Units {
		if u.Kind == plan.UnitForced {
			groups[group{u.Place, u.Parent}] = true
		} else {
			boxes++
		}
	}
	if got := strings.Count(picture, `<div class="unit`); got != boxes+len(groups) || got == 0 {
		t.Errorf("%s: the tree has %d boxes for %d units and %d groups", name, got, boxes, len(groups))
	}
	if !strings.Contains(picture, `<ol class="tree">`) {
		t.Errorf("%s has no tree", name)
	}
	has(t, name, plain(picture), "Base:", "PR 1 · Tests that can fail")
}

func TestStateNoPlan(t *testing.T) {
	sentences := map[string]string{
		plan.NoPlanProjectNotAudited:          "Audit did not audit this project.",
		plan.NoPlanEvaluationUnsupported:      "Audit cannot work out recommendations for this project.",
		plan.NoPlanRecommendationsNotComputed: "This run has no recommendations. Run Audit with --remediation-facts to ask for them.",
		plan.NoPlanDigestUnbalanced:           "Audit wrote no rows for this project: a count did not add up, or a record was too large. The smaller plan in remediation.json is not shown in its place.",
		plan.NoPlanNothingAffected:            "No affected dependency was found, so there is nothing to plan.",
		plan.NoPlanPinsWithoutOrder:           "Audit found fixed releases for single pinned packages and no order for them. What must move together is not known.",
		plan.NoPlanNoStepFound:                "Audit looked for repairs and found none.",
		plan.NoPlanNotPlaced:                  "Audit found steps for this project and could not put them into an order that holds. This concerns this project only.",
		plan.NoPlanEvidenceIncomplete:         "The saved data was not enough for a plan.",
	}
	if set := closedSet(t, "NoPlan", "properties", "reason"); len(set) != len(sentences) {
		t.Fatalf("%d sentences for the reasons %v", len(sentences), set)
	}
	for reason, sentence := range sentences {
		about := plan.AboutPlan
		if reason == plan.NoPlanNotPlaced {
			about = plan.CheckBalance
		}
		doc := part(t, drawn(t, made(t, without("quarry", about, reason))), "p1")
		text := plain(doc)
		want := "Every number in this part counts affected packages, where it names nothing else. 1 What you must decide No plan. " + sentence +
			map[bool]string{true: " A step or a count is missing or was counted twice."}[about == plan.CheckBalance] + " Where to look: the saved reasons of quarry 3 affected packages today: 3 high."
		if reason == plan.NoPlanProjectNotAudited { // nobody counted, so no number stands there
			want = "No plan. " + sentence + " Where to look: the saved reasons of quarry"
		}
		is(t, reason, text, want)
		for other, not := range sentences {
			if other != reason && strings.Contains(text, not) {
				t.Errorf("%s: the page also gives the reason %s", reason, other)
			}
		}
		lacks(t, reason, doc, `class="tree"`, `class="request"`, `id="p1-picture"`, `id="p1-requests"`, `id="p1-open"`, `id="p1-warnings"`, "<svg")
	}

	pins := saved(t, "capital")
	text := plain(part(t, drawn(t, pins), "p1"))
	for _, pin := range pins.Projects[0].Beside.Pins {
		has(t, "the pins", text, pin.Package+" "+pin.Today+" "+pin.Fixed)
	}
	lacks(t, "the pins", text, "Known to be exploited")

	listed := changed(t, made(t, without("quarry", plan.AboutPlan, plan.NoPlanNoStepFound)), func(b *plan.Beside) {
		b.Exploited.Entries = []plan.ExploitedEntry{{ID: "SLATE-77", Package: "chisel", Version: "0.3", At: []plan.StateAt{}}}
	})
	has(t, "an exploited package without a plan", firstPart(t, listed, "-warnings"), "Known to be exploited", "chisel 0.3. SLATE-77")
	unread := changed(t, made(t, without("quarry", plan.AboutPlan, plan.NoPlanNoStepFound)), func(b *plan.Beside) { b.Exploited.List = plan.ListNotRead })
	has(t, "a list that was not read", firstPart(t, unread, "-warnings"), "The list of known-exploited advisories did not answer for every advisory of this project")

	for _, reason := range []string{plan.NoPlanNothingAffected, plan.NoPlanProjectNotAudited} {
		empty := part(t, drawn(t, emptyProject(t, reason)), "p1")
		if text := plain(empty); text != "No plan. "+sentences[reason]+" Where to look: the saved reasons of empty" {
			t.Errorf("an empty project says %q", text)
		}
	}
	has(t, "the hand record", firstPart(t, saved(t, "N"), ""), sentences[plan.NoPlanEvidenceIncomplete], "2 affected packages today.")
}

// TestStateNotPlaced has one project that could not be placed beside one with a plan, once for each check.
func TestStateNotPlaced(t *testing.T) {
	checks := map[string]string{plan.CheckInput: "A step is not complete.", plan.CheckRuntime: "Steps need two different runtimes.",
		plan.CheckUnits: "A step needs two pull requests that do not stand on each other.",
		plan.CheckNeeds: "A step would stand where something that it needs is missing.", plan.CheckBalance: "A step or a count is missing or was counted twice."}
	alone := made(t, madeProject("cellar", madeStep("shelf"), madeStep("lamp", leaves)))
	complete := strings.ReplaceAll(part(t, drawn(t, alone), "p1"), `"p1-`, `"p2-`)
	region := regexp.MustCompile(`(role="region" aria-label="[^"]*), project cellar \(made-up\)"`)
	for check, sentence := range checks {
		doc := drawn(t, notPlaced(t, check))
		text := plain(part(t, doc, "p1"))
		has(t, check, text, sentence, "Where to look: the saved reasons of attic")
		for other, not := range checks {
			if other != check && strings.Contains(text, not) {
				t.Errorf("%s: the page also names the check %s", check, other)
			}
		}
		if got := region.ReplaceAllString(part(t, doc, "p2"), `$1"`); got != complete || !region.MatchString(doc) {
			t.Errorf("%s: the other project's part is not the one that it has alone", check)
		}
		has(t, check, plain(doc), "attic (made-up) no plan: see below 3 affected packages no plan")
	}
}

func TestStateFork(t *testing.T) {
	for _, name := range []string{"F1", "F2"} {
		r := saved(t, name)
		p := r.Projects[0]
		doc := drawn(t, r)
		decide, picture := plain(part(t, doc, "p1-decide")), part(t, doc, "p1-picture")
		if n := strings.Count(plain(picture), "Merge only one stack"); n != 2 {
			t.Errorf("%s: the tree says %d times to merge one stack", name, n)
		}
		if a, b := strings.Index(picture, `class="branch a"`), strings.Index(picture, `class="branch b"`); a < 0 || b < a {
			t.Errorf("%s: the branches stand at %d and %d", name, a, b)
		}
		has(t, name, decide, "One decision: which option stack is merged.")
		for _, end := range p.Ends {
			has(t, name, decide, fmt.Sprintf("%d of %d affected packages cleared when every planned pull request up to here is merged", *end.Cleared.Value, *p.Affected.Value))
		}
		for place, option := range map[string]string{plan.PlaceOptionA: "Option A", plan.PlaceOptionB: "Option B"} {
			_, n := sumWhere(p, func(s plan.Step) bool { return s.Place == place })
			has(t, name, decide, option+" has "+map[bool]string{true: "1 step", false: fmt.Sprintf("%d steps", n)}[n == 1]+" of its own:")
		}
	}
	bars := part(t, drawn(t, forkWithValues(t)), "p1-picture")
	if n := strings.Count(bars, `class="label" x="218"`); n != 3 {
		t.Errorf("a fork has %d bars, want today and the two ends", n)
	}
	has(t, "a fork", bars, `role="img" aria-label="Affected packages by severity. Today 20 affected packages. After Option A 11 affected packages. After Option B 6 affected packages."`,
		"After the common pull requests: not worked out for this part alone.")
}

func TestForkNamesItsQuestion(t *testing.T) {
	has(t, "F1", firstPart(t, saved(t, "F1"), "-decide"),
		"platform.version in billing/versions.toml: Option A writes 3.4.9. Option B writes 4.1.0. Today it is 3.4.1.", "Option A has 1 step of its own: platform.version",
		"Option B has 2 steps of its own: platform.version, mail.version")
	lacks(t, "F1", firstPart(t, saved(t, "F1"), "-decide"), "This is a forced version")

	// The two options force other releases of one package. The package manager writes the text of one.
	forces := func(version string, open bool) func(*plan.Step) {
		return func(s *plan.Step) {
			forced(s)
			s.Edits[0].After, s.Edits[0].Target = version, version
			if open {
				s.Edits[0].After = ""
				s.Open = append(s.Open, plan.Open{About: "edits.after", Reason: plan.ReasonPackageManagerDecides, Look: "the difference"})
			}
		}
	}
	in := madeProject("orchard", madeStep("ladder"), madeStep("press", leaves), madeStep("cork", forces("2.9.0", true)))
	in.OptionA = ptr(planInput(madeStep("ladder"), madeStep("press"), madeStep("cork", forces("2.1.0", false))))
	r := made(t, in)
	if len(r.Projects[0].WrittenByBoth) != 2 {
		t.Fatalf("the options write %v", r.Projects[0].WrittenByBoth)
	}
	text := firstPart(t, r, "-decide")
	has(t, "forced versions", text, "cork in ledger.toml: Option A writes 2.1.0. Option B writes release 2.9.0; the package manager writes the text. Today it is 2.0.0. "+
		"This is a forced version and not a declaration.", "Option A has 1 step and 1 forced version of its own: press, cork")
	if n := strings.Count(text, "This is a forced version and not a declaration."); n != 1 {
		t.Errorf("%d values are called forced", n)
	}

	// Without a value that both write, the page has only what each plan has of its own.
	in = madeProject("orchard", madeStep("ladder"), madeStep("press", leaves))
	in.OptionA = ptr(planInput(madeStep("ladder"), madeStep("sieve")))
	text = firstPart(t, made(t, in), "-decide")
	has(t, "a fork without such a value", text, "Option A has 1 step of its own: sieve", "Option B has 1 step of its own: press")
	lacks(t, "a fork without such a value", text, "Option A writes")
}

func TestStateMigrationAlone(t *testing.T) {
	doc := drawn(t, saved(t, "M2"))
	decide := part(t, doc, "p1-decide")
	if n := strings.Count(decide, `<section class="opt b">`); n != 1 || strings.Contains(decide, `<section class="opt a">`) {
		t.Errorf("%d violet columns", n)
	}
	has(t, "M2", plain(decide), "One decision: whether the major upgrade is merged.", "5 of 6 affected packages cleared when every planned pull request is merged",
		"No step is known to need it, so it stands beside the stack.")
	if side := regexp.MustCompile(`(?s)<ul class="side">.*?</ul>`).FindString(part(t, doc, "p1-picture")); !strings.Contains(side, "Change the build of engine") {
		t.Errorf("the runtime does not stand beside: %q", side)
	}

	// With an Option A that only forces a version there are two places to stop.
	in := madeProject("dock", madeStep("crane", leaves))
	in.OptionA = ptr(planInput(madeStep("buoy", forced)))
	text := firstPart(t, made(t, in), "-decide")
	has(t, "an evaluated Option A", text, "First place to stop · Option A 1 of 3", "Second place to stop · Option B 1 of 3")
	lacks(t, "an evaluated Option A", text, "derived", "Derived")
}

func TestEveryNumberNamesItsUnit(t *testing.T) {
	for _, at := range allPages(t) {
		name, r, doc := at.name, at.record, at.doc
		for i, p := range r.Projects {
			text := plain(part(t, doc, fmt.Sprintf("p%d", i+1)))
			other := map[string]string{"affected copies": "affected package", "affected packages": "affected cop"}[unitOf(p)]
			lacks(t, name+" "+p.Dir, text, other)
			if strings.Contains(doc, fmt.Sprintf(`id="p%d-decide"`, i+1)) {
				has(t, name+" "+p.Dir, text, "Every number in this part counts "+unitOf(p)+", where it names nothing else.")
			}
			for _, end := range p.Ends {
				if end.Cleared.Value != nil {
					has(t, name+" "+p.Dir, text, ofText(p, *end.Cleared.Value)+" cleared")
				}
			}
			for _, credit := range regexp.MustCompile(`Audit credits [^.]*? with (\d+)([^,.]*)`).FindAllStringSubmatch(text, -1) {
				if want := unitOf(p); credit[2] != " "+want && (credit[1] != "1" || credit[2] != " "+strings.Replace(strings.TrimSuffix(want, "s"), "copie", "copy", 1)) {
					t.Errorf("%s %s: %q names no unit", name, p.Dir, credit[0])
				}
			}
		}
	}
	for _, name := range []string{"M1", "capital"} {
		r := saved(t, name)
		doc := drawn(t, r)
		table, _, _ := strings.Cut(doc[strings.Index(doc, "<caption>The projects"):], "</table>")
		sum := 0
		for _, p := range r.Projects {
			sum += *p.Affected.Value
			has(t, name, plain(table), fmt.Sprintf("%d %s", *p.Affected.Value, unitOf(p)))
		}
		if regexp.MustCompile(`\b`+strconv.Itoa(sum)+`\b`).MatchString(plain(table)) || strings.Count(table, "<tr>") != len(r.Projects)+1 {
			t.Errorf("%s: the table of projects has a sum: %s", name, plain(table))
		}
	}
}

func TestForcedVersionsAreCountedApart(t *testing.T) {
	for name, at := range map[string]int{"vuln-nextjs": 0, "juice-shop": 0, "M1": 1, "vuln-yarn-berry": 0} {
		r := saved(t, name)
		p := r.Projects[at]
		id := fmt.Sprintf("p%d", at+1)
		doc := drawn(t, r)
		decide, picture, warnings := plain(part(t, doc, id+"-decide")), part(t, doc, id+"-picture"), plain(part(t, doc, id+"-warnings"))
		all := 0
		rows := rowsOf(t, r, at)
		for _, place := range []string{plan.PlaceCommon, plan.PlaceOptionB} {
			credit, n := sumWhere(p, func(s plan.Step) bool { return s.Place == place && s.Forced != plan.ForcedNo })
			if n == 0 {
				continue
			}
			all += n
			fits := func(row string) bool {
				return strings.Contains(row, fmt.Sprintf("Stands for %d planned pull request", n)) && strings.Contains(row, fmt.Sprintf("with %d affected", credit))
			}
			if !slices.ContainsFunc(rows, fits) {
				t.Errorf("%s: no row stands for the %d forced versions of %s", name, n, place)
			}
			has(t, name, warnings, fmt.Sprintf("with %d affected", credit))
		}
		noun := "forced versions"
		if all == 1 {
			noun = "forced version"
		}
		has(t, name, decide, fmt.Sprintf("is merged, with the %d %s", all, noun))
		has(t, name, plain(picture), fmt.Sprintf("cleared, with the %d %s", all, noun))
		side := strings.Join(regexp.MustCompile(`(?s)<ul class="side">.*?</ul>`).FindAllString(picture, -1), "")
		trunk := strings.Count(plain(picture), "forced version planned") + strings.Count(plain(picture), "forced versions planned")
		if beside := strings.Count(plain(side), "forced version planned") + strings.Count(plain(side), "forced versions planned"); beside == 0 || beside != trunk {
			t.Errorf("%s: %d of %d boxes of forced versions stand beside the trunk", name, beside, trunk)
		}
	}
}

func TestRuntimeStandsWhereTheRecordSays(t *testing.T) {
	const beside = "No step is known to need it, so it stands beside the stack."
	for _, c := range []struct {
		record  string
		project int
	}{{"juice-shop", 0}, {"juice-shop", 1}, {"F1", 0}, {"M2", 0}, {"python-eol-plan", 0}, {"vuln-symfony", 0}} {
		r := saved(t, c.record)
		p := r.Projects[c.project]
		at := slices.IndexFunc(p.Units, func(u plan.Unit) bool { return u.Kind == plan.UnitRuntime })
		var waiting []string
		for _, u := range p.Units {
			if u.Kind != plan.UnitRuntime && slices.Contains(u.Marks, plan.MarkRuntime) {
				for _, id := range u.Steps {
					i := slices.IndexFunc(p.Steps, func(s plan.Step) bool { return s.ID == id && s.Place == u.Place })
					waiting = append(waiting, p.Steps[i].Name)
				}
			}
		}
		rows := rowsOf(t, r, c.project)
		row := slices.IndexFunc(rows, func(row string) bool {
			return strings.Contains(row, "on ") && (strings.Contains(row, "Raise "+p.Runtimes[0].Name) || strings.Contains(row, "Change the build of "+p.Runtimes[0].Name))
		})
		if row < 0 {
			t.Fatalf("%s: no row for %s", c.record, p.Units[at].ID)
		}
		if (len(waiting) == 0) != strings.Contains(rows[row], beside) || (len(waiting) == 0) != strings.HasPrefix(rows[row], "Beside ") {
			t.Errorf("%s: %d steps wait, and the row says %q", c.record, len(waiting), short(rows[row]))
		}
		for _, name := range waiting {
			has(t, c.record, rows[row], name)
		}
	}
}

func TestLargePlanFoldsAndLosesNothing(t *testing.T) {
	for name, r := range map[string]plan.Record{"made-up": largePlan(t), "capital": saved(t, "capital")} {
		doc := drawn(t, r)
		for i, p := range r.Projects {
			if p.NoPlan != nil {
				continue
			}
			requests := part(t, doc, fmt.Sprintf("p%d-requests", i+1))
			if n := strings.Count(requests, `<li class="step">`); n != len(p.Steps) {
				t.Errorf("%s: %d steps on the page, %d in the record", name, n, len(p.Steps))
			}
			for _, s := range p.Steps {
				if n := strings.Count(requests, `<li class="step"><strong><code>`+s.Name+`</code></strong>`); n < 1 || name == "made-up" && n != 1 {
					t.Errorf("%s: step %s stands %d times", name, s.Name, n)
				}
			}
			// Every step stands inside a fold: outside of the folds there is none.
			depth, outside := 0, 0
			for _, token := range regexp.MustCompile(`<details|</details>|<li class="step">`).FindAllString(requests, -1) {
				switch token {
				case "<details":
					depth++
				case "</details>":
					depth--
				default:
					if depth == 0 {
						outside++
					}
				}
			}
			if outside > 0 || depth != 0 {
				t.Errorf("%s: %d steps stand outside a fold", name, outside)
			}
		}
	}
	pictureStands(t, "made-up", largePlan(t))
	has(t, "made-up", firstPart(t, largePlan(t), "-picture"), "200 steps: tile-000, tile-002, tile-004, tile-006 and 196 more", "200 planned pull requests: tile-001, tile-003, tile-005, tile-007 and 196 more")
}

func TestStateForcedLeavesItsLine(t *testing.T) {
	r := forcedLeaves(t)
	doc := drawn(t, r)
	if n := strings.Count(part(t, doc, "p1-decide"), `<section class="opt`); n != 1 {
		t.Errorf("%d columns", n)
	}
	lacks(t, "the part", plain(part(t, doc, "p1")), "Option A", "Option B", "Major upgrade", "place to stop")
	pictureStands(t, "the part", r)
	has(t, "the warnings", plain(part(t, doc, "p1-warnings")), "Across a line 1 forced version leaves its version line: anchor")
	has(t, "the row", rowsOf(t, r, 0)[2], "Beside PR 2", "on PR 2", "anchor leaves its line", "Needs your word")
}

func TestStateForcedOnlyInA(t *testing.T) {
	r := forcedOnlyInA(t)
	doc := drawn(t, r)
	first, second, _ := strings.Cut(plain(part(t, doc, "p1-decide")), "Second place to stop · Option B")
	has(t, "the first column", first, "First place to stop · Option A 2 of 5 affected packages cleared when every planned pull request up to here is merged, with the 1 forced version")
	lacks(t, "the first column", first, "derived", "Derived", "Not worked out")
	second, _, _ = strings.Cut(second, "Recommendation at this stage")
	has(t, "the second column", second, "3 of 5 affected packages cleared when every planned pull request up to here is merged")
	lacks(t, "the second column", second, "forced version")
	const only = "Only if you stop here. Leave it out if you go on to the major upgrade."
	has(t, "the picture", plain(part(t, doc, "p1-picture")), "Beside PR 2 · 1 forced version, only for Option A", only)
	has(t, "the table", plain(part(t, doc, "p1-requests")), only)
	lacks(t, "a fork", plain(drawn(t, forkWithValues(t))), only)
}

func TestEachPartOpensWithItsForm(t *testing.T) {
	forms := map[string]string{
		plan.ShapeOneStack:       "One recommended plan.",
		plan.ShapeMigrationAlone: "One recommended plan.",
		plan.ShapeMigrationOnTop: "One recommended plan with one option: a place to stop below the major upgrades.",
		plan.ShapeFork:           "Two separate plans that share their first pull requests. You merge one of them.",
		plan.ShapeNone:           "No plan.",
	}
	seen := map[string]bool{}
	for _, at := range allPages(t) {
		name, r, doc := at.name, at.record, at.doc
		for i, p := range r.Projects {
			id := fmt.Sprintf("p%d", i+1)
			if strings.Contains(doc, `id="`+id+`-decide"`) {
				id += "-decide"
			}
			if text := plain(part(t, doc, id)); !strings.HasPrefix(text, forms[p.Shape]+" ") {
				t.Errorf("%s %s opens with %q", name, p.Dir, text[:min(len(text), 120)])
			}
			seen[p.Shape] = true
		}
	}
	if len(seen) != len(forms) {
		t.Errorf("the records show only the forms %v", seen)
	}
}

func TestPlaceOfTheLinksIsNamed(t *testing.T) {
	for _, at := range allPages(t) {
		name, r, doc := at.name, at.record, at.doc
		has(t, name, plain(doc), "Nothing was installed, built or tested, and no pull request exists.")
		for i, p := range r.Projects {
			if p.NoPlan != nil {
				continue
			}
			requests := part(t, doc, fmt.Sprintf("p%d-requests", i+1))
			has(t, name, plain(requests), "No pull request exists yet, so the column “State” has no link.")
			has(t, name, requests, `<th scope="col" class="w20">State</th>`)
			for _, row := range strings.Split(requests, `<tr class="request">`)[1:] {
				cells := strings.Split(row, "<td>")
				if state := cells[len(cells)-1]; strings.Contains(state, "href") || !strings.Contains(state, ">planned</span>") {
					t.Errorf("%s: the state is %q", name, state)
				}
			}
		}
	}
}

// TestEveryPlanThatBuildMakesIsDrawn: the records that are made at random have every form of a plan and
// every reason for none, and each is drawn with every step.
func TestEveryPlanThatBuildMakesIsDrawn(t *testing.T) {
	shapes, reasons := map[string]int{}, map[string]int{}
	for i := range randomPages {
		at := allPages(t)[len(allPages(t))-randomPages+i]
		steps := 0
		for j, p := range at.record.Projects {
			shapes[p.Shape]++
			steps += len(p.Steps)
			if p.NoPlan != nil {
				reasons[p.NoPlan.Reason]++
				continue
			}
			id := fmt.Sprintf("p%d", j+1)
			boxes := strings.Count(part(t, at.doc, id+"-picture"), `<div class="unit`)
			if rows := strings.Count(part(t, at.doc, id+"-requests"), `<tr class="request">`); boxes != rows {
				t.Errorf("%s: %d boxes and %d rows", at.name, boxes, rows)
			}
		}
		if got := strings.Count(at.doc, `<li class="step">`); got != steps {
			t.Errorf("%s: %d steps on the page, %d in the record", at.name, got, steps)
		}
	}
	if len(reasons) != 9 {
		t.Errorf("the records have only the reasons %v", reasons)
	}
	for _, shape := range []string{plan.ShapeOneStack, plan.ShapeMigrationOnTop, plan.ShapeMigrationAlone, plan.ShapeFork, plan.ShapeNone} {
		if shapes[shape] < 20 {
			t.Errorf("the records have the shapes %v", shapes)
		}
	}
}
