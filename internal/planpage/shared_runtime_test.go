package planpage

import (
	"bytes"
	"fmt"
	"html"
	"math/rand/v2"
	"regexp"
	"slices"
	"strings"
	"testing"

	plan "github.com/zazzcode/zazzles/internal/remediationplan"
)

// kilnFile states the version of the kiln for several projects.
const kilnFile = "deploy/base.image"

// inKilnFile gives a project the raise of the kiln to a line, in the file that states it.
func inKilnFile(in plan.ProjectInput, ecosystem, line string) plan.ProjectInput {
	r := kiln()
	r.StatedFile, r.TargetLine = kilnFile, line
	in.Ecosystem, in.Runtimes = ecosystem, []plan.Runtime{r}
	return in
}

// potter and baker are two projects of different ecosystems, with other packages.
func potter(line string) plan.ProjectInput {
	return inKilnFile(madeProject(".", madeStep("glaze"), madeStep("wheel", waits)), "clay", line)
}

func baker(line string) plan.ProjectInput {
	return inKilnFile(madeProject("bakery", madeStep("flour"), madeStep("yeast", leaves), madeStep("rye", leaves, waits)), "grain", line)
}

// smithy has two options, and only one of them needs the kiln.
func smithy(line string) plan.ProjectInput {
	in := madeProject("smithy", madeStep("anvil"), madeStep("bellows", leaves, waits), madeStep("bench", leaves))
	in.OptionA = ptr(planInput(madeStep("anvil"), madeStep("bellows"), madeStep("tongs", forced)))
	return inKilnFile(in, "iron", line)
}

// cooper has one update, and it needs the kiln.
func cooper(line string) plan.ProjectInput {
	return inKilnFile(madeProject("cellar", madeStep("cork", waits)), "hops", line)
}

func sharedKiln(t *testing.T) plan.Record { return made(t, potter("9"), baker("9")) }

// boxesOf gives each box of a page as one line.
func boxesOf(t *testing.T, doc string) []string {
	t.Helper()
	var out []string
	for _, b := range look(t, doc, "none").boxes {
		out = append(out, strings.Join(append([]string{b.name, strings.Join(b.tags, ", ")}, b.lines...), " | "))
	}
	return out
}

func wantBoxes(t *testing.T, doc string, want ...string) {
	t.Helper()
	got := boxesOf(t, doc)
	if len(got) != len(want) {
		t.Fatalf("%d boxes, want %d: %q", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("box %d is\n%s, want\n%s", i+1, got[i], want[i])
		}
	}
}

// Each directory shows the one pull request in its own path, under one name, and counts only its own ones.
func TestSharedRuntimeOnThePage(t *testing.T) {
	r := sharedKiln(t)
	doc := drawn(t, r)
	wantBoxes(t, doc,
		"Pull request 1 of 4 | tag planned: planned, tag tests: tests of the application | Independent | Makes the tests of the application work, before anything changes.",
		"Pull request 2 of 4 | tag planned: planned, tag tests: existing tests | Stacked on pull request 1 | glaze | 2.0.0 → 2.0.4",
		"Pull request 3 of ., also for bakery | tag planned: planned, tag tests: new tests if code changes | Stacked on pull request 2 of bakery | Kiln 7 → 9",
		"Pull request 4 of 4 | tag planned: planned, tag tests: existing tests | Stacked on pull request 3 | wheel | 2.0.0 → 2.0.4",
		"Pull request 1 of 4 | tag planned: planned, tag tests: tests of the application | Stacked on pull request 2 of . | Makes the tests of the application work, before anything changes.",
		"Pull request 2 of 4 | tag planned: planned, tag tests: existing tests | Stacked on pull request 1 | flour | 2.0.0 → 2.0.4",
		"Pull request 3 of ., also for bakery See its state at . | tag tests: new tests if code changes | Stacked on pull request 2 | Kiln 7 → 9",
		"Pull request 3 of 4 | tag planned: planned, tag tests: new tests if code changes | Stacked on pull request 2 | yeast | 2.0.0 → 3.0.0",
		"Pull request 4 of 4 | tag planned: planned, tag tests: new tests if code changes | Stacked on pull request 3 of . | rye | 2.0.0 → 3.0.0")
	first, second := plain(part(t, doc, "p1-path")), plain(part(t, doc, "p2-path"))
	has(t, "the first part", first,
		"deploy/base.image also states the Kiln version of bakery, so they share this pull request. Pull request 4 and pull request 4 of bakery are stacked on it.",
		"you stay on Kiln 7. Close pull request 4 too: wheel needs the new version. 1 of the plan's 2 fixes is missing. Close pull request 4 of bakery too: rye needs the new version. 1 of the plan's 3 fixes for bakery is missing.")
	has(t, "the second part", second,
		"All of these come after pull request 2 of .: deploy/base.image states the Kiln version of . and bakery, and the tests of each must pass when it changes.",
		"deploy/base.image also states the Kiln version of ., so they share this pull request. Pull request 4 of . and pull request 4 are stacked on it.",
		"Close pull request 4 too: rye needs the new version. 1 of the plan's 3 fixes is missing. Close pull request 4 of . too: wheel needs the new version. 1 of the plan's 2 fixes for . is missing.")
	lacks(t, "the first part", first, "come after")
	has(t, "the page", plain(doc), "2 more pull requests. Pull request 3 of . is also for this part, and counts there. 4 total for both phases.",
		"2 parts of this page raise it. The path of each says whether they share one pull request.")
	inert(t, "the page", doc)
	for _, link := range regexp.MustCompile(`href="#([^"]+)"`).FindAllStringSubmatch(doc, -1) {
		if strings.Count(doc, ` id="`+link[1]+`"`) != 1 {
			t.Errorf("a link leads to %q, which the page does not have once", link[1])
		}
	}
}

// What became of the shared one shows in both directories. What needs it falls in both, and nothing falls when it was not made.
func TestSharedRuntimeAfterTheWork(t *testing.T) {
	const pointIt = " below it is merged. Point this one at the main branch and bring it up to date, if your host did not do it."
	r := sharedKiln(t)
	for state, want := range map[string]struct{ label, wheel, rye, first, second string }{
		plan.WorkClosed: {"tag closed: closed",
			"Stacked on pull request 3 That one was closed. Close this one too: it needs that one.",
			"Stacked on pull request 3 of . That one was closed. Close this one too: it needs that one.",
			"Pull request 3 was closed. Close pull request 4 too: it needs that one.",
			"Pull request 3 of . was closed. Close pull request 4 too: it needs that one."},
		plan.WorkNotMade: {"tag not_made: not made",
			"Stacked on pull request 2 of bakery Pull request 3 below it was not made. The plan says that this one needs it, so read there why.",
			"Stacked on pull request 2 Pull request 3 of . below it was not made. The plan says that this one needs it, so read there why.", "", ""},
	} {
		t.Run(state, func(t *testing.T) {
			w := workOf(r, but(plan.WorkReady, map[string]string{"runtime:kiln": state}))
			doc := drawnWork(t, r, w)
			got := boxesOf(t, doc)
			for _, i := range []int{2, 6} {
				has(t, "a box of the shared one", got[i], "Pull request 3 of ., also for bakery", want.label)
				lacks(t, "a box of the shared one", got[i], "See its state")
			}
			has(t, "wheel", got[3], want.wheel)
			has(t, "rye", got[8], want.rye)
			has(t, "the first part", plain(part(t, doc, "p1-path")), want.first)
			has(t, "the second part", plain(part(t, doc, "p2-path")), want.second)
			if state == plan.WorkNotMade {
				lacks(t, "the page", plain(doc), "was closed. Close", "one too: it needs")
			}
		})
	}
	t.Run("the first trunk is merged", func(t *testing.T) {
		w := workOf(r, func(p plan.Project, u plan.Unit) *plan.Request {
			if p.Dir == "." && (u.ID == "tests" || u.ID == "common") {
				return became(plan.WorkMerged)
			}
			return became(plan.WorkReady)
		})
		doc := drawnWork(t, r, w)
		has(t, "the tests of the second part", boxesOf(t, doc)[4], "Independent Pull request 2 of ."+pointIt)
		lacks(t, "the second part", plain(part(t, doc, "p2-path")), "All of these come after")
	})
}

// One in the second directory that needs the closed runtime counts as closed too. What stands on it without a need stays, and
// is built again without both, although one of them belongs to the first directory.
func TestWhatNeedsAClosedSharedRuntimeCountsAsClosed(t *testing.T) {
	second := inKilnFile(madeProject("bakery", madeStep("flour"), madeStep("rye", leaves, waits), madeStep("oat", leaves, notOrdering("rye"))), "grain", "9")
	r := made(t, potter("9"), second)
	units := r.Projects[1].Units // tests, the update, rye on the runtime of the first project, and oat on rye as a precaution
	if len(units) != 4 || units[2].ParentProject == nil || units[3].Parent != units[2].ID {
		t.Fatalf("the plan is another one: %+v", units)
	}
	const again = "What is stacked on a closed one must be built again without it, before you merge it."
	has(t, "the decision in the first part", plain(part(t, drawn(t, r), "p1-path")),
		"Close pull request 4 too: wheel needs the new version. 1 of the plan's 2 fixes is missing. Close pull request 3 of bakery too: rye needs the new version. 1 of the plan's 3 fixes for bakery is missing. "+again)

	doc := drawnWork(t, r, workOf(r, but(plan.WorkReady, map[string]string{"runtime:kiln": plan.WorkClosed})))
	above, below := plain(part(t, doc, "p1-path")), plain(part(t, doc, "p2-path"))
	has(t, "the head of the first part", above, "pull requests. Pull request 3 was closed. Close pull request 4 too: it needs that one. Merge pull requests 1 and 2, in this order.")
	has(t, "the head of the second part", below, "pull requests. Pull request 3 of . was closed. Close pull request 3 too: it needs that one. "+again+" All of these come after")
	boxes := boxesOf(t, doc)
	has(t, "rye", boxes[7], "Stacked on pull request 3 of . That one was closed. Close this one too: it needs that one.")
	has(t, "oat", boxes[8], "Stacked on pull request 3 That one has to be closed. Pull request 3 of . was closed. Merge this one only after it was built again without those.")
}

// The list has one entry for the shared pull request, where the record has it. The page takes its own list again, and the
// script fills each box that has an entry.
func TestSharedRuntimeInTheList(t *testing.T) {
	r := sharedKiln(t)
	doc := drawn(t, r)
	l := listOf(t, doc)
	var got []string
	for _, p := range l.Projects {
		for _, e := range p.Requests {
			got = append(got, p.Dir+" "+e.Unit+" "+e.Name)
		}
	}
	units := 0
	for _, p := range r.Projects {
		units += len(p.Units)
	}
	if kiln := slices.DeleteFunc(slices.Clone(got), func(s string) bool { return !strings.Contains(s, "runtime:kiln Pull") }); len(got) != units || len(kiln) != 1 || kiln[0] != ". runtime:kiln Pull request 3 of ., also for bakery" {
		t.Errorf("the list has %q", got)
	}
	page := changedList(t, doc, func(l []plan.Request) {
		for i := range l {
			if l[i].Unit == "runtime:kiln" {
				l[i].State, l[i].URL, l[i].Tests = plan.WorkMerged, mergedOne, plan.TestsPassed
			}
		}
	})
	again, err := ReadList([]byte(page))
	if err != nil {
		t.Fatal(err)
	}
	if err := WriteAgain(&bytes.Buffer{}, r, *again); err != nil {
		t.Error(err)
	}
	seen := readByScript(t, page)
	if seen.Alarm != "" || !strings.Contains(seen.Boxes[2].Head, "PR #123 merged") || !strings.Contains(seen.Boxes[6].Head, "See its state at .") || strings.Contains(seen.Boxes[6].Head, "planned") {
		t.Errorf("the page shows %+v", seen)
	}
}

// Another target in the same file is its own pull request, on top of the lower one.
func TestTwoTargetsOnThePage(t *testing.T) {
	doc := drawn(t, made(t, potter("11"), baker("9")))
	got := boxesOf(t, doc)
	has(t, "the higher one", got[2], "Pull request 3 of 4 |", "Stacked on pull request 3 of bakery", "Kiln 7 → 11")
	has(t, "the lower one", got[6], "Pull request 3 of 5 |", "Stacked on pull request 2 |", "Kiln 7 → 9")
	has(t, "the first part", plain(part(t, doc, "p1-path")), "deploy/base.image also states the Kiln version of bakery, which goes to Kiln 9 first. "+
		"Both change the same line, so this pull request is stacked on that one. This also changes the Kiln version of bakery, which deploy/base.image states too.",
		"Close without merging: if pull request 3 of bakery is merged, you stay on Kiln 9. If not, you stay on Kiln 7. Close pull request 4 too")
	has(t, "the second part", plain(part(t, doc, "p2-path")), "Close pull request 5 too: rye needs the new version. 1 of the plan's 3 fixes is missing. What is stacked on a closed one must be built again without it, before you merge it.")
	has(t, "the second part", plain(part(t, doc, "p2-path")), "It comes early, so problems with the new version show first. This also changes the Kiln version of ., which deploy/base.image states too.",
		"Close without merging: you stay on Kiln 7. Close pull request 5 too")
	has(t, "the card of the second part", plain(part(t, doc, "p2")), "The Kiln version changes here too when pull request 3 of . is merged.")
	lacks(t, "the page", plain(doc), "also for")
}

// Three directories are named in the head of each that comes after another one, and their two sharers in the step.
func TestThreeDirectoriesOnOneFile(t *testing.T) {
	doc := drawn(t, made(t, potter("9"), baker("9"), cooper("9")))
	const states = " deploy/base.image states the Kiln version of ., bakery and cellar, and the tests of each must pass when it changes."
	for id, want := range map[string][]string{
		"p1-path": {"deploy/base.image also states the Kiln version of bakery and cellar, so they share this pull request."},
		"p2-path": {"All of these come after pull request 2 of .:" + states, "deploy/base.image also states the Kiln version of . and cellar, so they share this pull request."},
		"p3-path": {"All of these come after pull request 2 of bakery:" + states, "deploy/base.image also states the Kiln version of . and bakery, so they share this pull request."},
	} {
		has(t, id, plain(part(t, doc, id)), append(want, "Close without merging: you stay on Kiln 7. Close")...)
	}
	lacks(t, "the page", plain(doc), "both parts", "the tests of both", "This also changes")
}

// Three directories with three targets. Closing the highest one leaves what is merged of the lower ones, before the work and
// after it.
func TestWhatClosingTheHigherTargetLeaves(t *testing.T) {
	r := made(t, potter("9"), baker("11"), cooper("13"))
	const first, second = "pull request 3 of .", "pull request 3 of bakery"
	const both = "if " + second + " is merged, you stay on Kiln 11. If not, and " + first + " is merged, you stay on Kiln 9. If not, you stay on Kiln 7."
	for name, c := range map[string]struct{ lower, middle, want string }{
		"both to decide":      {plan.WorkReady, plan.WorkOpen, both},
		"the lower is merged": {plan.WorkMerged, plan.WorkReady, "if " + second + " is merged, you stay on Kiln 11. If not, you stay on Kiln 9."},
		"both are merged":     {plan.WorkMerged, plan.WorkMerged, "you stay on Kiln 11."},
		"one was closed":      {plan.WorkMerged, plan.WorkClosed, "you stay on Kiln 9."},
		"one was not made":    {plan.WorkReady, plan.WorkNotMade, "if " + first + " is merged, you stay on Kiln 9. If not, you stay on Kiln 7."},
		"none is there":       {plan.WorkNotMade, plan.WorkClosed, "you stay on Kiln 7."},
	} {
		doc := drawnWork(t, r, workOf(r, func(p plan.Project, u plan.Unit) *plan.Request {
			if u.Kind == plan.UnitRuntime && p.Dir != "cellar" {
				return became(map[string]string{".": c.lower, "bakery": c.middle}[p.Dir])
			}
			return became(plan.WorkReady)
		}))
		has(t, name, plain(part(t, doc, "p3-path")), "Close without merging: "+c.want+" Close")
	}
	doc := drawn(t, r)
	has(t, "before the work", plain(part(t, doc, "p3-path")), "Close without merging: "+both+" Close", "This also changes the Kiln version of . and bakery, which deploy/base.image states too.")
	has(t, "the lowest one", plain(part(t, doc, "p1-path")), "This also changes the Kiln version of bakery and cellar, which deploy/base.image states too.")
}

// A card that leaves the runtime as it is says that it changes here too when another directory merges its upgrade.
func TestTheRuntimeChangesHereToo(t *testing.T) {
	cardsOf := func(doc, id string) []string {
		return strings.Split(plain(strings.ReplaceAll(part(t, doc, id), "<section", "<p>CARD</p><section")), "CARD")[1:]
	}
	const too = "changes here too"
	forge := smithy("9")
	forge.Dir = "."
	r := made(t, forge, baker("9"), cooper("11"))
	for name, doc := range map[string]string{"a plan": drawn(t, r), "the work": drawnWork(t, r, workOf(r, but(plan.WorkReady, nil)))} {
		const higher = "The Kiln version changes here too when pull request 2 of cellar is merged."
		options, phases := cardsOf(doc, "p1"), cardsOf(doc, "p2")
		if len(options) != 2 || len(phases) != 2 {
			t.Fatalf("%s: %d and %d cards", name, len(options), len(phases))
		}
		has(t, name+", Option A", options[0], "Runtime No change needed. The Kiln version changes here too when Option B, 1 of 3 is merged for bakery. "+higher)
		has(t, name+", Option B", options[1], higher)
		has(t, name+", Phase 1", phases[0], "The Kiln version changes here too when Option B, 1 of 3 of . is merged. "+higher)
		if strings.Count(options[1], too) != 1 || strings.Contains(phases[1], too) {
			t.Errorf("%s: a card names an upgrade that it has: %q, %q", name, options[1], phases[1])
		}
		lacks(t, name+", the highest one", cardsOf(doc, "p3")[0], too)
	}
	// One that was closed or not made changes nothing.
	gone := drawnWork(t, r, workOf(r, but(plan.WorkReady, map[string]string{"runtime:kiln": plan.WorkClosed})))
	lacks(t, "after both were closed", plain(gone), too)
	// One that only this directory wants is its own decision.
	own := cardsOf(drawn(t, made(t, forge, cooper("11"))), "p1")
	if has(t, "a runtime of its own", own[0], "The Kiln version changes here too when pull request 2 of cellar is merged."); strings.Count(own[0], too) != 1 {
		t.Errorf("Option A names the upgrade of Option B: %q", own[0])
	}
	// Two other directories have a file of their own. It changes nothing here, and this one nothing there.
	pair := []plan.ProjectInput{cooper("9"), cooper("11")}
	for i := range pair {
		pair[i].Dir, pair[i].Runtimes[0].StatedFile = fmt.Sprintf("store-%d", i), "deploy/other.image"
	}
	two := drawn(t, made(t, forge, baker("9"), pair[0], pair[1]))
	for id, others := range map[string]string{"p1": "store-", "p2": "store-", "p3": "bakery", "p4": "bakery"} {
		lacks(t, "with two files, "+id, plain(part(t, two, id+"-path")), others)
		lacks(t, "the cards with two files, "+id, strings.Join(cardsOf(two, id), " "), others)
	}
}

// TestMergeListAcrossDirectories reads the lists of a fork whose pull requests stand on those of other directories, in each order
// of three directories and with many states: each list has the undecided ones below its members, each one after those that it
// stands on, and one of another directory with its name.
func TestMergeListAcrossDirectories(t *testing.T) {
	type at struct {
		dir, unit string
	}
	d := dice{rand.New(rand.NewPCG(3, 9)), "kiln"}
	elsewhere, checked := 0, 0
	forge := smithy("9")
	forge.Dir = "."
	r := made(t, forge, baker("9"))
	chosen := look(t, sectionOf(t, drawnWork(t, r, workOf(r, but(plan.WorkReady, nil))), 0), "b").lines
	if line := lineWith(chosen, "Review and merge"); line != "Review and merge, in this order: #301 #302 #308 of bakery #309 of bakery #305 #306 #307" {
		t.Errorf("the list of Option B is %q", line)
	}
	for _, order := range [][]plan.ProjectInput{
		{smithy("9"), baker("9"), cooper("9")}, {baker("9"), smithy("9"), cooper("9")}, {cooper("9"), baker("9"), smithy("9")},
		{smithy("11"), baker("9"), cooper("13")}, {cooper("9"), smithy("9"), baker("8")},
	} {
		for i := range order {
			order[i].Dir = fmt.Sprintf("%d-%s", i+1, order[i].Dir) // the record has them in the order of their directories
		}
		r := made(t, order...)
		mine := slices.IndexFunc(r.Projects, func(p plan.Project) bool { return p.Shape == plan.ShapeFork })
		forge := r.Projects[mine].Dir
		units, parent := map[at]plan.Unit{}, map[at]at{}
		for _, p := range r.Projects {
			for _, u := range p.Units {
				units[at{p.Dir, u.ID}] = u
				if on := p.Dir; u.Parent != "" {
					if u.ParentProject != nil {
						on = u.ParentProject.Dir
					}
					parent[at{p.Dir, u.ID}] = at{on, u.Parent}
				}
			}
		}
		for range 40 {
			work := workOf(r, func(p plan.Project, u plan.Unit) *plan.Request {
				if p.Dir == forge {
					return became(pick(d, plan.WorkReady, plan.WorkReady, plan.WorkReady, plan.WorkMerged, plan.WorkClosed))
				}
				return became(pick(d, plan.WorkReady, plan.WorkReady, plan.WorkOpen, plan.WorkMerged, plan.WorkClosed))
			})
			named, state := map[string]at{}, map[at]string{}
			for _, p := range work.Projects {
				for _, e := range p.Requests {
					named[fmt.Sprintf("#%d", e.Number)], state[at{p.Dir, e.Unit}] = at{p.Dir, e.Unit}, e.State
				}
			}
			undecided := func(a at) bool { return state[a] == plan.WorkReady || state[a] == plan.WorkOpen }
			doc := sectionOf(t, drawnWork(t, r, work), mine)
			if !strings.Contains(doc, "<fieldset") {
				continue // another directory still works on the shared one
			}
			for class, option := range map[string]string{"a": plan.PlaceOptionA, "b": plan.PlaceOptionB} {
				lines := look(t, doc[strings.Index(doc, "<fieldset"):strings.Index(doc, "</fieldset>")]+"</fieldset>", class).lines
				review, check := lineWith(lines, "Review and merge, in this order:"), lineWith(lines, "Check first")
				got := map[at]bool{}
				for _, line := range []string{review, check} {
					for _, item := range strings.Split(line, " #")[1:] {
						number, of, other := strings.Cut(item, " of ")
						a := named["#"+number]
						shared := slices.ContainsFunc(units[a].SharedWith, func(n plan.ProjectName) bool { return n.Dir == forge })
						if want := a.dir != forge && !shared; other != want || other && of != a.dir {
							t.Errorf("%q is about %v", item, a)
						}
						if other {
							elsewhere++
						}
						for on, found := parent[a]; found; on, found = parent[on] {
							if undecided(on) && !got[on] {
								t.Errorf("%v stands before %v, on which it stands: %q, %q", a, on, review, check)
							}
							if state[on] == plan.WorkClosed && line == review {
								t.Errorf("%v stands on %v, which was closed: %q", a, on, review)
							}
						}
						got[a] = true
					}
				}
				checked += len(numbersIn(check))
				want := map[at]bool{}
				for a, u := range units {
					sees := a.dir == forge && (u.Place == plan.PlaceCommon || u.Place == option) ||
						option == plan.PlaceOptionB && slices.ContainsFunc(u.SharedWith, func(n plan.ProjectName) bool { return n.Dir == forge })
					if !sees || state[a] != plan.WorkReady {
						continue
					}
					for on, found := a, true; found; on, found = parent[on] {
						if undecided(on) {
							want[on] = true
						}
					}
				}
				if len(got) != len(want) {
					t.Errorf("the lists have %v, want %v", got, want)
				}
			}
		}
	}
	if elsewhere < 100 || checked < 50 {
		t.Errorf("only %d of another directory, and %d to check first", elsewhere, checked)
	}
}

// Three directories had an upgrade each, and share it now. The one that is ready shows in each of them, and the page says of the
// others that their change is there.
func TestTheLivingUpgradeShowsWhenSharingBegins(t *testing.T) {
	var apart []plan.ProjectInput
	for _, in := range []plan.ProjectInput{potter("9"), baker("9"), cooper("9")} {
		in.Runtimes[0].StatedFile = "" // a plan that does not say the file
		apart = append(apart, in)
	}
	old, now := made(t, apart...), made(t, potter("9"), baker("9"), cooper("9"))
	work := workOf(old, func(p plan.Project, u plan.Unit) *plan.Request {
		if u.Kind != plan.UnitRuntime {
			return nil
		}
		return became(map[string]string{".": plan.WorkClosed, "bakery": plan.WorkNotMade, "cellar": plan.WorkReady}[p.Dir])
	})
	for i := range work.Projects {
		for j := range work.Projects[i].Requests {
			work.Projects[i].Requests[j].Title = "Kiln 7 to 9"
		}
	}
	work.Projects = plan.Carry(old, work, now)
	doc := drawnWork(t, now, work)
	shown := 0
	for _, box := range boxesOf(t, doc) {
		if strings.Contains(box, "also for bakery and cellar") {
			shown++
			has(t, "a box of the shared one", box, "PR #303", "ready for your decision", "tests passed")
		}
	}
	const why = "The plan below has another pull request in its place."
	if text := plain(doc); shown != 3 || strings.Count(text, why) != 2 {
		t.Errorf("%d boxes, and the reason stands %d times", shown, strings.Count(text, why))
	}
	lacks(t, "the page", plain(doc), "other changes in its place", "Nothing left to decide")
}

// An option that is not chosen leaves the shared runtime open, because another directory can want it.
func TestSharedRuntimeStaysWhenItsOptionIsNotChosen(t *testing.T) {
	r := made(t, smithy("9"), potter("9"))
	if r.Projects[1].Shape != plan.ShapeFork {
		t.Fatalf("the plan is %s", r.Projects[1].Shape)
	}
	doc := drawnWork(t, r, workOf(r, but(plan.WorkReady, nil)))
	kiln, rest := 0, 0
	for _, b := range look(t, doc, "a").boxes {
		tags := strings.Join(b.tags, ", ")
		switch {
		case strings.Contains(b.name, "also for"):
			kiln++
			lacks(t, b.name, tags, "close this one")
		case strings.Contains(tags, "close this one"):
			rest++
		}
	}
	one, lists := entryOf(workOf(r, but(plan.WorkReady, nil)), 0, "runtime:kiln"), 0
	for _, line := range look(t, doc, "a").lines {
		if strings.Contains(line, "Close") || strings.Contains(line, "close") {
			lacks(t, "what to close", line, fmt.Sprintf("#%d", one.Number))
		}
		if strings.Contains(line, "Close without merging: #") {
			lists++
		}
	}
	if lists != 1 {
		t.Errorf("%d lists of what to close", lists)
	}
	if kiln != 2 || rest == 0 {
		t.Errorf("%d boxes of the shared one, and %d others to close", kiln, rest)
	}
}

// Two projects in one directory are told apart by their ecosystem.
func TestSharedRuntimeInOneDirectory(t *testing.T) {
	second := baker("9")
	second.Dir = "."
	got := boxesOf(t, drawn(t, made(t, potter("9"), second)))
	has(t, "the shared one", got[2], "Pull request 3 of . (clay), also for . (grain)")
}

// Projects whose files are not known share nothing, and their page says nothing of another part.
func TestNoSharedRuntimeWithoutAFile(t *testing.T) {
	first, second := potter("9"), baker("9")
	first.Runtimes[0].StatedFile, second.Runtimes[0].StatedFile = "", ""
	doc := plain(drawn(t, made(t, first, second)))
	lacks(t, "the page", doc, "also for", "come after", "also states", "See its state")
	has(t, "the page", doc, "2 parts of this page raise it. Whether that is one change is not in the saved data.")
}

var orderForm = regexp.MustCompile(`<p class="order" id="([^"]+)">(.*?)</p>`)

// TestSharedRuntimeInRandomPages counts again, from the record alone, what the page of projects on one file says: one entry
// for each planned pull request, one box more for each project that shares it, and a label that looks at the real one below.
func TestSharedRuntimeInRandomPages(t *testing.T) {
	shared, across, closedAcross := 0, 0, 0
	for number := range uint64(300) {
		d := dice{rand.New(rand.NewPCG(number, 33)), "kiln"}
		var projects []plan.ProjectInput
		for i := range 2 + d.IntN(2) {
			in := d.project(fmt.Sprintf("loom-%d", i))
			in.Ecosystem = pick(d, "clay", "grain")
			for j := range in.Runtimes {
				r := &in.Runtimes[j]
				if r.StatedFile = pick(d, kilnFile, kilnFile, kilnFile, ""); r.TargetLine != "" && r.Change == plan.ChangeRaise {
					r.TargetLine = pick(d, "9", "9", "11")
				}
			}
			projects = append(projects, in)
		}
		r, err := plan.Build(plan.Input{Projects: projects, Identity: plan.Identity{Target: "clay-shop"}})
		if err != nil {
			t.Fatal(err)
		}
		type unit struct {
			project plan.ProjectName
			id      string
		}
		units, state, boxes := map[unit]plan.Unit{}, map[unit]string{}, 0
		for _, p := range r.Projects {
			for _, u := range p.Units {
				units[unit{plan.ProjectName{Dir: p.Dir, Ecosystem: p.Ecosystem}, u.ID}] = u
				boxes += 1 + len(u.SharedWith)
				shared += len(u.SharedWith)
			}
		}
		if len(units) == 0 {
			continue
		}
		w := d.work(r, d.one(2))
		for _, p := range w.Projects {
			for _, e := range p.Requests {
				state[unit{plan.ProjectName{Dir: p.Dir, Ecosystem: p.Ecosystem}, e.Unit}] = e.State
			}
		}
		doc := drawnWork(t, r, w)
		labels := map[string]string{}
		for _, at := range orderForm.FindAllStringSubmatch(doc, -1) {
			labels[at[1]] = plain(at[2])
		}
		places := placeForm.FindAllStringSubmatch(doc, -1)
		if len(places) != len(units) || len(labels) != boxes || strings.Count(doc, `class="request"`) != boxes {
			t.Fatalf("record %d: %d entries for %d pull requests, and %d boxes, want %d", number, len(places), len(units), len(labels), boxes)
		}
		for _, link := range hrefForm.FindAllStringSubmatch(doc, -1) {
			if id, local := strings.CutPrefix(link[1], "#"); local && strings.Count(doc, ` id="`+id+`"`) != 1 {
				t.Errorf("record %d: a link leads to %q", number, id)
			}
		}
		for _, place := range places {
			key := strings.Split(html.UnescapeString(place[2]), "\n")
			at := unit{plan.ProjectName{Dir: key[0], Ecosystem: key[1]}, key[2]}
			label, open, closed := labels[place[1]], state[at] == plan.WorkOpen || state[at] == plan.WorkReady, false
			on, passed, elsewhere := units[at], true, false
			for next := at; on.Parent != ""; {
				if on.ParentProject != nil {
					next.project, elsewhere = *on.ParentProject, true
				}
				next.id, on = on.Parent, units[unit{next.project, on.Parent}]
				closed = closed || state[next] == plan.WorkClosed
				passed = passed && (state[next] == plan.WorkMerged || state[next] == plan.WorkNotMade)
			}
			if elsewhere {
				across++
			}
			independent := units[at].Parent == "" || open && passed
			if strings.HasPrefix(label, "Independent") != independent || strings.Contains(label, "was closed.") != (open && closed) ||
				strings.Contains(label, "Point this one") && !open {
				t.Errorf("record %d: %v is %s: %q", number, at, state[at], label)
			}
			if elsewhere && strings.Contains(label, "was closed.") {
				closedAcross++
			}
		}
	}
	if shared < 25 || across < 200 || closedAcross < 20 {
		t.Errorf("only %d are shared, %d stand on another project and %d of those on a closed one", shared, across, closedAcross)
	}
}
