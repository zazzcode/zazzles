package report

import (
	"path"
	"slices"

	"github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// selectedFindings restricts the detail rendered in HTML. The saved findings and the
// report's whole-project totals stay authoritative for native audit coverage.
func selectedFindings(f model.Findings, d *Digest) model.Findings {
	if d == nil || d.Header.Selection == nil {
		return f
	}
	type key struct{ dir, ecosystem string }
	copies := map[key][]digest.CopyState{}
	for _, c := range d.Copies {
		k := key{c.Dir, c.Ecosystem}
		copies[k] = append(copies[k], c)
	}
	f.Projects = slices.Clone(f.Projects)
	for i := range f.Projects {
		p := &f.Projects[i]
		selected := d.Header.Selection.For(p.Dir, p.Ecosystem)
		if selected == nil {
			continue
		}
		p.Workspaces = slices.Clone(selected.Closure)
		p.Libraries = selectedLibraries(p.Libraries, copies[key{p.Dir, p.Ecosystem}], selected)
	}
	if f.CandidateReport != nil {
		c := *f.CandidateReport
		c.Plans = slices.DeleteFunc(slices.Clone(c.Plans), func(p model.CandidatePlanSummary) bool {
			return d.Header.Selection.For(p.Project, p.Ecosystem) != nil
		})
		c.Groups = slices.DeleteFunc(slices.Clone(c.Groups), func(g model.CandidateGroupSummary) bool {
			return d.Header.Selection.For(g.Project, g.Ecosystem) != nil
		})
		c.Recommendations = slices.DeleteFunc(slices.Clone(c.Recommendations), func(r model.CandidateRecommendationSummary) bool {
			if d.Header.Selection.For(r.Project, r.Ecosystem) == nil {
				return false
			}
			return !slices.ContainsFunc(d.Records, func(rec digest.Record) bool {
				return rec.Project.Dir == r.Project && rec.Project.Ecosystem == r.Ecosystem &&
					rec.Action != nil && rec.Action.Recommendation == r.ID
			})
		})
		for i := range c.Recommendations {
			r := &c.Recommendations[i]
			if d.Header.Selection.For(r.Project, r.Ecosystem) == nil {
				continue
			}
			outside := func(loc model.CandidateLocationSummary) bool {
				return !slices.ContainsFunc(copies[key{r.Project, r.Ecosystem}], func(copy digest.CopyState) bool {
					return copy.Location == loc.Location
				})
			}
			r.Covered = slices.DeleteFunc(slices.Clone(r.Covered), outside)
			r.Remaining = slices.DeleteFunc(slices.Clone(r.Remaining), outside)
		}
		c.EdgeGaps = slices.DeleteFunc(slices.Clone(c.EdgeGaps), func(g model.CandidateGapSummary) bool {
			if d.Header.Selection.For(g.Project, g.Ecosystem) == nil {
				return false
			}
			return !slices.ContainsFunc(copies[key{g.Project, g.Ecosystem}], func(copy digest.CopyState) bool {
				return copy.Location == g.Location || copy.Location == g.Target
			})
		})
		f.CandidateReport = &c
	}
	return f
}

func selectedLibraries(libraries []model.Library, copies []digest.CopyState, selection *digest.ProjectSelection) []model.Library {
	byLibrary := map[facts.RecordKey][]digest.CopyState{}
	for _, c := range copies {
		byLibrary[c.Record] = append(byLibrary[c.Record], c)
	}
	var out []model.Library
	for _, l := range libraries {
		copies := byLibrary[facts.RecordKey{Name: l.Name, Version: l.Version}]
		if len(copies) == 0 {
			continue
		}
		l.Advisories = slices.DeleteFunc(slices.Clone(l.Advisories), func(a model.Advisory) bool {
			return !slices.ContainsFunc(copies, func(c digest.CopyState) bool { return slices.Contains(c.Advisories, a.ID()) })
		})
		if len(l.Advisories) == 0 {
			continue
		}
		l.Scope = "dev"
		if slices.ContainsFunc(copies, func(c digest.CopyState) bool { return c.Scope == "prod" }) {
			l.Scope = "prod"
		}
		l.SetPaths(slices.DeleteFunc(slices.Clone(l.Paths), func(p model.Path) bool {
			member := path.Clean(p.Workspace)
			return !slices.Contains(selection.Closure, member)
		}))
		l.AffectedCopies = new(len(copies))
		out = append(out, l)
	}
	return out
}
