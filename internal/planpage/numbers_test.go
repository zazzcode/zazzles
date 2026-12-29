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
	for name, r := range everyPage(t) {
		doc := drawn(t, r)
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
			if at < 0 {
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
			cleared, affected := *p.Ends[at].Cleared.Value, *p.Affected.Value
			here := map[bool]string{true: " up to here"}[len(p.Ends) > 1]
			is(t, place+", the count", before, fmt.Sprintf("%d of %s cleared when every planned pull request%s is merged%s", cleared, unitText(p, affected), here, withText(steps)))
			open := unitText(p, affected-cleared)
			switch {
			case affected == cleared:
				open += "."
			case p.Beside == nil:
				open += ". By severity: Not in this record."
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
				if u.Place == plan.PlaceOptionA && p.Shape != plan.ShapeFork {
					stands += " Only if you stop here. Leave it out if you go on to the major upgrade."
				}
			}
			name := plain(cells[0])
			if !strings.HasPrefix(name, want.name+" ") || !strings.HasSuffix(name, " "+on+stands) {
				t.Errorf("row %d is %q, want %q … %q", i, name, want.name, on+stands)
			}
			switch u.Kind {
			case plan.UnitTests:
				is(t, want.name+", size", plain(cells[3]), "Not known until they are written.")
			case plan.UnitRuntime:
				is(t, want.name+", size", plain(cells[3]), "Not known at this stage.")
				if waiting := unitSteps(p, over(p, u.ID)...); len(waiting) > 0 {
					has(t, want.name, plain(cells[1]), many(len(waiting), "step waits", "steps wait")+" for it: "+namesText(waiting))
				} else {
					has(t, want.name, plain(cells[1]), "No step is known to need it, so it stands beside the stack.")
				}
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
	items := strings.Split(list, `<li class="step">`)[1:]
	if len(items) != len(steps) {
		t.Fatalf("%s: %d steps, want %d", name, len(items), len(steps))
	}
	for i, s := range steps {
		is(t, name+", "+s.Name, plain(items[i]), stepText(p, s))
	}
	// Each reason is said once for the steps that have it, with their number.
	open, said := map[string]int{}, map[string]int{}
	for _, s := range steps {
		reasons := map[string]bool{}
		for _, o := range s.Open {
			reasons[o.Reason] = true
		}
		for reason := range reasons {
			open[openWords[reason]]++
		}
	}
	for _, line := range regexp.MustCompile(`For (this|\d+ of (\d+)) [a-z ]+: (.*?) This concerns `).FindAllStringSubmatch(plain(below), -1) {
		n := 1
		if line[1] != "this" {
			n, _ = strconv.Atoi(strings.Fields(line[1])[0])
			if line[2] != strconv.Itoa(len(steps)) {
				t.Errorf("%s: %q, and the row has %d", name, line[0], len(steps))
			}
		}
		said[line[3]] += n
	}
	if fmt.Sprint(open) != fmt.Sprint(said) {
		t.Errorf("%s: open are %v, and the page says %v", name, open, said)
	}
}

func TestPictureHasTheNumbersOfTheRecord(t *testing.T) {
	eachPlan(t, func(t *testing.T, p plan.Project, doc, id string) {
		picture := part(t, doc, id+"-picture")
		for _, row := range rowsOfRecord(p) {
			steps := unitSteps(p, row.units...)
			text := ""
			first := strings.Join(namesOf(steps[:min(len(steps), 4)]), ", ")
			if len(steps) > 4 {
				first += fmt.Sprintf(" and %d more", len(steps)-4)
			}
			switch row.units[0].Kind {
			case plan.UnitSteps, plan.UnitRemovals:
				text = stepsText(len(steps)) + ": " + first
			case plan.UnitForced:
				text = requestText(len(steps)) + ": " + first
			default:
				continue
			}
			found := false
			for _, box := range strings.Split(picture, `<div class="unit`)[1:] {
				box, _, _ = strings.Cut(box, "</div>")
				lines := strings.Split(box, "<p")
				found = found || strings.Contains(plain("<p"+lines[1]), row.name+" · ") && strings.HasSuffix(flat(plain("<p"+lines[2])), flat(text))
			}
			if !found {
				t.Errorf("no box %s has %q", row.name, text)
			}
		}
		for _, end := range p.Ends {
			has(t, "the end", plain(picture), fmt.Sprintf(": %d of %s cleared%s", *end.Cleared.Value, unitText(p, *p.Affected.Value), withText(upTo(p, end.Place))))
		}
		if p.Beside != nil {
			barsOf(t, p, picture)
		}
	})
}

// barsOf compares each bar and each cell of the table behind the bars.
func barsOf(t *testing.T, p plan.Project, picture string) {
	t.Helper()
	_, table, _ := strings.Cut(picture, "<tbody>")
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
	}
}

// TestTableOfProjectsHasTheNumbersOfTheRecord reads the table that stands once, above the projects.
func TestTableOfProjectsHasTheNumbersOfTheRecord(t *testing.T) {
	seen := 0
	for name, r := range everyPage(t) {
		if len(r.Projects) < 2 {
			continue
		}
		doc := drawn(t, r)
		table, _, _ := strings.Cut(doc[strings.Index(doc, "<caption>The projects"):], "</table>")
		rows := strings.Split(table, "<tr>")[2:]
		for i, p := range r.Projects {
			cells := cellsOf(rows[i])
			var cleared []string
			for _, end := range p.Ends {
				at := ""
				if len(p.Ends) > 1 {
					at = placeText(p, end.Place) + ": "
				}
				cleared = append(cleared, at+unitText(p, *end.Cleared.Value)+withText(upTo(p, end.Place)))
			}
			if p.NoPlan != nil {
				cleared = []string{"no plan"}
			}
			seen = max(seen, len(cleared))
			is(t, name+", affected", plain(cells[2]), unitText(p, *p.Affected.Value))
			is(t, name+", cleared", plain(cells[3]), strings.Join(cleared, "; "))
		}
	}
	if seen < 2 {
		t.Error("no record has a project with two ends beside another project")
	}
}
