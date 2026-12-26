package report

import (
	"slices"
	"strconv"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/maveninv"
)

// notBuilt names the ecosystems of a run whose packages come only from an inventory. Audit does not build
// recommendations for them yet.
type notBuilt struct {
	Names string
	// Only is set when no other project of the run was audited with a tool, so that an option for
	// recommendations does nothing in the run.
	Only bool
}

func newNotBuilt(projects []model.Project) notBuilt {
	names, only := model.InventoryEcosystems(projects)
	return notBuilt{Names: strings.Join(names, " and "), Only: only}
}

// noFixReason says why a vulnerable package has no fix target, for an ecosystem whose reader decides
// the target. The two reasons are those that the limits of the project count.
func noFixReason(ecosystem string, l model.Library) string {
	if !model.EcosystemOf(ecosystem).ReaderFix || len(l.Advisories) == 0 || l.Fix.Target != "" {
		return ""
	}
	if maveninv.NamesFix(l) {
		return "An advisory names a fixed version, but no later stable release of the same kind on Maven Central clears all such advisories. " + sameKind
	}
	open := openFixes{}
	for _, a := range l.Advisories {
		open.add(maveninv.OpenFixAt(l.Version, a))
	}
	parts, later := open.words()
	if later == "" && open.unread == 0 {
		return "The advisories name no later fixed version."
	}
	return strings.TrimSpace("No advisory states a fix for the range that holds this version. Of the advisories, " + strings.Join(parts, "; ") + ". " + later)
}

// sameKind says which releases can follow the installed one.
const sameKind = "Audit counts only releases of the same kind: `-jre` is not followed by `-android`, a plain number not by `-jre`, and a number not by a date."

// openFixes counts advisories that state no fix for the range that holds the installed version.
type openFixes struct {
	none, unread, outside, later int
	// first has the first fixed versions of the later lines, each once.
	first []string
}

func (f *openFixes) add(o maveninv.OpenFix) {
	switch {
	case o.Unread:
		f.unread++
	case o.First == "":
		f.none++
	default:
		f.later++
		if !slices.Contains(f.first, o.First) {
			f.first = append(f.first, o.First)
		}
	}
}

// words gives a clause for each case, and what the reader can do about the advisories that name a fix for a
// later line.
func (f openFixes) words() (parts []string, later string) {
	if f.none > 0 {
		parts = append(parts, pluralize(f.none, "names", "name")+" no later fixed version")
	}
	if f.unread > 0 {
		parts = append(parts, pluralize(f.unread, "gives", "give")+" no version range that Audit can read")
	}
	if f.outside > 0 {
		parts = append(parts, pluralize(f.outside, "has", "have")+" ranges that do not hold the target, but the whole record does not confirm that the target is clear")
	}
	if f.later > 0 {
		slices.SortFunc(f.first, model.MavenCompare)
		parts = append(parts, pluralize(f.later, "names", "name")+" a fixed version only for a later line (first fixed: "+strings.Join(f.first, ", ")+")")
		later = "A move to such a version can clear " + map[bool]string{true: "it", false: "them"}[f.later == 1] + "."
	}
	return parts, later
}

// unresolvedReason says why a fix target leaves advisories open, for an ecosystem whose reader decides the
// target. An advisory that states no fix for the range of the installed version cannot move the target, also
// when it names one for a later line. Another one stays open only when no release that can follow the
// installed one clears it.
func unresolvedReason(ecosystem string, l model.Library) string {
	if !model.EcosystemOf(ecosystem).ReaderFix || l.Fix.Target == "" || len(l.Fix.Unresolved) == 0 {
		return ""
	}
	open, rest := openFixes{}, 0
	for _, a := range l.Advisories {
		switch {
		case !slices.Contains(l.Fix.Unresolved, a.IDs[0]):
		case a.Patched == "" && maveninv.LeavesOut(a, l.Fix.Target):
			open.outside++
		case a.Patched == "":
			open.add(maveninv.OpenFixAt(l.Fix.Target, a))
		default:
			rest++
		}
	}
	parts, later := open.words()
	if rest > 0 {
		parts = append(parts, pluralize(rest, "is", "are")+" cleared by no later stable release of the same kind")
	}
	if later != "" {
		later = " The target does not include such a version, because the advisory states no fix for the range that holds the installed version. " + later
	}
	return "The target is the lowest release that clears the other advisories. Of the unresolved, " + strings.Join(parts, "; ") + "." + later
}

// coverageNotBuilt is what a report says instead of the saved reason of a requested project that needs an
// inventory, "" for another one. That reason names a missing input, but no input is missing.
func coverageNotBuilt(projects []model.Project, p model.RemediationProject) string {
	row := model.EcosystemOf(p.Ecosystem)
	if !row.NeedsInventory() || slices.ContainsFunc(projects, func(r model.Project) bool {
		return r.Dir == p.Dir && r.Ecosystem == p.Ecosystem && r.Status == "excluded"
	}) {
		return ""
	}
	return "not built yet for " + row.Display
}

// candidateCoverage says which releases were looked up for a project.
func candidateCoverage(projects []model.Project, p model.RemediationProject) string {
	if text := coverageNotBuilt(projects, p); text != "" {
		return text
	}
	text := statusLabel(p.Candidates)
	if len(p.Reasons) > 0 {
		text += " (" + strings.Join(candidateReasonLabels(p.Reasons), ", ") + ")"
	}
	return text
}

// readerReason is a project's reason on the page. The reasons of a project that an inventory describes, or
// could describe, have code in them.
func readerReason(p model.Project) any {
	return reasonText(p.Ecosystem, model.ReaderReason(p))
}

// reasonText leaves the text of any other ecosystem to the template, which escapes it.
func reasonText(ecosystem, text string) any {
	if model.EcosystemOf(ecosystem).NeedsInventory() {
		return inline(text)
	}
	return text
}

// limitText is a recorded limit on the page, with the code of the limits of an inventory.
func limitText(projects []model.Project, limit string) any {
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
