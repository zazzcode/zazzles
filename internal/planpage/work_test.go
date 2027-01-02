package planpage

import (
	"bytes"
	"fmt"
	"html"
	"math/rand/v2"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	plan "github.com/zazzcode/zazzles/internal/remediationplan"
)

// workOf says of each planned pull request what became of it. The numbers go up in the order of the record. A nil entry
// was not begun.
func workOf(r plan.Record, of func(p plan.Project, u plan.Unit) *plan.Request) plan.Work {
	w := plan.Work{Schema: plan.WorkSchema, ReadAt: "2026-12-29T10:59:00Z"}
	number := 300
	for _, p := range r.Projects {
		made := plan.WorkProject{Dir: p.Dir, Ecosystem: p.Ecosystem}
		for _, u := range p.Units {
			request := of(p, u)
			if request == nil {
				continue
			}
			number++
			request.Unit = u.ID
			if request.State != plan.WorkNotMade {
				request.Number, request.URL = number, fmt.Sprintf("https://git.example/bakery/pull/%d", number)
			}
			made.Requests = append(made.Requests, *request)
		}
		w.Projects = append(w.Projects, made)
	}
	return w
}

// became is an entry in a state, with tests that passed.
func became(state string) *plan.Request {
	if state == plan.WorkNotMade {
		return &plan.Request{State: state, URL: plan.NoAddress, Tests: plan.TestsNotRun, Note: "The oven does not start."}
	}
	return &plan.Request{State: state, Tests: plan.TestsPassed}
}

// but gives every pull request one state, and those with an ID here another one. "" is not begun.
func but(state string, others map[string]string) func(plan.Project, plan.Unit) *plan.Request {
	return func(_ plan.Project, u plan.Unit) *plan.Request {
		own, ok := others[u.ID]
		if !ok {
			own = state
		}
		if own == "" {
			return nil
		}
		return became(own)
	}
}

func drawnWork(t *testing.T, r plan.Record, w plan.Work) string {
	t.Helper()
	var b bytes.Buffer
	if err := WriteWork(&b, r, w); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

// workedNames are the plans with an approved page after the work.
var workedNames = []string{"verademo", "juice-shop", "vuln-symfony"}

// worked reads a plan and the made-up record of its work.
func worked(t *testing.T, name string) (plan.Record, plan.Work) {
	t.Helper()
	file := filepath.Join("testdata", "records", name+".json")
	if name == "verademo" {
		file = filepath.Join("testdata", "work", name+".json")
	}
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	saved, err := os.ReadFile(filepath.Join("testdata", "work", name+".work.json"))
	if err != nil {
		t.Fatal(err)
	}
	r, err := plan.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	w, err := plan.DecodeWork(saved)
	if err != nil {
		t.Fatal(err)
	}
	if err := w.Follows(data); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return r, w
}

// ---- what a person sees ----

// seen is a page as a browser shows it with one choice: a line for each block, and the boxes apart.
type seen struct {
	lines []string
	boxes []seenBox
}

type seenBox struct {
	name, link string
	tags       []string // class and text of each label that is shown
	lines      []string
}

var (
	pieceForm = regexp.MustCompile(`<(/?)([a-z0-9]+)([^>]*)>|[^<]+`)
	classForm = regexp.MustCompile(`\sclass="([^"]*)"`)
	aloneTags = []string{"input", "br", "rect", "meta", "link"}
	inside    = []string{"strong", "code", "a", "span", "small", "b", "input", "br"}
)

// look reads a page, or a part of it, by the classes of work.css. chosen is "none", "a" or "b".
func look(t *testing.T, doc, chosen string) seen {
	t.Helper()
	if _, after, found := strings.Cut(doc, "<main>"); found {
		doc = after
	}
	doc, _, _ = strings.Cut(doc, "</main>")
	type element struct {
		tag     string
		classes []string
		hidden  bool
	}
	var out seen
	var stack []element
	var text, tag strings.Builder
	var box *seenBox
	flush := func() {
		if line := strings.Join(strings.Fields(html.UnescapeString(text.String())), " "); line != "" {
			if out.lines = append(out.lines, line); box != nil {
				out.lines = out.lines[:len(out.lines)-1]
				box.lines = append(box.lines, line)
			}
		}
		text.Reset()
	}
	for _, piece := range pieceForm.FindAllStringSubmatch(doc, -1) {
		name, hidden := piece[2], len(stack) > 0 && stack[len(stack)-1].hidden
		if name == "" {
			if !hidden {
				text.WriteString(piece[0])
				tag.WriteString(piece[0])
			}
			continue
		}
		if !slices.Contains(inside, name) {
			flush()
		}
		if piece[1] == "" {
			e := element{tag: name, hidden: hidden}
			if class := classForm.FindStringSubmatch(piece[3]); class != nil {
				e.classes = strings.Fields(class[1])
			}
			other := map[string]string{"a": "side-b", "b": "side-a"}[chosen]
			for _, class := range e.classes {
				when, isWhen := strings.CutPrefix(class, "when-")
				e.hidden = e.hidden || isWhen && when != chosen || class == "not-"+chosen ||
					class == "ask" && other != "" && slices.ContainsFunc(stack, func(e element) bool { return slices.Contains(e.classes, other) })
			}
			if slices.Contains(e.classes, "request") {
				out.boxes = append(out.boxes, seenBox{})
				box = &out.boxes[len(out.boxes)-1]
			}
			if slices.Contains(e.classes, "tag") {
				if box != nil && box.name == "" {
					box.name = strings.Join(strings.Fields(html.UnescapeString(text.String())), " ")
				}
				tag.Reset()
			}
			inLabel := slices.ContainsFunc(stack, func(e element) bool { return slices.Contains(e.classes, "order") })
			if href := hrefForm.FindStringSubmatch(piece[3]); href != nil && box != nil && !inLabel {
				box.link = href[1]
			}
			if !slices.Contains(aloneTags, name) {
				stack = append(stack, e)
			}
			continue
		}
		if len(stack) == 0 || stack[len(stack)-1].tag != name {
			t.Fatalf("</%s> closes another element: %+v", name, stack)
		}
		e := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if slices.Contains(e.classes, "tag") && box != nil && !e.hidden {
			classes := slices.DeleteFunc(e.classes, func(c string) bool { return strings.HasPrefix(c, "when-") })
			box.tags = append(box.tags, strings.Join(classes, " ")+": "+html.UnescapeString(tag.String()))
		}
		if name == "p" && box != nil && len(box.lines) == 1 && strings.HasPrefix(box.lines[0], box.name) && len(box.tags) > 0 {
			box.lines = nil // the first line of a box is its name and its labels
		}
		if slices.Contains(e.classes, "request") {
			box = nil
		}
	}
	if len(stack) > 0 {
		t.Fatalf("elements stay open: %+v", stack)
	}
	return out
}

// all gives every line of a page, those of the boxes too.
func (s seen) all() []string {
	out := slices.Clone(s.lines)
	for _, b := range s.boxes {
		out = append(out, b.lines...)
	}
	return out
}

func (s seen) text() string { return strings.Join(s.all(), "\n") }

func TestLook(t *testing.T) {
	const doc = `<main><p>One <code>two</code></p><div class="choice"><p class="when-none">open</p><p class="when-a left">A <a href="#x">#1</a></p><div class="side-b"><div class="ask"><p>ask</p></div>` +
		`<div class="request"><p><strong>Box 1</strong> <a class="tag pr" href="https://git.example/1">PR #1</a> <span class="tag ready when-none">ready</span><span class="tag stop when-a">close</span></p><p>Its line</p></div></div>` +
		`<table class="not-b"><caption>List</caption></table></div></main><p>after</p>`
	for chosen, want := range map[string]string{"none": "One two|open|ask|List|Its line / ready: ready", "a": "One two|A #1|List|Its line / stop: close", "b": "One two|ask|Its line / "} {
		got := look(t, doc, chosen)
		if len(got.boxes) != 1 || got.boxes[0].name != "Box 1" || got.boxes[0].link != "https://git.example/1" || got.boxes[0].tags[0] != "tag pr: PR #1" {
			t.Fatalf("%s: %+v", chosen, got.boxes)
		}
		labels := strings.ReplaceAll(strings.Join(got.boxes[0].tags[1:], ","), "tag ", "")
		if text := strings.Join(got.all(), "|") + " / " + labels; text != want {
			t.Errorf("%s: %q, want %q", chosen, text, want)
		}
	}
}

// ---- the boxes ----

// work gives each planned pull request an outcome that can stand in a record. A finished one leaves none open.
func (d dice) work(r plan.Record, finished bool) plan.Work {
	states := []string{plan.WorkReady, plan.WorkReady, plan.WorkMerged, plan.WorkClosed, plan.WorkNotMade}
	if !finished {
		states = append(states, plan.WorkOpen, "")
	}
	w := workOf(r, func(plan.Project, plan.Unit) *plan.Request {
		state := pick(d, states...)
		if state == "" {
			return nil
		}
		request := became(state)
		if state != plan.WorkReady && state != plan.WorkNotMade {
			request.Tests = pick(d, plan.TestsPassed, plan.TestsFailed, plan.TestsNotRun)
		}
		return request
	})
	for i := range w.Projects {
		for j := range w.Projects[i].Requests {
			if w.Projects[i].Requests[j].Made() && d.one(4) {
				w.Projects[i].Requests[j].URL = ""
			}
		}
	}
	return w
}

// workedPage is a page of a record made at random with work made at random.
type workedPage struct {
	name, doc string
	record    plan.Record
	work      plan.Work
}

var workedAtRandom []workedPage

func randomWorked(t *testing.T) []workedPage {
	t.Helper()
	if workedAtRandom != nil {
		return workedAtRandom
	}
	for i := range randomPages {
		r := randomRecord(t, uint64(i))
		if !slices.ContainsFunc(r.Projects, func(p plan.Project) bool { return len(p.Units) > 0 }) {
			continue
		}
		for _, finished := range []bool{true, false} {
			w := dice{rand.New(rand.NewPCG(uint64(i), 9)), ""}.work(r, finished)
			workedAtRandom = append(workedAtRandom, workedPage{fmt.Sprintf("worked-%03d-%v", i, finished), drawnWork(t, r, w), r, w})
		}
	}
	return workedAtRandom
}

// entryOf gives what a record of the work says of a planned pull request, nil when it was not begun.
func entryOf(w plan.Work, project int, unit string) *plan.Request {
	requests := w.Projects[project].Requests
	if i := slices.IndexFunc(requests, func(r plan.Request) bool { return r.Unit == unit }); i >= 0 {
		return &requests[i]
	}
	return nil
}

var saysState = map[string]string{plan.WorkOpen: "open", plan.WorkReady: "ready for your decision", plan.WorkMerged: "merged", plan.WorkClosed: "closed", plan.WorkNotMade: "not made"}

// TestWorkStandsInItsBox: as many boxes as planned pull requests, and each entry in the box of its unit and in no other.
func TestWorkStandsInItsBox(t *testing.T) {
	links, texts, planned := 0, 0, 0
	for _, at := range randomWorked(t) {
		boxes := look(t, at.doc, "none").boxes
		for i, p := range at.record.Projects {
			names := boxNames(p)
			if len(boxes) < len(p.Units) {
				t.Fatalf("%s has no box for each pull request", at.name)
			}
			own := map[string]seenBox{}
			for _, b := range boxes[:len(p.Units)] {
				own[b.name] = b
			}
			boxes = boxes[len(p.Units):]
			for _, u := range p.Units {
				b, there := own[names[u.ID]]
				if !there {
					t.Fatalf("%s has no box %q", at.name, names[u.ID])
				}
				entry := entryOf(at.work, i, u.ID)
				if entry == nil {
					if planned++; b.tags[0] != "tag planned: planned" || len(b.tags) != 2 || b.link != "" {
						t.Errorf("%s: %s was not begun and says %q", at.name, b.name, b.tags)
					}
					continue
				}
				link := entry.URL
				want := []string{fmt.Sprintf("tag pr: PR #%d", entry.Number), "tag " + entry.State + ": " + saysState[entry.State], map[string]string{plan.TestsPassed: "tag tests: tests passed",
					plan.TestsFailed: "tag tests failed: tests failed", plan.TestsNotRun: "tag tests not_run: tests not run"}[entry.Tests]}
				if entry.State == plan.WorkNotMade {
					want, link = want[1:2], ""
				}
				if !slices.Equal(b.tags, want) || b.link != link {
					t.Errorf("%s: %s says %q with the link %q, want %q with %q", at.name, b.name, b.tags, b.link, want, link)
				}
				if reason := slices.Contains(b.lines, "Not made: The oven does not start."); reason != (entry.State == plan.WorkNotMade) {
					t.Errorf("%s: %s is %s and has the lines %q", at.name, b.name, entry.State, b.lines)
				}
				if entry.URL != "" {
					links++
				} else {
					texts++
				}
				if line := labelAfter(p, at.work, i, u); b.lines[0] != line {
					t.Errorf("%s: %s says %q, want %q", at.name, b.name, b.lines[0], line)
				}
			}
		}
		if len(boxes) > 0 {
			t.Errorf("%s has %d boxes too many", at.name, len(boxes))
		}
	}
	if links < 100 || texts < 100 || planned < 50 {
		t.Errorf("only %d links, %d without an address and %d planned ones were read", links, texts, planned)
	}
	if !regexp.MustCompile(`(?m)^a\.tag\.pr\{text-decoration:underline`).MatchString(workStyles) {
		t.Error("the link of a pull request is not underlined")
	}
}

// TestTheHeadSaysWhatTheBoxesSay holds the words above the path against the state and the needs of each pull request, begun
// or not, on pages made at random.
func TestTheHeadSaysWhatTheBoxesSay(t *testing.T) {
	seen := map[bool]int{}
	for _, at := range randomWorked(t) {
		for i, p := range at.record.Projects {
			if len(p.Units) < 2 {
				continue
			}
			closed, again := map[string][]plan.Unit{}, map[string]bool{}
			state := func(id string) string {
				if entry := entryOf(at.work, i, id); entry != nil {
					return entry.State
				}
				return ""
			}
			for _, u := range p.Units {
				if gone, needed := becauseOf(p, state, u); needed {
					closed[gone[0]] = append(closed[gone[0]], u)
				} else {
					for _, id := range gone {
						again[id] = true
					}
				}
			}
			want := "These are stacked branches and stacked pull requests."
			for _, u := range p.Units {
				too := closed[u.ID]
				if len(too) == 0 && (!again[u.ID] || state(u.ID) != plan.WorkClosed) {
					continue
				}
				want += " " + upper(shortName(p, u.ID)) + " was closed."
				if len(too) > 0 {
					want += " Close " + shortNames(p, too) + " too: " + map[bool]string{true: "it needs", false: "they need"}[len(too) == 1] + " that one."
				}
				seen[len(too) > 0]++
			}
			if len(again) > 0 {
				want += " What is stacked on a closed one must be built again without it, before you merge it."
			}
			text := plain(part(t, at.doc, fmt.Sprintf("p%d-path", i+1)))
			begin := strings.Index(text, "These are stacked")
			if begin < 0 {
				t.Errorf("%s: no words above the path", at.name)
				continue
			}
			if text = text[begin:]; !strings.HasPrefix(text, want) || regexp.MustCompile(`^ [^.]*( was closed| was not made|What is stacked on a closed)`).MatchString(text[len(want):]) {
				t.Errorf("%s: %q, want %q", at.name, text[:min(len(text), len(want)+100)], want)
			}
		}
	}
	if seen[true] < 20 || seen[false] < 20 {
		t.Errorf("only %d heads close another one and %d do not", seen[true], seen[false])
	}
}

// labelAfter is the label of a pull request after the work. Only one that is still open looks past those that are merged.
func labelAfter(p plan.Project, w plan.Work, project int, u plan.Unit) string {
	const pointIt = " below it is merged. Point this one at the main branch and bring it up to date, if your host did not do it."
	state := func(id string) string {
		if entry := entryOf(w, project, id); entry != nil {
			return entry.State
		}
		return ""
	}
	open := state(u.ID) == plan.WorkOpen || state(u.ID) == plan.WorkReady
	at, merged, notMade, asks := u.Parent, "", "", false // the nearest of each state between this one and the one that it stands on
	for open && at != "" && (state(at) == plan.WorkMerged || state(at) == plan.WorkNotMade) {
		if state(at) == plan.WorkMerged && merged == "" {
			merged = at
		}
		if state(at) == plan.WorkNotMade && (notMade == "" || !asks && standsOnlyWith(p, u, unitAt(p, at))) {
			notMade, asks = at, standsOnlyWith(p, u, unitAt(p, at))
		}
		at = unitAt(p, at).Parent
	}
	text := "Independent"
	if at != "" {
		text = "Stacked on " + shortName(p, at)
	}
	gone, needed := becauseOf(p, state, u)
	if notMade != "" && !needed {
		text += " " + upper(shortName(p, notMade)) + " below it was not made."
		if asks {
			text += " The plan says that this one needs it, so read there why."
		}
	}
	if merged != "" && !needed {
		text += " " + upper(shortName(p, merged)) + pointIt
	}
	if len(gone) == 0 || !open {
		return text
	}
	for _, id := range gone {
		name := "That one"
		if id != at || !needed && merged+notMade != "" {
			name = upper(shortName(p, id))
		}
		text += " " + name + map[bool]string{true: " was closed.", false: " has to be closed."}[state(id) == plan.WorkClosed]
	}
	if needed {
		return text + " Close this one too: it needs that one."
	}
	return text + " Merge this one only after it was built again without " + map[bool]string{true: "that one.", false: "those."}[len(gone) == 1]
}

// closedUnder names the first unit below another one that was closed.
func closedUnder(p plan.Project, w plan.Work, project int, u plan.Unit) string {
	for u.Parent != "" {
		u = unitAt(p, u.Parent)
		if entry := entryOf(w, project, u.ID); entry != nil && entry.State == plan.WorkClosed {
			return u.ID
		}
	}
	return ""
}
