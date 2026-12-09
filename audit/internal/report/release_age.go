package report

import (
	"html/template"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// releaseAgeLine is one run-conditions line: the projects it names and their release-age
// condition, in the digest's words.
type releaseAgeLine struct {
	Labels   []releaseAgeLabel
	HTML     template.HTML
	Markdown string
}

type releaseAgeLabel struct{ Dir, Ecosystem string }

// releaseAgeLines lists one line per npm or pnpm project, or one line naming them all when
// every project has the same policy.
func releaseAgeLines(projects []model.Project) []releaseAgeLine {
	var lines []releaseAgeLine
	for _, p := range projects {
		if p.Ecosystem != "npm" && p.Ecosystem != "pnpm" {
			continue
		}
		lines = append(lines, releaseAgeLine{
			Labels: []releaseAgeLabel{{Dir: p.Dir, Ecosystem: p.Ecosystem}},
			HTML: template.HTML(model.ReleaseAgeCondition(p.ReleaseAgePolicy, func(code string) string {
				return "<code>" + template.HTMLEscapeString(code) + "</code>"
			})),
			Markdown: model.ReleaseAgeCondition(p.ReleaseAgePolicy, func(code string) string { return "`" + markdown(code) + "`" }),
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

// summarizeRunConditions writes summary.md's run conditions: the release-age lines.
func summarizeRunConditions(b *strings.Builder, projects []model.Project) {
	lines := releaseAgeLines(projects)
	if len(lines) == 0 {
		return
	}
	b.WriteString("\n## Run conditions\n\n")
	for _, line := range lines {
		labels := make([]string, 0, len(line.Labels))
		for _, label := range line.Labels {
			labels = append(labels, markdown(label.Dir)+" ("+markdown(label.Ecosystem)+")")
		}
		b.WriteString("- " + strings.Join(labels, ", ") + ": " + line.Markdown + "\n")
	}
}
