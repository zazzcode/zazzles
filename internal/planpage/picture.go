package planpage

import (
	"fmt"
	"slices"
	"strings"

	plan "github.com/zazzcode/zazzles/internal/remediationplan"
)

type pictureView struct {
	Base    string
	Tree    []treeItem
	Unasked string // the line on the mark that the Agent does not know
	Bars    barsView
}

// treeItem is one place of the trunk: a box with what stands beside it, a place to stop, or the two
// options of a fork side by side. What stands beside a box of an earlier part has no box here.
type treeItem struct {
	Box       *box
	Beside    []box
	Stop      string
	StopClass string
	Branches  []branch
}

type branch struct {
	Class, Title, Note string
	Items              []treeItem
}

type box struct {
	Name, Title, Class string
	Tags               []tag
	Text               []string
	On                 string // what it stands on, when that is not the box above it
	Note               string
}

// namesInBox is how many names a box has. The table of pull requests has every one.
const namesInBox = 4

// picture draws the groups in the order of the record, which has the common ones first, then those of
// Option A and then those of Option B. Each place to stop stands after the last group that is merged up
// to it. So no place to stop depends on what stands on what: a box says that where the order does not.
func (p *project) picture() *pictureView {
	v := &pictureView{Base: "Base: " + p.counted(p.Affected) + " today", Bars: p.bars()}
	if p.Affected.Value == nil {
		v.Base = "Base: " + affectedOpen
	}
	switch {
	case p.Shape == plan.ShapeFork:
		common, last := p.stretch(nil, plan.PlaceCommon)
		var options treeItem
		for _, place := range []string{plan.PlaceOptionA, plan.PlaceOptionB} {
			items, _ := p.stretch(last, place)
			options.Branches = append(options.Branches, branch{Class: placeClass(place), Title: p.stopName(place), Note: mergeOnlyOne,
				Items: append(items, p.stop(place))})
		}
		v.Tree = append(common, options)
	case p.twoStops():
		first, last := p.stretch(nil, plan.PlaceCommon, plan.PlaceOptionA)
		second, _ := p.stretch(last, plan.PlaceOptionB)
		v.Tree = slices.Concat(first, []treeItem{p.stop(plan.PlaceOptionA)}, second, []treeItem{p.stop(plan.PlaceOptionB)})
	default:
		all, _ := p.stretch(nil, plan.PlaceCommon, plan.PlaceOptionB)
		v.Tree = append(all, p.stop(p.Ends[len(p.Ends)-1].Place))
	}
	if p.asksForWord() {
		v.Unasked = agentIgnoresMark
	}
	return v
}

// stretch draws the groups of some places, above the last box that was drawn before them.
func (p *project) stretch(last *group, places ...string) ([]treeItem, *group) {
	var out []treeItem
	at := map[*group]int{}
	for _, g := range p.groups {
		if !slices.Contains(places, g.first().Place) {
			continue
		}
		b := p.box(g)
		if g.beside() {
			i, here := at[g.on]
			if !here {
				i, out = len(out), append(out, treeItem{})
			}
			out[i].Beside = append(out[i].Beside, *b)
			continue
		}
		if g.on != last {
			b.On = "Stands on " + g.on.name + "."
		}
		at[g], last = len(out), g
		out = append(out, treeItem{Box: b})
	}
	return out, last
}

// stop is the pill at a place to stop, with its count when that was worked out.
func (p *project) stop(place string) treeItem {
	name := p.stopName(place)
	if rest, ok := strings.CutPrefix(name, "the "); ok {
		name = capital(rest)
	} else {
		name = "After " + name
	}
	item := treeItem{Stop: name, StopClass: "a"}
	if place == plan.PlaceOptionB {
		item.StopClass = "b"
	}
	if end := p.end(place); end != nil && end.Cleared.Value != nil {
		number, unit := p.cleared(*end)
		item.Stop += fmt.Sprintf(": %s %s cleared%s", number, unit, p.withForced(p.columnSteps(place)))
	}
	return item
}

func (p *project) box(g *group) *box {
	b := &box{Name: g.name, Title: g.title, Class: placeClass(g.first().Place), Tags: p.tags(g), Note: p.belongs(g)}
	steps := p.stepsOf(g)
	switch kind := g.first().Kind; {
	case kind == plan.UnitTests:
		b.Text = []string{"Audit did not look for tests."}
	case kind == plan.UnitRuntime:
		for _, part := range p.byPart(p.waitingFor(g)) {
			b.Text = append(b.Text, part.says+waitFor(len(part.steps))+" "+firstNames(part.steps))
		}
		if len(b.Text) == 0 {
			b.Text = []string{noStepNeedsIt}
		}
	case g.forced():
		b.Text = []string{requestNoun.count(len(g.units)) + ": " + firstNames(steps)}
	default:
		b.Text = []string{stepNoun.count(len(steps)) + ": " + firstNames(steps)}
	}
	return b
}

func firstNames(steps []plan.Step) string {
	names := stepNames(steps).Items
	if len(names) <= namesInBox {
		return strings.Join(names, ", ")
	}
	return fmt.Sprintf("%s and %d more", strings.Join(names[:namesInBox], ", "), len(names)-namesInBox)
}

// barsView has the bars by severity, one for each place that has a row, and the same numbers as a table.
type barsView struct {
	In      string // the project, for the names of the regions
	Missing *line  // why there are no bars
	Name    string
	Height  int
	Bars    []bar
	Without []string // the places without a row
	Unit    string
	One     string
	Labels  []tag // the legend
}

type bar struct {
	Label   string
	Y       int
	Pieces  []piece
	TotalX  int
	Total   string
	Numbers []int // in the order of the legend, and then their sum
}

type piece struct {
	Class, Title string
	X, Width     int
	Number       string // empty when it does not fit
	Middle       int
}

// The measures of the bars, in the units of their drawing.
const (
	barsLeft  = 230
	barsWidth = 590
	barStep   = 44
	digit     = 9
)

func (p *project) bars() barsView {
	v := barsView{In: p.in, Missing: p.besideMissing(), Unit: p.noun.many, One: p.noun.one}
	if v.Missing == nil && len(p.Beside.Severity) == 0 {
		v.Missing = &line{Text: p.counted(p.Affected) + " today, so there is no bar."}
	}
	if v.Missing != nil {
		return v
	}
	for _, word := range plan.Severities {
		v.Labels = append(v.Labels, tag{p.severity(word), word})
	}
	most := 1
	for _, row := range p.Beside.Severity {
		most = max(most, row.Total())
	}
	var totals []string
	for i, row := range p.Beside.Severity {
		b := bar{Label: "Today", Y: 8 + i*barStep}
		if row.At != plan.AtToday {
			b.Label = "After " + p.stopName(row.At)
		}
		x := barsLeft
		for _, word := range plan.Severities {
			n := *row.Of(word)
			b.Numbers = append(b.Numbers, n)
			if n == 0 {
				continue
			}
			width := max(2, n*barsWidth/most)
			part := piece{Class: word, X: x, Width: max(1, width-2), Middle: x + width/2, Title: fmt.Sprintf("%s: %d %s", b.Label, n, severityWords[word])}
			if number := fmt.Sprint(n); width >= digit*len(number)+6 {
				part.Number = number
			}
			b.Pieces = append(b.Pieces, part)
			x += width
		}
		b.Numbers = append(b.Numbers, row.Total())
		b.TotalX, b.Total = x+8, p.noun.count(row.Total())
		totals = append(totals, b.Label+" "+b.Total)
		v.Bars = append(v.Bars, b)
	}
	v.Height = 8 + len(v.Bars)*barStep
	v.Name = capital(v.Unit) + " by severity. " + strings.Join(totals, ". ") + "."
	v.Without = p.withoutBars()
	return v
}

func (p *project) severity(word string) string { return say(p.words, "severity", severityWords, word) }

func capital(text string) string {
	if text == "" { // the noun of a unit that the page has no words for, which Write says
		return ""
	}
	return strings.ToUpper(text[:1]) + text[1:]
}

// withoutBars names the places to stop whose severities were not worked out.
func (p *project) withoutBars() []string {
	common := slices.ContainsFunc(p.Steps, func(s plan.Step) bool { return s.Place == plan.PlaceCommon })
	switch {
	case p.twoStops() && p.end(plan.PlaceOptionA) == nil:
		return []string{"After the first place to stop: not worked out for this part alone."}
	case p.Shape == plan.ShapeFork && common:
		return []string{"After the common pull requests: not worked out for this part alone."}
	}
	return nil
}
