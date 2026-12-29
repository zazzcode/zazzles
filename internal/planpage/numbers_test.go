package planpage

import (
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
// reader, and TestBarsHaveTheirShareOfTheLongest reads each number. Every other attribute and every class is told.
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
	head, body, _ := strings.Cut(doc, "</head>")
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

// TestWholePageIsRetold compares every page with its second computation.
func TestWholePageIsRetold(t *testing.T) {
	seen, differ := map[string]int{}, 0
	for _, at := range allPages(t) {
		got, want := told(at.doc), flat(pageText(at.record))
		if got != want {
			differ++
		}
		if got != want && differ <= 3 { // one changed sentence stands on every page
			from := 0
			for from < min(len(got), len(want)) && got[from] == want[from] {
				from++
			}
			around := func(text string) string {
				return strings.ToValidUTF8(text[max(0, from-160):min(len(text), from+240)], "")
			}
			t.Errorf("%s differs at %d:\n got … %s …\nwant … %s …", at.name, from, around(got), around(want))
		}
		for _, sentence := range rareSentences {
			if strings.Contains(want, sentence) {
				seen[sentence]++
			}
		}
	}
	if differ > 3 {
		t.Errorf("%d more pages differ", differ-3)
	}
	for _, sentence := range rareSentences {
		if seen[sentence] == 0 {
			t.Errorf("no record shows %q", sentence)
		}
	}
}

// rareSentences are those that a record must have for the comparison to say something of them.
var rareSentences = []string{onlyInA, onlyInB, noneNeeds, " Stands on ", "Open after each of the two", "Open only after", "Open after everything", "that waits for the change of",
	"after the first place to stop: not worked out", "for the runtime of today", "on a line that is not known", "Option A, if its trial holds.", "Option B, if its trial holds.",
	"judged with all their steps in place, and here", "this record does not hold them", "Audit has not worked that out", "Do not merge the major upgrade.", "Stop at the first place",
	"Merge the major upgrade", "Go up as far", "passed over as too young: ", "parts of this page raise it", "in no plan, so", "with changes that are not in that revision", "its address is not known",
	"No step writes a release.", "None is saved.", "no state is saved", "Not in this record.", "their sums did not hold", "at least one step leaves", "is not known from the versions",
	"none of its steps leaves", "Common pull requests: 1 step waits", "Only for Option A: 2 steps wait", "This is a forced version", "Section 5 has no package", "None of the advisories that Audit found",
	"nothing of what Audit found", "Nothing of what Audit found", "so there is no bar", "Not known: " + noCount, "Not known: " + tooMany, "not known, because " + tooMany}

// ---- the second computation of a page ----

// headText is the head of a section, with its number when it has one.
func headText(level, id, text string) string {
	return " {" + level + "} {#" + id + "} " + regexp.MustCompile(`^\d `).ReplaceAllString(text, "{num} $0")
}

// cardText is the head of a card of section 1.
func cardText(class, head string) string { return " {" + class + "} {h4} " + head + " " }

// linkText gives a text with its address, when that is one that the page may link.
func linkText(text string, address *string) string {
	if address == nil || !regexp.MustCompile(`^https://[a-z0-9.-]+(/|$)`).MatchString(*address) {
		return " " + text
	}
	return " " + text + " [→ " + *address + "]"
}

// tableText tells a table. A class of a column stands before its head, and that of a number before each cell too.
func tableText(heads []string, rows ...[]string) string {
	text := ""
	for _, head := range heads {
		text += " {scope col} " + head
	}
	for _, row := range rows {
		for i, cell := range row {
			name := heads[i][strings.LastIndex(heads[i], "}")+1:]
			text += " ‹" + strings.TrimSpace(name) + "› "
			if i == 0 {
				text += "{scope row} "
			} else if strings.HasPrefix(heads[i], "{n}") {
				text += "{n} "
			}
			text += cell
		}
	}
	return text
}

func projectText(p plan.Project) string { return p.Dir + " (" + p.Ecosystem + ")" }

// regionText is the name of what scrolls, with its project when there are several.
func regionText(name string, r plan.Record, p plan.Project) string {
	if len(r.Projects) > 1 {
		name += ", project " + projectText(p)
	}
	return " {role region} {label " + name + "} {tabindex 0} "
}

func pageText(r plan.Record) string {
	const product = "Zazzles · Dependency Audit · Remediation Plan"
	text := r.Identity.Target + " · Dependency Audit · Remediation Plan {logo} {aria-hidden true} Z " + product + " {h1} " + r.Identity.Target + " {sub} " + aboutText(r) + navText(r) +
		" {stage} Stage 1: from Audit's data alone. Nothing was installed, built or tested, and no pull request exists. The grouping into pull requests is a proposal. " +
		"{#agent-is-behind} The remediation Agent does not work from this page yet. It takes its steps and their order from Audit's other files, so " +
		"its pull requests can be grouped and ordered in another way than here. Read what each one says it stands on before you merge it."
	if len(r.Projects) > 1 {
		text += tableOfProjectsText(r)
	}
	for i, p := range r.Projects {
		id := fmt.Sprintf("p%d", i+1)
		text += headText("h2", id, "Project "+projectText(p))
		if p.NoPlan != nil {
			text += " " + noPlanText(r, p, id)
		} else {
			text += unitLine(p) + headText("h3", id+"-decide", "1 What you must decide ") + decideText(p) +
				headText("h3", id+"-picture", "2 The picture of the plan ") + treeText(p) + barsText(r, p) +
				headText("h3", id+"-requests", "3 Each pull request") + rowsText(r, p)
		}
		text += warningsText(r, p, id)
		if p.NoPlan == nil {
			text += headText("h3", id+"-open", "5 What stays open after everything, and why ") + staysText(p) + staysTablesText(r, p)
		}
	}
	return text + sourceText(r) + referencesText(r) + " One file, no script, no network."
}

func unitLine(p plan.Project) string {
	return " {sub} Every number in this part counts " + unitOf(p) + " that Audit found, where it names nothing else."
}

// ---- section 1 ----

func decideText(p plan.Project) string {
	text := " {card} " + decisionText(p)
	if p.Shape == plan.ShapeFork {
		text += cardText("card question", "What the two options decide differently") + questionText(p)
	}
	text += " {options}" + columnsText(p) + cardText("card recommend", "Recommendation at this stage") + adviceText(p)
	if word := wordText(p); word != "" {
		text += cardText("card word", "Needs your word") + word
	}
	if major := majorCardText(p); major != "" {
		text += cardText("card major", "Major upgrade") + major
	}
	return text
}

func columnsText(p plan.Project) string {
	type column struct{ color, title, place string }
	columns := []column{{"a", "Option A", plan.PlaceOptionA}, {"b", "Option B", plan.PlaceOptionB}}
	switch {
	case p.Shape == plan.ShapeOneStack:
		columns = []column{{"a", "One stack", plan.PlaceCommon}}
	case hasTwoStops(p):
		columns[0].title, columns[1].title = "First place to stop · Option A", "Second place to stop · Option B"
		if len(p.Ends) == 1 {
			columns[0].title += " (derived)"
		}
	case p.Shape == plan.ShapeMigrationAlone:
		columns = columns[1:]
	}
	text := ""
	for _, c := range columns {
		steps, end := upTo(p, c.place), endAt(p, c.place)
		text += " {opt " + c.color + "} {h4} " + c.title
		open := "Not worked out for this part alone."
		if end == nil || end.Cleared.Value == nil {
			text += " {not-worked-out} " + open + byParts(p, steps, func(begin string, part plan.Part, own []plan.Step) string {
				ordinary, forced := where(own, ordinaryStep), where(own, forcedStep)
				credits, beside := "", ""
				if len(own) == len(steps) {
					begin = " " // the column has nothing else
				}
				if len(ordinary) > 0 && part.Clears.Value != nil {
					credits, beside = begin+creditText(p, ordinary, part.Clears, theseText(len(ordinary), "step")), map[bool]string{true: " beside it", false: " beside them"}[len(ordinary) == 1]
				}
				if len(forced) > 0 && part.ForcedClears.Value != nil {
					credits += begin + creditText(p, forced, part.ForcedClears, "the "+forcedText(len(forced))+beside)
				}
				return credits
			})
		} else {
			here := map[bool]string{true: " up to here"}[len(p.Ends) > 1]
			text += " {big} " + ofText(p, *end.Cleared.Value) + " cleared when every planned pull request" + here + " is merged" + withText(steps)
			open = leavesOpenText(p, *end)
		}
		if c.place == plan.PlaceOptionA && len(p.Ends) == 1 {
			text += " {sub} Derived: These are the steps of Audit's plan that stay inside their line. Audit did not search again with that limit, " +
				"so a smaller or a forced step inside a line can be missing."
		}
		text += " Steps " + stepsAndForced(steps) + ". Leaves open " + open + " Costs " + costsText(p, c.place) + " Risks " + risksText(p, c.place)
	}
	return text
}

func leavesOpenText(p plan.Project, end plan.End) string {
	if p.Affected.Value == nil {
		return "Not known: " + noCount
	}
	left := *p.Affected.Value - *end.Cleared.Value
	switch {
	case left < 0:
		return "Not known: " + tooMany
	case left == 0:
		return unitText(p, 0) + "."
	case p.Beside == nil:
		return unitText(p, left) + ". By severity: " + missingText(p)
	}
	at := slices.IndexFunc(p.Beside.Severity, func(r plan.SeverityRow) bool { return r.At == end.Place })
	return unitText(p, left) + ": " + severityText(p.Beside.Severity[at]) + "."
}

func majorCardText(p plan.Project) string {
	var ordinary []plan.Step
	for _, u := range p.Units {
		if u.Kind == plan.UnitSteps && u.Place == plan.PlaceOptionB {
			ordinary = append(ordinary, unitSteps(p, u)...)
		}
	}
	if len(ordinary) == 0 {
		return ""
	}
	text := " Only for Option B"
	if len(where(ordinary, func(s plan.Step) bool { return s.Line == plan.LineLeaves || s.Line == plan.LineNotStated })) == 0 {
		text = ""
	}
	add := func(one, more string, fits func(line string) bool) {
		if steps := where(ordinary, func(s plan.Step) bool { return fits(s.Line) }); len(steps) > 0 {
			text += " " + many(len(steps), "step "+one, "steps "+more) + " " + namesText(steps)
		}
	}
	add("leaves its version line:", "leave their version line:", func(line string) bool { return line == plan.LineLeaves })
	add("of which it is not known whether it leaves its line:", "of which it is not known whether they leave their line:", func(line string) bool { return line == plan.LineNotStated })
	add("does not leave its version line:", "do not leave their version line:", func(line string) bool { return line != plan.LineLeaves && line != plan.LineNotStated })
	return text + " " + majorText(p)
}

// ---- section 3 ----

func rowsText(r plan.Record, p plan.Project) string {
	var rows [][]string
	for _, row := range rowsOfRecord(p) {
		u, steps := row.units[0], unitSteps(p, row.units...)
		on, stands, what := "on "+row.on, "", "step"
		if u.Kind == plan.UnitForced {
			what, stands = "forced version", " Stands for "+requestText(len(row.units))+"."
			if len(row.units) > 1 {
				on = "each " + on
			}
		}
		tag := map[string]string{plan.PlaceOptionA: "{tag a} ", plan.PlaceOptionB: "{tag b} "}[u.Place]
		if tag == "" {
			tag = "{tag} "
		}
		cells := []string{tag + row.name + " " + titleText(p, row) + " {sub} " + on + stands + placeNote(p, u), "", "Nothing by itself.", "", stateText(p, u)}
		switch u.Kind {
		case plan.UnitTests:
			cells[1], cells[3] = "Working tests for the application, so that a later pull request can fail them. Audit did not look for tests.", "Not known until they are written."
		case plan.UnitRuntime:
			cells[1], cells[3] = changeText(p, runtimeOf(p, u.Runtime))+" "+waitsText(p, u, "", namesText), "Not known at this stage."
		default:
			cells[1], cells[2], cells[3] = many(len(steps), what, what+"s")+" {ol} {steps}", clearsText(p, u, steps, what), filesText(steps)
			if len(steps) <= 3 {
				cells[1] = "{open} " + cells[1]
			}
			cells[1] = "{details} " + cells[1]
			for _, s := range steps {
				cells[1] += " {step} " + stepText(p, s)
			}
			cells[1] += openLines(steps, what)
		}
		rows = append(rows, cells)
	}
	return " {sub} All are planned. No pull request exists yet, so the column “State” has no link." + " {scroll}" + regionText("Each pull request", r, p) + "{wide}" +
		tableText([]string{"{w20} Pull request", "What it changes", "{w20} What it clears", "{w12} Size", "{w20} State"}, rows...)
}

// clearsText is what a row clears. A count of the part holds for the row that has all of the part's steps.
func clearsText(p plan.Project, u plan.Unit, steps []plan.Step, what string) string {
	fits, judged := ordinaryStep, partOf(p, u.Place).Clears
	if u.Kind == plan.UnitForced {
		fits, judged = forcedStep, partOf(p, u.Place).ForcedClears
	}
	if whole := where(p.Steps, func(s plan.Step) bool { return s.Place == u.Place && fits(s) }); len(whole) != len(steps) {
		judged = plan.Count{}
	}
	if judged.Open != nil {
		return openText(*judged.Open)
	}
	return creditText(p, steps, judged, theseText(len(steps), what))
}

// ---- the bars ----

var bandWords = []string{"Critical", "High", "Moderate", "Low", "Unknown"}

func bandNumbers(r plan.SeverityRow) []int {
	return []int{r.Critical, r.High, r.Moderate, r.Low, r.Unknown}
}

func sumOf(numbers []int) int {
	sum := 0
	for _, n := range numbers {
		sum += n
	}
	return sum
}

// shareOf is the width of a number in the bars, of which the longest has 590.
func shareOf(p plan.Project, n int) int {
	most := 0
	for _, r := range p.Beside.Severity {
		most = max(most, sumOf(bandNumbers(r)))
	}
	return max(2, n*590/most)
}

func barsText(r plan.Record, p plan.Project) string {
	text := " {h4} By severity, before and after "
	if p.Beside == nil {
		return text + missingText(p)
	}
	if len(p.Beside.Severity) == 0 {
		return text + unitText(p, 0) + " today, so there is no bar."
	}
	units := unitOf(p)
	name, drawing, heads, rows := strings.ToUpper(units[:1])+units[1:]+" by severity.", "", []string{"State"}, [][]string{}
	text += " {fig}" + regionText("Bars by severity", r, p) + "{legend}"
	for _, word := range bandWords {
		text += " {svg} {aria-hidden true} {s-" + strings.ToLower(word) + "} " + word
		heads = append(heads, "{n} "+word)
	}
	for _, at := range p.Beside.Severity {
		label := "Today"
		if at.At != plan.AtToday {
			label = "After " + placeText(p, at.At)
		}
		row, all := []string{label}, unitText(p, sumOf(bandNumbers(at)))
		drawing += " {label} " + label
		for i, n := range bandNumbers(at) {
			row = append(row, strconv.Itoa(n))
			if n == 0 {
				continue
			}
			class := strings.ToLower(bandWords[i])
			drawing += fmt.Sprintf(" {s-%s} %s: %d %s", class, label, n, bandWords[i])
			if number := strconv.Itoa(n); shareOf(p, n) >= 6+9*len(number) { // a digit has a width of 9
				drawing += " {n-" + class + "} " + number
			}
		}
		drawing += " {label} " + all
		name += " " + label + " " + all + "."
		rows = append(rows, append(row, strconv.Itoa(sumOf(bandNumbers(at)))))
	}
	text += " {sub} Each " + unitText(p, 1)[2:] + " counts once, by its highest severity today. {svg} {bars} {role img} {label " + name + "}" + drawing
	switch {
	case hasTwoStops(p) && len(p.Ends) == 1:
		text += " After the first place to stop: not worked out for this part alone."
	case p.Shape == plan.ShapeFork && len(where(p.Steps, func(s plan.Step) bool { return s.Place == plan.PlaceCommon })) > 0:
		text += " After the common pull requests: not worked out for this part alone."
	}
	return text + " {details} The same numbers as a table {scroll}" + regionText("The numbers by severity", r, p) + "{caption} All numbers count " + units + "." +
		tableText(append(heads, "{n} Together"), rows...)
}

// TestBarsHaveTheirShareOfTheLongest reads each number that told leaves out of the drawing of the bars.
func TestBarsHaveTheirShareOfTheLongest(t *testing.T) {
	place := regexp.MustCompile(`<(svg|rect|text)([^>]*)>`)
	eachPlan(t, func(t *testing.T, p plan.Project, doc, id string) {
		var want, got []string
		if p.Beside != nil && len(p.Beside.Severity) > 0 {
			for range bandWords {
				want = append(want, "svg 0 0 12 12", "rect 12 12 2")
			}
			want = append(want, fmt.Sprintf("svg 0 0 1000 %d", 8+44*len(p.Beside.Severity)))
			for i, r := range p.Beside.Severity {
				x, y := 230, 8+44*i
				want = append(want, fmt.Sprintf("text 218 %d end", y+19))
				for _, n := range bandNumbers(r) {
					if n == 0 {
						continue
					}
					share := shareOf(p, n) // and a gap of 2 to the next
					want = append(want, fmt.Sprintf("rect %d %d %d 28", x, y, max(1, share-2)))
					if share >= 6+9*len(strconv.Itoa(n)) {
						want = append(want, fmt.Sprintf("text %d %d middle", x+share/2, y+19))
					}
					x += share
				}
				want = append(want, fmt.Sprintf("text %d %d", x+8, y+19))
			}
		}
		for _, found := range place.FindAllStringSubmatch(part(t, doc, id+"-picture"), -1) {
			numbers := found[1]
			for _, attribute := range attributeForm.FindAllStringSubmatch(found[2], -1) {
				if slices.Contains(outside, attribute[1]) {
					numbers += " " + attribute[2]
				}
			}
			got = append(got, numbers)
		}
		if !slices.Equal(got, want) {
			t.Errorf("the drawings have the places %q, want %q", got, want)
		}
	})
}

// eachPlan calls check for each project with a plan, with the page and the number of the project.
func eachPlan(t *testing.T, check func(t *testing.T, p plan.Project, doc, id string)) {
	for _, at := range allPages(t) {
		for i, p := range at.record.Projects {
			if p.NoPlan == nil {
				t.Run(at.name+" "+p.Dir, func(t *testing.T) { check(t, p, at.doc, fmt.Sprintf("p%d", i+1)) })
			}
		}
	}
}

// TestWarningsAgreeWithTheColumns reads only the page. What section 4 says of the common pull requests and of what
// one option has alone is together what section 1 says of the end of that option, and never more.
func TestWarningsAgreeWithTheColumns(t *testing.T) {
	kinds := []struct{ above, below string }{ // the risks of a column, and the lines of section 4
		{`(\d+) steps? leaves? (?:its|their) version line, so code changes are likely\.`, `(\d+) steps? leaves? (?:its|their) version line, so`},
		{`(\d+) forced versions? leaves? (?:its|their) version line\.`, `(\d+) forced versions? leaves? (?:its|their) version line:`},
		{`(\d+) packages? moves? across`, `(\d+) packages? moves? across`},
		{`(\d+) forced versions?: at least one library`, `(\d+) forced versions?\. (?:It gives|Each gives)`},
		{`For (\d+) forced versions? it is not known`, `Whether a library accepts (\d+) forced`},
	}
	sum := func(form, text string) int {
		n := 0
		for _, found := range regexp.MustCompile(form).FindAllStringSubmatch(text, -1) {
			one, _ := strconv.Atoi(found[1])
			n += one
		}
		return n
	}
	forks := map[string]int{}
	eachPlan(t, func(t *testing.T, p plan.Project, doc, id string) {
		warnings := plain(part(t, doc, id+"-warnings"))
		for _, column := range strings.Split(part(t, doc, id+"-decide"), `<section class="opt `)[1:] {
			text, _, _ := strings.Cut(column, "</section>")
			own := map[bool]string{true: "Only for Option A: ", false: "Only for Option B: "}[strings.HasPrefix(column, "a")]
			for _, kind := range kinds {
				begin := `(?:Common pull requests: |` + own + `)`
				if p.Shape == plan.ShapeOneStack {
					begin = ""
				}
				if above, below := sum(kind.above, plain(text)), sum(begin+kind.below, warnings); above != below {
					t.Errorf("%q: section 1 has %d and section 4 %d", kind.above, above, below)
				} else if above > 0 && p.Shape == plan.ShapeFork {
					forks[kind.above]++
				}
			}
		}
	})
	for _, kind := range kinds {
		if forks[kind.above] < 5 {
			t.Errorf("%q: only %d numbers of a fork were compared", kind.above, forks[kind.above])
		}
	}
}

// TestNoListTakesInBothOptions reads only the page of a fork of which no two parts share a word. Only one option is
// merged, so nothing that the page says in one piece names something of both, and each option is named by itself.
func TestNoListTakesInBothOptions(t *testing.T) {
	doc := drawn(t, twoPlans(t))
	names := map[string]*regexp.Regexp{"west": regexp.MustCompile(`\bwest-|\bA, \d of`), "east": regexp.MustCompile(`\beast-|\bB, \d of`), "trunk": regexp.MustCompile(`\btrunk-|\bPR [2-9]`)}
	seen := map[string]int{}
	for _, form := range []string{`<details.*?</details>`, `<table.*?</table>`, `<p.*?</p>`, `<li.*?</li>`, `<dd.*?</dd>`} {
		for _, piece := range regexp.MustCompile(`(?s)`+form).FindAllString(doc, -1) {
			if strings.Contains(piece, ">What it changes<") || strings.HasPrefix(form, "<li") && strings.Contains(piece, "<p") {
				continue // the table of section 3 has a row for each, and an entry with paragraphs is read by those
			}
			text := plain(piece)
			for part, name := range names {
				if name.MatchString(text) {
					seen[part]++
				}
			}
			if names["west"].MatchString(text) && names["east"].MatchString(text) {
				t.Errorf("one piece names both options: %s", short(text))
			}
		}
	}
	for part := range names {
		if seen[part] < 20 {
			t.Errorf("only %d pieces name something of %s", seen[part], part)
		}
	}
}
