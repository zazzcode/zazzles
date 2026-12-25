package analysis

import (
	"errors"
	"maps"
	"reflect"
	"slices"

	"github.com/zazzcode/zazzles/scan/internal/lang"
)

// RunnerCoverage distinguishes selected Java handlers, syntax and inventory cuts.
func RunnerCoverage(scope AppliedRunScope, entries []EntryPoint) []Observation {
	languages := map[lang.Language]bool{}
	for _, cut := range scope.Exclusions {
		if cut.Stage == "runner" && cut.Reason == "runner_unsupported" && cut.Path != nil {
			language, _ := lang.Detect(*cut.Path)
			languages[language] = true
		}
	}
	var events []Observation
	for _, language := range []lang.Language{lang.Go, lang.Java} {
		if languages[language] {
			events = append(events, Observation{Surface: string(language), State: "unsupported"})
		}
	}
	if slices.Contains(scope.Runners, "java") {
		state := "syntax_only"
		if slices.ContainsFunc(entries, func(e EntryPoint) bool { return e.Location.Kind == "java_http_mapping" }) {
			state = "partial"
		}
		events = append(events, Observation{Surface: "java", State: state})
	}
	return events
}

// ValidateCoverage checks the recorded row states and binds all reproducible
// dimensions, memberships and counts to the saved findings and input scope.
func ValidateCoverage(coverage *Coverage, r *AnalysisReport, scope AppliedRunScope, claims []RunClaim) error {
	if coverage == nil || coverage.Events == nil || coverage.Rows == nil || coverage.Counts.FindingsByStatus == nil {
		return errors.New("coverage events, rows or counts missing")
	}
	events, err := validateCoverageEvents(coverage.Events, r, scope)
	if err != nil {
		return err
	}
	expected, err := buildCoverage(r, events, coverageReferenceCount(coverage))
	if err != nil {
		return err
	}
	expected.Counts.BlockedClaims = CountBlockedRunClaims(claims)
	if !reflect.DeepEqual(expected.Events, coverage.Events) || !reflect.DeepEqual(expected.Rows, coverage.Rows) {
		return errors.New("coverage rows disagree with recorded observations and saved evidence")
	}
	if !sameCoverageCounts(expected.Counts, coverage.Counts) {
		return errors.New("coverage counts disagree with saved evidence")
	}
	return nil
}

func validateCoverageEvents(recorded []CoverageEvent, r *AnalysisReport, scope AppliedRunScope) ([]Observation, error) {
	catalog := newCoverageCatalog(r)
	requiredUnsupported := map[string]string{}
	for _, event := range RunnerCoverage(scope, r.Entries) {
		requiredUnsupported[event.Surface] = event.State
	}
	requiredExcluded := map[string]bool{}
	for _, cut := range scope.Exclusions {
		if cut.Stage == "entry_selection" && cut.EntryID != nil {
			requiredExcluded[*cut.EntryID] = true
		}
	}
	declared := map[string]bool{}
	for _, id := range scope.CheckIDs {
		declared[id] = true
	}
	matched, coreKeys, err := coverageMatches(r, catalog)
	if err != nil {
		return nil, err
	}
	observedChecks, unmatchedChecks := map[string]bool{}, map[string]bool{}
	events := make([]Observation, 0, len(recorded))
	seenExcluded := map[string]bool{}
	operationEvidence := indexCoverageOperationEvidence(r, catalog)
	logging, err := validateLoggingMatches(r, scope, catalog)
	if err != nil {
		return nil, err
	}
	completedChecks := map[string]bool{}
	for _, event := range recorded {
		if event.CheckID != nil && (*event.CheckID == "" || !declared[*event.CheckID]) ||
			event.State == "completed" && event.CheckID == nil {
			return nil, errors.New("coverage event check lacks a recorded declaration")
		}
		if event.State == "completed" {
			completedChecks[*event.CheckID] = true
		}
	}
	pythonOutcomes := indexCoveragePythonOutcomes(r, catalog, completedChecks, true)
	outcomes := map[coverageKey]bool{}
	for i, wire := range recorded {
		if i > 0 && compareCoverageEvents(recorded[i-1], wire) >= 0 {
			return nil, errors.New("coverage events must be ordered and distinct")
		}
		o := Observation{wire.Surface, inputString(wire.EntryID), inputString(wire.InvocationContextID), inputString(wire.CheckID), wire.State}
		key := coverageKey{surface: o.Surface, entry: o.EntryID, context: o.InvocationContextID, check: o.CheckID}
		switch o.State {
		case "unsupported", "syntax_only", "partial":
			if o.EntryID != "" || o.InvocationContextID != "" || o.CheckID != "" || requiredUnsupported[o.Surface] != o.State {
				return nil, errors.New("unsupported surface disagrees with the input inventory")
			}
			delete(requiredUnsupported, o.Surface)
		case "selector_unmatched":
			if o.EntryID != "" || o.InvocationContextID != "" || o.CheckID == "" || !KnownEntryKind(o.Surface) || unmatchedChecks[o.CheckID] {
				return nil, errors.New("unmatched check event has invalid selector dimensions")
			}
			unmatchedChecks[o.CheckID] = true
		case "context_observed":
			_, selected := catalog.entries[o.EntryID]
			switch {
			case selected:
				if !coreKeys[key] {
					return nil, errors.New("coverage context event lacks a saved caller or check match")
				}
				delete(coreKeys, key)
			case requiredExcluded[o.EntryID] && (KnownEntryKind(o.Surface) || o.Surface == "unknown") &&
				(o.InvocationContextID == "" || SafeInputLabel(o.InvocationContextID, 256)):
				seenExcluded[o.EntryID] = true
			default:
				return nil, errors.New("coverage context event lacks a recorded entry")
			}
			if o.CheckID != "" {
				observedChecks[o.CheckID] = true
			}
		case "operation_unresolved", "completed", "failed":
			if !matched[key] || outcomes[key] {
				return nil, errors.New("coverage check outcomes conflict or lack a recorded caller")
			}
			potential, precise := operationEvidence.forCaller(key, catalog)
			if o.State == "operation_unresolved" && !precise ||
				o.State == "completed" && (potential || catalog.bindingFor(key).Resolution != "resolved" ||
					pythonOutcomes[key].seen && !pythonOutcomes[key].complete ||
					scope.isLoggingCheck(o.CheckID) && !logging[key]) {
				return nil, errors.New("coverage check outcome contradicts saved operation evidence")
			}
			outcomes[key] = true
		default:
			return nil, errors.New("invalid coverage event state")
		}
		events = append(events, o)
	}
	for id := range declared {
		if observedChecks[id] == unmatchedChecks[id] {
			return nil, errors.New("coverage must record each declared check with its caller or one unmatched event")
		}
	}
	if len(coreKeys) != 0 || len(requiredUnsupported) != 0 || len(seenExcluded) != len(requiredExcluded) {
		return nil, errors.New("coverage events omit known callers or excluded or unsupported surfaces")
	}
	return events, nil
}

// SelectCoverageObservations keeps negative runner events only where the final
// report can independently associate their typed gap with one exact caller.
func SelectCoverageObservations(r *AnalysisReport, events []Observation) []Observation {
	catalog := newCoverageCatalog(r)
	evidence := indexCoverageOperationEvidence(r, catalog)
	completed := map[string]bool{}
	for _, event := range events {
		if event.State == "completed" && event.CheckID != "" {
			completed[event.CheckID] = true
		}
	}
	pythonOutcomes := indexCoveragePythonOutcomes(r, catalog, completed, true)
	logging := map[coverageKey]bool{}
	for _, m := range r.CheckMatches {
		if m.LoggingPrivacy != nil && m.LoggingPrivacy.Outcome != "" {
			key := catalog.entryKey(m.EntryID, m.InvocationContextID)
			key.check = m.CheckID
			logging[key] = true
		}
	}
	out := events[:0]
	for _, event := range events {
		switch event.State {
		case "operation_unresolved", "completed", "failed":
			key := coverageKey{surface: event.Surface, entry: event.EntryID, context: event.InvocationContextID, check: event.CheckID}
			potential, precise := evidence.forCaller(key, catalog)
			if _, picked := catalog.entries[key.entry]; !picked ||
				event.State == "operation_unresolved" && !precise || event.State == "completed" && (potential || !pythonOutcomes[key].complete && !logging[key]) {
				continue
			}
		}
		out = append(out, event)
	}
	return out
}

type coverageOperationEvidence struct {
	located           map[Span]int
	origins           map[string]Span
	unlocated         bool
	unmatchedLocation bool
}

func indexCoverageOperationEvidence(r *AnalysisReport, catalog coverageCatalog) coverageOperationEvidence {
	evidence := coverageOperationEvidence{located: map[Span]int{}, origins: map[string]Span{}}
	for _, gap := range r.Gaps {
		switch gap.Kind {
		case "check_context_unresolved", "check_operation_missing", "python_check_unresolved":
			if gap.At.File == "" {
				evidence.unlocated = true
			} else {
				evidence.located[gap.At] = 0
			}
		}
	}
	for _, reg := range r.Registrations {
		evidence.origins[reg.ID] = reg.Origin.Span
	}
	for _, m := range r.CheckMatches {
		key := catalog.entryKey(m.EntryID, m.InvocationContextID)
		for _, at := range evidence.locations(key, catalog) {
			if n, ok := evidence.located[at]; ok {
				evidence.located[at] = n + 1
			}
		}
	}
	// Gaps from a filtered caller may legitimately have no saved location join.
	// They cannot positively locate an event or certify any remaining check.
	for _, n := range evidence.located {
		if n == 0 {
			evidence.unmatchedLocation = true
			break
		}
	}
	return evidence
}

func (e coverageOperationEvidence) locations(key coverageKey, c coverageCatalog) []Span {
	entry := c.entries[key.entry].Location.Span
	origin := e.origins[c.bindingFor(key).RegistrationID]
	if entry == origin {
		return []Span{entry}
	}
	return []Span{entry, origin}
}

func (e coverageOperationEvidence) forCaller(key coverageKey, c coverageCatalog) (potential, precise bool) {
	if _, selected := c.entries[key.entry]; !selected {
		return e.unlocated || e.unmatchedLocation, false
	}
	potential = e.unlocated || e.unmatchedLocation
	for _, at := range e.locations(key, c) {
		n, ok := e.located[at]
		potential = potential || ok
		precise = precise || n == 1
	}
	return potential, precise
}

func coverageReferenceCount(c *Coverage) int {
	total := len(c.Events) + len(c.Rows)
	for _, row := range c.Rows {
		total += len(row.UseIDs) + len(row.GapRefs)
	}
	return min(total, savedMaxReferences)
}

func coverageMatches(r *AnalysisReport, catalog coverageCatalog) (map[coverageKey]bool, map[coverageKey]bool, error) {
	matched, expected := map[coverageKey]bool{}, map[coverageKey]bool{}
	useCounts := map[coverageKey]int{}
	for _, use := range r.Uses {
		key, _ := catalog.useKey(use)
		if key.check != "" {
			useCounts[key]++
		}
	}
	withContext := map[string]bool{}
	for _, c := range r.InvocationContexts {
		expected[catalog.entryKey(c.EntryID, c.ID)] = true
		withContext[c.EntryID] = true
	}
	for _, e := range r.Entries {
		if !withContext[e.ID] {
			expected[catalog.entryKey(e.ID, "")] = true
		}
	}
	for _, match := range r.CheckMatches {
		if SafeInputLabel(match.CheckID, 128) {
			key := catalog.entryKey(match.EntryID, match.InvocationContextID)
			key.check = match.CheckID
			context, known := catalog.contexts[key.context]
			count := useCounts[key]
			if match.LoggingPrivacy != nil && match.LoggingPrivacy.UseID != "" {
				count++
			}
			if !known || context.EntryID != key.entry || matched[key] || match.UseCount != count {
				return nil, nil, errors.New("check match contradicts its caller or counted uses")
			}
			matched[key], expected[key] = true, true
		}
	}
	return matched, expected, nil
}

func sameCoverageCounts(a, b CoverageCounts) bool {
	if !maps.Equal(a.FindingsByStatus, b.FindingsByStatus) {
		return false
	}
	a.FindingsByStatus, b.FindingsByStatus = nil, nil
	return reflect.DeepEqual(a, b)
}

func CountBlockedRunClaims(claims []RunClaim) int {
	count := 0
	for _, claim := range claims {
		if len(claim.Blockers) != 0 {
			count++
		}
	}
	return count
}
