package planpage

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"

	plan "github.com/zazzcode/zazzles/internal/remediationplan"
)

// numbersIn gives the numbers of the pull requests that a line lists.
func numbersIn(line string) []string { return regexp.MustCompile(`#\d+`).FindAllString(line, -1) }

func lineWith(lines []string, begin string) string {
	if i := slices.IndexFunc(lines, func(l string) bool { return strings.HasPrefix(l, begin) }); i >= 0 {
		return lines[i]
	}
	return ""
}

// sectionOf gives a project of a page with its choice, so a line of another one is not read.
func sectionOf(t *testing.T, doc string, project int) string {
	t.Helper()
	return part(t, doc, fmt.Sprintf("p%d", project+1))
}

// TestChoice compares each fork of the pages made at random with its record: when the choice stands, what is chosen at
// first, and which pull request each list has.
func TestChoice(t *testing.T) {
	stands, without, check, chosenFirst := 0, 0, 0, 0
	for _, at := range randomWorked(t) {
		for i, p := range at.record.Projects {
			if p.Shape != plan.ShapeFork {
				continue
			}
			doc := sectionOf(t, at.doc, i)
			made, merged, finished := map[string]int{}, map[string]int{}, true
			for _, u := range p.Units {
				entry := entryOf(at.work, i, u.ID)
				if entry == nil || entry.State == plan.WorkOpen {
					finished = false
					continue
				}
				if entry.State != plan.WorkNotMade {
					made[u.Place]++
				}
				if entry.State == plan.WorkMerged {
					merged[u.Place]++
				}
			}
			begins := look(t, doc, "none")
			const mark = "Choose one option. Merge its pull requests, and close those of the other."
			if !finished || made[plan.PlaceOptionA] == 0 || made[plan.PlaceOptionB] == 0 {
				without++
				want := mark
				if finished {
					want = "Option A has no pull request, so there is nothing to choose."
					if made[plan.PlaceOptionA] > 0 {
						want = strings.Replace(want, "Option A", "Option B", 1)
					}
				}
				if !slices.Contains(begins.lines, want) || strings.Contains(doc, "<input") || strings.Contains(doc, "when-") {
					t.Errorf("%s: want no choice and %q", at.name, want)
				}
				continue
			}
			stands++
			first := map[bool]string{true: "a", false: "b"}[merged[plan.PlaceOptionA] > 0]
			if (merged[plan.PlaceOptionA] > 0) == (merged[plan.PlaceOptionB] > 0) {
				first = "none"
			} else {
				chosenFirst++
			}
			if checked := regexp.MustCompile(`<input class="pick-(\w+)"[^>]* checked>`).FindAllStringSubmatch(doc, -1); len(checked) != 1 || checked[0][1] != first {
				t.Errorf("%s: %q is chosen at first, want %s", at.name, checked, first)
			}
			names := boxNames(p)
			for _, option := range []string{plan.PlaceOptionA, plan.PlaceOptionB} {
				class := map[string]string{plan.PlaceOptionA: "a", plan.PlaceOptionB: "b"}[option]
				page := look(t, doc, class)
				lists := look(t, doc[strings.Index(doc, "<fieldset"):strings.Index(doc, "</fieldset>")]+"</fieldset>", class).lines
				var review, first, closing []string
				says := map[string]string{}
				for _, steps := range pathOf(p) {
					for _, s := range steps {
						for _, u := range s.units {
							entry := entryOf(at.work, i, u.ID)
							if says[names[u.ID]] = saysState[entry.State]; entry.State != plan.WorkReady {
								continue
							}
							number := fmt.Sprintf("#%d", entry.Number)
							switch {
							case u.Place != plan.PlaceCommon && u.Place != option:
								closing, says[names[u.ID]] = append(closing, number), "close this one"
							case closedUnder(p, at.work, i, u) != "":
								first = append(first, number)
							default:
								if u.Parent != "" && entryOf(at.work, i, u.Parent).State == plan.WorkReady && !slices.Contains(review, fmt.Sprintf("#%d", entryOf(at.work, i, u.Parent).Number)) {
									t.Errorf("%s: %s stands before the one that it stands on", at.name, number)
								}
								review, says[names[u.ID]] = append(review, number), "review and merge"
							}
						}
					}
				}
				check += len(first)
				for begin, want := range map[string][]string{"Review and merge, in this order:": review, "Check first, because one below was closed:": first, "Close without merging:": closing} {
					line := lineWith(lists, begin)
					if (line == "") != (len(want) == 0) || !slices.Equal(numbersIn(line), want) {
						t.Errorf("%s, %s: %q, want %q", at.name, option, line, want)
					}
				}
				if left := lineWith(page.lines, "Not chosen."); !slices.Equal(numbersIn(left), closing) || strings.Count(strings.Join(page.lines, "\n"), "Not chosen.") != 1 {
					t.Errorf("%s, %s: %q, want %q", at.name, option, left, closing)
				}
				for _, b := range page.boxes {
					if !slices.ContainsFunc(b.tags, func(tag string) bool { return strings.HasSuffix(tag, ": "+says[b.name]) }) {
						t.Errorf("%s, %s: %s says %q, want %q", at.name, option, b.name, b.tags, says[b.name])
					}
				}
				if made := lineWith(lists, "You chose "); made != "You chose Option "+strings.ToUpper(class)+"." {
					t.Errorf("%s, %s: %q", at.name, option, made)
				}
			}
		}
	}
	if stands < 20 || without < 20 || check < 10 || chosenFirst < 10 {
		t.Errorf("only %d choices, %d forks without one, %d to check first and %d chosen at first", stands, without, check, chosenFirst)
	}
}

// TestDecisionsOfAnOption: the line names the kinds of decisions that are still to be made.
func TestDecisionsOfAnOption(t *testing.T) {
	r, _ := worked(t, "verademo")
	p := r.Projects[0]
	forced := unitsBy(p, plan.UnitForced, "")
	for name, c := range map[string]struct {
		closed []string
		a, b   string
	}{
		"both kinds": {nil, "Each forced version is still a decision of its own", "Each forced version and the Java change is still a decision of its own"},
		"forced":     {[]string{"runtime:java"}, "Each forced version is still a decision", "Each forced version is still a decision"},
		"a runtime":  {forced, "", "The Java change is still a decision of its own"},
		"none":       {append([]string{"runtime:java"}, forced...), "", ""},
	} {
		doc := drawnWork(t, r, workOf(r, but(plan.WorkReady, each(plan.WorkClosed, c.closed...))))
		for chosen, want := range map[string]string{"a": c.a, "b": c.b} {
			text := look(t, doc, chosen).text()
			if got := strings.Contains(text, "still a decision of its own"); got != (want != "") || !strings.Contains(text, want) {
				t.Errorf("%s, %s: want %q", name, chosen, want)
			}
		}
	}
}

// ---- what stays open ----

// openPart gives what the page shows below "What stays open" with one choice.
func openPart(t *testing.T, doc, chosen string) []string {
	t.Helper()
	below := strings.TrimSpace(part(t, doc, "p1-open"))
	return look(t, strings.TrimSuffix(below, "</div>"), chosen).lines // the choice ends there
}

// TestOpenFollowsTheChoice has a row for each way in which an option ends, for both options in turn.
func TestOpenFollowsTheChoice(t *testing.T) {
	for _, option := range []string{plan.PlaceOptionA, plan.PlaceOptionB} {
		own, class, place, elsewhere := "Option A", "a", 0, 1
		if option == plan.PlaceOptionB {
			own, class, place, elsewhere = "Option B", "b", 1, 0
		}
		entries := func(ats ...[]string) []plan.StaysOpen {
			var out []plan.StaysOpen
			for i, at := range ats {
				out = append(out, plan.StaysOpen{Severity: plan.SeverityHigh, Source: fmt.Sprintf("left:%d", i), Count: 1, OpenAt: at, Packages: []plan.PackageCount{{Name: fmt.Sprintf("gull-%d", i), Version: "1", Count: 1}},
					Advisories: []plan.Advisory{{ID: "SLATE-1"}}, Reason: plan.Note{Code: "none", Text: "Nobody looked."}, Way: plan.Way{Action: plan.WayNone}})
			}
			return out
		}
		both := []string{plan.PlaceOptionA, plan.PlaceOptionB}
		mine, theirs := []string{option}, []string{both[elsewhere]}
		listed := "You chose " + own + ". These stay open after all its pull requests are merged: "
		one := "You chose " + own + ". This stays open after all its pull requests are merged: 1 (1 high)."
		nothing := "You chose " + own + ". Nothing of what Audit found stays open after all its pull requests are merged. Run Audit again to confirm."
		afterBoth, afterMine, onlyMine := "Open after Option A and after Option B", "Open after "+own, "Open only after "+own
		for name, c := range map[string]struct {
			open     []plan.StaysOpen
			says     string
			captions []string
		}{
			"one list for both and one of each": {entries(both, mine, theirs), listed + "2 (2 high).", []string{afterBoth, onlyMine}},
			"both and only the other one":       {entries(both, theirs), one, []string{afterMine}},
			"both and only this one":            {entries(both, mine), listed + "2 (2 high).", []string{afterBoth, onlyMine}},
			"only this one":                     {entries(mine), one, []string{onlyMine}},
			"only the other one":                {entries(theirs), nothing, nil},
			"nothing":                           {nil, nothing, nil},
		} {
			r := forkThatLeaves(t, c.open)
			doc := drawnWork(t, r, workOf(r, but(plan.WorkReady, nil)))
			got := openPart(t, doc, class)
			if len(got) == 0 || got[0] != c.says {
				t.Errorf("%s, %s: %q, want %q", own, name, got, c.says)
			}
			captions := slices.DeleteFunc(slices.Clone(got), func(l string) bool { return !strings.HasPrefix(l, "Open ") })
			if !slices.Equal(captions, c.captions) {
				t.Errorf("%s, %s: the lists %q, want %q", own, name, captions, c.captions)
			}
			before, plain := openPart(t, doc, "none"), look(t, part(t, drawn(t, r), "p1-open"), "none").lines
			if !slices.Equal(before, plain) {
				t.Errorf("%s, %s: before a choice the lists are not those of the plan: %q and %q", own, name, before, plain)
			}
		}

		// A count that is not known, and a record without a list.
		in := inputOf(forkThatLeaves(t, nil).Projects[0])
		[]*plan.PlanInput{in.OptionA, &in.Plan}[place].Cleared = dice{}.open("cleared")
		r := builtFrom(t, in)
		got := openPart(t, drawnWork(t, r, workOf(r, but(plan.WorkReady, nil))), class)
		if want := "You chose " + own + ". How much stays open after all its pull requests are merged is not known: how much the plan fixes was not worked out."; got[0] != want {
			t.Errorf("%s: %q, want %q", own, got, want)
		}
		r = forkThatLeaves(t, entries(both, both))
		r.Projects[0].Beside = nil
		got = openPart(t, drawnWork(t, r, workOf(r, but(plan.WorkReady, nil))), class)
		if want := "You chose " + own + ". After all its pull requests are merged, so many stay open: 2."; got[0] != want || !strings.Contains(strings.Join(got, "|"), "Which packages stay open, and why: ") {
			t.Errorf("%s: %q, want %q", own, got, want)
		}
	}
}

// inputOf gives what a fork was made from.
func inputOf(p plan.Project) plan.ProjectInput {
	in := plan.ProjectInput{Dir: p.Dir, Ecosystem: p.Ecosystem, Source: p.Source, VersionsStateLines: p.VersionsStateLines, Affected: p.Affected, Runtimes: p.Runtimes, Open: p.Open}
	in.OptionA = &plan.PlanInput{Cleared: p.Ends[0].Cleared}
	in.Plan.Cleared = p.Ends[1].Cleared
	for _, s := range p.Steps {
		place := s.Place
		s.Place = ""
		if place != plan.PlaceOptionA {
			in.Plan.Steps = append(in.Plan.Steps, s)
		}
		if place != plan.PlaceOptionB {
			in.OptionA.Steps = append(in.OptionA.Steps, s)
		}
	}
	return in
}

// builtFrom makes a record without values beside its plan.
func builtFrom(t *testing.T, in plan.ProjectInput) plan.Record {
	t.Helper()
	r, err := plan.Build(plan.Input{Projects: []plan.ProjectInput{in}, Identity: plan.Identity{Target: "harbor", Build: plan.ToolBuild{AuditVersion: "0.0.1"}}})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// forkThatLeaves is a fork that leaves these entries open, each of one high copy, at the ends that they name.
func forkThatLeaves(t *testing.T, open []plan.StaysOpen) plan.Record {
	t.Helper()
	in := inputOf(saved(t, "F1").Projects[0])
	at := map[string]int{}
	for _, e := range open {
		for _, place := range e.OpenAt {
			at[place]++
		}
	}
	today := *in.Affected.Value
	in.OptionA.Cleared, in.Plan.Cleared = count(today-at[plan.PlaceOptionA], plan.BasisEvaluated), count(today-at[plan.PlaceOptionB], plan.BasisEvaluated)
	r := builtFrom(t, in)
	b := fitting(r.Projects[0])
	b.StaysOpen = append([]plan.StaysOpen{}, open...)
	b.Severity = []plan.SeverityRow{{At: plan.AtToday, High: today}, {At: plan.PlaceOptionA, High: at[plan.PlaceOptionA]}, {At: plan.PlaceOptionB, High: at[plan.PlaceOptionB]}}
	if r.Projects[0] = r.Projects[0].WithBeside(b); r.Projects[0].Beside == nil {
		t.Fatal(r.Projects[0].Open)
	}
	return r
}

// TestAMissingPullRequestLeavesMoreOpen: one that was closed or not made counts at each end above it, unless it is known
// to fix nothing.
func TestAMissingPullRequestLeavesMoreOpen(t *testing.T) {
	java, _ := worked(t, "verademo")
	symfony, _ := worked(t, "vuln-symfony")
	phases := phasesWithEnds(t)
	says := func(n int, name string) string {
		if n == 1 {
			return "1 pull request of " + name + " was closed or not made, so more can stay open than this list shows. Run Audit again for the exact number."
		}
		return fmt.Sprintf("%d pull requests of %s were closed or not made, so more can stay open than this list shows. Run Audit again for the exact number.", n, name)
	}
	common := unitsBy(java.Projects[0], plan.UnitForced, plan.PlaceCommon)
	for name, c := range map[string]struct {
		r     plan.Record
		state string
		gone  []string
		want  map[string][]string // by the choice
	}{
		"none":                     {java, plan.WorkClosed, nil, map[string][]string{"none": nil, "a": nil, "b": nil}},
		"one of A closed":          {java, plan.WorkClosed, []string{"option_a"}, map[string][]string{"none": {says(1, "Option A")}, "a": {says(1, "Option A")}, "b": nil}},
		"one of B not made":        {java, plan.WorkNotMade, []string{"option_b-on-runtime"}, map[string][]string{"none": {says(1, "Option B")}, "a": nil, "b": {says(1, "Option B")}}},
		"the runtime of B":         {java, plan.WorkClosed, []string{"runtime:java"}, map[string][]string{"none": {says(1, "Option B")}, "a": nil, "b": {says(1, "Option B")}}},
		"two of both":              {java, plan.WorkClosed, common, map[string][]string{"none": {says(2, "Option A"), says(2, "Option B")}, "a": {says(2, "Option A")}, "b": {says(2, "Option B")}}},
		"the tests":                {java, plan.WorkClosed, []string{"tests"}, map[string][]string{"none": nil, "a": nil, "b": nil}},
		"the plan":                 {symfony, plan.WorkClosed, unitsBy(symfony.Projects[0], plan.UnitSteps, ""), map[string][]string{"none": {says(1, "the plan")}}},
		"an optional runtime":      {symfony, plan.WorkClosed, unitsBy(symfony.Projects[0], plan.UnitRuntime, ""), map[string][]string{"none": nil}},
		"common steps of 2 phases": {phases, plan.WorkClosed, unitsBy(phases.Projects[0], plan.UnitSteps, plan.PlaceCommon), nil},
	} {
		doc := drawnWork(t, c.r, workOf(c.r, but(plan.WorkReady, each(c.state, c.gone...))))
		missing := func(chosen string) []string {
			return slices.DeleteFunc(look(t, doc, chosen).lines, func(l string) bool { return !strings.Contains(l, "so more can stay open") })
		}
		for chosen, want := range c.want {
			if got := missing(chosen); !slices.Equal(got, want) {
				t.Errorf("%s, choice %s: %q, want %q", name, chosen, got, want)
			}
		}
		if c.want == nil {
			if got := missing("none"); len(got) != 2 || !strings.HasPrefix(got[0], "1 pull request of Phase 1 was") || !strings.HasPrefix(got[1], "1 pull request of the plan was") {
				t.Errorf("%s: %q", name, got)
			}
		}
	}
}

// TestNoListOfAnEnd: a list that only the other option has is not "this list".
func TestNoListOfAnEnd(t *testing.T) {
	left := plan.StaysOpen{Severity: plan.SeverityHigh, Source: "left:0", Count: 1, OpenAt: []string{plan.PlaceOptionB}, Packages: []plan.PackageCount{{Name: "gull", Version: "1", Count: 1}},
		Advisories: []plan.Advisory{{ID: "SLATE-1"}}, Reason: plan.Note{Code: "none", Text: "Nobody looked."}, Way: plan.Way{Action: plan.WayNone}}
	r := forkThatLeaves(t, []plan.StaysOpen{left})
	var gone []string
	for _, u := range r.Projects[0].Units {
		if u.Kind == plan.UnitSteps && u.Place == plan.PlaceCommon {
			gone = append(gone, u.ID)
		}
	}
	if len(gone) == 0 {
		t.Fatal("the fork has no common steps")
	}
	doc := drawnWork(t, r, workOf(r, but(plan.WorkReady, each(plan.WorkClosed, gone...))))
	for chosen, want := range map[string]string{
		"a": "of Option A was closed or not made, so more can stay open. Run",
		"b": "of Option B was closed or not made, so more can stay open than this list shows. Run",
	} {
		if text := strings.Join(openPart(t, doc, chosen), "\n"); !strings.Contains(text, want) {
			t.Errorf("choice %s: %q lacks %q", chosen, text, want)
		}
	}
}

// TestChoiceIsOfOneProject: two forks on one page have their own inputs and lists, and no name or ID stands twice.
func TestChoiceIsOfOneProject(t *testing.T) {
	r, w := worked(t, "verademo")
	second := r.Projects[0]
	second.Dir = "tools"
	r.Projects = append(r.Projects, second)
	w = workOf(r, but(plan.WorkReady, nil))
	doc := drawnWork(t, r, w)
	inert(t, "two forks", doc)
	names := map[string]int{}
	for _, input := range regexp.MustCompile(`<input [^>]*name="([^"]*)"`).FindAllStringSubmatch(doc, -1) {
		names[input[1]]++
	}
	if len(names) != 2 || names["p1-option"] != 3 || names["p2-option"] != 3 {
		t.Errorf("the inputs have the names %v", names)
	}
	if n := strings.Count(doc, `<div class="choice">`); n != 2 {
		t.Errorf("%d parts have a choice", n)
	}
	ids := map[string]bool{}
	for _, id := range idForm.FindAllStringSubmatch(doc, -1) {
		if ids[id[1]] {
			t.Errorf("the ID %s stands twice", id[1])
		}
		ids[id[1]] = true
	}
	regions := map[string]bool{}
	for _, by := range regexp.MustCompile(` aria-labelledby="([^"]*)"`).FindAllStringSubmatch(doc, -1) {
		if regions[by[1]] {
			t.Errorf("two regions are named by %s", by[1])
		}
		regions[by[1]] = true
		for _, id := range strings.Fields(by[1]) {
			if !ids[id] {
				t.Errorf("no element has the ID %s", id)
			}
		}
	}
	if len(regions) != 4 {
		t.Errorf("%d regions are named by their captions", len(regions))
	}
	// Each rule that asks for the choice begins at the element of one project, and that element holds all it changes.
	for _, rule := range ruleForm.FindAllStringSubmatch(commentForm.ReplaceAllString(workStyles, ""), -1) {
		for _, selector := range strings.Split(rule[1], ",") {
			if strings.Contains(selector, ".pick-") && !strings.HasPrefix(strings.TrimSpace(selector), ".choice:has(.pick-") {
				t.Errorf("%s reaches beyond one project", selector)
			}
		}
	}
	outside := regexp.MustCompile(`(?s)<div class="choice">.*?\n<h3 id="p\d-details">`).ReplaceAllString(doc[strings.Index(doc, "<main>"):], "")
	if found := regexp.MustCompile(`class="[^"]*\b(when|not|side|pick)-`).FindString(outside); found != "" {
		t.Errorf("%s stands outside the choice", found)
	}
}

// TestListsNameAPullRequestOnce: one pull request can stand for several planned ones, and the owner merges or closes it once.
func TestListsNameAPullRequestOnce(t *testing.T) {
	r, _ := worked(t, "verademo")
	w := workOf(r, but(plan.WorkReady, nil))
	p := r.Projects[0]
	var two []plan.Unit
	for _, u := range p.Units {
		if u.Place == plan.PlaceOptionB && len(two) < 2 {
			two = append(two, u)
		}
	}
	first, second := entryOf(w, 0, two[0].ID), entryOf(w, 0, two[1].ID)
	gone := fmt.Sprintf("#%d", second.Number)
	second.Number, second.URL, second.Tests = first.Number, first.URL, first.Tests
	doc := drawnWork(t, r, w)
	field := doc[strings.Index(doc, "<fieldset"):strings.Index(doc, "</fieldset>")] + "</fieldset>"
	for class, begin := range map[string]string{"b": "Review and merge, in this order:", "a": "Close without merging:"} {
		numbers := numbersIn(lineWith(look(t, field, class).lines, begin))
		once := slices.DeleteFunc(slices.Clone(numbers), func(n string) bool { return n != fmt.Sprintf("#%d", first.Number) })
		if len(once) != 1 || slices.Contains(numbers, gone) {
			t.Errorf("%s %v", begin, numbers)
		}
	}
}
