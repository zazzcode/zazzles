package digest

import (
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// needsShown bounds each list of a project in digest.md.
const needsShown = 15

// writeNeeds lists the pins that recommended Python releases need to move. It collapses with the
// support dates, because it comes before the action tables too.
func writeNeeds(b *strings.Builder, texts []model.NeedsText, collapsed bool) {
	if len(texts) == 0 {
		return
	}
	b.WriteString("## Python pins that have to move with a recommended release\n\n")
	b.WriteString(model.NeedsIntro + " All entries: `projects[].requires_moves` in `findings.json`.\n\n")
	if collapsed {
		b.WriteString("- " + model.NeedsCollapsed(texts) + "\n\n")
		return
	}
	b.WriteString(NeedsMarkdown(texts, needsShown) + "\n")
}

// NeedsMarkdown is the list as digest.md and summary.md show it, at most shown entries of a kind.
func NeedsMarkdown(texts []model.NeedsText, shown int) string {
	var b strings.Builder
	for _, t := range texts {
		b.WriteString("- " + CodeSpan(t.Dir) + ":\n")
		for _, lines := range [][]string{t.Moves, t.Unknown} {
			listed, rest := capList(lines, shown)
			for _, line := range listed {
				b.WriteString("  - " + line + "\n")
			}
			if rest > 0 {
				b.WriteString("  - " + quantity(rest, "more release") + ": `findings.json`.\n")
			}
		}
		if free, rest := capList(t.Free, shown); len(free) > 0 {
			b.WriteString("  - No listed pin has to move for: " + strings.Join(free, ", "))
			if rest > 0 {
				b.WriteString(" and " + quantity(rest, "more release"))
			}
			b.WriteString(".\n")
		}
	}
	return b.String()
}
