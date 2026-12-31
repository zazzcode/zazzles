package report

import (
	"html/template"
	"slices"

	"github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// releaseAgeLine is one run-conditions line: the projects it names and their release-age
// condition, in the digest's words. Only Markdown says that the age of new packages was not checked, which
// concerns an upgrade.
type releaseAgeLine struct {
	Labels   []releaseAgeLabel
	HTML     template.HTML
	Markdown string
}

type releaseAgeLabel struct{ Dir, Ecosystem string }

// releaseAgeLines lists one line per Node project, or one line naming them all when
// every project has the same policy. A project without a captured policy names the minimum its
// candidates applied (candidates[].release_age), when the companion records one.
func releaseAgeLines(projects []model.Project, candidates *model.CandidateOverview) []releaseAgeLine {
	var lines []releaseAgeLine
	for _, p := range projects {
		if !model.NodeEcosystem(p.Ecosystem) {
			continue
		}
		applied, unchecked := appliedReleaseAge(p, candidates), ""
		if candidates != nil && slices.ContainsFunc(candidates.Sources, func(s model.CandidateProjectSources) bool {
			return s.Project == p.Dir && s.Ecosystem == p.Ecosystem && s.NewUnchecked
		}) {
			unchecked = " " + model.NewPackagesUnchecked
		}
		lines = append(lines, releaseAgeLine{
			Labels: []releaseAgeLabel{{Dir: p.Dir, Ecosystem: p.Ecosystem}},
			HTML: template.HTML(model.ReleaseAgeCondition(p.ReleaseAgePolicy, applied, func(code string) string {
				return "<code>" + template.HTMLEscapeString(code) + "</code>"
			})),
			Markdown: model.ReleaseAgeCondition(p.ReleaseAgePolicy, applied, digest.CodeSpan) + unchecked,
		})
	}
	if len(lines) < 2 {
		return lines
	}
	for _, line := range lines[1:] {
		if line.Markdown != lines[0].Markdown {
			return lines
		}
	}
	shared := lines[0]
	for _, line := range lines[1:] {
		shared.Labels = append(shared.Labels, line.Labels...)
	}
	return []releaseAgeLine{shared}
}

// appliedReleaseAge is the minimum the project's candidates applied, from the companion.
func appliedReleaseAge(p model.Project, candidates *model.CandidateOverview) *model.ReleaseAgeValue {
	if candidates == nil {
		return nil
	}
	for _, source := range candidates.Sources {
		if source.Project == p.Dir && source.Ecosystem == p.Ecosystem && source.ReleaseAgeMinutes > 0 {
			minutes := source.ReleaseAgeMinutes
			return &model.ReleaseAgeValue{Minutes: &minutes, Source: source.ReleaseAgeSource}
		}
	}
	return nil
}
