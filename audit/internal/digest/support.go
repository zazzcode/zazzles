package digest

import (
	"fmt"
	"slices"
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
		b.WriteString("- " + strings.Join(SupportCollapsed(h.Support), "\n- ") + "\n\n")
		return
	}
	for _, t := range h.Support {
		fmt.Fprintf(b, "- %s (%s): %s", span(t.Dir), codeText(t.Ecosystem), t.Basis)
		if len(t.Warnings) == 0 && t.Dated {
			b.WriteString(" No warning for the installed and proposed versions with a known end.")
		}
		b.WriteString("\n")
		for i, line := range t.Warnings {
			if i == supportWarningsShown {
				fmt.Fprintf(b, "  - %s: `findings.json`.\n", quantity(len(t.Warnings)-i, "more package"))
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

// SupportCollapsed is the short form of the support dates in digest.md and summary.md. It keeps
// the unknown ends, the projects without readable inputs, and the age of the dates.
func SupportCollapsed(texts []model.SupportText) []string {
	warnings, unknown, unread := 0, 0, 0
	basis, notBuilt := "", []string(nil)
	for _, t := range texts {
		if t.NotBuilt {
			if !slices.Contains(notBuilt, t.Basis) {
				notBuilt = append(notBuilt, t.Basis)
			}
			continue
		}
		// Every other project of a bundle has the same day and the same dates.
		basis = t.Basis
		warnings, unknown = warnings+len(t.Warnings), unknown+len(t.Unknown)+t.OtherUnknown
		if t.Unread {
			unread++
		}
	}
	if basis == "" {
		return notBuilt
	}
	out := []string{quantity(warnings, "package") + " with an end within twelve months or in the past.",
		quantity(unknown, "package") + " with an unknown end of the installed, a proposed or the newest version. That does not mean supported."}
	if unread > 0 {
		out = append(out, quantity(unread, "project")+" with a missing or not fully readable lockfile or input, so package dates can be missing there.")
	}
	return append(append(out, notBuilt...), basis)
}
