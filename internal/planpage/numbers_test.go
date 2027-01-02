package planpage

import (
	"cmp"
	"fmt"
	"html"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	plan "github.com/zazzcode/zazzles/internal/remediationplan"
)

// The page is compared as a whole: told gives everything that a reader gets from it, and pageText says the same
// straight from the record, with recount_test.go. So nothing can stand on the page that no test compares.

// outside lists all that told leaves out: the numbers of the places in a drawing. drawnText reads what they do to a
// reader, and TestBarHasTheSharesOfThePlan reads each number. Every other attribute and every class is told.
var outside = strings.Fields("viewBox x y width height rx text-anchor")

var (
	tagForm       = regexp.MustCompile(`^(/?)([a-z0-9]+)(.*)$`)
	attributeForm = regexp.MustCompile(`([a-zA-Z-]+)(?:="([^"]*)")?`)
	drawingForm   = regexp.MustCompile(`(?s)<svg([^>]*)>(.*?)</svg>`)
	elementForm   = regexp.MustCompile(`<([a-z]+)([^>]*)>([^<]*)`)
)

// speaking are the elements that say something by themselves, to the eye or to a screen reader: the level of a head,
// a fold, a list with numbers, the name of a table, a way to the sections and a drawing.
var speaking = strings.Fields("h1 h2 h3 h4 h5 h6 details ol caption nav svg")

// told gives what a reader gets from a page, in its order: each text, and in a stable form what stands beside it.
// "{h2}" is an element that speaks, "{warn info}" a class, "{#p1}" the target of a link, "{label …}" a name that is
// read aloud, "{role img}" and the like any other attribute, "[→ …]" where the link before it leads, and "‹Package›"
// the head of the column in which a cell stands. An element for code gives nothing, TestIdentifiersStandInCode asks
// for it, and no other element says more than its text.
func told(doc string) string {
	head, body, _ := strings.Cut(shown(doc), "</head>")
	title := head[strings.Index(head, "<title>"):strings.Index(head, "</title>")]
	body = drawingForm.ReplaceAllStringFunc(body, func(drawing string) string {
		at := drawingForm.FindStringSubmatch(drawing)
		return "<svg" + at[1] + ">" + drawnText(at[1], at[2])
	})
	var out strings.Builder
	var heads []string
	href, inHeads, column := "", false, 0
	for _, token := range strings.Split(title+body, "<")[1:] {
		tag, text, _ := strings.Cut(token, ">")
		tagged := tagForm.FindStringSubmatch(tag)
		closing, name := tagged[1] != "", tagged[2]
		switch {
		case name == "a" && closing:
			out.WriteString(" [→ " + href + "]")
		case name == "thead":
			if inHeads = !closing; inHeads {
				heads = nil
			}
		case name == "tr":
			column = 0
		case !inHeads && !closing && (name == "td" || name == "th"):
			out.WriteString(" ‹" + heads[column] + "›")
			column++
		case !closing && slices.Contains(speaking, name):
			out.WriteString(" {" + name + "}")
		}
		if name == "a" && !closing {
			href = attributeOf(tagged[3], "href")
		}
		if name != "code" {
			out.WriteString(" ")
		}
		out.WriteString(attributesText(tagged[3]))
		if head := strings.TrimSpace(text); inHeads && head != "" {
			heads = append(heads, head)
		}
		out.WriteString(text)
	}
	return flat(html.UnescapeString(out.String()))
}

func attributeOf(tag, name string) string {
	for _, attribute := range attributeForm.FindAllStringSubmatch(tag, -1) {
		if attribute[1] == name {
			return attribute[2]
		}
	}
	return ""
}

// attributesText tells the attributes of an element, but where its link leads and the numbers of a drawing.
func attributesText(tag string) string {
	text := ""
	for _, attribute := range attributeForm.FindAllStringSubmatch(tag, -1) {
		switch key, value := attribute[1], strings.TrimSpace(attribute[2]); {
		case key == "href" || slices.Contains(outside, key) || key == "class" && value == "":
		case key == "class":
			text += "{" + value + "} "
		case key == "id":
			text += "{#" + value + "} "
		case key == "aria-label":
			text += "{label " + value + "} "
		default:
			text += "{" + strings.TrimSpace(key+" "+value) + "} "
		}
	}
	return text
}

// drawnText gives what the eye gets from a drawing: line by line and from the left each piece with its name, and each
// text. "{cut off}" is what does not lie in the box of the drawing, and "{covered}" what lies on something else. Only
// a number may lie on a piece, in its middle.
func drawnText(tag, inner string) string {
	type thing struct {
		left, right, top, bottom int
		said                     string
		piece                    bool
	}
	number := func(tag, name string) int {
		n, _ := strconv.Atoi(attributeOf(tag, name))
		return n
	}
	var things []thing
	for _, element := range elementForm.FindAllStringSubmatch(inner, -1) {
		name, at, text := element[1], element[2], attributesText(element[2])+element[3]
		x, y := number(at, "x"), number(at, "y")
		switch name {
		case "rect":
			things = append(things, thing{x, x + number(at, "width"), y, y + number(at, "height"), text, true})
		case "text": // a letter is about 7 wide, 10 above its line and 3 below it
			long := 7 * len([]rune(html.UnescapeString(element[3])))
			switch attributeOf(at, "text-anchor") {
			case "end":
				x -= long
			case "middle":
				x -= long / 2
			}
			things = append(things, thing{x, x + long, y - 10, y + 3, text, false})
		case "title":
			things[len(things)-1].said += text
		default:
			return "{" + name + "}"
		}
	}
	over := func(a, b thing) bool {
		return a.left < b.right && b.left < a.right && a.top < b.bottom && b.top < a.bottom
	}
	inMiddle := func(a, b thing) bool {
		off := a.left + a.right - b.left - b.right
		return b.piece && !a.piece && a.left >= b.left && a.right <= b.right && a.top >= b.top && a.bottom <= b.bottom && off >= -4 && off <= 4
	}
	slices.SortStableFunc(things, func(a, b thing) int {
		if a.top < b.bottom && b.top < a.bottom {
			return a.left - b.left
		}
		return a.top - b.top
	})
	var wide, high int
	fmt.Sscanf(attributeOf(tag, "viewBox"), "0 0 %d %d", &wide, &high)
	text := ""
	for i, a := range things {
		text += " " + a.said
		if a.left < 0 || a.top < 0 || a.right > wide || a.bottom > high {
			text += " {cut off}"
		}
		for _, b := range things[:i] {
			if over(a, b) && !inMiddle(a, b) && !inMiddle(b, a) {
				text += " {covered}"
			}
		}
	}
	return text
}

// differenceOf shows where a page and its second computation part, "" when they are equal.
func differenceOf(doc string, r plan.Record) string {
	got, want := told(doc), flat(pageText(r))
	if got == want {
		return ""
	}
	from := 0
	for from < min(len(got), len(want)) && got[from] == want[from] {
		from++
	}
	around := func(text string) string {
		return strings.ToValidUTF8(text[max(0, from-160):min(len(text), from+240)], "")
	}
	return fmt.Sprintf("differs at %d:\n got … %s …\nwant … %s …", from, around(got), around(want))
}

// TestWholePageIsRetold compares every page with its second computation.
func TestWholePageIsRetold(t *testing.T) {
	seen, differ := map[string]bool{}, 0
	for _, at := range allPages(t) {
		if difference := differenceOf(at.doc, at.record); difference != "" {
			if differ++; differ <= 3 { // one changed sentence stands on every page
				t.Errorf("%s %s", at.name, difference)
			}
		}
		text := flat(pageText(at.record))
		for _, sentence := range rareSentences {
			seen[sentence] = seen[sentence] || strings.Contains(text, sentence)
		}
	}
	if differ > 3 {
		t.Errorf("%d more pages differ", differ-3)
	}
	for _, sentence := range rareSentences {
		if !seen[sentence] {
			t.Errorf("no record shows %q", sentence)
		}
	}
}

// TestForkSaysWhatANewRuntimeBrings compares what no other record shows: a new runtime that only Option B needs, for
// each state of the support of today's version and of the new one.
func TestForkSaysWhatANewRuntimeBrings(t *testing.T) {
	said := 0
	for _, today := range []string{plan.StatusSupported, plan.StatusEnding, plan.StatusEOL, plan.StatusUnknown} {
		for _, next := range []string{plan.StatusSupported, plan.StatusEnding} {
			for _, end := range []*string{nil, ptr("2027-04-30")} {
				r := changed(t, richFork(t), func(b *plan.Beside) {
					b.Support = []plan.Support{{Runtime: ptr("kiln"), Name: "kiln", Today: &plan.SupportLine{Line: "7", Status: today, End: end}, Suggested: &plan.SupportLine{Line: "9", Status: next, End: end}, DeclaredIn: []string{}}}
				})
				if difference := differenceOf(drawn(t, r), r); difference != "" {
					t.Errorf("today %s, then %s: %s", today, next, difference)
				}
				said += strings.Count(pageText(r), "It also makes future upgrades and maintenance easier")
			}
		}
	}
	if said != 4 {
		t.Errorf("the sentence stands on %d pages, want 4", said)
	}
}

// TestCasesThatNoOtherRecordShows compares pages of records that are made for one rule each, and asks for its sentence.
func TestCasesThatNoOtherRecordShows(t *testing.T) {
	kind := func(name string, in plan.ProjectInput) plan.ProjectInput { in.Ecosystem = name; return in }
	named := func(name string, move ...plan.Move) func(*plan.Step) {
		return func(s *plan.Step) { s.Name, s.Moves[0].Name, s.Moves = name, name, append(s.Moves, move...) }
	}
	carrying := madeProject("mill", madeStep("wheel"), madeStep("belt", forced), madeStep("stone", leaves))
	carrying.OptionA = ptr(planInput(madeStep("wheel"), madeStep("belt", forced), madeStep("nail", forced, needing("belt")), madeStep("rod", forced, needing("belt"))))
	waiting := madeProject("yard", madeStep("rope"), madeStep("mast", waits), madeStep("stone", leaves))
	waiting.OptionA = ptr(planInput(madeStep("rope"), madeStep("mast", waits), madeStep("nail", forced, needing("mast"))))
	waiting.Runtimes = []plan.Runtime{kiln()}
	attacked := changed(t, forcedOnlyInA(t), func(b *plan.Beside) {
		b.Exploited.Entries = []plan.ExploitedEntry{{ID: "CVE-2024-0001", Package: "shaft", Version: "2.0.0", At: []plan.StateAt{{Place: plan.PlaceOptionA, State: plan.ExploitedCleared}, {Place: plan.PlaceOptionB, State: plan.ExploitedCleared}}}}
	})
	glass := plan.Move{Name: "glass", From: "1", To: "2", Line: plan.LineLeaves}
	open := func(s *plan.Step) { s.Clears = dice{}.open("clears") }
	for _, one := range []struct {
		name   string
		record plan.Record
		say    []string
		not    string
	}{
		{"a forced version carries another step", made(t, carrying), []string{"Pull request 4 and pull request 5 are stacked on it.", "With pull request 3 of 6, close pull request 4 of 6 too. With pull request 3 of 6, close pull request 5 of 6 too."}, "do not agree"},
		{"a step that Phase 2 leaves out waits", made(t, waiting), []string{"too: mast needs the new version. 1 of the plan's 3 fixes is missing."}, "2 of the plan's 3 fixes are missing"},
		{"the fix is left out later", attacked, []string{"shaft 2.0.0 (CVE-2024-0001). The plan fixes it."}, "The fix is in"},
		{"one directory twice", made(t, madeProject("mill", madeStep("wheel")), kind("python", madeProject("mill", madeStep("cog")))), []string{"has 2 kinds of dependencies in one directory."}, "monorepo"},
		{"two of three directories", made(t, madeProject("barn", madeStep("wheel")), madeProject("mill", madeStep("wheel")), kind("python", madeProject("mill", madeStep("cog")))), []string{"stand in 3 parts below: barn directory (made-up)"}, "3 directories"},
		{"one name in two steps", made(t, madeProject("mill", madeStep("a", named("wheel", glass)), madeStep("b", named("cog", glass)))), []string{"None expected. 1 package moves across a version line"}, "stays within"},
		{"one major name in two steps", made(t, madeProject("mill", madeStep("a", leaves, named("wheel")), madeStep("b", leaves, named("wheel")))), []string{"1 package moves to a new major version: wheel."}, "2 packages move"},
		{"open credits", made(t, madeProject("mill", madeStep("wheel"), madeStep("belt", forced, open), madeStep("rod", forced))), []string{"A new audit shows which ones are fixed. Close without merging: the old version stays."}, "Merge: fixed"},
	} {
		if difference := differenceOf(drawn(t, one.record), one.record); difference != "" {
			t.Errorf("%s: %s", one.name, difference)
		}
		text := flat(pageText(one.record))
		has(t, one.name, text, one.say...)
		lacks(t, one.name, text, one.not)
	}
}

func eachPlan(t *testing.T, check func(t *testing.T, p plan.Project, doc, id string)) {
	for _, at := range allPages(t) {
		for i, p := range at.record.Projects {
			if p.NoPlan == nil {
				t.Run(at.name+" "+p.Dir, func(t *testing.T) { check(t, p, at.doc, fmt.Sprintf("p%d", i+1)) })
			}
		}
	}
}

// TestBarHasTheSharesOfThePlan reads each number that told leaves out of the drawing of a bar.
func TestBarHasTheSharesOfThePlan(t *testing.T) {
	place := regexp.MustCompile(`<(svg|rect|text)([^>]*)>`)
	bars := map[string]int{}
	eachPlan(t, func(t *testing.T, p plan.Project, doc, id string) {
		var want, got []string
		for _, bar := range barPieces(p) {
			bars[p.Shape]++
			want = append(want, "svg 0 0 1000 34")
			for _, one := range bar {
				want = append(want, fmt.Sprintf("rect %d 0 %d 34", one.x, one.width))
				if one.fits() {
					want = append(want, fmt.Sprintf("text %d 22 middle", one.x+one.width/2))
				}
			}
		}
		opening := between(doc, `id="`+id+`"`, `id="`+id+`-path"`)
		for _, found := range place.FindAllStringSubmatch(opening, -1) {
			numbers := found[1]
			for _, attribute := range attributeForm.FindAllStringSubmatch(found[2], -1) {
				if slices.Contains(outside, attribute[1]) {
					numbers += " " + attribute[2]
				}
			}
			got = append(got, numbers)
		}
		if !slices.Equal(got, want) {
			t.Errorf("the bars have the places %q, want %q", got, want)
		}
	})
	if bars[plan.ShapeFork] < 5 || bars[plan.ShapeMigrationOnTop] < 5 {
		t.Errorf("too few bars were read: %v", bars)
	}
}

// rareSentences are those that a record must have for the comparison to say something of them.
var rareSentences = []string{
	// the opening
	"is a monorepo", "not audited", "The fix is in Phase 1", "The fix is in Phase 2", "The plan does not fix it.", "Both options fix it.", "No option fixes it.", "Whether the plan fixes it is not known.", "Option A: cleared. Option B: still open.",
	"The first pull request: cleared.", "Phase 1: cleared. Phase 2: still open.", "One plan. There is nothing", "One plan, and it is a major upgrade.", "One plan, in two phases.", "Both write",
	// the cards
	"Phase 1 · Updates only", "Option A · Updates and forced versions", "Phase 1 · Upgrades", "Phase 1 · Major upgrades", "Phase 2 · Updates only", "Phase 2 · Upgrades", "Phase 2 · Major upgrades", "Option A · Upgrades", "Option B · Updates only", "The plan · Major upgrade",
	"{big} Fixes all", "Fixes the one", "How much it fixes was not worked out", "All of the plan's", "The plan's one fix", "Both phases fix", "None expected.", "across a version line as part of a step.", "Rework Not known.",
	"crosses a major version", "cross a major version", "whose support ended on", "whose support has ended", "version the project uses today is not known.", ", from loam.cfg.", ", from a measured release.", "Not used, and different: ", " in loam-0 and ", " in loam-5 and 3 more.", ", which is no exact version line.", "These files name different versions, and Audit takes none of them: ",
	"is the lowest version that loam.cfg allows. Which one runs is not known.", "is the lowest version that the project allows. Which one runs is not known.", "Lowest allowed: ", "because the project allows ", "Stays on the ",
	"{sub} First find out which ", "from Phase 1, for", "No change needed.", "can need code changes.", "None expected. 1 package moves across",
	"only for a stop after Phase 1.", "total for both phases", " and 2 more", "of Phase 2 is missing", "of Phase 2 are missing", "No fix of the plan is missing.", "How much stays open was not worked out.",
	"Not known: more is counted", "Not known: how many", "Not known: how much", "Still open Nothing that Audit found.", " stay open (", "1 stays open (",
	// the recommendation
	"Recommended: merge the plan", "Recommended: merge the major upgrade", "Recommended: merge Phase 1 first.", "Leave out what Phase 1 marks", "Recommended: stop after Phase 1.", "do not merge the major upgrade.", "do not merge the plan.",
	"Recommended: Option A, if", "Recommended: Option B, if", "in place, and here at least one was not", "this record does not hold them", "Audit has not worked that out", "at the two ends do not agree.", "with no fix, apart from its forced versions.", "fewer are fixed", "How much Phase 2 fixes was not",
	"more, and costs", "and no code change is expected.", "Which option fixes more was not", "Both fix the same number.", "Option A fixes", "Option B fixes", "perhaps code changes", "a new build of", "ended on 2024-01.", "ends on 2027-04-30.", "no longer is.",
	// the path
	"You can stop here: ", "{dot a} You can stop here {h4}", "End of Option A: ", "End of Option B {", "packages for the major upgrades", "to remove", "on the new", "2 of Option A's", "in both options.",
	"All of Option B's", "Option A's one fix", "Audit credits it with no fix.", "You can stop here: Audit credits Phase 1 with no fix.", "Support of", "{tag tests} recommended", ", in 4 months.", " gets them until ", "needs it too.", "need it too.", "before that day.", "before that month.", "Whether a library accepts the fixed version",
	"the forced version is in place, and the tests passed. Close", "A new audit shows whether it is fixed.", "A new audit shows which ones are fixed. Close without merging: the old version stays.", "close pull request", "All of them closed: ", "in both options are missing.", "so they can differ.", "does not know the version of today", onlyInA,
	// on what a pull request stands
	"{ind} Independent", "{st} Stacked on pull request ", "{st} Stacked on Option A, 1", "Merge pull request 1 first. Then", ", in this order. Then merge the others in any order", "Then merge those of the option you choose", "Then merge the others of both options",
	"each is tested together", "it is tested together", "the tests of the application come first.", " upgrade, because", "because it needs the new version.", "because they need the new version.", "because it needs that one.", "because it needs those.", "can stand on both.",
	"The other one is stacked on the updates", "The others are stacked on the updates", "stacked on the tests by choice", "It comes early", "is stacked on it.", "are stacked on it.", "is stacked on pull request", "Nothing is stacked on it", "Nothing is stacked on them", "Nothing is stacked on the other one", "Nothing is stacked on the others",
	"one pull request each", "Major upgrade of ", "gets security fixes until", "the application runs on", "without security fixes after", "version of today. Close", "build of today.", " too: ", "Then merge the other one.", "Merge pull requests 1 and 2, in this order. {details}",
	// what stays open, and the details
	"Nothing of what Audit found, when every planned", "of the option that you choose is merged", "Which packages stay open, and why", "Open after Phase 1 and after Phase 2", "Open only after Phase 1", "Open after Option A and after Option B", "Open after the first pull request and after the plan",
	"that waits for the change of", "for the version that the project states today", "on a line that is not known", "Which version the project uses today is not known. {sub}", "Audit's own words", "No known step.",
	"What Option A and Option B write differently", "What Phase 1 and Phase 2 write differently", "This is a forced version", "passed over as too young: ", "parts of this page raise it", "in no plan, so", "has no package of this name and version",
	"After Phase 1: not worked out for this part alone", "None of the advisories that Audit found", "judged with all steps of the plan in place.", "its address is not known", "No step writes a release.", "their sums did not hold", "Not in this record.",
	// a part without a plan, and the end of the page
	"A release with a fix for", "No release with a fix is in the record", "more has no release", "more have no release", "This list is not everything.", "installed copies: ", "Counts of", "the whole plan or option", "the whole option merged",
	"with changes that are not in that revision", "None is saved.", "no state is saved",
}

// ---- the second computation of a page ----

func headText(level, id, text string) string { return " {" + level + "} {#" + id + "} " + text + " " }

// linkText gives a text with its address, when that is one that the page may link.
func linkText(text string, address *string) string {
	if address == nil || !regexp.MustCompile(`^https://[a-z0-9.-]+(/|$)`).MatchString(*address) {
		return " " + text
	}
	return " " + text + " [→ " + *address + "] "
}

// tableText tells a table. The class of a column stands before its head.
func tableText(heads []string, rows ...[]string) string {
	text := ""
	for _, head := range heads {
		text += " {scope col} " + head
	}
	for _, row := range rows {
		for i, cell := range row {
			text += " ‹" + strings.TrimSpace(heads[i][strings.LastIndex(heads[i], "}")+1:]) + "› " + when(i == 0, "{scope row} ") + cell
		}
	}
	return text
}

// regionText is the name of what scrolls, with its project when there are several.
func regionText(name string, r plan.Record, p plan.Project) string {
	return " {scroll} {role region} {label " + name + when(len(r.Projects) > 1, ", "+p.Dir+" ("+p.Ecosystem+")") + "} {tabindex 0} "
}

// partName is the directory of a project, with its ecosystem when a directory stands twice on the page.
func partName(r plan.Record, p plan.Project) string {
	return directoryText(p) + when(directories(r) < len(r.Projects), " ("+p.Ecosystem+")")
}

func directories(r plan.Record) int {
	seen := map[string]bool{}
	for _, p := range r.Projects {
		seen[p.Dir] = true
	}
	return len(seen)
}

func directoryText(p plan.Project) string {
	return map[bool]string{true: "Root directory", false: p.Dir + " directory"}[p.Dir == "."]
}

func pageText(r plan.Record) string {
	const product = "Dependency Remediation Plan"
	text := r.Identity.Target + " · " + product + " {logo} {aria-hidden true} Z Zazzles " + product + " {h1} " + r.Identity.Target + " {sub} " + aboutText(r) +
		" {sub} {#plan-now} This is a plan: nothing has been installed or tested, and no pull request exists yet."
	if slices.ContainsFunc(r.Projects, func(p plan.Project) bool { return len(p.Units) > 0 }) {
		text += " {sub} {#needs-script} The boxes show the plan as Audit drew it. What became of each pull request stands in the list at the beginning of this file, and needs a script to be shown."
	}
	if n := len(r.Projects); n > 1 {
		var parts []string
		for i, p := range r.Projects {
			parts = append(parts, fmt.Sprintf("%s [→ #p%d] ", partName(r, p), i+1))
		}
		begin := fmt.Sprintf("is a monorepo. %d directories have their own dependencies, and each has its own part below", n)
		switch directories(r) {
		case n:
		case 1:
			begin = fmt.Sprintf("has %d kinds of dependencies in one directory. Each has its own part below", n)
		default:
			begin = fmt.Sprintf("is a monorepo. Its dependencies stand in %d parts below", n)
		}
		text += " {lead} " + r.Identity.Target + " " + begin + ": " + strings.Join(parts, ", ") + "."
	}
	for i, p := range r.Projects {
		text += projectText(r, p, fmt.Sprintf("p%d", i+1))
	}
	return text + sourceText(r) + " One file, one script of its own, no network."
}

func aboutText(r plan.Record) string {
	text := "Revision " + deref(r.Identity.Revision, "not known")
	switch {
	case r.Run == nil:
		return text + " · Evidence assessed, scope: not in this record"
	case r.Run.AssessedAt == nil:
		text += " · evidence assessed: not known"
	default:
		text += " · evidence assessed " + timeSaid(*r.Run.AssessedAt)
	}
	return text + " · scope " + r.Run.Scope
}

func projectText(r plan.Record, p plan.Project, id string) string {
	text := headText("h2", id, directoryText(p)) + p.Ecosystem + " · "
	switch {
	case p.NoPlan != nil && p.NoPlan.Reason == plan.NoPlanProjectNotAudited:
		text += "not audited"
	case p.Affected.Value == nil:
		text += "how many are affected today was not worked out"
	default:
		text += unitText(p, *p.Affected.Value) + " today"
		if p.Beside != nil && len(p.Beside.Severity) > 0 {
			text += " (" + severityText(p.Beside.Severity[0]) + ")"
		}
	}
	text += alarmsText(p)
	looked := ""
	if r.Run != nil {
		looked = deref(r.Run.AssessedAt, "")
	}
	if p.NoPlan != nil {
		text += noPlanText(r, p)
	} else {
		text += openingText(r, p, id) + headText("h3", id+"-path", "The path, step by step") + howToMerge(r, p) +
			" {sub} The tests of the application run on every pull request, before and after the change. New tests come with a forced version, and wherever code must change. A normal update needs none." +
			pathText(p, id, looked) + openPartText(r, p, id)
	}
	return text + detailsText(r, p, id)
}

// alarmsText names what is already exploited, and what the plan does about it.
func alarmsText(p plan.Project) string {
	text := ""
	if p.Beside == nil {
		return ""
	}
	for _, e := range p.Beside.Exploited.Entries {
		text += " {alarm} Attackers already use this one: " + e.Package + " " + e.Version + " (" + linkText(e.ID, e.URL) + ")."
		text = strings.Replace(text, "( "+e.ID+")", "("+e.ID+")", 1)
		if p.NoPlan == nil {
			text += " " + fixText(p, e)
		}
	}
	return text
}

func fixText(p plan.Project, e plan.ExploitedEntry) string {
	last := e.At[len(e.At)-1]
	if first := e.At[0]; len(e.At) == 2 && (first.State != last.State || last.State == plan.ExploitedNotKnown) {
		said := map[string]string{plan.ExploitedCleared: "cleared", plan.ExploitedOpen: "still open", plan.ExploitedNotKnown: "not known"}
		return upper(endName(p, first.Place)) + ": " + said[first.State] + ". " + upper(endName(p, last.Place)) + ": " + said[last.State] + "."
	}
	switch last.State {
	case plan.ExploitedOpen:
		return map[bool]string{true: "No option fixes it.", false: "The plan does not fix it."}[p.Shape == plan.ShapeFork]
	case plan.ExploitedNotKnown:
		return "Whether the plan fixes it is not known."
	}
	if p.Shape == plan.ShapeFork {
		return "Both options fix it."
	}
	var phases, moves []string
	leftOut := false
	for _, s := range p.Steps {
		for _, m := range s.Moves {
			if m.Name == e.Package && m.From == e.Version && m.To != "" {
				leftOut = s.Place == plan.PlaceOptionA // the way to Phase 2 does not have it
				phases = append(phases, map[bool]string{true: "Phase 2", false: "Phase 1"}[s.Place == plan.PlaceOptionB])
				moves = append(moves, m.Name+" "+m.From+" → "+m.To)
			}
		}
	}
	if len(moves) != 1 || !twoPhases(p) || leftOut {
		return "The plan fixes it."
	}
	return "The fix is in " + phases[0] + ": " + moves[0] + "."
}

// ---- the opening ----

func openingText(r plan.Record, p plan.Project, id string) string {
	text := ""
	switch {
	case p.Shape == plan.ShapeFork:
		text = "Two separate plans. Both are prepared, and you merge one of them."
		var both []string
		for _, v := range p.WrittenByBoth {
			if !slices.Contains(both, v.Value) {
				both = append(both, v.Value)
			}
		}
		if len(both) > 0 {
			text += " Both write " + andText(both) + ", each in another version."
		}
	case twoPhases(p):
		text = "One plan, in two phases. Phase 2 builds on Phase 1. All pull requests are prepared. You decide how far to merge."
	case onlyMajor(p):
		text = "One plan, and it is a major upgrade. The plan has no smaller step."
	default:
		text = "One plan. There is nothing to choose between."
	}
	text = " {lead} " + text + barText(r, p) + when(len(cardsOf(p)) == 2, " {cards}") + when(len(cardsOf(p)) == 1, " {cards one}")
	for i, c := range cardsOf(p) {
		text += " {card " + c.class + "} {h3} " + c.title + " {big} " + fixesText(p, i) + " Rework " + reworkText(p, c) + " Runtime " + runtimeRowText(p, c, i) + " To review " + reviewText(p, c, i)
		if asked, link := askedText(p, c); asked != "" {
			text += fmt.Sprintf(" Decision required [→ #%s-decision-%d] %s", id, link, asked)
		}
		if twoPhases(p) && i == 0 {
			text += " If you stop " + ifYouStopText(p)
		} else {
			text += " Still open " + staysText(p, c.end)
		}
	}
	return text + " {note} " + adviceText(p)
}

func fixesText(p plan.Project, card int) string {
	const open, none = "How much it fixes was not worked out", "Audit credits it with no fix."
	beside, _ := doubtAtEnd(p, cardsOf(p)[card].end)
	if twoPhases(p) && card == 0 {
		beside, _ = doubtAtEnd(p, plan.PlaceOptionA)
	}
	text := countText(p, card, open, none, beside != "")
	if text == open || text == none || beside == "" {
		return text
	}
	return text + " {under} " + upper(strings.TrimPrefix(beside, ", "))
}

func countText(p plan.Project, card int, open, none string, unsure bool) string {
	if twoPhases(p) && card == 0 {
		n, known := firstFixes(p)
		switch {
		case !known:
			return open
		case endAt(p, plan.PlaceOptionA) != nil:
			return ofToday(p, n) + " fixed"
		}
		return cmp.Or(when(n == 0, none), upper(shareText(p, plan.PlaceCommon, n)))
	}
	end := endAt(p, cardsOf(p)[card].end).Cleared.Value
	if end == nil {
		return open
	}
	if twoPhases(p) {
		if n, known := secondFixes(p); known {
			return fmt.Sprintf("Fixes %d more: %s", n, ofToday(p, *end))
		}
		return "Both phases fix " + ofToday(p, *end)
	}
	if p.Shape != plan.ShapeFork && p.Affected.Value != nil && *end == *p.Affected.Value && *end > 0 && !unsure {
		if *end == 1 {
			return "Fixes the one " + unitText(p, 1)[2:]
		}
		return fmt.Sprintf("Fixes all %d", *end)
	}
	return "Fixes " + ofToday(p, *end)
}

// crossed lists the packages that a step takes over a line beside its own, each name once.
func crossed(steps []plan.Step) []string {
	var out, names []string
	for _, s := range steps {
		for _, m := range s.Moves {
			if m.Line == plan.LineLeaves && !(s.Line == plan.LineLeaves && m.Name == s.Name) && !slices.Contains(names, m.Name) {
				names = append(names, m.Name)
				out = append(out, flat(m.Name+" "+m.From)+" to "+cmp.Or(m.To, "a version that is not known")+" (by "+s.Name+")")
			}
		}
	}
	return out
}

// reworkText expects no rework only when each step, with all that it moves, is known to stay in its line.
func reworkText(p plan.Project, c toldCard) string {
	steps := where(p.Steps, at(c.places...))
	leaving, unknown := where(steps, onLine(plan.LineLeaves)), where(steps, func(s plan.Step) bool {
		return s.Line == plan.LineNotStated || s.Line != plan.LineLeaves && slices.ContainsFunc(s.Moves, func(m plan.Move) bool { return m.Line == plan.LineNotStated })
	})
	raised := ""
	for _, r := range raisesOf(p, c) {
		if r.Change == plan.ChangeRaise {
			raised += " The change to " + newText(r) + " can need code changes."
		}
	}
	major, forced := where(leaving, ordinaryStep), where(leaving, forcedStep)
	whether := "The versions do not say whether " + many(len(unknown), "step is", "steps are") + " a major upgrade."
	switch moved := len(crossed(steps)); {
	case len(leaving) > 0:
		text := "Likely."
		if names := different(namesOf(major)); len(names) > 0 {
			text += " " + many(len(names), "package moves", "packages move") + " to a new major version: " + fewNames(names) + "."
		}
		if n := len(forced); n > 0 {
			text += " " + forcedText(n) + many(n, " crosses", " cross")[len(strconv.Itoa(n))+1:] + " a major version."
		}
		text += when(moved > 0, " "+many(moved, "package moves", "packages move")+" across a version line as part of a step.")
		return text + when(len(unknown) > 0, " "+whether) + " How much code must change is not known before it is tried."
	case len(unknown) > 0:
		return "Not known. " + whether + raised
	case moved > 0:
		return "None expected. " + many(moved, "package moves", "packages move") + " across a version line as part of a step." + raised
	}
	return "None expected. Every package stays within its current major version." + raised
}

// raisesOf gives the changes of a runtime of a card.
func raisesOf(p plan.Project, c toldCard) []plan.Runtime {
	var out []plan.Runtime
	for _, u := range p.Units {
		if u.Kind == plan.UnitRuntime && slices.Contains(c.places, u.Place) {
			out = append(out, runtimeOf(p, u.Runtime))
		}
	}
	return out
}

// runtimeRowText is the row of a card. The second card of two phases does not say again where the version comes from.
func runtimeRowText(p plan.Project, c toldCard, card int) string {
	text := runtimeWorkText(p, c, card)
	if p.Beside != nil && !(twoPhases(p) && card == 1) {
		for _, s := range p.Beside.Support {
			if said := sourceOf(s); len(said) > 0 {
				text += " " + said[0]
			}
		}
	}
	return flat(text)
}

func runtimeWorkText(p plan.Project, c toldCard, card int) string {
	var out, rest []string
	waiting := where(where(p.Steps, at(c.places...)), func(s plan.Step) bool { return s.Runtime.State == plan.RuntimeNeeded })
	for _, r := range raisesOf(p, c) {
		if len(waiting) > 0 && waiting[0].Runtime.Runtime == r.ID {
			if due := dueOf(p, r); due != "" {
				names := different(namesOf(waiting))
				out = append(out, raiseText(r)+", because "+allowedOf(p, r)+due+". "+fewText(waiting)+map[bool]string{true: " needs", false: " need"}[len(names) == 1]+" it too.")
				continue
			}
			out = append(out, raiseText(r)+", needed by "+fewText(waiting)+".")
		} else if due := dueOf(p, r); due != "" {
			rest = append(rest, raiseText(r)+", because "+allowedOf(p, r)+due+".")
		} else {
			rest = append(rest, raiseText(r)+".")
		}
	}
	if twoPhases(p) && card == 1 {
		for _, u := range p.Units { // a new version that Phase 1 brings already
			waiting := where(waitingFor(p, u.ID), func(s plan.Step) bool { return s.Place == plan.PlaceOptionB && s.Runtime.State == plan.RuntimeNeeded })
			if u.Kind == plan.UnitRuntime && u.Place != plan.PlaceOptionB && len(waiting) > 0 {
				out = append(out, "Needs "+newText(runtimeOf(p, u.Runtime))+" from Phase 1, for "+fewText(waiting)+".")
			}
		}
	}
	out = append(out, rest...)
	if len(raisesOf(p, c)) == 0 && !(twoPhases(p) && card == 1) && p.Beside != nil {
		for _, s := range p.Beside.Support {
			if s.LowerBound {
				out = append(out, "Stays on the "+titled(s.Name)+" version of today.")
				continue
			}
			if s.Today == nil && s.Runtime != nil && runtimeOf(p, *s.Runtime).Line != "" { // the change itself names it
				change := runtimeOf(p, *s.Runtime)
				s.Today = &plan.SupportLine{Line: change.Line, Status: change.LineStatus}
			}
			if s.Today == nil {
				out = append(out, "Which "+titled(s.Name)+" version the project uses today is not known.")
				continue
			}
			text := "Stays on " + titled(s.Name) + " " + s.Today.Line
			if s.Today.Status == plan.StatusEOL {
				text += map[bool]string{true: ", whose support has ended", false: ", whose support ended on " + deref(s.Today.End, "")}[s.Today.End == nil]
			}
			out = append(out, text+".")
		}
	}
	steps := where(p.Steps, at(c.places...))
	if n := len(where(steps, func(s plan.Step) bool { return s.Runtime.State == plan.RuntimeNotVerified })); n > 0 {
		none := "No change is planned."
		if p.Beside != nil {
			for _, s := range p.Beside.Support {
				if s.Runtime == nil && (s.Today == nil || s.Today.Status != plan.StatusSupported) {
					none = whyNoUpgrade(p, s)
				}
			}
		}
		return cmp.Or(strings.Join(out, " "), none) + fmt.Sprintf(" For %d of %d steps it is not known whether today's runtime is enough.", n, len(steps))
	}
	return cmp.Or(strings.Join(out, " "), "No change needed.")
}

func reviewText(p plan.Project, c toldCard, card int) string {
	all, onlyIf := 0, 0
	for _, u := range p.Units {
		if slices.Contains(c.places, u.Place) {
			all++
			onlyIf += len(when(twoPhases(p) && u.Place == plan.PlaceOptionA, "1"))
		}
	}
	if twoPhases(p) && card == 1 {
		return fmt.Sprintf("%s. %d total for both phases.", many(all, "more pull request", "more pull requests"), len(p.Units))
	}
	text := requestText(all) + ", the first one for tests."
	return text + when(onlyIf > 0, " "+many(onlyIf, "is", "are")+" only for a stop after Phase 1.")
}

// askedText names what a card asks a decision for, and the place of the first one.
func askedText(p plan.Project, c toldCard) (text string, link int) {
	var out []string
	for _, r := range raisesOf(p, c) {
		out = append(out, raiseText(r)+".")
	}
	if forced := where(where(p.Steps, at(c.places...)), forcedStep); len(forced) > 0 {
		out = append(out, forcedText(len(forced))+": "+fewText(forced)+".")
	}
	for _, steps := range pathOf(p) {
		for _, s := range steps {
			if link == 0 && slices.Contains(c.places, s.place()) && asks(s) {
				link = s.link
			}
		}
	}
	return strings.Join(out, " "), link
}

// asks holds for what has a trade that a normal update does not have.
func asks(s *toldStep) bool { return s.kind() == plan.UnitForced || s.kind() == plan.UnitRuntime }

func ifYouStopText(p plan.Project) string {
	if endAt(p, plan.PlaceOptionA) != nil {
		return regexp.MustCompile(`^(\d+)`).ReplaceAllStringFunc(staysText(p, plan.PlaceOptionA), func(n string) string {
			return n + map[bool]string{true: " stays open", false: " stay open"}[n == "1"]
		})
	}
	n, known := secondFixes(p)
	_, said := doubtAtEnd(p, plan.PlaceOptionA)
	switch {
	case !known:
		return "How much stays open was not worked out."
	case n == 0:
		return "No fix of the plan is missing." + said
	}
	return "The " + many(n, "fix of Phase 2 is", "fixes of Phase 2 are") + " missing." + said
}

// ---- the recommendation ----

// adviceText is the recommendation, by the table of the rules, and what the owner trades.
func adviceText(p plan.Project) string {
	const (
		none    = "No recommendation yet. "
		parts   = " {sub} A fixed rule makes this sentence. It compares what fixes advisories, without the forced versions. It does not know how much work a major upgrade is."
		options = " {sub} A fixed rule makes this sentence. It compares what stays open at the end of each plan, the worst severity first. It does not know how much work a major upgrade is."
	)
	if p.Shape == plan.ShapeOneStack {
		return "Recommended: merge the plan in the order below, as far as its tests pass."
	}
	if p.Shape == plan.ShapeFork {
		trade := " The trade: " + tradeOfForkText(p)
		if slices.ContainsFunc(p.Ends, func(e plan.End) bool { return e.Cleared.Basis != plan.BasisEvaluated }) {
			return none + "The rule for two plans compares two ends that were each judged with all their steps in place, and here at least one was not." + trade
		}
		if p.Beside == nil || len(p.Beside.Severity) != 3 {
			return none + "The rule for two plans compares the severities of what stays open at the end of each, and this record does not hold them." + trade
		}
		worst := func(r plan.SeverityRow) []int {
			return []int{r.Critical, r.High, r.Critical + r.High + r.Moderate + r.Low + r.Unknown}
		}
		text := "Recommended: Option A, if its tests pass."
		if slices.Compare(worst(p.Beside.Severity[2]), worst(p.Beside.Severity[1])) < 0 {
			text = "Recommended: Option B, if its tests pass. Option A if they do not."
		}
		return text + trade + options
	}
	trade := ""
	if twoPhases(p) {
		trade = " The trade: " + tradeOfPhasesText(p)
	}
	switch credit := partOf(p, plan.PlaceOptionB).Clears.Value; {
	case credit == nil:
		return none + "The rule compares what the parts fix, and Audit has not worked that out." + trade
	case endsDisagree(p):
		return none + "What Audit credits to Phase 2 and the counts at the two ends do not agree." + trade
	case *credit == 0 && twoPhases(p):
		apart := when(len(where(where(p.Steps, at(plan.PlaceOptionB)), forcedStep)) > 0, ", apart from its forced versions")
		return "Recommended: stop after Phase 1. Audit credits Phase 2 with no fix" + apart + "." + trade + parts
	case *credit == 0:
		return "Recommended: do not merge " + map[bool]string{true: "the major upgrade", false: "the plan"}[onlyMajor(p)] + ". Audit credits it with no fix." + parts
	case twoPhases(p):
		return "Recommended: merge Phase 1 first. Then go on with Phase 2 as far as its tests pass." +
			when(len(where(p.Steps, at(plan.PlaceOptionA))) > 0, " Leave out what Phase 1 marks for a stop there.") + trade + parts
	}
	if !onlyMajor(p) {
		return "Recommended: merge the plan in the order below, as far as its tests pass."
	}
	return "Recommended: merge the major upgrade, if its tests pass." + parts
}

// endsDisagree holds when the credits say that Phase 2 fixes nothing and the two ends that it does, or the other way
// round. The ends count the forced versions, so the credits do too. An end can also fall because Phase 2 leaves out steps
// of a stop after Phase 1: when all credits add up to both ends, nothing disagrees.
func endsDisagree(p plan.Project) bool {
	first, last := endAt(p, plan.PlaceOptionA), endAt(p, plan.PlaceOptionB)
	if !twoPhases(p) || first == nil || last == nil || first.Cleared.Value == nil || last.Cleared.Value == nil {
		return false
	}
	credit, known := creditOf(where(p.Steps, at(plan.PlaceOptionB)))
	return known && !fixesAddUp(p) && (credit > 0) != (*last.Cleared.Value > *first.Cleared.Value)
}

// costText is what a phase or an option costs, "" when that is nothing.
func costText(p plan.Project, c toldCard) string {
	var out []string
	switch rework := reworkText(p, c); {
	case strings.HasPrefix(rework, "Likely"):
		out = append(out, "likely code changes")
	case strings.HasPrefix(rework, "Not known"):
		out = append(out, "perhaps code changes")
	}
	for _, r := range raisesOf(p, c) {
		out = append(out, map[bool]string{true: "a new build of " + titled(r.Name), false: "a new " + titled(r.Name) + " version"}[r.Change == plan.ChangeBuild])
	}
	return andText(out)
}

func costSentence(p plan.Project, c toldCard) string {
	if cost := costText(p, c); cost != "" {
		return c.name + " costs " + cost + "."
	}
	return "For " + c.name + " no code change is expected."
}

// easierText says what a new runtime brings, only when its support is known to be good and that of today ends or ended.
func easierText(p plan.Project, c toldCard) string {
	c.places = c.places[len(c.places)-1:]
	var out []string
	for _, r := range raisesOf(p, c) {
		if p.Beside == nil || r.Change != plan.ChangeRaise {
			continue
		}
		for _, s := range p.Beside.Support {
			if s.Runtime == nil || *s.Runtime != r.ID || s.Today == nil || s.LowerBound || s.Suggested == nil || s.Suggested.Line != r.TargetLine || s.Suggested.Status != plan.StatusSupported {
				continue
			}
			today, name := titled(s.Name)+" "+s.Today.Line, titled(s.Name)+" "+s.Suggested.Line+" is supported"
			if s.Suggested.End != nil {
				name += " until " + *s.Suggested.End
			}
			switch end := deref(s.Today.End, ""); {
			case s.Today.Status == plan.StatusEOL && end != "":
				out = append(out, name+", and support of "+today+" ended on "+end)
			case s.Today.Status == plan.StatusEOL:
				out = append(out, name+", and "+today+" no longer is")
			case s.Today.Status == plan.StatusEnding && end != "":
				out = append(out, name+", and support of "+today+" ends on "+end)
			case s.Today.Status == plan.StatusEnding:
				out = append(out, name+", and "+today+" only for a short time")
			}
		}
	}
	if len(out) == 0 {
		return ""
	}
	return " It also makes future upgrades and maintenance easier: " + strings.Join(out, "; ") + "."
}

func tradeOfPhasesText(p plan.Project) string {
	second := cardsOf(p)[1]
	first, sure := firstFixes(p)
	n, known := secondFixes(p)
	end := endAt(p, plan.PlaceOptionB).Cleared.Value
	text := ""
	switch cost := costText(p, second); {
	case known && cost != "":
		text = fmt.Sprintf("Phase 2 fixes %d more, and costs %s.", n, cost)
	case known:
		text = fmt.Sprintf("Phase 2 fixes %d more, and no code change is expected.", n)
	case sure && end != nil:
		text = fmt.Sprintf("With Phase 2 fewer are fixed: %d and not %d. ", *end, first) + costSentence(p, second)
	default:
		text = "How much Phase 2 fixes was not worked out. " + costSentence(p, second)
	}
	return text + easierText(p, second)
}

func tradeOfForkText(p plan.Project) string {
	a, b := endAt(p, plan.PlaceOptionA).Cleared.Value, endAt(p, plan.PlaceOptionB).Cleared.Value
	text := "Both fix the same number."
	switch {
	case a == nil || b == nil:
		text = "Which option fixes more was not worked out."
	case *a > *b:
		text = fmt.Sprintf("Option A fixes %d more.", *a-*b)
	case *b > *a:
		text = fmt.Sprintf("Option B fixes %d more.", *b-*a)
	}
	return text + " " + costSentence(p, cardsOf(p)[1]) + easierText(p, cardsOf(p)[1]) + " " + costSentence(p, cardsOf(p)[0]) + easierText(p, cardsOf(p)[0])
}

// ---- the bar ----

// piece is a part of the bar: a number of packages and what becomes of them.
type piece struct {
	class, said string
	x, width    int
	number      int
}

// barPieces cuts a line of 1000 into the shares of today's count: one line for a plan, and one for each option of a
// fork. A bar stands only when each share is known, and the two of a fork stand together.
func barPieces(p plan.Project) [][]piece {
	var bars [][]piece
	cards := cardsOf(p)
	if p.Shape != plan.ShapeFork {
		cards = cards[len(cards)-1:]
	}
	for _, c := range cards {
		end := endAt(p, c.end).Cleared.Value
		if p.Affected.Value == nil || *p.Affected.Value == 0 || end == nil || *end > *p.Affected.Value {
			return nil
		}
		all := []piece{{class: c.class, said: map[bool]string{true: c.name, false: "fixed"}[p.Shape == plan.ShapeFork], number: *end}}
		if twoPhases(p) {
			first, _ := firstFixes(p)
			second, known := secondFixes(p)
			if !known {
				return nil
			}
			all = []piece{{class: "a", said: "Phase 1", number: first}, {class: "b", said: "Phase 2", number: second}}
		}
		x := 0
		var bar []piece
		for _, one := range append(all, piece{class: "open", said: "open", number: *p.Affected.Value - *end}) {
			if one.number > 0 {
				one.x, one.width = x, max(2, 1000*one.number / *p.Affected.Value)
				x += one.width
				bar = append(bar, one)
			}
		}
		bars = append(bars, bar)
	}
	return bars
}

func (b piece) text() string { return fmt.Sprintf("%d %s", b.number, b.said) }

// fits holds when the text has room on its piece: a letter is about 8 wide, and 4 stay free on each side.
func (b piece) fits() bool { return b.width >= 8*len(b.text())+8 }

func barText(r plan.Record, p plan.Project) string {
	bars := barPieces(p)
	if len(bars) == 0 {
		return ""
	}
	text := regionText(map[bool]string{true: "The two options as bars", false: "The plan as a bar"}[p.Shape == plan.ShapeFork], r, p)
	for _, bar := range bars {
		var said []string
		drawing := ""
		for _, one := range bar {
			said = append(said, one.text())
			drawing += " {fill-" + one.class + "}" + when(one.fits(), " {on-"+one.class+"} "+one.text())
		}
		text += " {svg} {bar} {role img} {label " + upper(unitsText(p)) + ": " + strings.Join(said, ", ") + "}" + drawing
	}
	return text
}

// ---- a project without a plan ----

func noPlanText(r plan.Record, p plan.Project) string {
	text := " {lead} No ordered plan. " + noPlanSaid[p.NoPlan.Reason]
	if p.NoPlan.Reason == plan.NoPlanNotPlaced {
		text += " " + checkSaid[p.NoPlan.About]
	}
	text += lookText(p.NoPlan.Look)
	var pins [][]string
	if p.Beside != nil {
		for _, pin := range p.Beside.Pins {
			pins = append(pins, []string{pin.Package, pin.Today, pin.Fixed})
		}
	}
	if len(pins) == 0 && (p.NoPlan.Reason == plan.NoPlanProjectNotAudited || p.Affected.Value != nil && *p.Affected.Value == 0) {
		return text // nobody counted, or nothing is affected
	}
	fixed, more := "No release with a fix is in the record", ""
	if n := len(pins); n > 0 {
		fixed = "A release with a fix for " + many(n, "pinned package", "pinned packages")
		more = " {note} This list is not everything. It has only the packages for which Audit found a release with a fix. A package without one can be the most severe."
		if p.Affected.Value != nil && n <= *p.Affected.Value {
			fixed = fmt.Sprintf("A release with a fix for %d of %s", n, unitText(p, *p.Affected.Value))
			more = ""
			if left := *p.Affected.Value - n; left > 0 {
				more = " {note} " + many(left, "more has", "more have") + " no release with a fix in this list. " + map[bool]string{true: "It", false: "They"}[left == 1] + " can be the most severe. See the audit report."
			}
		}
	}
	text += " {cards one} {card plain} {h3} What Audit has instead {big} " + fixed + " Rework Not known. To review No pull request is planned here."
	if len(pins) > 0 {
		text += " {h3} Releases with a fix" + regionText("Pinned packages with a fixed release", r, p) + tableText([]string{"Package", "Pinned today", "Release with a fix"}, pins...)
	}
	return text + more
}
