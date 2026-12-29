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

// The tests of this file and of lists_test.go work out each number and each list of a page a second
// time, with recount_test.go, and compare it with the whole text of its place on the page.

// eachPlan calls check for each project with a plan, with the page and the number of the project.
func eachPlan(t *testing.T, check func(t *testing.T, p plan.Project, doc, id string)) {
	for _, at := range allPages(t) {
		name, r, doc := at.name, at.record, at.doc
		for i, p := range r.Projects {
			if p.NoPlan == nil {
				t.Run(name+" "+p.Dir, func(t *testing.T) { check(t, p, doc, fmt.Sprintf("p%d", i+1)) })
			}
		}
	}
}

func TestColumnsHaveTheNumbersOfTheRecord(t *testing.T) {
	eachPlan(t, func(t *testing.T, p plan.Project, doc, id string) {
		columns := strings.Split(part(t, doc, id+"-decide"), `<section class="opt `)[1:]
		places := []string{plan.PlaceOptionA, plan.PlaceOptionB}
		switch {
		case p.Shape == plan.ShapeOneStack:
			places = []string{plan.PlaceCommon}
		case p.Shape == plan.ShapeMigrationAlone && len(p.Ends) == 1:
			places = places[1:]
		}
		if len(columns) != len(places) {
			t.Fatalf("%d columns for %v", len(columns), places)
		}
		if p.Shape == plan.ShapeFork {
			for _, place := range places {
				own := where(p.Steps, func(s plan.Step) bool { return s.Place == place })
				has(t, "what is a plan's own", plain(part(t, doc, id+"-decide")), placeText(p, place)+" has "+stepsAndForced(own)+" of its own: "+namesText(own))
			}
		}
		for i, place := range places {
			column, _, _ := strings.Cut(columns[i], "</section>")
			got := map[string]string{}
			for _, line := range regexp.MustCompile(`(?s)<dt>(.*?)</dt><dd>(.*?)</dd>`).FindAllStringSubmatch(column, -1) {
				got[line[1]] = plain(line[2])
			}
			steps := upTo(p, place)
			is(t, place+", Steps", got["Steps"], stepsAndForced(steps)+".")
			is(t, place+", Costs", got["Costs"], costsText(p, place))
			is(t, place+", Risks", got["Risks"], risksText(p, place))

			at := slices.IndexFunc(p.Ends, func(e plan.End) bool { return e.Place == place })
			before, _, _ := strings.Cut(column, "<dl>")
			before = plain(before[strings.Index(before, "</h4>"):])
			if at < 0 || p.Ends[at].Cleared.Value == nil {
				is(t, place+", Leaves open", got["Leaves open"], "Not worked out for this part alone.")
				want := "Not worked out for this part alone."
				for _, of := range []string{plan.PlaceCommon, place} {
					own := where(p.Steps, func(s plan.Step) bool { return s.Place == of })
					ordinary, forced := where(own, ordinaryStep), where(own, forcedStep)
					if len(ordinary) > 0 && partOf(p, of).Clears.Value != nil {
						want += " " + creditText(p, ordinary, partOf(p, of).Clears, theseText(len(ordinary), "step"))
					}
					if len(forced) > 0 && partOf(p, of).ForcedClears.Value != nil {
						want += " " + creditText(p, forced, partOf(p, of).ForcedClears, "the "+forcedText(len(forced))+" beside them")
					}
				}
				before, _, _ = strings.Cut(before, " Derived:")
				is(t, place+", the count", before, want)
				continue
			}
			cleared := *p.Ends[at].Cleared.Value
			here := map[bool]string{true: " up to here"}[len(p.Ends) > 1]
			is(t, place+", the count", before, ofText(p, cleared)+" cleared when every planned pull request"+here+" is merged"+withText(steps))
			if p.Affected.Value == nil {
				is(t, place+", Leaves open", got["Leaves open"], "Not known: "+noCount)
				continue
			}
			affected := *p.Affected.Value
			open := unitText(p, affected-cleared)
			switch {
			case affected == cleared:
				open += "."
			case p.Beside == nil:
				open += ". By severity: " + missingText(p)
			default:
				open += ": " + severityText(p.Beside.Severity[at+1]) + "."
			}
			is(t, place+", Leaves open", got["Leaves open"], open)
		}
	})
}

func cellsOf(row string) []string {
	var out []string
	for _, cell := range regexp.MustCompile(`(?s)<t[hd]\b[^>]*>(.*?)</t[hd]>`).FindAllStringSubmatch(row, -1) {
		out = append(out, cell[1])
	}
	return out
}

func TestRowsHaveTheNumbersOfTheRecord(t *testing.T) {
	eachPlan(t, func(t *testing.T, p plan.Project, doc, id string) {
		rows := strings.Split(part(t, doc, id+"-requests"), `<tr class="request">`)[1:]
		wanted := rowsOfRecord(p)
		if len(rows) != len(wanted) {
			t.Fatalf("%d rows, want %d", len(rows), len(wanted))
		}
		for i, want := range wanted {
			cells := cellsOf(rows[i])
			u, steps := want.units[0], unitSteps(p, want.units...)
			what := "step"
			on, stands := "on "+want.on, ""
			if u.Kind == plan.UnitForced {
				what, stands = "forced version", " Stands for "+requestText(len(want.units))+"."
				if len(want.units) > 1 {
					on = "each " + on
				}
			}
			is(t, fmt.Sprintf("row %d, state", i), plain(cells[4]), stateText(p, u))
			is(t, fmt.Sprintf("row %d", i), plain(cells[0]), want.name+" "+titleText(p, want)+" "+on+stands+placeNote(p, u))
			switch u.Kind {
			case plan.UnitTests:
				is(t, want.name+", size", plain(cells[3]), "Not known until they are written.")
			case plan.UnitRuntime:
				is(t, want.name+", size", plain(cells[3]), "Not known at this stage.")
				text := noneNeeds
				if waiting := unitSteps(p, over(p, u.ID)...); len(waiting) > 0 {
					text = many(len(waiting), "step waits", "steps wait") + " for it: " + namesText(waiting)
				}
				is(t, want.name, plain(cells[1]), changeText(p, runtimeOf(p, u.Runtime))+" "+text)
			default:
				rowOfSteps(t, p, want.name, cells, steps, u.Kind == plan.UnitForced, what)
				continue
			}
			is(t, want.name+", clears", plain(cells[2]), "Nothing by itself.")
		}
	})
}

func rowOfSteps(t *testing.T, p plan.Project, name string, cells []string, steps []plan.Step, forced bool, what string) {
	t.Helper()
	// A count of the part holds for the row that has all of the part's steps.
	fits, judged := ordinaryStep, partOf(p, steps[0].Place).Clears
	if forced {
		fits, judged = forcedStep, partOf(p, steps[0].Place).ForcedClears
	}
	if whole := where(p.Steps, func(s plan.Step) bool { return s.Place == steps[0].Place && fits(s) }); len(whole) != len(steps) {
		judged = plan.Count{}
	}
	clears := creditText(p, steps, judged, theseText(len(steps), what))
	if judged.Open != nil {
		clears = "Not worked out for this part alone." + lookText(judged.Open.Look)
	}
	is(t, name+", clears", plain(cells[2]), clears)
	is(t, name+", size", plain(cells[3]), filesText(steps))

	list, below, _ := strings.Cut(cells[1], "</ol></details>")
	title, list, _ := strings.Cut(list, "</summary>")
	is(t, name+", the fold", plain(title), many(len(steps), what, what+"s"))
	if open := strings.Contains(cells[1], "<details open>"); open != (len(steps) <= 3) {
		t.Errorf("%s: the fold of %d steps is open: %v", name, len(steps), open)
	}
	items := strings.Split(list, `<li class="step">`)[1:]
	if len(items) != len(steps) {
		t.Fatalf("%s: %d steps, want %d", name, len(items), len(steps))
	}
	for i, s := range steps {
		is(t, name+", "+s.Name, plain(items[i]), stepText(p, s))
	}
	is(t, name+", what is open", plain(below), openLines(steps, what))
}

func TestBarsHaveTheNumbersOfTheRecord(t *testing.T) {
	eachPlan(t, func(t *testing.T, p plan.Project, doc, id string) {
		picture := part(t, doc, id+"-picture")
		_, bars, _ := strings.Cut(picture, "By severity, before and after")
		if p.Beside == nil {
			is(t, "without bars", plain(bars), missingText(p))
			return
		}
		if len(p.Beside.Severity) == 0 {
			is(t, "without bars", plain(bars), "0 "+unitText(p, 2)[2:]+" today, so there is no bar.")
			return
		}
		barsOf(t, p, picture)
	})
}

// barsOf compares each bar and each cell of the table behind the bars.
func barsOf(t *testing.T, p plan.Project, picture string) {
	t.Helper()
	kind := strings.ToUpper(unitText(p, 2)[2:3]) + unitText(p, 2)[3:]
	name := kind + " by severity."
	_, table, _ := strings.Cut(picture, "<table>")
	caption := regexp.MustCompile(`(?s)<caption>(.*?)</caption>`).FindStringSubmatch(table)
	is(t, "the caption", plain(caption[1]), "All numbers count "+unitText(p, 2)[2:]+".")
	alone := ""
	switch {
	case hasTwoStops(p) && len(p.Ends) == 1:
		alone = "After the first place to stop: not worked out for this part alone."
	case p.Shape == plan.ShapeFork && len(where(p.Steps, func(s plan.Step) bool { return s.Place == plan.PlaceCommon })) > 0:
		alone = "After the common pull requests: not worked out for this part alone."
	}
	_, below, _ := strings.Cut(picture, "</svg></div>")
	below, _, _ = strings.Cut(below, "<details>")
	is(t, "places without a bar", plain(below), alone)
	_, table, _ = strings.Cut(table, "<tbody>")
	rows := strings.Split(table, "<tr>")[1:]
	_, drawing, _ := strings.Cut(picture, `<svg class="bars"`)
	drawing, _, _ = strings.Cut(drawing, "</svg>")
	bars := strings.Split(drawing, `<text class="label" x="218"`)[1:]
	if len(rows) != len(p.Beside.Severity) || len(bars) != len(rows) {
		t.Fatalf("%d rows and %d bars for %d places", len(rows), len(bars), len(p.Beside.Severity))
	}
	words := []string{"Critical", "High", "Moderate", "Low", "Unknown"}
	numbers := func(r plan.SeverityRow) []int { return []int{r.Critical, r.High, r.Moderate, r.Low, r.Unknown} }
	most := 0
	for _, r := range p.Beside.Severity {
		sum := 0
		for _, n := range numbers(r) {
			sum += n
		}
		most = max(most, sum)
	}
	for i, r := range p.Beside.Severity {
		label := "Today"
		if i > 0 {
			label = "After " + placeText(p, r.At)
		}
		sum := 0
		cells := label
		for _, n := range numbers(r) {
			sum += n
			cells += " " + strconv.Itoa(n)
		}
		is(t, "the table of the bars", plain(rows[i]), cells+" "+strconv.Itoa(sum))

		pieces := regexp.MustCompile(`<rect class="s-[a-z]+" x="(\d+)" y="\d+" width="(\d+)" height="28"><title>(.*?)</title></rect>(?:<text class="n-[a-z]+"[^>]*>(\d+)</text>)?`).FindAllStringSubmatch(bars[i], -1)
		x := 230
		for j, n := range numbers(r) {
			if n == 0 {
				continue
			}
			if len(pieces) == 0 {
				t.Fatalf("%s has no piece for %s", label, words[j])
			}
			piece := pieces[0]
			pieces = pieces[1:]
			at, _ := strconv.Atoi(piece[1])
			width, _ := strconv.Atoi(piece[2])
			// A piece has its share of the longest bar, and a gap of 2 to the next.
			share := max(2, n*590/most)
			if at != x || width != max(1, share-2) {
				t.Errorf("%s, %s: a piece of %d at %d, want %d at %d", label, words[j], width, at, max(1, share-2), x)
			}
			x += share
			is(t, label, piece[3], fmt.Sprintf("%s: %d %s", label, n, words[j]))
			if piece[4] != "" {
				is(t, label+", the number in the bar", piece[4], strconv.Itoa(n))
			} else if width > 30 {
				t.Errorf("%s, %s: a piece of %d has no number", label, words[j], width)
			}
		}
		if len(pieces) > 0 {
			t.Errorf("%s has %d pieces more than severities", label, len(pieces))
		}
		if !strings.HasSuffix(plain(bars[i][strings.LastIndex(bars[i], "<text"):]), unitText(p, sum)) {
			t.Errorf("%s does not end with %s", label, unitText(p, sum))
		}
		name += " " + label + " " + unitText(p, sum) + "."
	}
	has(t, "the bars", picture, `role="img" aria-label="`+name+`"`)
}

// TestTableOfProjectsHasTheNumbersOfTheRecord reads the table that stands once, above the projects.
func TestTableOfProjectsHasTheNumbersOfTheRecord(t *testing.T) {
	seen := 0
	for _, at := range allPages(t) {
		name, r, doc := at.name, at.record, at.doc
		if len(r.Projects) < 2 {
			continue
		}
		table, _, _ := strings.Cut(doc[strings.Index(doc, "<caption>The projects"):], "</table>")
		rows := strings.Split(table, "<tr>")[2:]
		for i, p := range r.Projects {
			cells := cellsOf(rows[i])
			var cleared []string
			for _, end := range p.Ends {
				at, count := "", "not worked out"
				if len(p.Ends) > 1 {
					at = placeText(p, end.Place) + ": "
				}
				if end.Cleared.Value != nil {
					count = unitText(p, *end.Cleared.Value)
				}
				cleared = append(cleared, at+count+withText(upTo(p, end.Place)))
			}
			affected := "not worked out"
			if p.Affected.Value != nil {
				affected = unitText(p, *p.Affected.Value)
			}
			if p.NoPlan != nil {
				cleared = []string{"no plan"}
				if p.NoPlan.Reason == plan.NoPlanProjectNotAudited {
					affected = "not known: Audit did not audit this project"
				}
			}
			seen = max(seen, len(cleared))
			is(t, name+", affected", plain(cells[2]), affected)
			is(t, name+", cleared", plain(cells[3]), strings.Join(cleared, "; "))
		}
	}
	if seen < 2 {
		t.Error("no record has a project with two ends beside another project")
	}
}
