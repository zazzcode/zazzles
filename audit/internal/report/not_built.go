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
	// WithRecords names those of them that have a vulnerable package in the run.
	WithRecords string
}

func newNotBuilt(projects []model.Project) notBuilt {
	names, only := model.InventoryEcosystems(projects)
	found, _ := model.InventoryEcosystems(slices.DeleteFunc(slices.Clone(projects), func(p model.Project) bool { return len(p.Libraries) == 0 }))
	return notBuilt{Names: strings.Join(names, " and "), Only: only, WithRecords: strings.Join(found, " and ")}
}

// fixReason says why a vulnerable package has no fix target, or why its target leaves advisories open, and
// names at most one later release. It is "" for an ecosystem whose reader does not decide the target.
// Rule: it prints the facts of maveninv.FactsOf and concludes nothing itself. So what a release clears or leaves is said
// from the saved release list and the ranges, whether the release is young or old. It follows model.FixAgeText, which names
// a release for each advisory that only young ones clear, and does not repeat those. age gives the state of a release, and is nil without saved times.
func fixReason(ecosystem string, l model.Library, releases map[string][]string, age func(name, version string) string) string {
	if !model.EcosystemOf(ecosystem).ReaderFix || len(l.Advisories) == 0 || l.Fix.Target != "" && len(l.Fix.Unresolved) == 0 {
		return ""
	}
	f := maveninv.FactsOf(l, releases)
	if l.Fix.Target == "" && f.Named > 0 && !f.Together {
		text := "An advisory names a fixed version, but no later stable release of the same kind on Maven Central clears all such advisories."
		if f.OtherKind {
			text += " " + sameKind
		}
		return text
	}
	here, text := "this version", "No advisory states a fix for the range that holds this version. Of the advisories, "
	switch {
	case l.Fix.Target != "" && len(l.Fix.TooNew) > 0: // The text before says what the target clears.
		here, text = "the target", "Of the unresolved advisories, "
	case l.Fix.Target != "":
		here, text = "the target", "The target is the lowest release that clears the other advisories. Of the unresolved, "
	case f.Untold > 0:
		text = "Of the advisories, "
	case f.Named > 0: // One young release clears all that name a fixed version, and the text before speaks of those.
		text = "Of the other advisories, "
	}
	cases := openCases(f, here)
	if len(cases) == 0 {
		return ""
	}
	text += strings.Join(cases, "; ") + ". " + nextRelease(f, here)
	if f.Next == "" || age == nil {
		return text
	}
	switch age(l.Name, f.Next) {
	case "ineligible":
		text += " It is younger than the minimum release age."
	case "unknown":
		text += " Audit does not know its age, and it can be younger than the minimum release age."
	}
	return text
}

// openCases gives a clause for each case of the open advisories.
func openCases(f maveninv.Facts, here string) []string {
	var parts []string
	for _, c := range []struct {
		n               int
		one, many, rest string
	}{
		{f.NoEnd, "gives", "give", " no end of the affected versions"},
		{f.LastAffected, "gives", "give", " only a last affected version (" + strings.Join(f.LastVersions, ", ") + ")"},
		{f.Unread, "gives", "give", " no version range that Audit can read"},
		{f.Outside, "has", "have", " ranges that do not hold " + here + ", but the whole record does not confirm that " + here + " is clear"},
		{f.Later, "names", "name", " a fixed version only for a later range of versions"},
		{f.Untold, "names", "name", " a fixed version"},
		{f.Named - f.Cleared, "is", "are", " cleared by no later stable release of the same kind"},
	} {
		if c.n > 0 {
			parts = append(parts, pluralize(c.n, c.one, c.many)+c.rest)
		}
	}
	return parts
}

// nextRelease names the later release that no range holds, or says why there is none. Rule: it speaks only of
// the advisories of the installed version, because the run asked for no others.
func nextRelease(f maveninv.Facts, here string) string {
	switch {
	case f.Clear:
		return strings.ToUpper(here[:1]) + here[1:] + " is " + outsideAll
	case f.Unread > 0:
		return "No later release is named here, because Audit cannot compare one with every advisory."
	case !f.Listed:
		return "No later release is named here: the list of releases is in the raw files of the run, in `raw/`."
	case f.Next == "":
		text := "Maven Central has no later stable release of the same kind."
		if f.Newest != "" {
			text = "No later release is named here: the newest stable release of the same kind on Maven Central, " + f.Newest + ", is inside the range of an advisory listed for the installed version."
		}
		if f.OtherKind {
			text += " " + sameKind
		}
		return text
	}
	next := f.Next
	if f.Change == "major" {
		next += " (a major version)"
	}
	return "On Maven Central, the newest stable release of the same kind in the " + f.Line + " line is " + next + ". It is " + outsideAll
}

const (
	outsideAll = "outside the range of every advisory listed for the installed version."
	sameKind   = "A later release of another kind is " + outsideAll + " Audit does not count it."
	// laterNote explains the words of fixReason. It stands once above a table or a list, not in each row.
	laterNote = "Releases of the same kind: `-jre` is not followed by `-android`, a plain number not by `-jre`, and a number not by a date. A line is all releases with the same major number. " +
		"Where a later release is named, Audit compared it only with the advisories listed for the installed version, by the ranges that they state. " +
		"A later version can have advisories of its own, which this audit did not ask for. Audit the project again after the change."
)

// LaterNote is the note above the packages of a project, "" when none of them has a reason.
func (s screen) LaterNote(p model.Project) string {
	if slices.ContainsFunc(p.Libraries, func(l model.Library) bool { return s.FixReason(p, l) != "" }) {
		return laterNote
	}
	return ""
}

// unfixedNote is the note above the packages without a fix, "" when none of them has a reason.
func unfixedNote(groups []unfixedGroup) string {
	for _, g := range groups {
		if slices.ContainsFunc(g.Libraries, func(l unfixedLibrary) bool { return l.Why != "" }) {
			return laterNote
		}
	}
	return ""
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
