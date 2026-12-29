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

// outside lists what told leaves out. Anything that is neither here nor in told comes out as it stands, and then
// the page differs from its second computation. No color is here: each one is told with the word that it repeats.
var outside = struct{ classes, attributes []string }{
	classes: strings.Fields("logo sub num base card checked options scroll wide w20 w12 n fig level tree legend bars label steps " + // size and place
		"form mark request step unasked"), // no style at all
	attributes: strings.Fields("viewBox x y width height rx text-anchor " + // places in a drawing: TestBarsHaveTheirShareOfTheLongest
		"role tabindex scope aria-hidden"), // for a keyboard and a screen reader: TestPageStructure
}

var (
	tagForm       = regexp.MustCompile(`^(/?)([a-z0-9]+)(.*)$`)
	attributeForm = regexp.MustCompile(`([a-zA-Z-]+)(?:="([^"]*)")?`)
)

// told gives what a reader gets from a page, in its order: each text, and in a stable form what stands beside it.
// "{warn info}" is a class, "{#p1}" the target of a link, "{label …}" a name that is read aloud, "{open}" an open
// fold, "[→ …]" where the link before it leads, and "‹Package›" the head of the column in which a cell stands. An
// element for code gives nothing, TestIdentifiersStandInCode asks for it, and no other element says more than
// its text.
func told(doc string) string {
	head, body, _ := strings.Cut(doc, "</head>")
	title := head[strings.Index(head, "<title>"):strings.Index(head, "</title>")]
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
		}
		if name != "code" {
			out.WriteString(" ")
		}
		for _, attribute := range attributeForm.FindAllStringSubmatch(tagged[3], -1) {
			switch key, value := attribute[1], attribute[2]; {
			case key == "class":
				words := slices.DeleteFunc(strings.Fields(value), func(word string) bool { return slices.Contains(outside.classes, word) })
				if len(words) > 0 {
					out.WriteString("{" + strings.Join(words, " ") + "} ")
				}
			case key == "href" && name == "a":
				href = value
			case key == "id":
				out.WriteString("{#" + value + "} ")
			case key == "aria-label":
				out.WriteString("{label " + value + "} ")
			case !slices.Contains(outside.attributes, key):
				out.WriteString("{" + strings.TrimSuffix(key+" "+value, " ") + "} ")
			}
		}
		if head := strings.TrimSpace(text); inHeads && head != "" {
			heads = append(heads, head)
		}
		out.WriteString(text)
	}
	return flat(html.UnescapeString(out.String()))
}

// TestWholePageIsRetold compares every page with its second computation.
func TestWholePageIsRetold(t *testing.T) {
	seen := map[string]int{}
	for _, at := range allPages(t) {
		got, want := told(at.doc), flat(pageText(at.record))
		if got != want {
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

func headText(id, text string) string { return " {#" + id + "} " + text }

// linkText gives a text with its address, when that is one that the page may link.
func linkText(text string, address *string) string {
	if address == nil || !regexp.MustCompile(`^https://[a-z0-9.-]+(/|$)`).MatchString(*address) {
		return " " + text
	}
	return " " + text + " [→ " + *address + "]"
}

func tableText(heads []string, rows ...[]string) string {
	text := " " + strings.Join(heads, " ")
	for _, row := range rows {
		for i, cell := range row {
			text += " ‹" + heads[i] + "› " + cell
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
	return " {label " + name + "} "
}

func pageText(r plan.Record) string {
	const product = "Zazzles · Dependency Audit · Remediation Plan"
	text := r.Identity.Target + " · Dependency Audit · Remediation Plan Z " + product + " " + r.Identity.Target + " " + aboutText(r) + navText(r) +
		" {stage} Stage 1: from Audit's data alone. Nothing was installed, built or tested, and no pull request exists. The grouping into pull requests is a proposal. " +
		"{#agent-is-behind} The remediation Agent does not work from this page yet. It takes its steps and their order from Audit's other files, so " +
		"its pull requests can be grouped and ordered in another way than here. Read what each one says it stands on before you merge it."
	if len(r.Projects) > 1 {
		text += tableOfProjectsText(r)
	}
	for i, p := range r.Projects {
		id := fmt.Sprintf("p%d", i+1)
		text += headText(id, "Project "+projectText(p))
		if p.NoPlan != nil {
			text += " " + noPlanText(r, p, id)
		} else {
			text += unitLine(p) + headText(id+"-decide", "1 What you must decide ") + decideText(p) +
				headText(id+"-picture", "2 The picture of the plan ") + treeText(p) + barsText(r, p) +
				headText(id+"-requests", "3 Each pull request") + rowsText(r, p)
		}
		text += warningsText(r, p, id)
		if p.NoPlan == nil {
			text += headText(id+"-open", "5 What stays open after everything, and why ") + staysText(p) + staysTablesText(r, p)
		}
	}
	return text + sourceText(r) + referencesText(r) + " One file, no script, no network."
}

func unitLine(p plan.Project) string {
	return " Every number in this part counts " + unitOf(p) + " that Audit found, where it names nothing else."
}

// ---- section 1 ----

func decideText(p plan.Project) string {
	text := decisionText(p)
	if p.Shape == plan.ShapeFork {
		text += " {question} What the two options decide differently " + questionText(p)
	}
	text += columnsText(p) + " {recommend} Recommendation at this stage " + adviceText(p)
	if word := wordText(p); word != "" {
		text += " {word} Needs your word" + word
	}
	if major := majorCardText(p); major != "" {
		text += " {major} Major upgrade" + major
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
		text += " {opt " + c.color + "} " + c.title
		open := "Not worked out for this part alone."
		if end == nil || end.Cleared.Value == nil {
			text += " {not-worked-out} " + open + byParts(p, steps, func(begin string, part plan.Part, steps []plan.Step) string {
				ordinary, forced := where(steps, ordinaryStep), where(steps, forcedStep)
				credits, beside := "", ""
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
			text += " Derived: These are the steps of Audit's plan that stay inside their line. Audit did not search again with that limit, " +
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
		cells := []string{tag + row.name + " " + titleText(p, row) + " " + on + stands + placeNote(p, u), "", "Nothing by itself.", "", stateText(p, u)}
		switch u.Kind {
		case plan.UnitTests:
			cells[1], cells[3] = "Working tests for the application, so that a later pull request can fail them. Audit did not look for tests.", "Not known until they are written."
		case plan.UnitRuntime:
			cells[1], cells[3] = changeText(p, runtimeOf(p, u.Runtime))+" "+waitsText(p, u, namesText), "Not known at this stage."
		default:
			cells[1], cells[2], cells[3] = many(len(steps), what, what+"s"), clearsText(p, u, steps, what), filesText(steps)
			if len(steps) <= 3 {
				cells[1] = "{open} " + cells[1]
			}
			for _, s := range steps {
				cells[1] += " " + stepText(p, s)
			}
			cells[1] += openLines(steps, what)
		}
		rows = append(rows, cells)
	}
	return " All are planned. No pull request exists yet, so the column “State” has no link." + regionText("Each pull request", r, p) +
		tableText([]string{"Pull request", "What it changes", "What it clears", "Size", "State"}, rows...)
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
	text := " By severity, before and after "
	if p.Beside == nil {
		return text + missingText(p)
	}
	if len(p.Beside.Severity) == 0 {
		return text + unitText(p, 0) + " today, so there is no bar."
	}
	units := unitOf(p)
	name, drawing, heads, rows := strings.ToUpper(units[:1])+units[1:]+" by severity.", "", []string{"State"}, [][]string{}
	text += regionText("Bars by severity", r, p)
	for _, word := range bandWords {
		text += " {s-" + strings.ToLower(word) + "} " + word
		heads = append(heads, word)
	}
	for _, at := range p.Beside.Severity {
		label := "Today"
		if at.At != plan.AtToday {
			label = "After " + placeText(p, at.At)
		}
		row, all := []string{label}, unitText(p, sumOf(bandNumbers(at)))
		drawing += " " + label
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
		drawing += " " + all
		name += " " + label + " " + all + "."
		rows = append(rows, append(row, strconv.Itoa(sumOf(bandNumbers(at)))))
	}
	text += " Each " + unitText(p, 1)[2:] + " counts once, by its highest severity today. {label " + name + "}" + drawing
	switch {
	case hasTwoStops(p) && len(p.Ends) == 1:
		text += " After the first place to stop: not worked out for this part alone."
	case p.Shape == plan.ShapeFork && len(where(p.Steps, func(s plan.Step) bool { return s.Place == plan.PlaceCommon })) > 0:
		text += " After the common pull requests: not worked out for this part alone."
	}
	return text + " The same numbers as a table" + regionText("The numbers by severity", r, p) + "All numbers count " + units + "." + tableText(append(heads, "Together"), rows...)
}

// TestBarsHaveTheirShareOfTheLongest reads the drawing, of which told has only the words.
func TestBarsHaveTheirShareOfTheLongest(t *testing.T) {
	piece := regexp.MustCompile(`<rect class="s-[a-z]+" x="(\d+)" y="(\d+)" width="(\d+)" height="28">`)
	eachPlan(t, func(t *testing.T, p plan.Project, doc, id string) {
		var want, got [][3]int
		if p.Beside != nil {
			for i, r := range p.Beside.Severity {
				x := 230
				for _, n := range bandNumbers(r) {
					if n > 0 { // and a gap of 2 to the next
						want = append(want, [3]int{x, 8 + 44*i, max(1, shareOf(p, n)-2)})
						x += shareOf(p, n)
					}
				}
			}
		}
		for _, found := range piece.FindAllStringSubmatch(part(t, doc, id+"-picture"), -1) {
			var at [3]int
			for i := range at {
				at[i], _ = strconv.Atoi(found[i+1])
			}
			got = append(got, at)
		}
		if !slices.Equal(got, want) {
			t.Errorf("the pieces have x, y and width %v, want %v", got, want)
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
	forks := 0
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
					forks++
				}
			}
		}
	})
	if forks < 50 {
		t.Errorf("only %d numbers of a fork were compared", forks)
	}
}
