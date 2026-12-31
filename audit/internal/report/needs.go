package report

import (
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
