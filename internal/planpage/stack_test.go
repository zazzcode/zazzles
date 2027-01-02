package planpage

import (
	"fmt"
	"go/ast"
	"math/rand/v2"
	"regexp"
	"slices"
	"strings"
	"testing"

	plan "github.com/zazzcode/zazzles/internal/remediationplan"
)

// These tests read the labels of a page: on what each pull request stands, and why.

var labelForm = regexp.MustCompile(`<p class="order" id="([^"]+)"><b class="(ind|st)">(.*?)</b>`)

type readLabel struct{ id, class, text, link string }

// labelsOf reads the labels of a part, in the order of the page.
func labelsOf(t *testing.T, doc, id string) []readLabel {
	t.Helper()
	var out []readLabel
	for _, m := range labelForm.FindAllStringSubmatch(part(t, doc, id+"-path"), -1) {
		l := readLabel{id: m[1], class: m[2], text: plain(m[3])}
		if href := hrefForm.FindStringSubmatch(m[3]); href != nil {
			l.link = strings.TrimPrefix(href[1], "#")
		}
		out = append(out, l)
	}
	return out
}

// called gives a step another ID, and it keeps its package.
func called(id string) func(*plan.Step) {
	return func(s *plan.Step) { s.ID = id }
}

// notOrdering leaves open whether a step needs others.
func notOrdering(ids ...string) func(*plan.Step) {
	return func(s *plan.Step) { s.OrderUnknown = ids }
}

// unsureRecords are plans made at random in which it is not known whether some steps need each other.
func unsureRecords(t *testing.T) []plan.Record {
	t.Helper()
	var out []plan.Record
	for i := range 150 {
		d := dice{rand.New(rand.NewPCG(uint64(i), 31)), ""}
		in := d.project("loom")
		for _, steps := range [][]plan.Step{in.Plan.Steps, optionSteps(in)} {
			for j := range steps {
				if other := steps[d.IntN(len(steps))]; d.one(2) && other.ID != steps[j].ID && ordinaryStep(steps[j]) && ordinaryStep(other) {
					steps[j].OrderUnknown = []string{other.ID}
				}
			}
		}
		r, err := plan.Build(plan.Input{Projects: []plan.ProjectInput{in}, Identity: plan.Identity{Target: "clay-shop", Build: plan.ToolBuild{AuditVersion: "0.0.1"}}})
		if err != nil {
			t.Fatal(err)
		}
		if r.Projects[0].NoPlan == nil {
			out = append(out, r)
		}
	}
	return out
}

func optionSteps(in plan.ProjectInput) []plan.Step {
	if in.OptionA == nil {
		return nil
	}
	return in.OptionA.Steps
}

// TestEachBoxHasOneLabel: a label follows from the parent alone, only the tests are independent, and no pull request stands
// on a later one of the page. So the numbers of the page are an order to merge in.
func TestEachBoxHasOneLabel(t *testing.T) {
	pages := slices.Clone(allPages(t))
	unsure := 0
	for i, r := range unsureRecords(t) {
		doc := drawn(t, r)
		pages = append(pages, drawnPage{fmt.Sprintf("unsure-%03d", i), doc, r})
		if difference := differenceOf(doc, r); difference != "" {
			t.Errorf("unsure-%03d %s", i, difference)
		}
		unsure += strings.Count(plain(doc), "as a precaution: Audit does not know whether")
	}
	if unsure < 20 {
		t.Errorf("only %d precautions were read", unsure)
	}
	for _, at := range pages {
		for i, p := range at.record.Projects {
			if p.NoPlan != nil {
				continue
			}
			labels := labelsOf(t, at.doc, fmt.Sprintf("p%d", i+1))
			if len(labels) != len(p.Units) {
				t.Fatalf("%s: %d labels for %d pull requests", at.name, len(labels), len(p.Units))
			}
			// The page has the units in the order of the record, so a label belongs to the unit at its place.
			seen := map[string]string{}
			for j, u := range p.Units {
				l := labels[j]
				if u.Parent == "" {
					if u.Kind != plan.UnitTests || l.class != "ind" || l.text != "Independent" || l.link != "" {
						t.Errorf("%s: %s has the label %+v", at.name, u.ID, l)
					}
				} else if l.class != "st" || !strings.HasPrefix(l.text, "Stacked on ") || seen[u.Parent] == "" || l.link != seen[u.Parent] {
					t.Errorf("%s: %s stands on %s and has the label %+v", at.name, u.ID, u.Parent, l)
				}
				seen[u.ID] = l.id
			}
		}
	}
}

// TestEachStackHasItsReason has a plan for each reason.
func TestEachStackHasItsReason(t *testing.T) {
	const alone = " Nothing is stacked on them, so you can close each one alone."
	for _, c := range []struct {
		name  string
		steps []plan.Step
		want  string
	}{
		{"a choice", []plan.Step{madeStep("rope"), madeStep("mast", leaves), madeStep("keel", leaves)},
			"2 major upgrades, one pull request each 2 of the plan's 3 fixes. Stacked by choice of the plan: each is tested together with the updates below it." + alone},
		{"a choice without updates", []plan.Step{madeStep("mast", leaves), madeStep("keel", leaves)},
			"2 major upgrades, one pull request each All of the plan's 2 fixes. Stacked by choice of the plan: the tests of the application come first." + alone},
		{"a need of the runtime", []plan.Step{madeStep("rope"), madeStep("mast", leaves, waits), madeStep("keel", leaves)},
			"2 major upgrades, one pull request each 2 of the plan's 3 fixes. mast is stacked on the Kiln upgrade, because it needs the new version. The other one is stacked on the updates by choice of the plan." + alone},
		{"a need of another one", []plan.Step{madeStep("rope"), madeStep("mast", leaves), madeStep("sail", forced, needing("mast"))},
			"1 forced version 1 of the plan's 3 fixes. sail is stacked on mast, because it needs that one. Nothing is stacked on it, so you can close it alone."},
		{"a precaution", []plan.Step{madeStep("rope"), madeStep("mast", leaves), madeStep("keel", leaves, notOrdering("mast"))},
			"keel is stacked on mast as a precaution: Audit does not know whether it needs that one. The other one is stacked on the updates by choice of the plan. Pull request 4 is stacked on pull request 3. Nothing is stacked on the other one, so you can close it alone."},
		{"one line for a third one", []plan.Step{madeStep("rope"), madeStep("mast", leaves), madeStep("keel", leaves), madeStep("sail", forced, needing("mast", "keel"))},
			"keel is stacked on mast by choice of the plan, so that a later pull request can stand on both."},
		{"upgrades that are linked", []plan.Step{madeStep("rope"), madeStep("mast", leaves, needing("keel")), madeStep("keel", leaves)},
			"2 major upgrades 2 of the plan's 3 fixes. keel and mast are linked, so they share one pull request. Stacked by choice of the plan: it is tested together with the updates below it."},
		{"a forced version of a package that is upgraded", []plan.Step{madeStep("rope"), madeStep("mast", leaves), madeStep("mast", forced, called("mast-inside"), needing("mast"))},
			"1 forced version 1 of the plan's 3 fixes. mast is stacked on the other change of mast, because it needs that one. Nothing is stacked on it, so you can close it alone."},
	} {
		in := madeProject("yard", c.steps...)
		if slices.ContainsFunc(c.steps, func(s plan.Step) bool { return s.Runtime.Runtime != "" }) {
			in.Runtimes = []plan.Runtime{kiln()}
		}
		has(t, c.name, plain(part(t, drawn(t, made(t, in)), "p1-path")), c.want)
	}
}

// TestLabelsAfterTheWork has the cases of a pull request that is still open: what is below it is open, merged in part,
// merged or gone. One that is decided keeps the label of the plan. The words above the path say the same as the boxes: one
// that must be built again is never called ready to merge.
func TestLabelsAfterTheWork(t *testing.T) {
	r := made(t, madeProject("yard", madeStep("rope"), madeStep("mast", leaves), madeStep("keel", leaves)))
	units := r.Projects[0].Units // tests, the update, and two major upgrades on it
	const (
		point = " below it is merged. Point this one at the main branch and bring it up to date, if your host did not do it."
		again = " Merge this one only after it was built again without that one."
		built = " What is stacked on a closed one must be built again without it, before you merge it."
		after = " in any order, each after the one that it names. What"
		head  = "stacked pull requests."
	)
	for name, c := range map[string]struct {
		tests, update, major string
		says, head           string
	}{
		"below is open":               {plan.WorkReady, plan.WorkOpen, plan.WorkReady, "Stacked on pull request 2", " Merge pull requests 1 and 2 first, in this order. Then merge the others" + after},
		"below is not begun":          {plan.WorkMerged, "", plan.WorkReady, "Stacked on pull request 2", " Merge pull request 2 first. Then merge the others" + after},
		"merged out of order":         {plan.WorkReady, plan.WorkMerged, plan.WorkOpen, "Stacked on pull request 1 Pull request 2" + point, " Merge pull request 1 first. Then merge the others" + after},
		"all below is merged":         {plan.WorkMerged, plan.WorkMerged, plan.WorkReady, "Independent Pull request 2" + point, " Now merge the others" + after},
		"below was closed":            {plan.WorkMerged, plan.WorkClosed, plan.WorkReady, "Stacked on pull request 2 That one was closed." + again, " Pull request 2 was closed." + built + " Then merge the others" + after},
		"below was not made":          {plan.WorkMerged, plan.WorkNotMade, plan.WorkOpen, "Independent Pull request 2 below it was not made. Pull request 1" + point, " Now merge the others" + after},
		"only one below was not made": {plan.WorkReady, plan.WorkNotMade, plan.WorkReady, "Stacked on pull request 1 Pull request 2 below it was not made.", " Merge pull request 1 first. Then merge the others" + after},
		"merged itself":               {plan.WorkMerged, plan.WorkMerged, plan.WorkMerged, "Stacked on pull request 2", " What"},
		"closed itself":               {plan.WorkMerged, plan.WorkMerged, plan.WorkClosed, "Stacked on pull request 2", " What"},
		"nothing waits for it":        {plan.WorkMerged, plan.WorkClosed, plan.WorkClosed, "Stacked on pull request 2", " What"},
		"a gap further down":          {plan.WorkClosed, plan.WorkMerged, plan.WorkReady, "Stacked on pull request 1 Pull request 2" + point + " Pull request 1 was closed." + again, " Pull request 1 was closed." + built + " Then merge the others" + after},
		"two levels above one":        {plan.WorkClosed, plan.WorkReady, plan.WorkReady, "Stacked on pull request 2 Pull request 1 was closed." + again, " Pull request 1 was closed." + built + " Merge pull request 2 first. Then merge the others" + after},
		"two in a row were closed":    {plan.WorkClosed, plan.WorkClosed, plan.WorkReady, "Stacked on pull request 2 That one was closed. Pull request 1 was closed. Merge this one only after it was built again without those.", " Pull request 1 was closed. Pull request 2 was closed." + built + " Then merge the others" + after},
		"the tests are gone":          {plan.WorkNotMade, plan.WorkReady, plan.WorkReady, "Stacked on pull request 2", " Merge pull request 2 first. Then merge the others" + after},
		"above it nothing is begun":   {plan.WorkMerged, plan.WorkClosed, "", "Stacked on pull request 2", " Pull request 2 was closed." + built + " Then merge the others" + after},
		"not begun itself yet":        {plan.WorkMerged, plan.WorkMerged, "", "Stacked on pull request 2", " Now merge the others" + after},
	} {
		doc := drawnWork(t, r, workOf(r, but(c.major, map[string]string{units[0].ID: c.tests, units[1].ID: c.update})))
		for _, b := range look(t, doc, "none").boxes[2:] {
			if b.lines[0] != c.says {
				t.Errorf("%s: %s says %q, want %q", name, b.name, b.lines[0], c.says)
			}
		}
		has(t, name, plain(part(t, doc, "p1-path")), head+c.head)
	}
	// Both are gone, each in its own way: the plan has a line of three below the last one.
	r = made(t, madeProject("yard", madeStep("rope"), madeStep("mast", leaves), madeStep("keel", leaves, notOrdering("mast"))))
	units = r.Projects[0].Units
	doc := drawnWork(t, r, workOf(r, but(plan.WorkReady, map[string]string{units[0].ID: plan.WorkNotMade, units[2].ID: plan.WorkClosed})))
	has(t, "two are gone", plain(part(t, doc, "p1-path")), head+" Pull request 3 was closed."+built+" Merge pull request 2 first. Then merge the other one.")
}

// TestStackedIsExplainedOnce: the first part that has a plan says what the words mean. The page names no host and no tool.
func TestStackedIsExplainedOnce(t *testing.T) {
	const title = "What stacked means"
	host := regexp.MustCompile(`(?i)git ?hub|git ?lab|bitbucket|gitea|azure|gh[ -]stack|graphite`)
	for _, at := range allPages(t) {
		first := slices.IndexFunc(at.record.Projects, func(p plan.Project) bool { return p.NoPlan == nil })
		if n := strings.Count(at.doc, title); n != min(1, first+1) {
			t.Errorf("%s explains it %d times", at.name, n)
		}
		if first >= 0 && !strings.Contains(part(t, at.doc, fmt.Sprintf("p%d-path", first+1)), title) {
			t.Errorf("%s does not explain it in its first plan", at.name)
		}
	}
	if found := host.FindString(regexp.MustCompile(`(?s)/\*.*?\*/`).ReplaceAllString(pageSource, "")); found != "" {
		t.Errorf("the page names %s", found)
	}
	_, files := productFiles(t)
	ast.Inspect(files[catalogFile], func(n ast.Node) bool {
		if _, ok := n.(*ast.ImportSpec); ok {
			return false
		}
		if literal, ok := n.(*ast.BasicLit); ok && host.MatchString(literal.Value) {
			t.Errorf("the catalog names a host: %s", literal.Value)
		}
		return true
	})
}

// TestWhatNeedsAClosedOneIsClosedToo: a pull request that needs one that was closed cannot be built without it. One that was
// not made has no branch, so a pull request above it was built without it, and nothing has to be closed.
// The words above the path, its box and the decision say so together. One that stood there by choice of the plan or as a
// precaution is built again.
func TestWhatNeedsAClosedOneIsClosedToo(t *testing.T) {
	const again = "Merge this one only after it was built again without that one."
	in := madeProject("yard", madeStep("rope"), madeStep("keel", leaves), madeStep("mast", leaves, waits, notOrdering("keel")), madeStep("sail", forced, needing("mast")))
	in.Runtimes = []plan.Runtime{kiln()}
	r := made(t, in)
	units := r.Projects[0].Units // tests, the update, the runtime, keel, mast on it as a precaution, and sail on mast
	if len(units) != 6 || units[3].Parent != units[2].ID || units[4].Parent != units[3].ID || units[5].Parent != units[4].ID {
		t.Fatalf("the plan is another one: %+v", units)
	}
	decision := "Close pull request 5 and pull request 6 too: mast needs the new version. 2 of the plan's 4 fixes are missing. What is stacked on a closed one must be built again without it, before you merge it."
	has(t, "the decision before the work", plain(part(t, drawn(t, r), "p1-path")), decision)
	for name, c := range map[string]struct {
		runtime, keel, mast, sail string // the update and the tests are merged
		head                      string
		boxes                     [3]string // what keel, mast and sail add to their labels
	}{
		"the runtime was closed": {plan.WorkClosed, plan.WorkReady, plan.WorkReady, plan.WorkOpen,
			"Pull request 3 was closed. Close pull request 5 and pull request 6 too: they need that one. What is stacked on a closed one must be built again without it, before you merge it. Then merge the other one. What",
			[3]string{"That one was closed. " + again, "Pull request 3 was closed. Close this one too: it needs that one.", "Pull request 3 was closed. Close this one too: it needs that one."}},
		"the runtime was not made, and the one between is merged": {plan.WorkNotMade, plan.WorkMerged, plan.WorkReady, plan.WorkReady,
			"Now merge the others in any order, each after the one that it names. What",
			[3]string{"", "Independent Pull request 3 below it was not made. The plan says that this one needs it, so read there why. Pull request 4 below it is merged. Point this one at the main branch and bring it up to date, if your host did not do it.", ""}},
		"the upgrade was closed": {plan.WorkMerged, plan.WorkMerged, plan.WorkClosed, plan.WorkReady,
			"Pull request 5 was closed. Close pull request 6 too: it needs that one. What",
			[3]string{"", "", "That one was closed. Close this one too: it needs that one."}},
		"the others are not begun": {plan.WorkClosed, "", "", "",
			"Pull request 3 was closed. Close pull request 5 and pull request 6 too: they need that one. What is stacked on a closed one must be built again without it, before you merge it. Then merge the other one. What", [3]string{}},
		"one is open and one is not begun": {plan.WorkClosed, plan.WorkMerged, plan.WorkOpen, "",
			"Pull request 3 was closed. Close pull request 5 and pull request 6 too: they need that one. What",
			[3]string{"", "That one was closed. Close this one too: it needs that one.", ""}},
	} {
		states := map[string]string{units[0].ID: plan.WorkMerged, units[1].ID: plan.WorkMerged, units[2].ID: c.runtime, units[3].ID: c.keel, units[4].ID: c.mast, units[5].ID: c.sail}
		doc := drawnWork(t, r, workOf(r, but(plan.WorkReady, states)))
		text := plain(part(t, doc, "p1-path"))
		has(t, name, text, "stacked pull requests. "+c.head)
		if c.runtime != plan.WorkNotMade { // one that was not made asks nothing
			has(t, name, text, decision)
		} else {
			lacks(t, name, text, "What is stacked on a closed one", "Close this one too:", "was closed. ")
		}
		for i, b := range look(t, doc, "none").boxes[3:] {
			_, says, _ := strings.Cut(b.lines[0], regexp.MustCompile(`^Stacked on pull request \d`).FindString(b.lines[0]))
			if strings.TrimSpace(says) != c.boxes[i] {
				t.Errorf("%s: %s says %q, want %q", name, b.name, says, c.boxes[i])
			}
		}
	}
}

// TestOneThatHasToBeClosedCountsAsClosed: what stands on it stays, so it is built again without both.
func TestOneThatHasToBeClosedCountsAsClosed(t *testing.T) {
	in := madeProject("yard", madeStep("rope"), madeStep("mast", leaves, waits), madeStep("keel", leaves, notOrdering("mast")))
	in.Runtimes = []plan.Runtime{kiln()}
	r := made(t, in)
	units := r.Projects[0].Units // tests, the update, the runtime, mast that needs it, and keel on mast as a precaution
	if len(units) != 5 || units[3].Parent != units[2].ID || units[4].Parent != units[3].ID {
		t.Fatalf("the plan is another one: %+v", units)
	}
	doc := drawnWork(t, r, workOf(r, but(plan.WorkReady, map[string]string{units[2].ID: plan.WorkClosed})))
	has(t, "the head", plain(part(t, doc, "p1-path")), "Pull request 3 was closed. Close pull request 4 too: it needs that one. What is stacked on a closed one must be built again without it, before you merge it. Merge")
	boxes := look(t, doc, "none").boxes
	for i, want := range map[int]string{3: "Stacked on pull request 3 That one was closed. Close this one too: it needs that one.",
		4: "Stacked on pull request 4 That one has to be closed. Pull request 3 was closed. Merge this one only after it was built again without those."} {
		if got := boxes[i].lines[0]; got != want {
			t.Errorf("%s says %q, want %q", boxes[i].name, got, want)
		}
	}
}

// TestNoPackageStandsOnItself: two directories can upgrade one package, and a forced version of it can need both.
func TestNoPackageStandsOnItself(t *testing.T) {
	doc := drawn(t, made(t, madeProject("yard", madeStep("rope"), madeStep("mast", leaves), madeStep("mast", leaves, called("mast-web")), madeStep("mast", forced, called("mast-inside"), needing("mast", "mast-web")))))
	text := plain(part(t, doc, "p1-path"))
	has(t, "two directories", text, "mast is stacked on the other change of mast by choice of the plan, so that a later pull request can stand on both.",
		"mast is stacked on the other change of mast, because it needs that one.")
	lacks(t, "two directories", text, "stacked on mast")
}

// TestAWholePullRequestFalls: the owner closes whole pull requests. One of them can bring two linked upgrades of which only
// one needs what was closed. What needs the other one is closed too.
func TestAWholePullRequestFalls(t *testing.T) {
	in := madeProject("yard", madeStep("rope"), madeStep("keel", leaves), madeStep("mast", leaves, waits, needing("keel")), madeStep("keel", forced, called("keel-inside"), needing("keel")))
	in.Runtimes = []plan.Runtime{kiln()}
	r := made(t, in)
	units := r.Projects[0].Units // tests, the update, the runtime, keel with mast, and the forced keel on them
	if len(units) != 5 || len(units[3].Steps) != 2 || units[3].Parent != units[2].ID || units[4].Parent != units[3].ID {
		t.Fatalf("the plan is another one: %+v", units)
	}
	const decision = "Close pull request 4 and pull request 5 too: mast needs the new version."
	before := plain(part(t, drawn(t, r), "p1-path"))
	has(t, "before the work", before, decision)
	lacks(t, "before the work", before, "stacked on it must be built again")
	doc := drawnWork(t, r, workOf(r, but(plan.WorkReady, map[string]string{units[0].ID: plan.WorkMerged, units[1].ID: plan.WorkMerged, units[2].ID: plan.WorkClosed})))
	has(t, "after the work", plain(part(t, doc, "p1-path")), "stacked pull requests. Pull request 3 was closed. Close pull request 4 and pull request 5 too: they need that one. What", decision)
	for i, want := range []string{"Stacked on pull request 3 That one was closed. Close this one too: it needs that one.", "Stacked on pull request 4 Pull request 3 was closed. Close this one too: it needs that one."} {
		if b := look(t, doc, "none").boxes[3+i]; b.lines[0] != want {
			t.Errorf("%s says %q, want %q", b.name, b.lines[0], want)
		}
	}
	// One that is merged is there, so nothing falls because of what it needed.
	doc = drawnWork(t, r, workOf(r, but(plan.WorkMerged, map[string]string{units[2].ID: plan.WorkClosed, units[4].ID: plan.WorkReady})))
	lacks(t, "the one between is merged", plain(part(t, doc, "p1-path")), "Close this one too", "Close pull request 5 too: it needs")
}
