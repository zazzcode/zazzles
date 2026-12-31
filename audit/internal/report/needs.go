package report

import (
	"html/template"

	"github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// needsRowsShown is how many entries of a kind summary.md lists for a project.
const needsRowsShown = 20

// summaryNeeds is the block of summary.md for the pins that recommended Python releases need to
// move, empty when none was collected; collapsed is its one-line form.
func summaryNeeds(f model.Findings, collapsed bool) string {
	texts := model.NeedsTexts(f.Projects, digest.CodeSpan)
	if len(texts) == 0 {
		return ""
	}
	if collapsed {
		return "Python pins that have to move, collapsed to fit 60,000 bytes: " + model.NeedsCollapsed(texts) + " See `findings.json`.\n\n"
	}
	return "## Python pins that have to move with a recommended release\n\n" + model.NeedsIntro + "\n\n" + digest.NeedsMarkdown(texts, needsRowsShown) + "\n"
}

// needsProject is a project's list as report.html shows it.
type needsProject struct {
	Dir                  string
	Moves, Unknown, Free []template.HTML
}

func needsProjects(projects []model.Project) []needsProject {
	// Only names, versions, ranges and conditions come from the bundle, and those are escaped here.
	code := func(s string) string { return "<code>" + template.HTMLEscapeString(model.CleanText(s)) + "</code>" }
	html := func(lines []string) []template.HTML {
		var out []template.HTML
		for _, line := range lines {
			out = append(out, template.HTML(line))
		}
		return out
	}
	var out []needsProject
	for _, t := range model.NeedsTexts(projects, code) {
		out = append(out, needsProject{Dir: t.Dir, Moves: html(t.Moves), Unknown: html(t.Unknown), Free: html(t.Free)})
	}
	return out
}
