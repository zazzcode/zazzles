package report

import (
	"html/template"
	"slices"
	"strconv"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/maveninv"
)

// notBuilt names the ecosystems of a run whose packages come from an inventory. Audit does not build
// recommendations for them yet.
type notBuilt struct {
	Names string
	// Only is set when no other project of the run was audited with a tool.
	Only bool
	// NoAdvice is set when an option for recommendations does nothing in the run.
	NoAdvice bool
}

func newNotBuilt(projects []model.Project) notBuilt {
	names, only := model.InventoryEcosystems(projects)
	tools, unread := false, false
	for _, p := range projects {
		row := model.EcosystemOf(p.Ecosystem)
		tools = tools || len(row.Tools) > 0 && p.Status != "excluded"
		unread = unread || row.Unread != ""
	}
	return notBuilt{Names: strings.Join(names, " and "), Only: only, NoAdvice: only || unread && !tools}
}

// noFixReason says why a vulnerable package has no fix target, for an ecosystem whose reader decides
// the target. The two reasons are those that the limits of the project count.
func noFixReason(ecosystem string, l model.Library) string {
	if !model.EcosystemOf(ecosystem).ReaderFix || len(l.Advisories) == 0 || l.Fix.Target != "" {
		return ""
	}
	if maveninv.NamesFix(l) {
		return "An advisory names a fixed version, but no later stable release on Maven Central clears all such advisories. " + sameKind
	}
	return "The advisories name no fixed version for this version."
}

// sameKind says which releases can follow the installed one.
const sameKind = "Audit counts only releases of the same kind: `-jre` is not followed by `-android`, nor a number by a date."

// unresolvedReason says why a fix target leaves advisories open, for an ecosystem whose reader decides the
// target. An advisory without a fixed version cannot move the target. Another one stays open only when no
// release that can follow the installed one clears it.
func unresolvedReason(ecosystem string, l model.Library) string {
	if !model.EcosystemOf(ecosystem).ReaderFix || l.Fix.Target == "" || len(l.Fix.Unresolved) == 0 {
		return ""
	}
	unnamed := 0
	for _, a := range l.Advisories {
		if slices.Contains(l.Fix.Unresolved, a.IDs[0]) && a.Patched == "" {
			unnamed++
		}
	}
	var parts []string
	if unnamed > 0 {
		parts = append(parts, pluralize(unnamed, "names", "name")+" no fixed version for this version")
	}
	if rest := len(l.Fix.Unresolved) - unnamed; rest > 0 {
		parts = append(parts, pluralize(rest, "is", "are")+" cleared by no later stable release of the same kind")
	}
	return "The target is the lowest release that clears the other advisories. Of the unresolved, " + strings.Join(parts, "; ") + "."
}

// candidateCoverage says which releases were looked up for a project. The saved reason of a project with an
// inventory names a missing input, but no input is missing.
func candidateCoverage(p model.RemediationProject) string {
	if row := model.EcosystemOf(p.Ecosystem); row.Inventory {
		return "not built yet for " + row.Display
	}
	text := statusLabel(p.Candidates)
	if len(p.Reasons) > 0 {
		text += " (" + strings.Join(candidateReasonLabels(p.Reasons), ", ") + ")"
	}
	return text
}

// readerReason is a project's reason on the page. The reasons of a project that an inventory describes, or
// could describe, have code in them.
func readerReason(p model.Project) template.HTML {
	return reasonText(p.Ecosystem, model.ReaderReason(p))
}

func reasonText(ecosystem, text string) template.HTML {
	if model.EcosystemOf(ecosystem).Inventory {
		return inline(text)
	}
	return template.HTML(template.HTMLEscapeString(text))
}

// limitText is a recorded limit on the page, with the code of the limits of an inventory.
func limitText(projects []model.Project, limit string) template.HTML {
	for _, p := range projects {
		if strings.HasPrefix(limit, p.Dir+" ("+p.Ecosystem+"): ") {
			return reasonText(p.Ecosystem, limit)
		}
	}
	return reasonText("", limit)
}

// publishersNotAsked follows the sources that are not final. Rule: their recorded reason speaks of an input
// that is missing, and for these ecosystems none is.
func publishersNotAsked(f model.Findings) string {
	names, _ := model.InventoryEcosystems(f.Projects)
	if len(names) == 0 || f.PublisherAdvisories == nil {
		return ""
	}
	return "Audit does not ask the publishers of " + strings.Join(names, " and ") + " packages yet. For them no input is missing."
}

// fixes is the cell of a project for its fixes. A fix target can leave advisories open, so the page says
// what it counts.
func fixes(p model.Project) string {
	n := fixCount(p.Libraries)
	if model.EcosystemOf(p.Ecosystem).ReaderFix {
		return pluralize(n, "package has a fix target", "packages have a fix target")
	}
	return strconv.Itoa(n)
}
