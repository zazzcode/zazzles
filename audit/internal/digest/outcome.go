package digest

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// Outcome is one paragraph that says what the report found and what is still open.
type Outcome struct {
	// Found, NoPlan and Open are the paragraph's parts in order. NoPlan is set only when the
	// digest has no plan for the advisories Found counts; report.html, which lists package
	// recommendations for such projects, words that part itself.
	Found, NoPlan, Open string
	// Counted marks the paragraph about copies the verdict's numbers already state.
	Counted bool
}

// Text is the paragraph as digest.md and summary.md write it.
func (o Outcome) Text() string {
	return strings.Join(slices.DeleteFunc([]string{o.Found, o.NoPlan, o.Open}, func(s string) bool { return s == "" }), " ")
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
	// recommended is set when remediation.json holds a recommendation for the project.
	recommended bool
}

// maxOutcomeProjects bounds the projects a paragraph names and maxReason a reason's length, so
// the paragraphs stay small in a repository with many projects.
const (
	maxOutcomeProjects = 5
	maxReason          = 300
)

func newProjectOutcome(in Input, p model.Project) projectOutcome {
	o := projectOutcome{status: p.Status, reason: p.Reason, advisories: map[string]string{}, versions: map[string]bool{},
		some: len(p.Libraries) > 0 || slices.ContainsFunc(p.PythonInputs, func(i model.PythonInput) bool { return i.Status == "audited" })}
	ordered := model.EnrichedDetails(in.Findings.AdvisoryDetails)
	for _, l := range p.Libraries {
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

func (h Header) uncounted() bool { return slices.ContainsFunc(h.Projects, ProjectHeader.uncounted) }

// outcomes says, for the whole report, which advisories have no plan, whether the plan covers
// every counted copy, what was not audited, and that nothing was found. Rule: "No known
// advisories found" stands alone only when every requested project was audited.
func outcomes(h Header, views []view) []Outcome {
	var requested, open, unaudited []ProjectHeader
	excluded, clean := 0, 0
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
			clean++
		}
	}
	several := len(requested) > 1
	var out []Outcome
	if len(open) > 0 {
		out = append(out, uncountedOutcome(open, several))
	}
	out = append(out, plannedOutcomes(views, several)...)
	if len(unaudited) > 0 {
		out = append(out, Outcome{Found: unauditedText(unaudited, several)})
	}
	if h.DiscoveryIncomplete {
		out = append(out, Outcome{Found: "Audit could not search the whole repository, so projects may be missing here. This is not a clean result."})
	}
	switch {
	case len(requested) == 0:
		out = append(out, Outcome{Found: "Not audited: Audit found no project to audit. This is not a clean result."})
		if excluded > 0 {
			out[len(out)-1].Found = "Not audited: every project is outside the requested ecosystems. This is not a clean result."
		}
	case clean == len(requested) && !h.DiscoveryIncomplete:
		text := "No known advisories found."
		switch h.Scope {
		case "prod":
			text = "No known advisories found in production packages. Development packages were not requested."
		case "dev":
			text = "No known advisories found in development packages. Production packages were not requested."
		}
		if excluded > 0 {
			text += " " + pluralWas(excluded, "project is", "projects are") + " outside the requested ecosystems and not audited."
		}
		out = append(out, Outcome{Found: text})
	case clean == len(requested):
		out = append(out, Outcome{Found: "No known advisories found in the " + pluralWas(clean, "project that was", "projects that were") + " audited."})
	case clean > 0:
		out = append(out, Outcome{Found: "No known advisories found in " + pluralWas(clean, "other project", "other projects") + "."})
	}
	return out
}

// uncountedOutcome counts the advisories of the projects without a plan, each once.
func uncountedOutcome(projects []ProjectHeader, several bool) Outcome {
	advisories, versions, bands := map[string]string{}, map[string]bool{}, map[string]int{}
	var labels, recommended []string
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
		if name := ecosystemName(p.Ecosystem); p.outcome.recommended && !slices.Contains(recommended, name) {
			recommended = append(recommended, name)
		}
	}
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
	o := Outcome{Found: found + ": " + strings.Join(split, ", ") + ".",
		NoPlan: "This report has no step-by-step plan for " + andList(labels) + ".", Open: "It is still open."}
	if len(advisories) > 1 {
		o.Open = fmt.Sprintf("All %d are still open.", len(advisories))
	}
	with := 0
	for _, p := range projects {
		if p.outcome.recommended {
			with++
		}
	}
	switch {
	case with == 0:
		o.Open += " Audit recorded no recommendation for " + pluralIt(len(advisories)) + ". The advisories are in `findings.json`."
	case with == len(projects):
		o.Open += " Audit's recommendations are in `remediation.json`."
	default:
		o.Open += " Audit's recommendations for " + andList(recommended) + " are in `remediation.json`. The other advisories are in `findings.json`."
	}
	return o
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
	return codeText(ecosystem)
}

// plannedOutcomes speaks for the counted copies when no line of Left open does.
func plannedOutcomes(views []view, several bool) []Outcome {
	total, planned, unknown, outside := 0, 0, 0, 0
	var projects, unselected []ProjectHeader
	var partial []string
	selected := false
	for _, v := range views {
		p := v.header
		affected, _, _ := p.decisionCounts()
		if p.Affected > 0 && affected == 0 {
			unselected = append(unselected, p)
			outside += p.Affected
		}
		if affected == 0 {
			continue
		}
		unknown += p.Unknown
		for _, reason := range p.Partial {
			if !slices.Contains(partial, reason) {
				partial = append(partial, reason)
			}
		}
		total += affected
		projects = append(projects, p)
		selected = selected || p.Selection != nil && p.Selection.Counts != nil
		for _, r := range v.rows {
			if r.Clears != nil {
				planned += r.Clears.Copies
			}
		}
	}
	var out []Outcome
	if total > 0 && planned == total {
		text := "The plan covers all " + quantity(total, "affected copy")
		if total == 1 {
			text = "The plan covers the 1 affected copy"
		}
		if selected {
			text += " in the selection"
		}
		if several {
			text += " of " + projectNames(projects)
		}
		if unknown > 0 || len(partial) > 0 {
			var gaps []string
			if unknown > 0 {
				gaps = append(gaps, pluralWas(unknown, "copy has", "copies have")+" unknown status")
			}
			if len(partial) > 0 {
				gaps = append(gaps, "some copies could not be checked ("+strings.Join(spans(partial), ", ")+")")
			}
			text += " that Audit could count. The count is incomplete: " + strings.Join(gaps, " and ")
		}
		out = append(out, Outcome{Found: text + ". Nothing has been changed yet. Run Audit again after the work to confirm.", Counted: true})
	}
	if len(unselected) > 0 {
		text := "No affected copy is in the selection"
		if several {
			text += " of " + projectNames(unselected)
		}
		out = append(out, Outcome{Found: text + ". Outside it, " + pluralWas(outside, "affected copy is", "affected copies are") + " still open."})
	}
	return out
}

// unauditedText names the projects that were not audited, with the reason Audit recorded.
func unauditedText(projects []ProjectHeader, several bool) string {
	head := "Not audited"
	if slices.ContainsFunc(projects, func(p ProjectHeader) bool { return p.outcome.some }) {
		head = "Not fully audited"
	}
	var parts []string
	for _, p := range projects[:min(len(projects), maxOutcomeProjects)] {
		reason := p.outcome.reason
		if reason == "" {
			reason = p.outcome.status
		}
		if r := []rune(reason); len(r) > maxReason {
			reason = string(r[:maxReason]) + "…"
		}
		text := span(reason)
		if several {
			text = projectNames([]ProjectHeader{p}) + ": " + text
		}
		parts = append(parts, text)
	}
	if extra := len(projects) - len(parts); extra > 0 {
		parts = append(parts, quantity(extra, "more project"))
	}
	return head + ": " + strings.Join(parts, "; ") + ". This is not a clean result."
}

// projectNames lists projects as "`dir` (ecosystem)", the first maxOutcomeProjects of them.
func projectNames(projects []ProjectHeader) string {
	var names []string
	for _, p := range projects[:min(len(projects), maxOutcomeProjects)] {
		names = append(names, span(p.Dir)+" ("+codeText(p.Ecosystem)+")")
	}
	if extra := len(projects) - len(names); extra > 0 {
		names = append(names, quantity(extra, "more project"))
	}
	return andList(names)
}

func andList(items []string) string {
	if len(items) < 2 {
		return strings.Join(items, "")
	}
	return strings.Join(items[:len(items)-1], ", ") + " and " + items[len(items)-1]
}

// writeOutcomes writes each paragraph; the verdict leaves out the one its numbers state.
func writeOutcomes(b *strings.Builder, list []Outcome, verdict bool) {
	for _, o := range list {
		if !verdict || !o.Counted {
			b.WriteString(o.Text() + "\n\n")
		}
	}
}
