package analysis

import (
	"cmp"
	"crypto/sha256"
	"errors"
	"fmt"
	"slices"
)

type Coverage struct {
	Events []CoverageEvent `json:"events"`
	Rows   []CoverageRow   `json:"rows"`
	Counts CoverageCounts  `json:"counts"`
}

// CoverageEvent is a recorded inventory or check event, separate from its row projection.
type CoverageEvent struct {
	Surface             string  `json:"surface"`
	EntryID             *string `json:"entry_id"`
	InvocationContextID *string `json:"invocation_context_id"`
	CheckID             *string `json:"check_id"`
	State               string  `json:"state"`
}

type CoverageRow struct {
	ID                  string               `json:"id"`
	Surface             string               `json:"surface"`
	EntryID             *string              `json:"entry_id"`
	InvocationContextID *string              `json:"invocation_context_id"`
	CheckID             *string              `json:"check_id"`
	ComponentID         *string              `json:"component_id"`
	SelectorRef         *CoverageSelectorRef `json:"selector_ref"`
	State               string               `json:"state"`
	Complete            bool                 `json:"complete"`
	UseIDs              []string             `json:"use_ids"`
	Reasons             []string             `json:"reasons"`
	GapRefs             []CoverageGapRef     `json:"gap_refs"`
}

type CoverageSelectorRef struct {
	Kind string `json:"kind"`
	ID   string `json:"id"`
}

type CoverageGapRef struct {
	Ledger            string  `json:"ledger"`
	UseID             *string `json:"use_id"`
	DispatchBindingID *string `json:"dispatch_binding_id"`
	Index             int     `json:"index"`
}

type CoverageCounts struct {
	Rows                 int            `json:"rows"`
	SelectedEntries      int            `json:"selected_entries"`
	ContextualUses       int            `json:"contextual_uses"`
	FindingsByStatus     map[string]int `json:"findings_by_status"`
	Representatives      int            `json:"representatives"`
	FoldedMembers        int            `json:"folded_members"`
	PracticeObservations int            `json:"practice_observations"`
	ReportGaps           int            `json:"report_gaps"`
	UsesWithGaps         int            `json:"uses_with_gaps"`
	BlockedClaims        int            `json:"blocked_claims"`
}

// Observation records a check attempt or inventory decision at its known scope.
// Completion is affirmative; a match or a counted use does not imply it.
type Observation struct {
	Surface, EntryID, InvocationContextID, CheckID string
	State                                          string
}

type coverageKey struct {
	surface, entry, context, check, component, selector string
}

type coverageEvidence struct {
	loggingObserved bool
	useIDs          []string
	gapRefs         []CoverageGapRef
	dispatches      []DispatchBinding
	reasons         []string
	state           string
}

type coverageCatalog struct {
	entries  map[string]EntryPoint
	bindings map[string]DispatchBinding
	contexts map[string]InvocationContext
}

func newCoverageCatalog(r *AnalysisReport) coverageCatalog {
	c := coverageCatalog{map[string]EntryPoint{}, map[string]DispatchBinding{}, map[string]InvocationContext{}}
	for _, entry := range r.Entries {
		c.entries[entry.ID] = entry
	}
	for _, binding := range r.DispatchBindings {
		c.bindings[binding.ID] = binding
	}
	for _, context := range r.InvocationContexts {
		c.contexts[context.ID] = context
	}
	return c
}

func (c coverageCatalog) entryKey(entry, context string) coverageKey {
	surface := c.entries[entry].Kind
	if !KnownEntryKind(surface) {
		surface = "unknown"
	}
	return coverageKey{surface: surface, entry: entry, context: context}
}

func (c coverageCatalog) useKey(u CandidateUse) (coverageKey, string) {
	key := c.entryKey(u.EntryID, u.InvocationContextID)
	reason := ""
	if u.Check != nil && SafeInputLabel(u.Check.ID, 128) {
		key.check = u.Check.ID
	} else {
		if u.Check != nil {
			reason = "check_id_redacted"
		}
		if u.Components != nil && SafeInputLabel(u.Components.Pack.ID, 256) {
			key.component = u.Components.Pack.ID
		}
	}
	return key, reason
}

func (c coverageCatalog) bindingFor(key coverageKey) DispatchBinding {
	return c.bindings[c.contexts[key.context].DispatchBindingID]
}

// BuildCoverage assembles recorded observations and saved finding evidence.
func BuildCoverage(r *AnalysisReport, events []Observation) (Coverage, error) {
	return buildCoverage(r, events, savedMaxReferences)
}

func buildCoverage(r *AnalysisReport, events []Observation, limit int) (Coverage, error) {
	catalog := newCoverageCatalog(r)
	data := make(map[coverageKey]*coverageEvidence)
	ensure := func(key coverageKey) *coverageEvidence {
		if data[key] == nil {
			data[key] = &coverageEvidence{useIDs: []string{}, gapRefs: []CoverageGapRef{}, reasons: []string{}}
		}
		return data[key]
	}
	withContext := make(map[string]bool, len(r.Entries))
	for _, context := range r.InvocationContexts {
		key := catalog.entryKey(context.EntryID, context.ID)
		ensure(key)
		withContext[context.EntryID] = true
	}
	for _, entry := range r.Entries {
		if !withContext[entry.ID] {
			ensure(catalog.entryKey(entry.ID, ""))
		}
	}
	for _, binding := range r.DispatchBindings {
		if binding.Resolution == "unresolved" || binding.Resolution == "partial" {
			key := catalog.entryKey(binding.EntryID, "")
			addCoverageDispatchGap(ensure(key), binding)
		}
	}
	for _, m := range r.CheckMatches {
		if SafeInputLabel(m.CheckID, 128) {
			key := catalog.entryKey(m.EntryID, m.InvocationContextID)
			key.check = m.CheckID
			row := ensure(key)
			if proof := m.LoggingPrivacy; proof != nil && proof.Outcome != "" {
				row.loggingObserved = true
				if proof.UseID != "" {
					row.useIDs = append(row.useIDs, proof.UseID)
				}
			}
		}
	}
	recorded := make([]CoverageEvent, 0, len(events))
	for _, event := range events {
		if event.CheckID != "" && !SafeInputLabel(event.CheckID, 128) {
			continue
		}
		if event.State == "" {
			event.State = "context_observed"
		}
		if !KnownEntryKind(event.Surface) && event.State != "unsupported" && event.State != "syntax_only" && event.State != "partial" {
			event.Surface = "unknown"
		}
		recorded = append(recorded, CoverageEvent{Surface: event.Surface, EntryID: coverageString(event.EntryID),
			InvocationContextID: coverageString(event.InvocationContextID), CheckID: coverageString(event.CheckID), State: event.State})
		addCoverageObservation(catalog, ensure, event)
	}
	slices.SortFunc(recorded, compareCoverageEvents)
	recorded = slices.CompactFunc(recorded, func(a, b CoverageEvent) bool { return compareCoverageEvents(a, b) == 0 })
	for _, u := range r.Uses {
		key, reason := catalog.useKey(u)
		row := ensure(key)
		row.useIDs = append(row.useIDs, u.ID)
		if reason != "" {
			row.reasons = append(row.reasons, reason)
		}
		for i := range u.Gaps {
			id := u.ID
			row.gapRefs = append(row.gapRefs, CoverageGapRef{Ledger: "use", UseID: &id, Index: i})
		}
	}
	// Check projected row and reference cardinality before expanding shared
	// dispatch gaps into every referencing row.
	budget := limit - len(recorded) - len(data)
	for key, row := range data {
		if binding := catalog.bindingFor(key); binding.Resolution == "unresolved" || binding.Resolution == "partial" {
			addCoverageDispatchGap(row, binding)
		}
		budget -= len(row.useIDs) + len(row.gapRefs)
		for _, binding := range row.dispatches {
			budget -= len(binding.Gaps)
		}
		if budget < 0 {
			return Coverage{}, errors.New("coverage projection exceeds indexed rows or references")
		}
	}
	if budget < 0 {
		return Coverage{}, errors.New("coverage projection exceeds indexed rows or references")
	}
	result := Coverage{Events: recorded, Rows: make([]CoverageRow, 0, len(data)), Counts: ProjectCoverageCounts(r)}
	for key, evidence := range data {
		result.Rows = append(result.Rows, coverageRow(key, evidence))
	}
	slices.SortFunc(result.Rows, func(a, b CoverageRow) int {
		return compareCoverageKeys(rowCoverageKey(a), rowCoverageKey(b))
	})
	result.Counts.Rows = len(result.Rows)
	return result, nil
}

func addCoverageObservation(c coverageCatalog, ensure func(coverageKey) *coverageEvidence, o Observation) {
	key := coverageKey{surface: o.Surface, entry: o.EntryID, context: o.InvocationContextID, check: o.CheckID}
	switch {
	case o.State == "unsupported" || o.State == "syntax_only" || o.State == "partial":
		ensure(key).state = o.State
	case o.State == "selector_unmatched":
		key.selector = o.CheckID
		ensure(key).state = "unmatched"
	case o.EntryID != "":
		ev := ensure(key)
		switch _, selected := c.entries[o.EntryID]; {
		case !selected:
			ev.state = "excluded"
		case o.State == "operation_unresolved":
			ev.reasons = append(ev.reasons, "operation_unresolved")
		case o.State == "failed":
			ev.state = "failed"
		case o.State == "completed" && ev.state != "failed" && c.bindingFor(key).Resolution == "resolved":
			ev.state = "completed"
		}
	}
}

func addCoverageDispatchGap(e *coverageEvidence, binding DispatchBinding) {
	e.reasons = append(e.reasons, "dispatch_unresolved")
	e.dispatches = append(e.dispatches, binding)
}

func coverageRow(key coverageKey, e *coverageEvidence) CoverageRow {
	row := CoverageRow{ID: coverageRowID(key), Surface: key.surface, EntryID: coverageString(key.entry),
		InvocationContextID: coverageString(key.context), CheckID: coverageString(key.check), ComponentID: coverageString(key.component)}
	for _, binding := range e.dispatches {
		id := binding.ID
		for i := range binding.Gaps {
			e.gapRefs = append(e.gapRefs, CoverageGapRef{Ledger: "dispatch", DispatchBindingID: &id, Index: i})
		}
	}
	switch e.state {
	case "excluded":
		row.State = "excluded"
		e.reasons = append(e.reasons, "entry_excluded")
	case "partial":
		row.State = "unknown"
		e.reasons = append(e.reasons, "partial_analysis")
	case "syntax_only":
		row.State = "unsupported"
		e.reasons = append(e.reasons, "syntax_only")
	case "unsupported":
		row.State = "unsupported"
		e.reasons = append(e.reasons, "runner_unsupported")
	case "unmatched":
		row.State = "unknown"
		row.SelectorRef = &CoverageSelectorRef{Kind: "check", ID: key.selector}
		e.reasons = append(e.reasons, "selector_unmatched")
	case "failed":
		row.State = "failed"
		e.reasons = append(e.reasons, "check_failed")
	default:
		row.State = "unknown"
		row.Complete = e.state == "completed" && !slices.Contains(e.reasons, "dispatch_unresolved") && !slices.Contains(e.reasons, "operation_unresolved")
		if len(e.useIDs) != 0 || e.loggingObserved {
			row.State = "observed"
		} else if row.Complete {
			row.State = "checked_zero"
		}
		if !row.Complete && key.check != "" {
			e.reasons = append(e.reasons, "check_completion_unrecorded")
		} else if !row.Complete {
			e.reasons = append(e.reasons, "coverage_completion_unrecorded")
		}
		if key.component == "" && key.check == "" && len(e.useIDs) != 0 {
			e.reasons = append(e.reasons, "component_unrecorded")
		}
	}
	slices.Sort(e.reasons)
	slices.Sort(e.useIDs)
	slices.SortFunc(e.gapRefs, compareCoverageGaps)
	row.Reasons = slices.Compact(e.reasons)
	row.UseIDs = slices.Compact(e.useIDs)
	row.GapRefs = slices.CompactFunc(e.gapRefs, func(a, b CoverageGapRef) bool { return compareCoverageGaps(a, b) == 0 })
	return row
}

func coverageString(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func rowCoverageKey(row CoverageRow) coverageKey {
	key := coverageKey{row.Surface, inputString(row.EntryID), inputString(row.InvocationContextID), inputString(row.CheckID), inputString(row.ComponentID), ""}
	if row.SelectorRef != nil {
		key.selector = row.SelectorRef.ID
	}
	return key
}

func compareCoverageKeys(a, b coverageKey) int {
	return slices.Compare([]string{a.surface, a.entry, a.context, a.check, a.component, a.selector},
		[]string{b.surface, b.entry, b.context, b.check, b.component, b.selector})
}

func coverageRowID(key coverageKey) string {
	data, _ := RunCanonicalJSON([]string{key.surface, key.entry, key.context, key.check, key.component, key.selector})
	return fmt.Sprintf("row:%x", sha256.Sum256(data))
}

func compareCoverageEvents(a, b CoverageEvent) int {
	return slices.Compare([]string{a.Surface, inputString(a.EntryID), inputString(a.InvocationContextID), inputString(a.CheckID), a.State},
		[]string{b.Surface, inputString(b.EntryID), inputString(b.InvocationContextID), inputString(b.CheckID), b.State})
}

func compareCoverageGaps(a, b CoverageGapRef) int {
	if order := slices.Compare([]string{a.Ledger, inputString(a.UseID), inputString(a.DispatchBindingID)},
		[]string{b.Ledger, inputString(b.UseID), inputString(b.DispatchBindingID)}); order != 0 {
		return order
	}
	return cmp.Compare(a.Index, b.Index)
}

// ProjectCoverageCounts counts saved evidence without inventing historical observations.
func ProjectCoverageCounts(r *AnalysisReport) CoverageCounts {
	count := CoverageCounts{SelectedEntries: len(r.Entries), ContextualUses: len(r.Uses),
		FindingsByStatus: map[string]int{}, PracticeObservations: len(r.Practice), ReportGaps: len(r.Gaps)}
	for _, finding := range r.Findings {
		count.FindingsByStatus[finding.Status]++
		if finding.GroupedInto == "" {
			count.Representatives++
		} else {
			count.FoldedMembers++
		}
		if len(finding.BlockingEvidence) != 0 {
			count.BlockedClaims++
		}
	}
	for _, u := range r.Uses {
		if len(u.Gaps) != 0 {
			count.UsesWithGaps++
		}
	}
	return count
}
