// Package report exports analysis results without changing finding eligibility.
package report

import (
	"cmp"
	"encoding/json"
	"fmt"
	"maps"
	"net/url"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/internal/scanmeaning"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

const SchemaURI = "https://docs.oasis-open.org/sarif/sarif/v2.1.0/errata01/os/schemas/sarif-schema-2.1.0.json"

// SARIF returns an interoperable view of the canonical evidence report. Advisory
// findings, protected claims and incomplete analysis remain distinct.
// A report without presentation is a report of this run and is prepared in
// place; any other is read as written, without Enrich.
func SARIF(report *analysis.AnalysisReport) map[string]any {
	return SARIFPrepared(prepareInPlace(report))
}

// SARIFPrepared is the SARIF log of a prepared report: one result for each
// problem of its homes (analysis.BuildHomes), represented by its worst
// member. Every member stays listed in scan.members, and the result claims
// nothing that a member lacks. A report without homes gives no result: one
// error notification says why. That is a report of another shared code rule,
// which names the rule and asks for a rescan; the readers of a saved report
// refuse one whose records cannot be joined before this.
func SARIFPrepared(p *Prepared) map[string]any {
	if p.HomesErr != nil {
		return sarifNoResults(p.HomesErr)
	}
	report := p.Report
	w := &sarifWriter{r: report, h: p.Homes, ix: newSARIFIndex(report), useOf: p.Homes.Use, ruleIndex: map[string]int{}, rules: []any{}, results: []any{}, successful: true,
		shared: sharedPlacesByUse(report.SharedCode), behind: functionEntries(p.Homes)}
	problems := make([]sarifProblem, 0, len(p.Homes.Problems))
	for n := range p.Homes.Problems {
		pr := &p.Homes.Problems[n]
		problems = append(problems, sarifProblem{records: slices.Sorted(slices.Values(pr.Records)), problem: pr})
	}
	slices.SortStableFunc(problems, func(a, b sarifProblem) int { return cmp.Compare(a.records[0], b.records[0]) })
	for n := range problems {
		w.result(&problems[n])
	}
	for _, entry := range report.Entries {
		for _, g := range report.EntryGaps(entry.ID) {
			w.notifications = append(w.notifications, map[string]any{"level": "warning", "message": map[string]string{"text": EntryLabel(entry) + ": " + g.Kind + ": " + g.Detail}, "properties": map[string]any{"scan.entryId": entry.ID, "scan.coverageGap": g}})
		}
	}
	if notice := analysis.LimitedRunNotice(report); notice != "" {
		// A limited test run left findings unjudged; it never reads as complete.
		w.successful = false
		w.notifications = append(w.notifications, map[string]any{"level": "warning", "message": map[string]string{"text": notice}})
	}
	for _, g := range report.Gaps {
		w.successful = false
		w.notifications = append(w.notifications, map[string]any{"level": "warning", "message": map[string]string{"text": g.Kind + ": " + g.Detail}})
	}
	for _, d := range report.Discovery {
		if d.State != "verified_existing" {
			w.successful = false
			w.notifications = append(w.notifications, map[string]any{"level": "warning", "message": map[string]string{"text": "Unverified route discovery: " + d.Reason}, "properties": map[string]any{"scan.discoveryProposal": d}})
		}
	}
	invocation := map[string]any{"executionSuccessful": w.successful, "properties": map[string]any{"scan.entries": sarifEntries(report.Entries), "scan.registrations": report.Registrations, "scan.dispatchBindings": report.DispatchBindings, "scan.invocationContexts": report.InvocationContexts}}
	if len(w.notifications) > 0 {
		invocation["toolExecutionNotifications"] = w.notifications
	}
	artifacts := []any{}
	for _, e := range report.Files {
		artifacts = append(artifacts, map[string]any{"location": map[string]string{"uri": relativeURI(e.Span.File)}, "hashes": map[string]string{"sha-256": e.SHA256}})
	}
	run := map[string]any{"tool": map[string]any{"driver": map[string]any{"name": "scan", "informationUri": "https://github.com/zazzcode/zazzles", "rules": w.rules}}, "results": w.results, "artifacts": artifacts, "invocations": []any{invocation}, "properties": map[string]any{"scan.findingTypes": report.FindingTypes, "scan.limitations": report.Limitations, "scan.practiceObservations": report.Practice, "scan.selectedRoute": report.SelectedRoute, "scan.selectedScope": report.SelectedScope, "scan.checkMatches": report.CheckMatches, "scan.identityPolicy": "snapshot-local use IDs; edit-stable baseline identity is not implemented"}}
	props := run["properties"].(map[string]any)
	if len(report.Discovery) > 0 {
		props["scan.discoveryProposals"] = report.Discovery
	}
	if len(report.SkippedFamilies) > 0 {
		props["scan.skippedFamilies"] = report.SkippedFamilies
	}
	if len(report.OnlyFamilies) > 0 {
		props["scan.onlyFamilies"] = report.OnlyFamilies
	}
	if report.SharedCode != nil || p.Homes != nil {
		props["zazzles_shared_code"] = sharedCodeRunProperty(report.SharedCode, p.Homes)
	}
	return map[string]any{"$schema": SchemaURI, "version": "2.1.0", "runs": []any{run}}
}

// sarifNoResults is the log of a report without homes: no result, no key,
// and one error notification with the reason.
func sarifNoResults(e error) map[string]any {
	invocation := map[string]any{"executionSuccessful": false,
		"toolExecutionNotifications": []any{map[string]any{"level": "error", "message": map[string]string{"text": e.Error()}}}}
	run := map[string]any{"tool": map[string]any{"driver": map[string]any{"name": "scan", "informationUri": "https://github.com/zazzcode/zazzles", "rules": []any{}}},
		"results": []any{}, "invocations": []any{invocation}}
	return map[string]any{"$schema": SchemaURI, "version": "2.1.0", "runs": []any{run}}
}

// sarifProblemKey is the partial fingerprint of a SARIF result: the problem
// key (analysis.ProblemKey). No key of an earlier build is carried.
const (
	sarifProblemKey     = "zazzlesProblem/v1"
	sarifMessageMembers = 3
)

// sarifProblem is the records of one result, sorted by report order.
type sarifProblem struct {
	records []int
	problem *analysis.Problem
}

type sarifWriter struct {
	r             *analysis.AnalysisReport
	h             *analysis.Homes
	ix            sarifIndex
	useOf         []int
	shared        map[string][]*analysis.SharedPlace
	behind        map[string]int // place -> entries that reach the function of its card
	rules         []any
	ruleIndex     map[string]int
	results       []any
	notifications []any
	successful    bool
}

// sarifIndex holds the run's records by ID, built once for the run.
type sarifIndex struct {
	entries       map[string][]int
	registrations map[string][]int
	contexts      map[string][]int
	bindings      map[string][]int
	callables     map[string][]int
	types         map[string]string
}

func newSARIFIndex(r *analysis.AnalysisReport) sarifIndex {
	ix := sarifIndex{entries: map[string][]int{}, registrations: map[string][]int{}, contexts: map[string][]int{}, bindings: map[string][]int{}, callables: map[string][]int{}, types: map[string]string{}}
	for i, e := range r.Entries {
		ix.entries[e.ID] = append(ix.entries[e.ID], i)
	}
	for i, reg := range r.Registrations {
		ix.registrations[reg.EntryID] = append(ix.registrations[reg.EntryID], i)
	}
	for i, c := range r.InvocationContexts {
		ix.contexts[c.ID] = append(ix.contexts[c.ID], i)
	}
	for i, b := range r.DispatchBindings {
		ix.bindings[b.ID] = append(ix.bindings[b.ID], i)
	}
	for i, c := range r.Callables {
		ix.callables[c.ID] = append(ix.callables[c.ID], i)
	}
	for _, t := range r.FindingTypes {
		if _, seen := ix.types[t.ID]; !seen {
			ix.types[t.ID] = t.Label
		}
	}
	return ix
}

func (w *sarifWriter) entryLabel(id string) string {
	if list := w.ix.entries[id]; len(list) > 0 {
		return EntryLabel(w.r.Entries[list[0]])
	}
	return id
}

// rule returns the index of a record's rule, defining it on first use.
func (w *sarifWriter) rule(use analysis.CandidateUse, g analysis.Recommendation) (string, int) {
	id, cwe := ruleIdentity(use)
	if index, ok := w.ruleIndex[id]; ok {
		return id, index
	}
	index := len(w.rules)
	w.ruleIndex[id] = index
	tags := []string{"security"}
	if cwe != "" {
		tags = append(tags, cwe)
	}
	markdown := g.Title + "\n\n"
	for _, action := range g.Actions {
		markdown += "- " + action + "\n"
	}
	if g.Example != "" {
		markdown += "\nIllustrative example (unverified):\n\n```\n" + g.Example + "\n```\n"
	}
	w.rules = append(w.rules, map[string]any{"id": id, "shortDescription": map[string]string{"text": g.Title}, "help": map[string]string{"text": g.Title + ". " + strings.Join(g.Actions, " "), "markdown": markdown}, "properties": map[string]any{"tags": tags}})
	return id, index
}

// representative is the member with the worst outcome, ties by the lowest
// finding ID.
func (w *sarifWriter) representative(records []int) int {
	return slices.MinFunc(records, func(a, b int) int {
		fa, fb := w.r.Findings[a], w.r.Findings[b]
		return cmp.Or(scanmeaning.CompareOutcomes(analysis.OutcomeOf(fa), analysis.OutcomeOf(fb)), strings.Compare(fa.ID, fb.ID), cmp.Compare(a, b))
	})
}

// SARIFMember is one record of a SARIF result (scan.members). Its
// AssessmentStatus is the status of a semantic assessment that did not
// complete, and is left out when it completed.
type SARIFMember struct {
	EntryID          string `json:"entryId"`
	UseID            string `json:"useId"`
	FindingID        string `json:"findingId"`
	Status           string `json:"status"`
	RuleID           string `json:"ruleId"`
	AssessmentStatus string `json:"assessmentStatus,omitempty"`
	OutboundProof    string `json:"outboundProof,omitempty"`
}

func (w *sarifWriter) result(pr *sarifProblem) {
	report := w.r
	i := w.representative(pr.records)
	use := report.Uses[w.useOf[i]]
	finding := report.Findings[i]
	g := finding.Recommendations
	id, index := w.rule(use, g)
	members := make([]SARIFMember, 0, len(pr.records))
	unassessed := map[string]int{}
	for _, m := range pr.records {
		u, f := report.Uses[w.useOf[m]], report.Findings[m]
		ruleID, _ := w.rule(u, f.Recommendations)
		member := SARIFMember{EntryID: u.EntryID, UseID: u.ID, FindingID: f.ID, Status: f.Status, RuleID: ruleID, OutboundProof: outboundObservationFingerprint(u, f.Status)}
		if s := u.Assessment.Status; s != "completed" {
			member.AssessmentStatus = s
			unassessed[s]++
		}
		members = append(members, member)
	}
	slices.SortStableFunc(members, func(a, b SARIFMember) int { return strings.Compare(a.FindingID, b.FindingID) })
	kind, level := resultKind(finding)
	route := w.routeName(use)
	var message string
	if len(pr.records) == 1 && len(finding.GroupedUseIDs) == 0 {
		message = fmt.Sprintf("%s: %s [%s]. %s %s", route, finding.Title, finding.Status, finding.Summary, finding.Protection)
		if finding.ModelResolved != nil {
			message += " [model-resolved: " + finding.ModelResolved.Provider + "/" + finding.ModelResolved.Model + " " + strings.Join(finding.ModelResolved.QuestionVersions, ",") + "; cited " + strings.Join(finding.ModelResolved.CitedIDs, "; ") + "]"
		}
	} else {
		message = w.membersMessage(pr.records, use)
	}
	props := map[string]any{"scan.finding": finding, "scan.useId": use.ID, "scan.kind": use.Kind, "scan.assessment": use.Assessment, "scan.reviewStatus": "not_run", "scan.runtimeConfirmation": "not_run", "scan.recommendations": g, "scan.coverageGaps": use.Gaps}
	if use.InputFacts != nil {
		props["scan.inputFacts"] = use.InputFacts
	}
	if use.Kind == "outbound_http_candidate" && use.Outbound != nil {
		props["scan.outbound"] = use.Outbound
	}
	props["scan.assessmentState"] = finding.AssessmentState
	if finding.Strategy != nil {
		props["scan.strategy"] = finding.Strategy
	}
	props["assessmentState"] = finding.AssessmentState
	if len(finding.BlockingEvidence) > 0 {
		props["scan.blockingEvidence"] = finding.BlockingEvidence
	}
	if len(finding.LinkedUseIDs) > 0 {
		props["scan.linkedUseIds"] = finding.LinkedUseIDs
	}
	if finding.ModelResolved != nil {
		props["scan.modelResolved"] = finding.ModelResolved
	}
	props["scan.entryKind"] = "unknown"
	props["scan.entryId"] = use.EntryID
	props["scan.invocationContextId"] = use.InvocationContextID
	for _, e := range w.ix.entries[use.EntryID] {
		e := report.Entries[e]
		props["scan.entryKind"] = e.Kind
		props["scan.entry"] = sarifEntryOf(e)
		if e.Kind == "http" {
			props["scan.route"] = route
		}
		if e.Kind == "browser" {
			props["scan.sourceKind"] = "client"
		}
	}
	if use.Check != nil {
		props["scan.check"] = use.Check
	}
	if c := use.Completeness; c != nil {
		props["scan.requiredEvidence"] = c.Required
		props["scan.blockingGaps"] = c.Blockers
		props["scan.coverageGaps"] = c.Coverage
		props["scan.scope"] = c.Scope
	}
	w.home(props, i, pr.problem)
	props["scan.members"] = members
	primary := use.Sink.Span
	if primary.File == "" {
		if list := w.ix.entries[use.EntryID]; len(list) > 0 {
			primary = report.Entries[list[0]].Location.Span
		}
	}
	result := map[string]any{"ruleId": id, "ruleIndex": index, "kind": kind, "level": level, "message": map[string]string{"text": message}, "properties": props}
	if primary.File != "" {
		loc := location(primary, g.Title)
		loc["logicalLocations"] = []any{map[string]string{"name": route, "fullyQualifiedName": route, "kind": "function"}}
		result["locations"] = []any{loc}
	}
	relatedUse := use
	relatedUse.Context = append([]analysis.Evidence(nil), use.Context...)
	for _, e := range w.ix.entries[use.EntryID] {
		relatedUse.Context = append(relatedUse.Context, report.Entries[e].Location)
	}
	for _, reg := range w.ix.registrations[use.EntryID] {
		reg := report.Registrations[reg]
		relatedUse.Context = append(relatedUse.Context, reg.Origin)
		relatedUse.Context = append(relatedUse.Context, reg.DerivedFrom...)
	}
	for _, c := range w.ix.contexts[use.InvocationContextID] {
		c := report.InvocationContexts[c]
		props["scan.invocationContext"] = c
		for _, b := range w.ix.bindings[c.DispatchBindingID] {
			b := report.DispatchBindings[b]
			props["scan.dispatchBinding"] = b
			for _, fn := range w.ix.callables[b.CallableID] {
				relatedUse.Context = append(relatedUse.Context, report.Callables[fn].Definition)
			}
		}
	}
	if use.Kind == "outbound_http_candidate" && use.Outbound != nil && use.Outbound.Provenance != nil {
		p := use.Outbound.Provenance
		relatedUse.Context = append(relatedUse.Context, p.Operand)
		relatedUse.Context = append(relatedUse.Context, p.Binding...)
		for _, path := range p.Origins {
			relatedUse.Context = append(relatedUse.Context, path.Source)
			relatedUse.Context = append(relatedUse.Context, path.Transfers...)
		}
	}
	related := relatedLocations(relatedUse)
	// Each other member's entry is a related location.
	entries := map[string]bool{use.EntryID: true}
	for _, m := range pr.records {
		member := report.Uses[w.useOf[m]]
		if entries[member.EntryID] {
			continue
		}
		entries[member.EntryID] = true
		for _, e := range w.ix.entries[member.EntryID] {
			if e := report.Entries[e]; e.Location.Span.File != "" {
				loc := location(e.Location.Span, "grouped entry "+EntryLabel(e))
				loc["id"] = len(related)
				related = append(related, loc)
			}
		}
	}
	for n, p := range w.shared[use.ID] {
		if n == sharedCodeSARIFLimit {
			break
		}
		loc := location(p.Location, sharedPlaceMessage(p, w.behind[p.ID]))
		loc["id"] = len(related)
		loc["properties"] = map[string]any{"scan.sharedPlaceId": p.ID}
		related = append(related, loc)
	}
	if len(related) > 0 {
		result["relatedLocations"] = related
	}
	if flows := w.flows(pr, i); len(flows) > 0 {
		result["codeFlows"] = flows
	}
	w.fingerprints(result, pr)
	control := []any{}
	for _, e := range use.ControlEdges {
		control = append(control, map[string]any{"kind": e.Kind, "from": location(e.From.Span, e.From.Kind), "to": location(e.To.Span, e.To.Kind)})
	}
	if len(control) > 0 {
		props["scan.controlEdges"] = control
	}
	w.results = append(w.results, result)
	// Which member was not assessed is its own field in scan.members; the
	// result gets one note for each status other than completed, naming the
	// problem and counting its members. A failed member makes the run
	// unsuccessful.
	if len(unassessed) > 0 {
		problem := w.problemName(pr.records, use)
		for _, status := range slices.Sorted(maps.Keys(unassessed)) {
			if status == "failed" {
				w.successful = false
			}
			text := fmt.Sprintf("%s: semantic assessment %s on %d of %s", problem, status, unassessed[status], plural(len(pr.records), "record"))
			w.notifications = append(w.notifications, map[string]any{"level": "note", "message": map[string]string{"text": text}})
		}
	}
}

// membersMessage describes a result by its current members only: its type,
// its place and the outcome on each entry. The saved summary of an earlier
// fold stays in scan.finding.
func (w *sarifWriter) membersMessage(records []int, use analysis.CandidateUse) string {
	// Each outcome names its entries, each once, by label and then ID; two
	// entries with one label are two entries, so "and N more" counts entries.
	byOutcome := map[analysis.Outcome][]string{}
	entries := map[string]bool{}
	for _, m := range records {
		u := w.r.Uses[w.useOf[m]]
		o := analysis.OutcomeOf(w.r.Findings[m])
		entries[u.EntryID] = true
		if !slices.Contains(byOutcome[o], u.EntryID) {
			byOutcome[o] = append(byOutcome[o], u.EntryID)
		}
	}
	var parts []string
	for _, o := range scanmeaning.Outcomes() {
		ids := byOutcome[o]
		if len(ids) == 0 {
			continue
		}
		slices.SortFunc(ids, func(a, b string) int {
			return cmp.Or(strings.Compare(w.entryLabel(a), w.entryLabel(b)), strings.Compare(a, b))
		})
		labels := make([]string, 0, sarifMessageMembers)
		for _, id := range ids[:min(len(ids), sarifMessageMembers)] {
			labels = append(labels, w.entryLabel(id))
		}
		shown := strings.Join(labels, ", ")
		if len(ids) > sarifMessageMembers {
			shown += fmt.Sprintf(" and %d more", len(ids)-sarifMessageMembers)
		}
		parts = append(parts, o.Words()+" on "+shown)
	}
	return fmt.Sprintf("%s: %s from %s: %s.", w.problemName(records, use), plural(len(records), "record"), pluralEntries(len(entries)), strings.Join(parts, "; "))
}

// problemName names a result by its type and place, "SQL Injection at
// lib/store.php:9", as its message and its notes do. The place is the
// representative's entry when the operation has no file.
func (w *sarifWriter) problemName(records []int, use analysis.CandidateUse) string {
	typ := analysis.PrimaryType(&use, w.r.Findings[w.representative(records)])
	if label := w.ix.types[typ]; label != "" {
		typ = label
	}
	place := use.Sink.Span.File
	if use.Sink.Span.StartLine > 0 {
		place += fmt.Sprintf(":%d", use.Sink.Span.StartLine)
	}
	if place == "" {
		place = w.entryLabel(use.EntryID)
	}
	return typ + " at " + place
}

func pluralEntries(n int) string {
	if n == 1 {
		return "1 entry"
	}
	return fmt.Sprintf("%d entries", n)
}

// home writes where the page shows the result's records: the packet's words
// settings, shared, route or unknown, with the card or the owner entry.
func (w *sarifWriter) home(props map[string]any, i int, pr *analysis.Problem) {
	home := w.h.Of[i]
	switch home.Kind {
	case analysis.HomeSetting:
		props["scan.home"] = "settings"
	case analysis.HomeCard:
		props["scan.home"] = "shared"
		props["scan.cardId"] = home.ID
	case analysis.HomePage:
		props["scan.home"] = "route"
		props["scan.ownerEntryId"] = home.ID
		for _, page := range w.h.Pages {
			if page.Owner == home.ID && page.Operation.File == pr.File && page.Operation.StartByte == pr.StartByte && page.Operation.EndByte == pr.EndByte {
				props["scan.directEntryId"] = page.Direct
				break
			}
		}
	default:
		if len(w.ix.entries[home.ID]) == 0 {
			props["scan.home"] = "unknown"
			return
		}
		props["scan.home"] = "route"
		props["scan.ownerEntryId"] = home.ID
	}
}

// flows is one set of code flows for each evidence group of the problem,
// from the group's first record, each flow marked with its use ID.
func (w *sarifWriter) flows(pr *sarifProblem, rep int) []any {
	firsts := []int{rep}
	if len(pr.problem.Groups) > 0 {
		firsts = firsts[:0]
		for _, g := range pr.problem.Groups {
			firsts = append(firsts, g.Records[0])
		}
	}
	out := []any{}
	for _, m := range firsts {
		use := w.r.Uses[w.useOf[m]]
		for _, flow := range codeFlows(w.r, use, w.ix.entries[use.EntryID]) {
			flow.(map[string]any)["properties"] = map[string]any{"scan.useId": use.ID}
			out = append(out, flow)
		}
	}
	return out
}

// fingerprints writes the problem key of a result.
func (w *sarifWriter) fingerprints(result map[string]any, pr *sarifProblem) {
	if pr.problem.Key != "" {
		result["partialFingerprints"] = map[string]string{sarifProblemKey: pr.problem.Key}
	}
}

func ruleIdentity(use analysis.CandidateUse) (string, string) {
	kind := use.Kind
	if use.Check != nil {
		kind = use.Check.Kind
	}
	switch kind {
	case "xss_data_candidate":
		return "scan/rendering-flow-review", ""
	case "xss_candidate":
		return "scan/xss-output-protection", "CWE-79"
	case "sql_query", "sql_query_candidate":
		return "scan/sql-input-protection", "CWE-89"
	case "nosql_query", "nosql_query_candidate":
		return "scan/nosql-input-protection", "CWE-943"
	case analysis.PollutionKind:
		return "scan/prototype-pollution", "CWE-1321"
	case "code", "code_execution_candidate":
		return "scan/code-injection", "CWE-95"
	case "template_injection_candidate":
		return "scan/template-injection", "CWE-1336"
	case "redirect", "open_redirect_candidate":
		return "scan/open-redirect", "CWE-601"
	case analysis.DeserializationKind:
		return "scan/unsafe-deserialization", "CWE-502"
	case analysis.ExposureKind:
		return "scan/information-exposure", "CWE-200"
	case analysis.MassAssignmentKind:
		return "scan/mass-assignment", "CWE-915"
	case analysis.AuthorizationKind:
		return authorizationRule(use)
	case analysis.AccountEnumerationKind, analysis.RecoveryDeliveryKind, analysis.PasswordHashKind:
		return accountRule(use)
	case analysis.ConfigurationKind:
		return configurationRule(use)
	case "upload", "file_upload_candidate":
		return "scan/unrestricted-upload", "CWE-434"
	case "ssrf_candidate":
		return "scan/ssrf", "CWE-918"
	case "path_traversal_candidate":
		if isArchiveExtraction(use) {
			return "scan/path-traversal-archive-extraction", "CWE-22"
		}
		return "scan/path-traversal", "CWE-22"
	case "command_execution_candidate":
		if use.Assessment.FindingStatus == "confirmed_vulnerability" && use.Assessment.Answers["shell_syntax_protection"] != "vulnerable" && use.Assessment.Answers["executable_control"] != "unsafe" && use.Assessment.Answers["argument_control"] == "unsafe" {
			return "scan/command-argument-injection", "CWE-88"
		}
		return "scan/command-injection", "CWE-78"
	case "input_validation", "input_validation_candidate":
		return "scan/input-validation", "CWE-20"
	case "account_creation", "account_creation_candidate":
		return "scan/required-field-validation", "CWE-20"
	case "log_sink", "log_sink_candidate":
		return "scan/sensitive-data-logging", "CWE-532"
	default:
		return "scan/unresolved-string-use", ""
	}
}

// resultKind is the SARIF kind and level of a result, from the outcome of its
// representative. A confirmed vulnerability and a confirmed data exposure are
// errors, also when other members have a lower outcome.
func resultKind(f analysis.Finding) (kind, level string) {
	switch analysis.OutcomeOf(f) {
	case analysis.OutcomeConfirmed, analysis.OutcomeExposed:
		return "fail", "error"
	case analysis.OutcomePoorPractice:
		return "fail", "warning"
	case analysis.OutcomeProtected:
		return "pass", "none"
	case analysis.OutcomeNotApplicable:
		return "notApplicable", "none"
	}
	return "review", "note"
}

func (w *sarifWriter) routeName(use analysis.CandidateUse) string {
	if list := w.ix.entries[use.EntryID]; len(list) > 0 {
		return EntryLabel(w.r.Entries[list[0]])
	}
	if use.Check != nil && use.Check.Method != "" && use.Check.Path != "" {
		if use.Check.Selector != nil {
			return use.EntryID
		}
		return use.Check.Method + " " + use.Check.Path
	}
	return use.EntryID
}

func relativeURI(path string) string { return (&url.URL{Path: path}).String() }
func location(span analysis.Span, text string) map[string]any {
	loc := map[string]any{"message": map[string]string{"text": text}}
	if span.File != "" {
		region := map[string]any{}
		if span.StartLine > 0 {
			region["startLine"] = span.StartLine
		}
		if span.EndLine >= span.StartLine && span.EndLine > 0 {
			region["endLine"] = span.EndLine
		}
		loc["physicalLocation"] = map[string]any{"artifactLocation": map[string]string{"uri": relativeURI(span.File)}, "region": region}
	}
	return loc
}

// SARIFEntry is an entry as SARIF writes it in scan.entry and scan.entries:
// the members of 2026-12 in their order, so that a later field of
// analysis.EntryPoint does not appear in SARIF unannounced.
type SARIFEntry struct {
	ID              string                          `json:"id"`
	Kind            string                          `json:"kind"`
	Name            string                          `json:"name,omitempty"`
	InstanceID      string                          `json:"instance_id"`
	Location        analysis.Evidence               `json:"location"`
	HTTP            *analysis.HTTPEntryMetadata     `json:"http,omitempty"`
	Browser         *analysis.BrowserEntryMetadata  `json:"browser,omitempty"`
	GraphQL         *analysis.GraphQLEntryMetadata  `json:"graphql,omitempty"`
	GRPC            *analysis.GRPCEntryMetadata     `json:"grpc,omitempty"`
	Function        *analysis.FunctionEntryMetadata `json:"function,omitempty"`
	UnknownMetadata json.RawMessage                 `json:"unknown_metadata,omitempty"`
	Transports      []analysis.TransportAssociation `json:"transports,omitempty"`
	Gaps            []analysis.Gap                  `json:"gaps,omitempty"`
	Access          *analysis.EntryAccess           `json:"access,omitempty"`
	StateChanges    []analysis.StateChange          `json:"state_changes,omitempty"`
}

func sarifEntryOf(e analysis.EntryPoint) SARIFEntry {
	return SARIFEntry{ID: e.ID, Kind: e.Kind, Name: e.Name, InstanceID: e.InstanceID, Location: e.Location, HTTP: e.HTTP, Browser: e.Browser, GraphQL: e.GraphQL,
		GRPC: e.GRPC, Function: e.Function, UnknownMetadata: e.UnknownMetadata, Transports: e.Transports, Gaps: e.Gaps, Access: e.Access, StateChanges: e.StateChanges}
}

func sarifEntries(entries []analysis.EntryPoint) []SARIFEntry {
	if entries == nil {
		return nil
	}
	out := make([]SARIFEntry, len(entries))
	for i, e := range entries {
		out[i] = sarifEntryOf(e)
	}
	return out
}
