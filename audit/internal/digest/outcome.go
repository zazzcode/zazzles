package digest

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// Statement is a text of the digest for its two kinds of reader. Text is what digest.md and summary.md
// write. Fact is what report.html writes, which says nothing of a plan or a recommendation. It is ""
// when the text speaks of nothing else, and Text is "" when digest.md says the fact in another place.
type Statement struct{ Text, Fact string }

// fact is a statement that says nothing of a plan.
func fact(text string) Statement { return Statement{Text: text, Fact: text} }

// Outcome is one paragraph that says what the report found and what is still open.
type Outcome struct {
	// Found, NoPlan, Open and Where are the paragraph's parts in order. Where says where the
	// recommendations are, or why there are none. NoPlan is set only when the
	// digest has no plan for the advisories Found counts.
	Found, NoPlan Statement
	Open          string
	Where         Statement
	// Counted marks the paragraph about copies the verdict's numbers already state.
	Counted bool
	// Projects are the projects NoPlan speaks of, or whose copies the paragraph counts.
	Projects []ProjectHeader
}

// Text is the paragraph as digest.md and summary.md write it.
func (o Outcome) Text() string {
	return sentences(o.Found.Text, o.NoPlan.Text, o.Open, o.Where.Text)
}

// Fact is the paragraph without what it says of the plan and the recommendations, as report.html
// writes it. There Open follows the advisories it speaks of.
func (o Outcome) Fact() string { return sentences(o.Found.Fact, o.Open, o.NoPlan.Fact, o.Where.Fact) }

func sentences(parts ...string) string {
	return strings.Join(slices.DeleteFunc(parts, func(s string) bool { return s == "" }), " ")
}

// projectOutcome is what a project's findings say apart from its installed copies.
type projectOutcome struct {
	// status and reason are the project's audit status and the reason Audit recorded.
	status, reason string
	// some is set when a project that was not audited still has results from part of its inputs.
	some bool
	// advisories holds each advisory's primary ID with its strongest band.
	advisories map[string]string
	// versions holds each affected package version once.
	versions map[string]bool
	// targets counts the packages with a fix target, leaving those of them whose target leaves advisories
	// open, and left these advisories, once for each package.
	targets, leaving, left int
	// recommended is set when remediation.json holds a recommendation for the project.
	recommended bool
}

// maxOutcomeProjects bounds the projects a paragraph names and maxReason a reason's length, so
// the paragraphs stay small in a repository with many projects.
const (
	maxOutcomeProjects = 5
	maxReason          = 300
	// The reason of a project with an inventory names up to five packages or files, which the reader
	// needs in full to supply what is missing.
	maxInventoryReason = 2000
)

func newProjectOutcome(in Input, p model.Project) projectOutcome {
	o := projectOutcome{status: p.Status, reason: model.ReaderReason(p), advisories: map[string]string{}, versions: map[string]bool{},
		some: slices.ContainsFunc(p.Libraries, model.Library.FromAudit) || slices.ContainsFunc(p.PythonInputs, func(i model.PythonInput) bool { return i.Status == "audited" || i.Status == "partial" })}
	ordered := model.EnrichedDetails(in.Findings.AdvisoryDetails)
	for _, l := range p.Libraries {
		if l.Fix.Target != "" {
			o.targets++
			if n := len(l.Fix.Unresolved); n > 0 {
				o.leaving++
				o.left += n
			}
		}
		for _, a := range l.Advisories {
			band := a.Severity
			if ordered {
				band = model.AdvisoryBand(a)
			}
			o.advisories[a.ID()] = worse(o.advisories[a.ID()], normalBand(band))
			o.versions[p.Ecosystem+"\x00"+l.Name+"\x00"+l.Version] = true
		}
	}
	if _, c := companionFor(in, p); c != nil {
		o.recommended = c.Plan != nil && len(c.Plan.Actions) > 0 || len(c.Groups) > 0 || c.Recommendations != nil && len(*c.Recommendations) > 0
	}
	return o
}

// uncounted reports whether the project has advisories but no affected copy the digest can
// plan for: its copies were not computed, or none could be matched to an advisory.
func (p ProjectHeader) uncounted() bool {
	return len(p.outcome.advisories) > 0 && (p.State == stateNoCopies || p.Affected == 0)
}

// LeftOut reports whether counts of installed copies say nothing about the project.
func (p ProjectHeader) LeftOut() bool { return p.uncounted() || p.NothingChecked() }

// notCounted reports whether a zero for the project's copies would not be a count.
func (p ProjectHeader) notCounted() bool { return p.State == stateNoCopies || p.LeftOut() }

// NothingChecked reports whether the project was requested, was not audited and has no advisory
// from a part of its inputs, so a zero for it is not a count.
func (p ProjectHeader) NothingChecked() bool {
	return !slices.Contains([]string{"", "audited", "excluded"}, p.outcome.status) && len(p.outcome.advisories) == 0
}

// incomplete reports whether a requested project was not audited, or may be missing.
func (h Header) incomplete() bool {
	return h.DiscoveryIncomplete || !slices.ContainsFunc(h.Projects, func(p ProjectHeader) bool { return p.outcome.status == "audited" }) ||
		slices.ContainsFunc(h.Projects, func(p ProjectHeader) bool { return p.outcome.status != "audited" && p.outcome.status != "excluded" })
}

func (h Header) uncounted() bool { return slices.ContainsFunc(h.Projects, ProjectHeader.uncounted) }

// countsAdvisories reports whether the text counts advisories beside affected copies.
func (h Header) countsAdvisories() bool {
	return h.uncounted() || len(h.Publisher.Found) > 0 || len(h.Publisher.Undecided) > 0
}

// outcomes says, for the whole report, which advisories have no plan, whether the plan covers
// every counted copy, what was not audited, and that nothing was found. Rule: "No known
// advisories found" stands alone only when every requested project was audited and every package was
// checked with its own publisher.
func outcomes(h Header, views []view) []Outcome {
	var requested, open, unaudited []ProjectHeader
	var clean []ProjectHeader
	excluded := 0
	for _, p := range h.Projects {
		if p.outcome.status == "excluded" {
			excluded++
			continue
		}
		requested = append(requested, p)
		if p.uncounted() {
			open = append(open, p)
		}
		if p.outcome.status != "audited" {
			unaudited = append(unaudited, p)
		} else if len(p.outcome.advisories) == 0 {
			clean = append(clean, p)
		}
	}
	several := len(requested) > 1
	var out []Outcome
	if len(open) > 0 {
		out = append(out, uncountedOutcome(h, open, several))
	}
	planned := plannedOutcomes(h, views, several)
	// These read as complete too. One sentence with the note is enough.
	if note := h.Publisher.Note(); len(clean) == 0 && note != "" {
		for i := len(planned) - 1; i >= 0; i-- {
			if planned[i].Found.Text != "" {
				planned[i].Found.Text += " " + note
				break
			}
		}
	}
	out = append(out, planned...)
	if len(unaudited) > 0 {
		out = append(out, Outcome{Found: fact(unauditedText(unaudited, several))})
	}
	if h.DiscoveryIncomplete {
		out = append(out, Outcome{Found: fact("Audit did not cover the whole repository. The " + LimitsPlace + " say what is missing. This is not a clean result.")})
	}
	note := h.Publisher.Note()
	if note != "" {
		note = " " + note
	}
	switch {
	case len(requested) == 0:
		text := "Not audited: Audit found no project to audit. This is not a clean result."
		if excluded > 0 {
			text = "Not audited: every project is outside the requested ecosystems. This is not a clean result."
		}
		out = append(out, Outcome{Found: fact(text)})
	case len(clean) == len(requested) && !h.DiscoveryIncomplete:
		out = append(out, Outcome{Found: fact(cleanText(h, excluded, "") + notChecked(h, clean, several) + note)})
	case len(clean) == len(requested):
		out = append(out, Outcome{Found: fact(cleanText(h, excluded, "the "+pluralWas(len(clean), "project that was", "projects that were")+" audited") + notChecked(h, clean, several) + note)})
	case len(clean) > 0:
		out = append(out, Outcome{Found: fact(cleanText(h, excluded, pluralWas(len(clean), "other project", "other projects")) + notChecked(h, clean, several) + note)})
	}
	return out
}

// cleanText is the clean statement for the projects named, or for the whole report when none
// is named. It names what the statement leaves out: the other scope, projects outside the
// requested ecosystems, advisories in the package manager's own packages and the findings of an
// imported image report.
func cleanText(h Header, excluded int, projects string) string {
	own := model.ManagerAdvisories(h.Limits)
	limited := h.imageFindings > 0 || h.imageIncomplete || own > 0
	text, note := "No known advisories found", scopeNote(h.Scope)
	switch h.Scope {
	case "prod":
		text += " in production packages"
	case "dev":
		text += " in development packages"
	}
	switch {
	case projects != "" && note != "":
		text += " of " + projects
	case projects != "":
		text += " in " + projects
	case limited && note != "":
		text += " of the projects"
	case limited:
		text += " in the projects' packages"
	}
	text += "." + note
	if excluded > 0 {
		text += " " + pluralWas(excluded, "project is", "projects are") + " outside the requested ecosystems and not audited."
	}
	if own > 0 {
		text += " Audit also found " + quantity(own, "advisory") + " in the package manager's own packages."
	}
	if h.imageFindings > 0 {
		text += " The image check lists " + quantity(h.imageFindings, "finding") + " in OS packages, in `findings.json`."
	}
	if h.imageIncomplete {
		text += " The image check is incomplete. This is not a clean result."
	}
	return text
}

// LimitsPlace is where the paragraphs send the reader for the recorded limits; report.html links it.
const LimitsPlace = "limits in the run conditions"

// notChecked names what Audit could not check in the clean projects: the most important reason,
// with its projects when several were requested, and the number of further reasons.
func notChecked(h Header, clean []ProjectHeader, several bool) string {
	ranks, projects := map[string]int{}, map[string][]ProjectHeader{}
	for _, p := range clean {
		for _, limit := range h.Limits {
			limit, own := strings.CutPrefix(limit, p.Dir+" ("+p.Ecosystem+"): ")
			if !own {
				continue
			}
			rank, text, ok := model.NotChecked(limit, h.Scope)
			if last := len(projects[text]) - 1; ok && (last < 0 || projects[text][last].index != p.index) {
				ranks[text], projects[text] = rank, append(projects[text], p)
			}
		}
	}
	if len(ranks) == 0 {
		return ""
	}
	texts := slices.SortedFunc(maps.Keys(ranks), func(a, b string) int {
		return cmp.Or(cmp.Compare(ranks[a], ranks[b]), cmp.Compare(projects[a][0].index, projects[b][0].index), strings.Compare(a, b))
	})
	text := " Not checked: " + texts[0]
	if in := projects[texts[0]]; len(in) > 1 {
		text += ", in each of " + projectNames(in)
	} else if several {
		text += ", in " + projectNames(in)
	}
	text += "."
	if rest := len(texts) - 1; rest > 0 {
		text += " The " + LimitsPlace + " give " + quantity(rest, "more reason") + "."
	}
	return text
}

// scopeNote says which packages were not requested, so no text or zero stands for them.
func scopeNote(scope string) string {
	switch scope {
	case "prod":
		return " Development packages were not requested."
	case "dev":
		return " Production packages were not requested."
	}
	return ""
}

// scopeRequested reports whether a count of the scope is shown: a zero only when it was requested.
func scopeRequested(requested, scope string, n int) bool {
	return n > 0 || scope != "unknown" && (scope == requested || requested != "prod" && requested != "dev")
}

// ScopeSplit words the counts per scope. Every report sentence with copy counts uses it, so none
// has a zero for a scope that was not requested.
func ScopeSplit(requested string, scopes map[string]int) string {
	var parts []string
	for _, s := range []struct{ scope, noun string }{{"prod", "production"}, {"dev", "development"}, {"unknown", "of unknown scope"}} {
		if n := scopes[s.scope]; scopeRequested(requested, s.scope, n) {
			parts = append(parts, strconv.Itoa(n)+" "+s.noun)
		}
	}
	return strings.Join(parts, ", ")
}

// imageOutcome counts the findings of the imported image reports and says whether one of them
// could not be read completely.
func imageOutcome(f model.Findings) (findings int, incomplete bool) {
	if f.Platform == nil || f.Platform.ImageOS == nil {
		return 0, false
	}
	for _, s := range f.Platform.ImageOS.Subjects {
		findings += len(s.Findings)
		incomplete = incomplete || s.Status != model.ImageOSAssessed
	}
	return findings, incomplete || len(f.Platform.ImageOS.Issues) > 0
}

// onPage are the projects whose steps stand on the plan's page.
func (h Header) onPage() []ProjectHeader {
	return slices.DeleteFunc(slices.Clone(h.Projects), func(p ProjectHeader) bool { return !h.Page.Has(p.Dir, p.Ecosystem) })
}

// planSentence says where the steps are, "" when none stand on a page. Its words are those of report.html.
func planSentence(h Header) string {
	on := h.onPage()
	if len(on) == 0 {
		return ""
	}
	text := "What to do" + forSome(on, h.Projects) + ", and in which order"
	if slices.ContainsFunc(on, func(p ProjectHeader) bool { return p.Selection != nil }) {
		text += ", for the whole project and not only for the selected copies"
	}
	return text + ": " + span(h.Page.File) + ". For a program: `audit query plan --bundle <this folder>`."
}

// forSome names the projects given when they are not all.
func forSome(projects, all []ProjectHeader) string {
	if len(projects) == len(all) {
		return ""
	}
	return " for " + projectNames(projects)
}

// uncountedOutcome counts the advisories of the projects without counted copies, each once, and says which of
// them have no plan.
func uncountedOutcome(h Header, projects []ProjectHeader, several bool) Outcome {
	advisories, versions, bands := map[string]string{}, map[string]bool{}, map[string]int{}
	var labels, without []string
	var named []ProjectHeader
	var recommended, onPage, offPage []ProjectHeader
	for _, p := range projects {
		for id, band := range p.outcome.advisories {
			advisories[id] = worse(advisories[id], band)
		}
		for version := range p.outcome.versions {
			versions[version] = true
		}
		label := noPlanLabel(p)
		if !slices.Contains(labels, label) {
			labels = append(labels, label)
		}
		if h.Page.Has(p.Dir, p.Ecosystem) {
			onPage = append(onPage, p)
			continue
		}
		offPage = append(offPage, p)
		if p.outcome.recommended {
			recommended = append(recommended, p)
		}
	}
	for _, p := range offPage {
		label := noPlanLabel(p)
		// Rule: a label that a project with steps has too would deny its plan, so the project is named.
		if slices.ContainsFunc(onPage, func(other ProjectHeader) bool { return noPlanLabel(other) == label }) {
			named = append(named, p)
		} else if !slices.Contains(without, label) {
			without = append(without, label)
		}
	}
	// One list for all of them, so that its limit holds.
	without = append(without, projectNameList(named)...)
	for _, band := range advisories {
		bands[band]++
	}
	var split []string
	for _, band := range Bands {
		if n := bands[band]; n > 0 {
			name := band
			if band == "unknown" {
				name = "of unknown severity"
			}
			split = append(split, strconv.Itoa(n)+" "+name)
		}
	}
	found := quantity(len(advisories), "advisory") + " found in " + quantity(len(versions), "package version")
	if several {
		found += " of " + projectNames(projects)
	}
	o := Outcome{Found: fact(found + ": " + strings.Join(split, ", ") + "." + scopeNote(h.Scope)),
		Projects: projects, NoPlan: Statement{Fact: notCountedText(projects)}, Open: "It is still open."}
	if len(without) > 0 {
		o.NoPlan.Text = "This report has no step-by-step plan for " + andList(without) + "."
	}
	switch {
	case len(advisories) == 2:
		o.Open = "Both are still open."
	case len(advisories) > 2:
		o.Open = fmt.Sprintf("All %d are still open.", len(advisories))
	}
	switch {
	case h.companionUnread:
		o.Where = Statement{Text: "Audit's recommendations could not be read: `remediation.json` is missing or was changed. The advisories are in `findings.json`.",
			Fact: "`remediation.json` could not be read: it is missing or was changed."}
	case !slices.ContainsFunc(projects, func(p ProjectHeader) bool { return !ofInventory(p.Ecosystem) }):
		where := targetsText(projects) + "The advisories and the fix targets are in " + FindingsPlace + "."
		o.Where = Statement{Text: "Audit does not build recommendations for " + andList(labels) + " yet. " + where, Fact: where}
	case len(offPage) == 0:
		o.Where.Text = "The advisories are in `findings.json`."
	case len(recommended) == 0:
		of := pluralIt(len(advisories))
		if len(onPage) > 0 {
			of = projectNames(offPage)
		}
		o.Where.Text = "Audit recorded no recommendation for " + of + ". The advisories are in `findings.json`."
	case len(recommended) == len(projects):
		o.Where.Text = "Audit's recommendations are in `remediation.json`."
	default:
		o.Where.Text = "Audit's recommendations for " + projectNames(recommended) + " are in `remediation.json`. All advisories are in `findings.json`."
	}
	if len(onPage) > 0 {
		o.Where.Text = span(h.Page.File) + " says what the plan leaves open" + forSome(onPage, projects) + ". " + o.Where.Text
	}
	return o
}

// FindingsPlace is where the paragraph on projects without a plan sends the reader. report.html, which is
// one of the two, words it for itself.
const FindingsPlace = "`report.html` and `findings.json`"

// targetsText counts the fix targets, and those that leave advisories of the installed version open. An open
// one can still be cleared by the target: the evidence only does not show it.
func targetsText(projects []ProjectHeader) string {
	targets, leaving, left := 0, 0, 0
	for _, p := range projects {
		targets, leaving, left = targets+p.outcome.targets, leaving+p.outcome.leaving, left+p.outcome.left
	}
	if targets == 0 {
		return ""
	}
	text := pluralWas(targets, "package has", "packages have") + " a fix target"
	switch {
	case leaving == 0:
		return text + ", which clears the known advisories of the installed version. "
	case targets == 1:
		text += ". For it, "
	default:
		text += ". For " + strconv.Itoa(leaving) + " of them, "
	}
	return text + pluralWas(left, "match of a package and an advisory is", "matches of a package and an advisory are") + " not shown to be cleared by the target. "
}

func pluralIt(n int) string {
	if n == 1 {
		return "it"
	}
	return "them"
}

// noPlanLabel names what the report has no plan for: a language Audit counts no copies of, or
// a Node project with the reason its copies are missing.
func noPlanLabel(p ProjectHeader) string {
	name := ecosystemName(p.Ecosystem)
	if !model.NodeEcosystem(p.Ecosystem) {
		return name
	}
	if p.State == stateNoCopies {
		return name + " (copies not computed: " + span(p.Reason) + ")"
	}
	return name + " (Audit could not tell which installed copies are affected)"
}

func ecosystemName(ecosystem string) string {
	switch ecosystem {
	case "python":
		return "Python"
	case "php":
		return "PHP"
	case model.EcosystemYarn:
		return "Yarn"
	}
	return codeText(cmp.Or(model.EcosystemOf(ecosystem).Display, ecosystem))
}

// plannedOutcomes speaks for the counted copies when no line of Left open does: once for the
// whole projects and once for those shown through a member selection.
func plannedOutcomes(h Header, views []view, several bool) []Outcome {
	var whole, selected []view
	for _, v := range views {
		if v.header.Selection != nil && v.header.Selection.Counts != nil {
			selected = append(selected, v)
		} else {
			whole = append(whole, v)
		}
	}
	return append(coveredOutcome(h, whole, several, false), coveredOutcome(h, selected, several, true)...)
}

func coveredOutcome(h Header, views []view, several, selection bool) []Outcome {
	total, planned, unknown, outside, emptyOutside := 0, 0, 0, 0, 0
	var projects, unselected []ProjectHeader
	var partial []string
	for _, v := range views {
		p := v.header
		affected, _, _ := p.decisionCounts()
		if affected == 0 {
			if p.Affected > 0 {
				unselected = append(unselected, p)
				emptyOutside += p.Affected
			}
			continue
		}
		if selection {
			outside += p.Selection.Outside
		}
		unknown += p.Unknown
		for _, reason := range p.Partial {
			if !slices.Contains(partial, reason) {
				partial = append(partial, reason)
			}
		}
		total += affected
		projects = append(projects, p)
		for _, r := range v.rows {
			if r.Clears != nil {
				planned += r.Clears.Copies
			}
		}
	}
	var out []Outcome
	if total > 0 {
		of, incomplete, rest := "", "", scopeNote(h.Scope)
		if several {
			of = " of " + projectNames(projects)
		}
		var gaps []string
		if unknown > 0 {
			gaps = append(gaps, pluralWas(unknown, "copy has", "copies have")+" unknown status")
		}
		if len(partial) > 0 {
			gaps = append(gaps, "some copies could not be checked ("+strings.Join(spans(partial), ", ")+")")
		}
		if len(gaps) > 0 {
			incomplete = " The count is incomplete: " + strings.Join(gaps, " and ") + "."
		}
		if outside > 0 {
			rest = " " + outsideText(outside) + rest
		}
		found := Statement{Fact: strings.TrimSpace(countedFact(total, selection, incomplete != "", of) + incomplete + rest)}
		if planned == total {
			found.Text = coveredText(total, selection, incomplete != "", of) + incomplete + rest + " Nothing has been changed yet. Run Audit again after the work to confirm."
		}
		out = append(out, Outcome{Found: found, Counted: true, Projects: projects})
	}
	if len(unselected) > 0 {
		text := "No affected copy is in the selection"
		if several {
			text += " of " + projectNames(unselected)
		}
		out = append(out, Outcome{Found: fact(text + ". " + outsideText(emptyOutside))})
	}
	return out
}

// coveredText opens the paragraph of a plan that covers every counted copy.
func coveredText(total int, selection, incomplete bool, of string) string {
	text := "The plan covers all " + quantity(total, "affected copy")
	if total == 1 {
		text = "The plan covers the 1 affected copy"
	}
	if selection {
		text += " in the selection"
	}
	text += of
	if incomplete {
		text += " that Audit could count"
	}
	return text + "."
}

// countedFact is the count that the sentences after it speak of, "" when none of them does.
func countedFact(total int, selection, incomplete bool, of string) string {
	text := "Audit counted " + quantity(total, "affected copy")
	if selection {
		return text + " in the selection" + of + "."
	}
	if incomplete {
		return text + of + "."
	}
	return ""
}

func outsideText(n int) string {
	return "Outside it, " + pluralWas(n, "affected copy is", "affected copies are") + " still open."
}

// unauditedText names the projects that were not audited, with the reason Audit recorded, apart
// from those with results from a part of their inputs.
func unauditedText(projects []ProjectHeader, several bool) string {
	var none, part []ProjectHeader
	for _, p := range projects {
		if p.outcome.some {
			part = append(part, p)
		} else {
			none = append(none, p)
		}
	}
	text := ""
	for _, group := range []struct {
		head     string
		projects []ProjectHeader
	}{{"Not audited", none}, {"Not fully audited", part}} {
		if len(group.projects) == 0 {
			continue
		}
		var parts []string
		for _, p := range group.projects[:min(len(group.projects), maxOutcomeProjects)] {
			reason := p.outcome.reason
			if reason == "" {
				reason = p.outcome.status
			}
			limit := maxReason
			if ofInventory(p.Ecosystem) {
				limit, reason = maxInventoryReason, strings.TrimSuffix(reason, ".")
			}
			if r := []rune(reason); len(r) > limit {
				reason = string(r[:limit]) + "…"
			}
			line := span(reason)
			if several {
				line = projectNames([]ProjectHeader{p}) + ": " + line
			}
			parts = append(parts, line)
		}
		if extra := len(group.projects) - len(parts); extra > 0 {
			parts = append(parts, quantity(extra, "more project"))
		}
		text += group.head + ": " + strings.Join(parts, "; ") + ". "
	}
	text += "This is not a clean result."
	var wrong []ProjectHeader
	for _, p := range projects {
		if p.state.NotRead {
			wrong = append(wrong, p)
		}
	}
	if len(wrong) > 0 {
		text += " " + correctFiles(wrong)
	}
	if way := wayOut(projects); way != "" {
		text += " " + way
	}
	return text
}

// uncountedLine is the console's text for a report without any counted copy: what was found, not
// a zero that reads as clean.
func (h Header) uncountedLine() string {
	var parts []string
	var projects []ProjectHeader
	for _, o := range outcomes(h, nil) {
		parts = append(parts, o.Found.Text)
		projects = append(projects, o.Projects...)
	}
	return sentences(append(parts, notCountedText(projects))...)
}

// notCountedText says for which of the projects, all without counted copies, there is no count, and why.
func notCountedText(projects []ProjectHeader) string {
	var parts, labels, notBuilt []string
	for _, p := range projects {
		list := &labels
		if ofInventory(p.Ecosystem) {
			list = &notBuilt
		}
		if label := noPlanLabel(p); !slices.Contains(*list, label) {
			*list = append(*list, label)
		}
	}
	if len(labels) > 0 {
		parts = append(parts, "Audit counted no installed copies for "+andList(labels)+".")
	}
	if len(notBuilt) > 0 {
		parts = append(parts, "Audit does not count installed copies for "+andList(notBuilt)+" yet.")
	}
	return strings.Join(parts, " ")
}

// uncountedClauses says for each project without counted copies what was found there.
func (h Header) uncountedClauses() string {
	var clauses []string
	for _, p := range h.Projects {
		if !p.notCounted() || p.Reason == "not_requested" {
			continue
		}
		clause := projectNames([]ProjectHeader{p})
		if p.NothingChecked() && !p.outcome.some {
			clauses = append(clauses, clause+" not audited")
			continue
		}
		if n := len(p.outcome.advisories); n > 0 {
			clause += ": " + quantity(n, "advisory")
		} else {
			clause += ": no known advisories"
		}
		clause += ", copies not counted"
		if model.NodeEcosystem(p.Ecosystem) && p.Reason != "" {
			clause += " (" + codeText(p.Reason) + ")"
		}
		if !slices.Contains([]string{"", "audited"}, p.outcome.status) {
			clause += ", not fully audited"
		}
		clauses = append(clauses, clause)
	}
	return strings.Join(clauses, "; ")
}

// ProjectNames names projects as the outcomes do.
func ProjectNames(projects []ProjectHeader) string { return projectNames(projects) }

// projectNames lists projects as "`dir` (ecosystem)", the first maxOutcomeProjects of them.
func projectNames(projects []ProjectHeader) string { return andList(projectNameList(projects)) }

// projectNameList names the first projects and counts the rest.
func projectNameList(projects []ProjectHeader) []string {
	var names []string
	for _, p := range projects[:min(len(projects), maxOutcomeProjects)] {
		names = append(names, span(p.Dir)+" ("+codeText(p.Ecosystem)+")")
	}
	if extra := len(projects) - len(names); extra > 0 {
		names = append(names, quantity(extra, "more project"))
	}
	return names
}

func andList(items []string) string {
	if len(items) < 2 {
		return strings.Join(items, "")
	}
	return strings.Join(items[:len(items)-1], ", ") + " and " + items[len(items)-1]
}

// writeOutcomes writes each paragraph; the verdict leaves out the one its numbers state.
func writeOutcomes(b *strings.Builder, list []Outcome, verdict bool, text func(Outcome) string) {
	for _, o := range list {
		if t := text(o); t != "" && (!verdict || !o.Counted) {
			b.WriteString(t + "\n\n")
		}
	}
}
