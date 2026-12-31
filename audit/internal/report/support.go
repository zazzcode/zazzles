package report

import (
	"html/template"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

const supportIntro = "Until when each version line gets security fixes. This is information: it changes no recommended version. The source page of each date is in"

// pageSupportIntro is supportIntro for report.html, which has no recommended version.
const pageSupportIntro = "Until when each version line gets security fixes. This is information. The source page of each date is in"

// supportRowsShown is how many lines of a project summary.md lists.
const supportRowsShown = 20

// summarySupport is the support dates block of summary.md; collapsed is its one-line form.
func summarySupport(f model.Findings, collapsed bool) string {
	texts := model.SupportTexts(f.Projects, digest.CodeSpan)
	if len(texts) == 0 {
		return "## Support dates\n\n" + model.SupportNotRecorded + "\n\n"
	}
	if collapsed {
		return "Support dates, collapsed to fit 60,000 bytes: " + strings.Join(digest.SupportCollapsed(texts), " ") + " See `report.html`.\n\n"
	}
	var b strings.Builder
	b.WriteString("## Support dates\n\n" + supportIntro + " `findings.json`.\n\n")
	for _, t := range texts {
		b.WriteString("- " + digest.CodeSpan(t.Dir) + " (" + digest.CodeText(t.Ecosystem) + "): " + t.Basis + "\n")
		for i, line := range t.Lines {
			if i == supportRowsShown {
				b.WriteString("  - " + quantity(len(t.Lines)-i, "more package") + " in `report.html`.\n")
				break
			}
			b.WriteString("  - " + line + "\n")
		}
		if t.Rest != "" {
			b.WriteString("  - " + t.Rest + "\n")
		}
	}
	b.WriteString("\n")
	return b.String()
}

// supportProject is a project's support dates as report.html shows them.
type supportProject struct {
	Dir, Ecosystem, Basis, Rest string
	Lines                       []template.HTML
}

func supportProjects(projects []model.Project) []supportProject {
	var out []supportProject
	for _, t := range model.SupportTexts(projects, func(s string) string { return "<code>" + template.HTMLEscapeString(s) + "</code>" }) {
		p := supportProject{Dir: t.Dir, Ecosystem: t.Ecosystem, Basis: t.Basis, Rest: t.Rest}
		for _, line := range t.Lines {
			// Only names and versions come from the bundle, and those are escaped above.
			p.Lines = append(p.Lines, template.HTML(line))
		}
		out = append(out, p)
	}
	return out
}
