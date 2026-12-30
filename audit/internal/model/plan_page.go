package model

import (
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/internal/remediationplan"
)

// PlanPageView is the page of the remediation plan that stands beside the report. File is its name in the
// folder, and Steps are the projects that have steps there.
type PlanPageView struct {
	File  string
	Steps []PlanPageProject
	// When is the condition under which the plan leaves no more open than it says, in the words of the page.
	When string
	// Doubt says what the plan counts as fixed although it is not certain, in the words of the page.
	Doubt string
}

// PlanPageProject is a project of the plan page. Pins says that its steps already move the pins that have
// to move with each other. Open is what the whole plan leaves open, in the unit Of, from the record that
// the page is drawn from. The report works out nothing else about what the plan does.
type PlanPageProject struct {
	Dir, Ecosystem string
	Pins           bool
	Of             string
	Open           []remediationplan.StaysOpen
}

// NewPlanPage reads from a record what the report has to know of the page that is drawn from it. A plan
// with two ends leaves open what is open at its last one. A record with steps that does not list what stays
// open gives nil, as if there were no page.
func NewPlanPage(file string, r remediationplan.Record) *PlanPageView {
	view := &PlanPageView{File: file}
	var whole, options, refused bool
	var doubts, in []string // each sentence, and its directory
	for _, p := range r.Projects {
		if p.NoPlan != nil {
			continue
		}
		if p.Beside == nil {
			return nil
		}
		fork := p.Shape == remediationplan.ShapeFork
		whole, options, refused = whole || !fork, options || fork, refused || p.CanBeRefused()
		project := PlanPageProject{Dir: p.Dir, Ecosystem: p.Ecosystem, Pins: p.Source == remediationplan.SourcePlanner, Of: p.Affected.Of}
		if len(p.Ends) > 0 {
			last := p.Ends[len(p.Ends)-1].Place
			for _, d := range p.Doubts(last) {
				doubts, in = append(doubts, d.Said), append(in, "In `"+strings.ReplaceAll(p.Dir, "`", "")+"`: ")
			}
			for _, e := range p.Beside.StaysOpen {
				if slices.Contains(e.OpenAt, last) {
					project.Open = append(project.Open, e)
				}
			}
		}
		view.Steps = append(view.Steps, project)
	}
	if view.When = remediationplan.WhenMerged(whole, options); refused {
		view.When += ", and " + remediationplan.IfSetAccepted
	}
	said := slices.Clone(doubts)
	for i, d := range doubts {
		if slices.Index(doubts, d) != i || slices.Contains(doubts[i+1:], d) { // Two directories have the same doubt.
			said[i] = in[i] + d
		}
	}
	view.Doubt = strings.Join(said, " ")
	return view
}

// Has reports whether the page has the steps of a project. Without a page it has none.
func (p *PlanPageView) Has(dir, ecosystem string) bool { return p.Project(dir, ecosystem) != nil }

// MovesPins reports whether the steps on the page move the project's pins together.
func (p *PlanPageView) MovesPins(dir, ecosystem string) bool {
	steps := p.Project(dir, ecosystem)
	return steps != nil && steps.Pins
}

// Project gives what the page has of a project, nil without its steps.
func (p *PlanPageView) Project(dir, ecosystem string) *PlanPageProject {
	if p != nil {
		for i, s := range p.Steps {
			if s.Dir == dir && s.Ecosystem == ecosystem {
				return &p.Steps[i]
			}
		}
	}
	return nil
}
