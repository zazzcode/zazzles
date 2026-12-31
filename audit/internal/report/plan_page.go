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

// planLink is the one sentence of the report about the remediation plan, before and after the link in it.
// Without a File it has no link and says why.
type planLink struct {
	File   string
	Before template.HTML
	After  string
}

// newPlanLink words the sentence for the page that stands beside the report, or for its absence. Rule: it
// says that there is no plan only where the run cannot have one. Otherwise a page can exist that Audit did
// not find, or that is of another audit.
func newPlanLink(f model.Findings, d *Digest, built notBuilt) planLink {
	if f.PlanPage == nil {
		switch {
		case built.Only:
			return planLink{Before: inline("There is no remediation plan: Audit does not build one for " + built.Names + " yet.")}
		case neverEvaluated(f.Run):
			return planLink{Before: inline("There is no remediation plan: this audit ran without `--remediation-facts`.")}
		}
		return planLink{Before: "There is no link to a remediation plan: Audit found no plan page of this audit in the folder of this report."}
	}
	l := planLink{File: f.PlanPage.File, After: "."}
	var on []digest.ProjectHeader
	for _, p := range f.Projects {
		if f.PlanPage.Has(p.Dir, p.Ecosystem) {
			on = append(on, digest.ProjectHeader{Dir: p.Dir, Ecosystem: p.Ecosystem})
		}
	}
	switch {
	case len(f.Projects) == 0:
		l.Before = "There are no steps, because this audit has no project: "
	case len(on) == 0:
		l.Before = "Why there are no steps: "
	case len(on) == len(f.Projects):
		l.Before = "What to do, and in which order: "
	default:
		l.Before = inline("What to do for " + digest.ProjectNames(on) + ", and why there are no steps for the rest: ")
	}
	if d != nil && d.Header.Selection != nil {
		l.After = ", for the whole project and not only for the selected copies."
	}
	return l
}

// neverEvaluated reports whether the saved options say that neither the audit nor a later step on its files
// evaluated candidates. Without a saved option it is not known.
func neverEvaluated(r *model.RunRecord) bool {
	if r == nil || r.Options == nil {
		return false
	}
	all := []model.AdvisoryOptions{r.Options.AdvisoryOptions}
	for _, step := range r.Steps {
		all = append(all, step.Options)
	}
	return !slices.ContainsFunc(all, func(o model.AdvisoryOptions) bool { return o.RemediationFacts == nil || *o.RemediationFacts })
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

// findingsOnly takes out of f what says how to repair a project: the saved recommendations, the target of the
// consolidated plan, the releases that have a support date because they were proposed, the moves of pins and
// the drivers that were proposed. Everything about what is wrong stays.
func findingsOnly(f model.Findings) model.Findings {
	f.Projects = slices.Clone(f.Projects)
	for i := range f.Projects {
		p := &f.Projects[i]
		p.RequiresMoves = nil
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
	}
	if f.Platform != nil {
		platform := *f.Platform
		platform.Compatibility = slices.DeleteFunc(slices.Clone(platform.Compatibility), func(c model.PlatformCompatibility) bool { return c.Candidate })
		f.Platform = &platform
	}
	if f.CandidateReport != nil {
		c := *f.CandidateReport
		c.Plans, c.Groups, c.Recommendations = nil, nil, nil
		f.CandidateReport = &c
	}
	return f
}
