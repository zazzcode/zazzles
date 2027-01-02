package planpage

import (
	"bytes"
	"slices"
	"strings"
	"testing"

	plan "github.com/zazzcode/zazzles/internal/remediationplan"
)

// ofBefore is an entry of a pull request that the plan does not have.
func ofBefore(title, state, reason string, number int) plan.Earlier {
	e := plan.Earlier{Request: plan.Request{Unit: "gone", Title: title, State: state, URL: plan.NoAddress, Tests: plan.TestsNotRun, Note: "Held by the baker."}, Reason: reason, Does: strings.Repeat("a", 64)}
	if e.Made() {
		e.Number, e.URL = number, "https://git.example/bakery/pull/"+strings.Repeat("1", number)
	}
	return e
}

// The page after the work lists what became of the pull requests of earlier plans, each with its state and the reason. A
// project that the plan does not have has them too.
func TestEarlierOnThePage(t *testing.T) {
	r, w := worked(t, "juice-shop")
	before := drawnWork(t, r, w)
	w.Projects[0].Earlier = []plan.Earlier{ofBefore("Upgrade of glaze", plan.WorkOpen, plan.EarlierReplaced, 1), ofBefore("Upgrade of salt", plan.WorkMerged, plan.EarlierDone, 2),
		ofBefore("Upgrade of rye", plan.WorkNotMade, plan.EarlierNotNeeded, 0), ofBefore("Upgrade of oats", plan.WorkPlanned, plan.EarlierNotNeeded, 0)}
	w.Projects = append(w.Projects, plan.WorkProject{Dir: "cellar", Ecosystem: "bread", Requests: []plan.Request{}, Earlier: []plan.Earlier{ofBefore("Upgrade of ice", plan.WorkReady, plan.EarlierNoOrder, 3)}})
	w.Projects[1].Earlier = nil
	last := &w.Projects[len(w.Projects)-1].Earlier[0]
	last.Tests = plan.TestsPassed
	doc := drawnWork(t, r, w)
	text := plain(part(t, doc, "earlier"))
	is(t, "the list", text, "Work on these began before the plan below was made. Audit closes and changes none of them. Closing one is your decision. "+
		"Upgrade of glaze PR #1 open tests not run Root directory (npm) The plan below has other changes in its place. Held by the baker. "+
		"Upgrade of salt PR #2 merged tests not run Root directory (npm) Its work ended with an earlier plan. If the plan below asks for the same, it is needed again. Held by the baker. "+
		"Upgrade of rye not made Root directory (npm) The plan below does not need it. Held by the baker. "+
		"Upgrade of oats planned Root directory (npm) The plan below does not need it. Held by the baker. "+
		"Upgrade of ice PR #3 ready for your decision tests passed cellar directory (bread) Audit has no order for this project now, so whether it is still needed is not known. Held by the baker.")
	has(t, "the list", doc, `href="https://git.example/bakery/pull/111">PR #3</a>`)

	// Nothing else of the page changes, and the script finds no mistake.
	from, to := strings.Index(doc, `<h2 id="earlier">`), 0
	to = from + strings.Index(doc[from:], "</ul>\n") + len("</ul>\n")
	if rest := doc[:from] + doc[to:]; withList(t, rest, "") != withList(t, before, "") {
		t.Error("another part of the page changed with the list")
	}
	if seen := readByScript(t, doc); seen.Alarm != "" {
		t.Error(seen.Alarm)
	}

	// The list at the beginning has them, and a page that is drawn again from it keeps them.
	list, err := ReadList([]byte(doc))
	if err != nil {
		t.Fatal(err)
	}
	var again bytes.Buffer
	if err := WriteAgain(&again, r, *list); err != nil || plain(part(t, again.String(), "earlier")) != text {
		t.Errorf("the page that is drawn again has another list: %v", err)
	}

	// Somebody wrote a new entry for the open one. Then only its box shows it.
	old := &w.Projects[0].Earlier[0]
	old.Number, old.URL = w.Projects[0].Requests[0].PR(), w.Projects[0].Requests[0].URL
	if text := plain(part(t, drawnWork(t, r, w), "earlier")); strings.Contains(text, "glaze") || !strings.Contains(text, "salt") {
		t.Errorf("with a new entry the list is %s", text)
	}
}

// A plan without a pull request shows what is left of the work on the one before it.
func TestEarlierWithoutAPlan(t *testing.T) {
	r := emptyProject(t, plan.NoPlanNothingAffected)
	w := plan.Work{Schema: plan.WorkSchema, ReadAt: "2026-12-29T10:59:00Z", Projects: []plan.WorkProject{{Dir: r.Projects[0].Dir, Ecosystem: r.Projects[0].Ecosystem, Requests: []plan.Request{},
		Earlier: []plan.Earlier{ofBefore("Upgrade of glaze", plan.WorkOpen, plan.EarlierNotNeeded, 1)}}}}
	doc := drawnWork(t, r, w)
	has(t, "a clean project", plain(doc), "The states were read on 2026-12-29 10:59 UTC", "Upgrade of glaze PR #1 open", reasonsWithoutPlan[plan.NoPlanNothingAffected])
	lacks(t, "a clean project", plain(doc), "no pull request exists yet", "was not made", "pull requests of this plan", "still works on this plan")
	if seen := readByScript(t, doc); seen.Alarm != "" {
		t.Error(seen.Alarm)
	}
}

// What the file says of an earlier pull request is text.
func TestEarlierHostileText(t *testing.T) {
	const attack = "\"'><script>alert(1)</script><img src=x onerror=alert(1)>{{.}}\u202e\u3164\x01b\x01"
	r, w := worked(t, "juice-shop")
	e := ofBefore(attack, plan.WorkOpen, plan.EarlierReplaced, 1)
	e.Note = strings.ReplaceAll(attack, "\x01", "")
	w.Projects = append(w.Projects, plan.WorkProject{Dir: attack, Ecosystem: attack, Requests: []plan.Request{}, Earlier: []plan.Earlier{e}})
	doc := drawnWork(t, r, w)
	inert(t, "an earlier entry", doc)
	lacks(t, "an earlier entry", doc, "<img", "\u202e", "\u3164", "ZgotmplZ", "\x01")
	lacks(t, "an earlier entry", shown(doc), "<script")
}

// Each title is the one of the page of the old plan.
func TestTitled(t *testing.T) {
	r, w := worked(t, "juice-shop")
	list, err := ReadList([]byte(drawnWork(t, r, w)))
	if err != nil {
		t.Fatal(err)
	}
	named, err := Titled(r, w)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for i, p := range named.Projects {
		for j, request := range p.Requests {
			for _, of := range list.Projects[i].Requests {
				if of.Unit == request.Unit && of.Title == request.Title && of.Title != "" {
					n++
				}
			}
			if w.Projects[i].Requests[j].Title != "" {
				t.Error("the work that was given got a title")
			}
		}
	}
	if all := len(named.Projects[0].Requests) + len(named.Projects[1].Requests); n != all || n == 0 {
		t.Errorf("%d of %d entries have the title of the page", n, all)
	}
	// The page of a damaged plan has none for a unit without steps.
	at := slices.IndexFunc(r.Projects[0].Units, func(u plan.Unit) bool { return u.Kind == plan.UnitSteps })
	r.Projects[0].Units[at].Steps = nil
	w.Projects[0].Requests = []plan.Request{{Unit: r.Projects[0].Units[at].ID}}
	if named, err = Titled(r, w); err != nil || named.Projects[0].Requests[0].Title != r.Projects[0].Units[at].ID {
		t.Errorf("without steps the title is %+v, %v", named.Projects[0].Requests, err)
	}
}
