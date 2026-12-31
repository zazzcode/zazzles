package model

import (
	"slices"

	"github.com/zazzcode/zazzles/internal/remediationplan"
)

// PlanPageView is the page of the remediation plan that stands beside the report. File is its name in the
// folder, and Steps are the projects that have steps there.
type PlanPageView struct {
	File  string
	Steps []PlanPageProject
}

// PlanPageProject is a project of the plan page.
type PlanPageProject struct{ Dir, Ecosystem string }

// NewPlanPage reads from a record what the report has to know of the page that is drawn from it.
func NewPlanPage(file string, r remediationplan.Record) *PlanPageView {
	view := &PlanPageView{File: file}
	for _, p := range r.Projects {
		if p.NoPlan == nil {
			view.Steps = append(view.Steps, PlanPageProject{Dir: p.Dir, Ecosystem: p.Ecosystem})
		}
	}
	return view
}

// Has reports whether the page has the steps of a project. Without a page it has none.
func (p *PlanPageView) Has(dir, ecosystem string) bool {
	return p != nil && slices.Contains(p.Steps, PlanPageProject{Dir: dir, Ecosystem: ecosystem})
}
