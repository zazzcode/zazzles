// Package report exports analysis results without changing finding eligibility.
package report

import (
	"cmp"
	"encoding/json"
	"fmt"
	"net/url"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

const SchemaURI = "https://docs.oasis-open.org/sarif/sarif/v2.1.0/errata01/os/schemas/sarif-schema-2.1.0.json"

// SARIF returns an interoperable view of the canonical evidence report. Advisory
// findings, protected claims and incomplete analysis remain distinct.
// A native saved report is read as written, without Enrich.
func SARIF(report *analysis.AnalysisReport) map[string]any {
	return SARIFPrepared(prepareInPlace(report))
}

// SARIFPrepared is the SARIF log of a prepared report: one result for each
// problem of its homes (analysis.BuildHomes), represented by its worst
// member. Every member stays listed in scan.members, and the result claims
// nothing that a member lacks. A report of a newer shared code rule, or one
// whose records cannot be joined, gives one result for each record.
func SARIFPrepared(p *Prepared) map[string]any {
	report := p.Report
	w := &sarifWriter{r: report, h: p.Homes, ix: newSARIFIndex(report), ruleIndex: map[string]int{}, rules: []any{}, results: []any{}, successful: true,
		shared: sharedPlacesByUse(report.SharedCode)}
	grouped := p.Homes != nil && p.Homes.Source != analysis.HomesWithheld
	if grouped {
		w.useOf = p.Homes.Use
	} else {
		w.useOf = make([]int, min(len(report.Findings), len(report.Uses)))
		for i := range w.useOf {
			w.useOf[i] = i
		}
		switch {
		case p.Homes != nil:
			w.notifications = append(w.notifications, map[string]any{"level": "note", "message": map[string]string{"text": sarifWithheldNote}})
		case p.HomesErr != nil:
			w.notifications = append(w.notifications, map[string]any{"level": "warning", "message": map[string]string{"text": sarifUngroupedNote}})
		}
	}
	w.old = oldSARIFResults(report, w.useOf)
	var problems []sarifProblem
	if grouped {
		for n := range p.Homes.Problems {
			pr := &p.Homes.Problems[n]
			problems = append(problems, sarifProblem{records: slices.Sorted(slices.Values(pr.Records)), problem: pr})
		}
		slices.SortStableFunc(problems, func(a, b sarifProblem) int { return cmp.Compare(a.records[0], b.records[0]) })
	} else {
		for i := range w.useOf {
			problems = append(problems, sarifProblem{records: []int{i}})
		}
	}
	w.keep = w.keptOldKeys(problems)
	for n := range problems {
		w.result(&problems[n], n)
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
	if p.Mode == PreparedRegenerated {
		props["scan.presentationMode"] = PreparedRegenerated
	}
	return map[string]any{"$schema": SchemaURI, "version": "2.1.0", "runs": []any{run}}
}

const (
	sarifWithheldNote = "Shared code was recorded by a newer rule than this build knows: each record is a result of its own, " +
		"without a problem key."
	sarifUngroupedNote = "The records of this report could not be joined to their uses: each record is a result of its own, " +
		"without a problem key."
)

// The names of the partial fingerprints of SARIF results.
const (
	sarifProblemKey     = "zazzlesProblem/v1"
	sarifSinkGroupKey   = "zazzlesSinkGroup/v1"
	sarifOutboundKey    = "zazzlesOutboundGroup/v1"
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
	rules         []any
	ruleIndex     map[string]int
	results       []any
	notifications []any
	successful    bool
	old           oldResults
	// keep is, for each result, the earlier key it keeps one to one.
	keep []sarifKey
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
		return cmp.Or(cmp.Compare(analysis.OutcomeOf(fa), analysis.OutcomeOf(fb)), strings.Compare(fa.ID, fb.ID), cmp.Compare(a, b))
	})
}

// SARIFMember is one record of a SARIF result (scan.members).
type SARIFMember struct {
	EntryID       string `json:"entryId"`
	UseID         string `json:"useId"`
	FindingID     string `json:"findingId"`
	Status        string `json:"status"`
	RuleID        string `json:"ruleId"`
	OutboundProof string `json:"outboundProof,omitempty"`
}

func (w *sarifWriter) result(pr *sarifProblem, n int) {
	report := w.r
	i := w.representative(pr.records)
	use := report.Uses[w.useOf[i]]
	finding := report.Findings[i]
	g := finding.Recommendations
	id, index := w.rule(use, g)
	members := make([]SARIFMember, 0, len(pr.records))
	for _, m := range pr.records {
		u, f := report.Uses[w.useOf[m]], report.Findings[m]
		ruleID, _ := w.rule(u, f.Recommendations)
		members = append(members, SARIFMember{EntryID: u.EntryID, UseID: u.ID, FindingID: f.ID, Status: f.Status, RuleID: ruleID, OutboundProof: outboundObservationFingerprint(u, f.Status)})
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
		loc := location(p.Location, sharedPlaceMessage(p))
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
	w.fingerprints(result, props, pr, n)
	control := []any{}
	for _, e := range use.ControlEdges {
		control = append(control, map[string]any{"kind": e.Kind, "from": location(e.From.Span, e.From.Kind), "to": location(e.To.Span, e.To.Kind)})
	}
	if len(control) > 0 {
		props["scan.controlEdges"] = control
	}
	w.results = append(w.results, result)
	// One note for each assessment status other than completed among the
	// members; a failed member makes the run unsuccessful.
	var noted []string
	for _, m := range append([]int{i}, pr.records...) {
		status := report.Uses[w.useOf[m]].Assessment.Status
		if status == "completed" || slices.Contains(noted, status) {
			continue
		}
		noted = append(noted, status)
		if status == "failed" {
			w.successful = false
		}
		w.notifications = append(w.notifications, map[string]any{"level": "note", "message": map[string]string{"text": route + ": semantic assessment " + status}})
	}
}

// membersMessage describes a result by its current members only: its type,
// its place and the outcome on each entry. The saved summary of an earlier
// fold stays in scan.finding.
func (w *sarifWriter) membersMessage(records []int, use analysis.CandidateUse) string {
	typ := analysis.PrimaryType(&use, w.r.Findings[w.representative(records)])
	if label := w.ix.types[typ]; label != "" {
		typ = label
	}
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
	for o := analysis.OutcomeConfirmed; o <= analysis.OutcomeNotApplicable; o++ {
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
	place := use.Sink.Span.File
	if use.Sink.Span.StartLine > 0 {
		place += fmt.Sprintf(":%d", use.Sink.Span.StartLine)
	}
	if place == "" {
		place = w.entryLabel(use.EntryID)
	}
	return fmt.Sprintf("%s at %s: %s from %s: %s.", typ, place, plural(len(records), "record"), pluralEntries(len(entries)), strings.Join(parts, "; "))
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
	if w.h == nil {
		return
	}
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
			if pr != nil && page.Owner == home.ID && page.Operation.File == pr.File && page.Operation.StartByte == pr.StartByte && page.Operation.EndByte == pr.EndByte {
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
	if pr.problem != nil && len(pr.problem.Groups) > 0 {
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

// sarifKey is one earlier partial fingerprint.
type sarifKey struct{ name, value string }

// oldResults is the results an earlier export gave: one for each record
// outside a saved fold, standing for its fold's members, with its key.
type oldResults struct {
	of      []int // record -> its earlier result, -1 for none
	members [][]int
	keys    []sarifKey
}

func oldSARIFResults(r *analysis.AnalysisReport, useOf []int) oldResults {
	old := oldResults{of: make([]int, len(useOf))}
	reps := map[string]int{}
	for i := range useOf {
		old.of[i] = -1
		f := r.Findings[i]
		if f.GroupedInto != "" {
			continue
		}
		if _, seen := reps[f.ID]; !seen {
			reps[f.ID] = len(old.members)
		}
		old.of[i] = len(old.members)
		old.members = append(old.members, []int{i})
		u := r.Uses[useOf[i]]
		var key sarifKey
		if v := outboundObservationFingerprint(u, f.Status); v != "" {
			key = sarifKey{sarifOutboundKey, v}
		}
		if len(f.GroupedUseIDs) > 0 && u.Kind != "outbound_http_candidate" {
			key = sarifKey{sarifSinkGroupKey, sinkGroupFingerprint(u)}
		}
		old.keys = append(old.keys, key)
	}
	for i := range useOf {
		if into := r.Findings[i].GroupedInto; into != "" {
			if o, ok := reps[into]; ok {
				old.of[i] = o
				old.members[o] = append(old.members[o], i)
			}
		}
	}
	for o := range old.members {
		slices.Sort(old.members[o])
	}
	return old
}

// keptOldKeys returns, for each result, the earlier key it keeps: its
// members are exactly those of one earlier result, that result had a key,
// and no other result would keep the same value.
func (w *sarifWriter) keptOldKeys(problems []sarifProblem) []sarifKey {
	keep := make([]sarifKey, len(problems))
	count := map[sarifKey]int{}
	for n, pr := range problems {
		o := w.old.of[pr.records[0]]
		if o < 0 || w.old.keys[o].value == "" || !slices.Equal(w.old.members[o], pr.records) {
			continue
		}
		keep[n] = w.old.keys[o]
		count[keep[n]]++
	}
	for n := range keep {
		if count[keep[n]] > 1 {
			keep[n] = sarifKey{}
		}
	}
	return keep
}

// fingerprints writes the problem key, an earlier key kept one to one, and
// otherwise the earlier keys of the members under scan.previousFingerprints.
func (w *sarifWriter) fingerprints(result, props map[string]any, pr *sarifProblem, n int) {
	keys := map[string]string{}
	if pr.problem != nil && pr.problem.Key != "" {
		keys[sarifProblemKey] = pr.problem.Key
	}
	if k := w.keep[n]; k.value != "" {
		keys[k.name] = k.value
	} else {
		previous := map[string][]string{}
		for _, m := range pr.records {
			if o := w.old.of[m]; o >= 0 && w.old.keys[o].value != "" && !slices.Contains(previous[w.old.keys[o].name], w.old.keys[o].value) {
				previous[w.old.keys[o].name] = append(previous[w.old.keys[o].name], w.old.keys[o].value)
			}
		}
		for _, values := range previous {
			slices.Sort(values)
		}
		if len(previous) > 0 {
			props["scan.previousFingerprints"] = previous
		}
	}
	if len(keys) > 0 {
		result["partialFingerprints"] = keys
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
func resultKind(f analysis.Finding) (string, string) {
	if f.Status == "not_applicable" {
		return "notApplicable", "none"
	}
	switch f.RecordType {
	case "finding":
		return "fail", "warning"
	case "protection":
		return "pass", "none"
	default:
		return "review", "note"
	}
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
