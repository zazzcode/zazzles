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
		"All of these come after pull request 2 of .: deploy/base.image states the Kiln version of both parts, and the tests of both must pass when it changes.",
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
		"Both change the same line, so this pull request is stacked on that one.")
	has(t, "the second part", plain(part(t, doc, "p2-path")), "Close pull request 5 too: rye needs the new version. 1 of the plan's 3 fixes is missing. What is stacked on a closed one must be built again without it, before you merge it.")
	lacks(t, "the page", plain(doc), "also for")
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
