package codescan

import (
	"cmp"
	"errors"
	"io"
	"slices"
)

// Comparison accounts for every original and candidate regardless of selection.
type Comparison struct {
	Schema           string                `json:"schema"`
	Kind             string                `json:"kind"`
	Algorithm        string                `json:"algorithm"`
	ComparisonID     string                `json:"comparison_id"`
	Before           Pins                  `json:"before"`
	After            Pins                  `json:"after"`
	Rows             []ComparisonRow       `json:"rows"`
	Candidates       []ComparisonCandidate `json:"candidates"`
	New              []NewObservation      `json:"new"`
	Regressions      []string              `json:"regressions"`
	Investigations   []Investigation       `json:"investigations"`
	Holds            []Hold                `json:"holds"`
	CoverageChanges  []CoverageChange      `json:"coverage_changes"`
	WholeCounts      ComparisonCounts      `json:"whole_counts"`
	SelectedCounts   ComparisonCounts      `json:"selected_counts"`
	BaselineState    string                `json:"baseline_state"`
	EvaluationOnly   bool                  `json:"evaluation_only"`
	MeasuredCoverage bool                  `json:"measured_coverage"`
	BeforeCarry      []CarryResult         `json:"before_carry_forward"`
	AfterCarry       []CarryResult         `json:"after_carry_forward"`
	diagnostic       bool
}

// ComparisonRow preserves the original work reference alongside its observed successors.
type ComparisonRow struct {
	WorkID          string      `json:"work_id"`
	Relation        string      `json:"relation"`
	CandidateIDs    []string    `json:"candidate_ids"`
	Evidence        EvidenceRef `json:"evidence"`
	CoverageChanges []Hold      `json:"coverage_changes"`
	Outcome         string      `json:"outcome"`
	Reasons         []string    `json:"reasons"`
	NextAction      string      `json:"next_action"`
	Successors      []Successor `json:"successors"`
	Selected        bool        `json:"selected"`
}

// EvidenceRef joins a receipt row to its original native evidence.
type EvidenceRef struct {
	FindingID           string   `json:"finding_id"`
	UseID               string   `json:"use_id"`
	EntryID             string   `json:"entry_id"`
	InvocationContextID string   `json:"invocation_context_id"`
	DispatchBindingID   string   `json:"dispatch_binding_id"`
	CallerID            string   `json:"caller_id"`
	OperandRoles        []string `json:"operand_roles"`
}

// Successor reports one candidate relationship and its evidence outcome.
type Successor struct {
	FindingID string   `json:"finding_id"`
	Basis     string   `json:"basis"`
	Outcome   string   `json:"outcome"`
	Reasons   []string `json:"reasons"`
}

// ComparisonCandidate keeps each candidate and all of its reverse links.
type ComparisonCandidate struct {
	FindingID    string        `json:"finding_id"`
	Evidence     EvidenceRef   `json:"evidence"`
	Status       string        `json:"status"`
	Action       string        `json:"action"`
	ReverseLinks []ReverseLink `json:"reverse_links"`
}

// ReverseLink identifies an original with evidence pointing to this candidate.
type ReverseLink struct {
	WorkID string `json:"work_id"`
	Basis  string `json:"basis"`
}

// NewObservation records inventory without an established original relationship.
type NewObservation struct {
	FindingID      string `json:"finding_id"`
	Classification string `json:"classification"`
	Action         string `json:"action"`
	Status         string `json:"status"`
}

// Investigation retains a Review finding separately from confirmed repair work.
type Investigation struct {
	Side      string  `json:"side"`
	WorkID    *string `json:"work_id"`
	FindingID string  `json:"finding_id"`
}

// ComparisonCounts summarizes work outcomes and candidate inventory.
type ComparisonCounts struct {
	Originals         int `json:"originals"`
	Candidates        int `json:"candidates"`
	New               int `json:"new"`
	ActionableNew     int `json:"actionable_new"`
	Regressions       int `json:"regressions"`
	Open              int `json:"open"`
	Held              int `json:"held"`
	CandidateResolved int `json:"candidate_resolved"`
	Unchanged         int `json:"unchanged"`
	Investigations    int `json:"investigations"`
}

// RunComparison validates and encodes the complete receipt before writing it.
func RunComparison(path string, out io.Writer) (int, error) {
	b := new(budget)
	req, err := readComparisonRequest(path, b)
	if err != nil {
		return 1, err
	}
	result, err := compare(req, b)
	if err != nil {
		return 1, err
	}
	raw, err := result.MarshalJSON()
	if err != nil {
		return 1, err
	}
	raw = append(raw, '\n')
	n, err := out.Write(raw)
	if err != nil || n != len(raw) {
		return 1, errors.New("cannot write comparison response")
	}
	if len(result.Holds) > 0 {
		return 2, nil
	}
	return 0, nil
}

// MarshalJSON preserves the diagnostic-only shape on an unbound comparison.
func (r Comparison) MarshalJSON() ([]byte, error) {
	return encodeComparison(r, maxResponse)
}

func encodeComparison(r Comparison, limit int) ([]byte, error) {
	// RunComparison adds the final LF after the payload fits its reserved space.
	b := &responseBuffer{limit: limit - 1}
	if r.diagnostic {
		encodeComparisonDiagnostic(b, r)
	} else {
		encodeComputedComparison(b, r)
	}
	if b.err != nil {
		return nil, errors.New("size_limit: comparison response exceeds limit")
	}
	return b.body.Bytes(), nil
}

func encodeComparisonDiagnostic(b *responseBuffer, r Comparison) {
	b.add(`{"algorithm":`)
	b.value(r.Algorithm)
	b.add(`,"holds":`)
	responseRows(b, r.Holds)
	b.add(`,"kind":`)
	b.value(r.Kind)
	b.add(`,"schema":`)
	b.value(r.Schema)
	b.add("}")
}

// Emit keys in byte order and write each inventory record within the response cap.
func encodeComputedComparison(b *responseBuffer, r Comparison) {
	b.add(`{"after":`)
	b.value(r.After)
	b.add(`,"after_carry_forward":`)
	responseRows(b, r.AfterCarry)
	b.add(`,"algorithm":`)
	b.value(r.Algorithm)
	b.add(`,"baseline_state":`)
	b.value(r.BaselineState)
	b.add(`,"before":`)
	b.value(r.Before)
	b.add(`,"before_carry_forward":`)
	responseRows(b, r.BeforeCarry)
	b.add(`,"candidates":`)
	comparisonArray(b, r.Candidates, encodeComparisonCandidate)
	b.add(`,"comparison_id":`)
	b.value(r.ComparisonID)
	b.add(`,"coverage_changes":`)
	responseRows(b, r.CoverageChanges)
	b.add(`,"evaluation_only":`)
	b.value(r.EvaluationOnly)
	b.add(`,"holds":`)
	responseRows(b, r.Holds)
	b.add(`,"investigations":`)
	responseRows(b, r.Investigations)
	b.add(`,"kind":`)
	b.value(r.Kind)
	b.add(`,"measured_coverage":`)
	b.value(r.MeasuredCoverage)
	b.add(`,"new":`)
	responseRows(b, r.New)
	b.add(`,"regressions":`)
	responseRows(b, r.Regressions)
	b.add(`,"rows":`)
	comparisonArray(b, r.Rows, encodeComparisonRow)
	b.add(`,"schema":`)
	b.value(r.Schema)
	b.add(`,"selected_counts":`)
	b.value(r.SelectedCounts)
	b.add(`,"whole_counts":`)
	b.value(r.WholeCounts)
	b.add("}")
}

func comparisonArray[T any](b *responseBuffer, rows []T, encode func(*responseBuffer, T)) {
	b.add("[")
	for n, row := range rows {
		if b.err != nil {
			break
		}
		if n != 0 {
			b.add(",")
		}
		encode(b, row)
	}
	b.add("]")
}

func encodeComparisonCandidate(b *responseBuffer, r ComparisonCandidate) {
	b.add(`{"action":`)
	b.value(r.Action)
	b.add(`,"evidence":`)
	b.value(r.Evidence)
	b.add(`,"finding_id":`)
	b.value(r.FindingID)
	b.add(`,"reverse_links":`)
	responseRows(b, r.ReverseLinks)
	b.add(`,"status":`)
	b.value(r.Status)
	b.add("}")
}

func encodeComparisonRow(b *responseBuffer, r ComparisonRow) {
	b.add(`{"candidate_ids":`)
	responseRows(b, r.CandidateIDs)
	b.add(`,"coverage_changes":`)
	responseRows(b, r.CoverageChanges)
	b.add(`,"evidence":`)
	b.value(r.Evidence)
	b.add(`,"next_action":`)
	b.value(r.NextAction)
	b.add(`,"outcome":`)
	b.value(r.Outcome)
	b.add(`,"reasons":`)
	responseRows(b, r.Reasons)
	b.add(`,"relation":`)
	b.value(r.Relation)
	b.add(`,"selected":`)
	b.value(r.Selected)
	b.add(`,"successors":`)
	responseRows(b, r.Successors)
	b.add(`,"work_id":`)
	b.value(r.WorkID)
	b.add("}")
}

func bindingDiagnostic(holds ...Hold) Comparison {
	return Comparison{Schema: ComparisonSchema, Kind: "comparison", Algorithm: comparisonAlgorithm,
		Holds: orderedCoverageHolds(holds), diagnostic: true}
}

func evidenceRef(item Item) EvidenceRef {
	return EvidenceRef{
		FindingID: item.FindingID, UseID: item.UseID, EntryID: item.EntryID, InvocationContextID: item.InvocationContextID,
		DispatchBindingID: item.DispatchBindingID, CallerID: item.CallerID, OperandRoles: item.Claim.OperandRoles,
	}
}

func reconcile(req RequestPair, before, after boundCapture, b *budget) (Comparison, error) {
	facts := newFactPool()
	leftFacts := newIdentityBuilder(before.index, b, facts)
	rightFacts := newIdentityBuilder(after.index, b, facts)
	left, err := buildIdentities(before, leftFacts)
	if err != nil {
		return Comparison{}, err
	}
	right, err := buildIdentities(after, rightFacts)
	if err != nil {
		return Comparison{}, err
	}
	slices.SortFunc(left, func(a, b identity) int { return cmp.Compare(a.item.WorkID, b.item.WorkID) })
	slices.SortFunc(right, func(a, b identity) int { return cmp.Compare(a.item.FindingID, b.item.FindingID) })
	selected, err := selectWork(req.WorkIDs, left)
	if err != nil {
		return Comparison{}, err
	}
	g, err := relate(left, right, b, framedDigest)
	if err != nil {
		return Comparison{}, err
	}
	proposals, review := sortedRelationships(req)
	if err := applyRelationships(&g, left, right, before.pin, after.pin, proposals, review, b); err != nil {
		return Comparison{}, err
	}
	g.ordered(left, right)
	c, err := compareCoverageWithFacts(before, after, b, leftFacts, rightFacts)
	if err != nil {
		return Comparison{}, err
	}
	result := Comparison{
		Schema: ComparisonSchema, Kind: "comparison", Algorithm: comparisonAlgorithm, Before: before.pin, After: after.pin,
		ComparisonID: comparisonID(req, before, after, proposals, review), CoverageChanges: c.changes,
		EvaluationOnly: c.sameTree && c.evaluatorChanged, MeasuredCoverage: c.measured,
		BeforeCarry: before.carry, AfterCarry: after.carry,
	}
	result.Holds = append(append(append([]Hold{}, c.holds...), before.holds...), after.holds...)
	return completeInventory(result, left, right, g, c, selected, b)
}

func completeInventory(result Comparison, before, after []identity, g matchGraph, c coverageComparison, selected map[string]bool, b *budget) (Comparison, error) {
	result.Rows = make([]ComparisonRow, 0, len(before))
	result.Candidates = make([]ComparisonCandidate, 0, len(after))
	result.New, result.Regressions, result.Investigations = []NewObservation{}, []string{}, []Investigation{}
	result.BaselineState = "has_baseline_findings"
	if len(before) == 0 {
		result.BaselineState = "no_baseline_findings"
	}
	for n, a := range before {
		row, holds, err := compareRow(n, before, after, g, c, selected == nil || selected[a.item.WorkID], b)
		if err != nil {
			return Comparison{}, err
		}
		result.Rows = append(result.Rows, row)
		result.Holds = append(result.Holds, holds...)
		if c.sameTree && slices.ContainsFunc(holds, func(h Hold) bool {
			return oneOf(h.Reason, "component_changed", "judgment_policy_changed")
		}) {
			result.EvaluationOnly = true
		}
		result.WholeCounts.add(row)
		if row.Selected {
			result.SelectedCounts.add(row)
		}
		if row.Outcome == "regressed" {
			result.Regressions = append(result.Regressions, row.WorkID)
		}
		if a.item.Action == "investigate" {
			result.addInvestigation("before", &row.WorkID, a.item.FindingID, row.Selected)
		}
	}
	for n, z := range after {
		candidate, isSelected := compareCandidate(n, z.item, before, g, selected)
		result.Candidates = append(result.Candidates, candidate)
		result.WholeCounts.Candidates++
		if isSelected {
			result.SelectedCounts.Candidates++
		}
		if len(candidate.ReverseLinks) == 0 {
			class := "newly_observed"
			if !z.complete {
				class = "unclassified"
			}
			result.New = append(result.New, NewObservation{z.item.FindingID, class, z.item.Action, z.item.Status})
			result.WholeCounts.New++
			if z.item.Action == "repair" {
				result.WholeCounts.ActionableNew++
			}
		}
		if z.item.Action == "investigate" {
			result.addInvestigation("after", nil, z.item.FindingID, isSelected)
		}
	}
	if selected == nil {
		result.SelectedCounts = result.WholeCounts
	}
	result.Holds = orderedCoverageHolds(result.Holds)
	return result, nil
}

func compareCandidate(n int, item Item, before []identity, g matchGraph, selected map[string]bool) (ComparisonCandidate, bool) {
	result := ComparisonCandidate{item.FindingID, evidenceRef(item), item.Status, item.Action, make([]ReverseLink, 0, len(g.right[n]))}
	isSelected := selected == nil
	for _, edge := range g.right[n] {
		key := before[edge.left].item.WorkID
		if selected[key] {
			isSelected = true
		}
		result.ReverseLinks = append(result.ReverseLinks, ReverseLink{key, g.pairs[edge]})
	}
	return result, isSelected
}

func (r *Comparison) addInvestigation(side string, workID *string, finding string, selected bool) {
	r.Investigations = append(r.Investigations, Investigation{side, workID, finding})
	r.WholeCounts.Investigations++
	if selected {
		r.SelectedCounts.Investigations++
	}
}

func (c *ComparisonCounts) add(row ComparisonRow) {
	c.Originals++
	switch row.Outcome {
	case "regressed":
		c.Regressions++
	case "open":
		c.Open++
	case "held":
		c.Held++
	case "candidate_resolved":
		c.CandidateResolved++
	case "unchanged":
		c.Unchanged++
	}
}
