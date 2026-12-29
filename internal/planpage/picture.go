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

// treeItem is one place of the trunk: a box with what stands beside it, a place to stop, or branches
// that stand side by side.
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
	Text               string
	Note               string
}

// namesInBox is how many names a box has. The table of pull requests has every one.
const namesInBox = 4

func (p *project) picture() *pictureView {
	v := &pictureView{Base: "Base: " + p.counted(p.Affected) + " today", Bars: p.bars()}
	v.Tree = p.chain(p.groups[0])
	if p.Shape != plan.ShapeFork {
		if end := p.end(p.lastPlace()); end != nil && end.Cleared.Value != nil {
			v.Tree = append(v.Tree, p.stop(*end))
		}
	}
	if p.asksForWord() {
		v.Unasked = agentIgnoresMark
	}
	return v
}

func (p *project) lastPlace() string {
	if len(p.Ends) == 0 {
		return ""
	}
	return p.Ends[len(p.Ends)-1].Place
}

// stop is the pill at an end, with its count.
func (p *project) stop(end plan.End) treeItem {
	number, _ := p.result(end, nil)
	name := p.stopName(end.Place)
	if rest, ok := strings.CutPrefix(name, "the "); ok {
		name = strings.ToUpper(rest[:1]) + rest[1:]
	} else {
		name = "After " + name
	}
	class := "a"
	if end.Place == plan.PlaceOptionB {
		class = "b"
	}
	return treeItem{Stop: fmt.Sprintf("%s: %s %s cleared%s", name, number, p.noun.many, p.withForced(p.columnSteps(end.Place))), StopClass: class}
}

// chain follows the trunk upwards from a group. Where more than one group goes on, each is a branch.
func (p *project) chain(from *group) []treeItem {
	var out []treeItem
	for g := from; g != nil; {
		item := treeItem{Box: p.box(g)}
		var next []*group
		for _, above := range g.above {
			if above.beside() {
				item.Beside = append(item.Beside, *p.box(above))
			} else {
				next = append(next, above)
			}
		}
		out = append(out, item)
		if len(next) == 1 {
			if p.twoStops() && g.first().Place != plan.PlaceOptionB && next[0].first().Place == plan.PlaceOptionB {
				out = append(out, p.firstStop())
			}
			g = next[0]
			continue
		}
		if len(next) > 1 {
			out = append(out, p.branches(g, next))
		}
		return out
	}
	return out
}

func (p *project) firstStop() treeItem {
	if end := p.end(plan.PlaceOptionA); end != nil && end.Cleared.Value != nil {
		return p.stop(*end)
	}
	return treeItem{Stop: "First place to stop", StopClass: "a"}
}

func (p *project) branches(below *group, next []*group) treeItem {
	var item treeItem
	for _, g := range next {
		b := branch{Items: p.chain(g), Title: "Also on " + below.name}
		if place := g.first().Place; p.Shape == plan.ShapeFork && place != plan.PlaceCommon {
			b.Class, b.Title, b.Note = placeClass(place), p.stopName(place), mergeOnlyOne
			last := !slices.ContainsFunc(p.groups[slices.Index(p.groups, g)+1:], func(o *group) bool {
				return o.first().Place == place && !o.beside() && slices.Contains(next, o)
			})
			if end := p.end(place); last && end != nil && end.Cleared.Value != nil {
				b.Items = append(b.Items, p.stop(*end))
			}
		}
		item.Branches = append(item.Branches, b)
	}
	return item
}

func (p *project) box(g *group) *box {
	b := &box{Name: g.name, Title: g.title, Class: placeClass(g.first().Place), Tags: p.tags(g)}
	steps := p.stepsOf(g)
	switch kind := g.first().Kind; {
	case kind == plan.UnitTests:
		b.Text = "Audit did not look for tests."
	case kind == plan.UnitRuntime:
		b.Text = noStepNeedsIt
		if waiting := p.waitingFor(g); len(waiting) > 0 {
			b.Text = waitFor(len(waiting)) + " " + firstNames(waiting)
		}
	case g.forced():
		b.Text = requestNoun.count(len(g.units)) + ": " + firstNames(steps)
		if p.onlyIfStopped(g) {
			b.Note = onlyIfYouStop
		}
	default:
		b.Text = stepNoun.count(len(steps)) + ": " + firstNames(steps)
	}
	return b
}

func firstNames(steps []plan.Step) string {
	names := stepNames(steps)
	if len(names) <= namesInBox {
		return strings.Join(names, ", ")
	}
	return fmt.Sprintf("%s and %d more", strings.Join(names[:namesInBox], ", "), len(names)-namesInBox)
}

// barsView has the bars by severity, one for each place that has a row, and the same numbers as a table.
type barsView struct {
	Missing *line // why there are no bars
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
	v := barsView{Missing: p.besideMissing(), Unit: p.noun.many, One: p.noun.one}
	if v.Missing != nil {
		return v
	}
	for _, word := range plan.Severities {
		v.Labels = append(v.Labels, tag{say(p.words, "severity", severityWords, word), word})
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
	v.Name = strings.ToUpper(v.Unit[:1]) + v.Unit[1:] + " by severity. " + strings.Join(totals, ". ") + "."
	v.Without = p.withoutBars()
	return v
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
