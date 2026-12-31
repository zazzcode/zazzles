package report

import (
	"html/template"
	"slices"

	"github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/model"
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

// findingsOnly takes out of f what says how to repair a project: the releases that have a support date because
// they were proposed, and the drivers that were proposed. Everything about what is wrong stays.
func findingsOnly(f model.Findings) model.Findings {
	f.Projects = slices.Clone(f.Projects)
	for i := range f.Projects {
		p := &f.Projects[i]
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
	return f
}
