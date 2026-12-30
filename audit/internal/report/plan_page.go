package report

import (
	"html/template"
	"slices"

	"github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// planLink is the one sentence of the report about the plan page, before and after the link in it.
type planLink struct {
	File   string
	Before template.HTML
	After  string
}

// newPlanLink is nil when no page of a plan stands beside the report.
func newPlanLink(f model.Findings) *planLink {
	if f.PlanPage == nil {
		return nil
	}
	l := planLink{File: f.PlanPage.File}
	var on []digest.ProjectHeader
	for _, p := range f.Projects {
		if f.PlanPage.Has(p.Dir, p.Ecosystem) {
			on = append(on, digest.ProjectHeader{Dir: p.Dir, Ecosystem: p.Ecosystem})
		}
	}
	switch len(on) {
	case 0:
		l.Before, l.After = "The ", " has no steps, and says why."
	case len(f.Projects):
		l.Before, l.After = "What to do, and in which order: ", "."
	default:
		l.Before, l.After = inline("What to do, and in which order, for "+digest.ProjectNames(on)+": "), ". It also says why there are no steps for the rest."
	}
	return &l
}

// withoutPlanned takes out of f what says how to repair a project whose steps are on the plan page: the
// saved recommendations, the target of the consolidated plan and the moves of pins that the steps make.
// Everything about what is wrong stays.
func withoutPlanned(f model.Findings) model.Findings {
	if f.PlanPage == nil || len(f.PlanPage.Steps) == 0 {
		return f
	}
	f.Projects = slices.Clone(f.Projects)
	for i := range f.Projects {
		p := &f.Projects[i]
		if !f.PlanPage.Has(p.Dir, p.Ecosystem) {
			continue
		}
		p.Libraries = slices.Clone(p.Libraries)
		for j := range p.Libraries {
			p.Libraries[j].PlanTarget = ""
		}
		if f.PlanPage.MovesPins(p.Dir, p.Ecosystem) {
			p.RequiresMoves = nil
		}
	}
	if f.CandidateReport != nil {
		c := *f.CandidateReport
		c.Plans = slices.DeleteFunc(slices.Clone(c.Plans), func(p model.CandidatePlanSummary) bool { return f.PlanPage.Has(p.Project, p.Ecosystem) })
		c.Groups = slices.DeleteFunc(slices.Clone(c.Groups), func(g model.CandidateGroupSummary) bool { return f.PlanPage.Has(g.Project, g.Ecosystem) })
		c.Recommendations = slices.DeleteFunc(slices.Clone(c.Recommendations), func(r model.CandidateRecommendationSummary) bool {
			return f.PlanPage.Has(r.Project, r.Ecosystem)
		})
		f.CandidateReport = &c
	}
	return f
}
