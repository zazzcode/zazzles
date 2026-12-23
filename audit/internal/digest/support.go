package digest

import (
	"fmt"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// Rule: the support section stays short and is the first part to collapse, because it comes before
// the action tables and must not push rows out of the digest.
const (
	supportWarningsShown = 10
	supportUnknownShown  = 10
)

// writeSupport lists the packages whose installed or proposed version line gets security fixes
// for at most twelve months, and names those with a proposed version of unknown support.
func writeSupport(b *strings.Builder, h Header, c collapse) {
	b.WriteString("## Support ends within twelve months or is unknown\n\n")
	if len(h.Support) == 0 {
		b.WriteString("- " + model.SupportNotRecorded + "\n\n")
		return
	}
	b.WriteString("Information only: it changes no target. All dates: `projects[].support` in `findings.json`.\n\n")
	if c.support {
		warnings, unknown := 0, 0
		for _, t := range h.Support {
			warnings, unknown = warnings+len(t.Warnings), unknown+len(t.Unknown)
		}
		fmt.Fprintf(b, "- %s with an end within twelve months or in the past.\n- %s in the plan or with a newer line, of unknown end. That does not mean supported.\n\n",
			quantity(warnings, "package"), quantity(unknown, "package"))
		return
	}
	for _, t := range h.Support {
		fmt.Fprintf(b, "- %s (%s): %s", span(t.Dir), codeText(t.Ecosystem), t.Basis)
		if len(t.Warnings) == 0 {
			b.WriteString(" No known end within twelve months.")
		}
		b.WriteString("\n")
		for i, line := range t.Warnings {
			if i == supportWarningsShown {
				fmt.Fprintf(b, "  - %s: `summary.md`.\n", quantity(len(t.Warnings)-i, "more package"))
				break
			}
			b.WriteString("  - " + line + "\n")
		}
		if names, rest := capList(t.Unknown, supportUnknownShown); len(names) > 0 {
			b.WriteString("  - The end of the installed, a proposed or the newest version is unknown, which does not mean supported: " + strings.Join(names, ", "))
			if rest > 0 {
				fmt.Fprintf(b, " and %d more", rest)
			}
			b.WriteString(".\n")
		}
		if t.Rest != "" {
			b.WriteString("  - " + t.Rest + "\n")
		}
	}
	b.WriteString("\n")
}
