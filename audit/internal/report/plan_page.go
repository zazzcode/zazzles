package report

import (
	"fmt"
	"html/template"
	"slices"
	"strconv"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

// planLink is the one sentence of the report about the plan page, before and after the link in it.
type planLink struct {
	File   string
	Before template.HTML
	After  string
}

// newPlanLink is nil when no page of a plan stands beside the report.
func newPlanLink(f model.Findings, d *Digest) *planLink {
	if f.PlanPage == nil {
		return nil
	}
	l := planLink{File: f.PlanPage.File}
	var on []digest.ProjectHeader
	selected := false
	for _, p := range f.Projects {
		if f.PlanPage.Has(p.Dir, p.Ecosystem) {
			on = append(on, digest.ProjectHeader{Dir: p.Dir, Ecosystem: p.Ecosystem})
			selected = selected || d != nil && d.Header.Selection != nil && d.Header.Selection.For(p.Dir, p.Ecosystem) != nil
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
	if selected {
		l.After += " It is for the whole project, not only for the selected copies."
	}
	return &l
}

// openOnPage lists what needs a decision in the projects whose steps are on the plan page. Rule: what stays
// open, and how much, comes from the record that the page is drawn from, whoever made the plan. Where the
// counted copies of an entry are all known they stand for it, else its packages do.
func (p *resultsPage) openOnPage(f model.Findings, x resultIndex) {
	left := map[recordKey][]*installation{}
	for _, item := range p.Instances {
		if item.OnPage && item.ClearedBy == "" {
			key := recordKey{projectKey{item.Dir, item.Ecosystem}, item.Line}
			left[key] = append(left[key], item)
		}
	}
	units := map[string]int{}
	for i, project := range f.Projects {
		page := f.PlanPage.Project(project.Dir, project.Ecosystem)
		if page == nil {
			continue
		}
		key := projectKey{project.Dir, project.Ecosystem}
		steps := nextSteps(f.CandidateReport, key)
		first := len(p.OpenOnPage)
		for _, e := range page.Open {
			units[page.Of] += e.Count
			label, _, _ := decisionText(e.Reason.Code)
			why := e.Reason.Text
			if e.NoFix != nil {
				why = e.NoFix.Text + " · " + why
			}
			if copies := left[recordKey{key, e.Source}]; len(copies) == e.Count {
				for _, item := range copies {
					item.ReasonLabel, item.Why, item.Next = label, why+" · The remediation plan leaves this copy open.", e.Way.Text
					p.decide(item, x)
				}
				continue
			}
			add := func(row proposal) {
				row.Anchor, row.Label = fmt.Sprintf("open-%d-%d", i, len(p.OpenOnPage)-first+1), x.projects[key].Label
				row.Kind, row.Reason, row.Way = label, why, e.Way.Text
				row.of(project, x)
				p.OpenOnPage = append(p.OpenOnPage, &row)
			}
			named := 0
			for _, o := range e.Packages {
				named += o.Count
				row := proposal{Package: o.Name, Current: o.Version, Count: o.Count, Next: steps[e.Source], Detail: "The remediation plan leaves this package open."}
				if o.Count > 1 {
					row.Detail = "The remediation plan leaves " + strconv.Itoa(o.Count) + " copies of it open."
				}
				add(row)
			}
			if e.PackagesMore > 0 {
				add(proposal{Package: quantity(e.PackagesMore, "more package"), Count: e.Count - named, Detail: "The saved plan counts these packages and does not name them."})
			}
		}
	}
	var parts []string
	for _, unit := range []struct{ of, one, many string }{
		{remediationplan.OfAffectedCopies, "affected copy", "affected copies"}, {remediationplan.OfPackages, "package", "packages"}} {
		if n := units[unit.of]; n > 0 {
			parts = append(parts, pluralize(n, unit.one, unit.many))
		}
	}
	p.LeavesOpen = strings.Join(parts, " and ")
	if f.PlanPage != nil {
		p.When, p.Doubt = f.PlanPage.When, inline(f.PlanPage.Doubt)
	}
}

// nextSteps are the options that were saved for what a consolidated plan leaves, by location.
func nextSteps(c *model.CandidateOverview, key projectKey) map[string][]string {
	out := map[string][]string{}
	if c == nil {
		return out
	}
	for _, plan := range c.Plans {
		if plan.Project == key.dir && plan.Ecosystem == key.eco {
			for _, r := range plan.Remaining {
				out[r.Location] = r.NextSteps
			}
		}
	}
	return out
}

// withoutPlanned takes out of f what says how to repair a project whose steps are on the plan page: the
// saved recommendations, the target of the consolidated plan, the releases that a support date is given for
// because they were proposed, and the moves of pins that the steps make.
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
		if p.Support != nil {
			support := *p.Support
			support.Packages = slices.Clone(support.Packages)
			for j := range support.Packages {
				row := &support.Packages[j]
				row.Proposed = slices.DeleteFunc(slices.Clone(row.Proposed), func(v model.ProposedVersion) bool { return v.Role != model.ProposedFix })
			}
			p.Support = &support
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
