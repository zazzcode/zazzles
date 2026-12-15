package codescan

import "slices"

func compareRow(n int, before, after []identity, g matchGraph, c coverageComparison, selected bool, b *budget) (ComparisonRow, []Hold, error) {
	original := before[n].item
	edges := g.left[n]
	row := ComparisonRow{
		WorkID: original.WorkID, Relation: g.relation(n, before, after), Evidence: evidenceRef(original), Selected: selected,
		CandidateIDs: make([]string, 0, len(edges)), Successors: make([]Successor, 0, len(edges)),
		CoverageChanges: []Hold{}, Reasons: []string{}, Outcome: "unchanged",
	}
	reasons := map[string]bool{}
	coverageReasons := map[Hold]bool{}
	if row.Relation == "missing" || row.Relation == "ambiguous" {
		for _, hold := range c.delta(original, nil) {
			coverageReasons[hold] = true
			reasons[hold.Reason] = true
		}
		row.Outcome = "held"
		if row.Relation == "missing" {
			reasons["claim_missing"] = true
		} else {
			reasons["relationship_ambiguous"] = true
		}
	}
	for _, edge := range edges {
		candidate := after[edge.right].item
		s := Successor{FindingID: candidate.FindingID, Basis: g.pairs[edge], Outcome: "held", Reasons: []string{"relationship_ambiguous"}}
		if row.Relation != "ambiguous" {
			delta := c.delta(original, &candidate)
			s.Outcome, s.Reasons = successorOutcome(original, candidate, delta)
			// Informational: the status changed although no cited file did.
			if g.unchanged[edge] && oneOf(s.Outcome, "candidate_resolved", "regressed") {
				s.Reasons = append(s.Reasons, "cited_source_unchanged")
			}
			for _, hold := range delta {
				coverageReasons[hold] = true
				s.Reasons = append(s.Reasons, hold.Reason)
			}
			s.Reasons = canonicalSet(s.Reasons)
		}
		if outcomeRank(s.Outcome) > outcomeRank(row.Outcome) {
			row.Outcome = s.Outcome
		}
		for _, reason := range s.Reasons {
			reasons[reason] = true
		}
		if err := b.add(len(s.Reasons)); err != nil {
			return ComparisonRow{}, nil, err
		}
		row.CandidateIDs = append(row.CandidateIDs, candidate.FindingID)
		row.Successors = append(row.Successors, s)
	}
	holds := make([]Hold, 0, len(coverageReasons)+2)
	for hold := range coverageReasons {
		row.CoverageChanges = append(row.CoverageChanges, hold)
		holds = append(holds, hold)
	}
	row.CoverageChanges = orderedCoverageHolds(row.CoverageChanges)
	for reason := range reasons {
		row.Reasons = append(row.Reasons, reason)
		if oneOf(reason, "claim_missing", "relationship_ambiguous", "review_disposition_required", "claim_newly_inapplicable", "claim_evidence_incomplete") {
			holds = append(holds, Hold{original.WorkID, reason})
		}
	}
	slices.Sort(row.Reasons)
	row.NextAction = nextComparisonAction(row.Outcome, row.Relation)
	return row, holds, nil
}

func successorOutcome(before, after Item, holds []Hold) (string, []string) {
	if after.Action == "repair" {
		if before.Action == "preserve" && len(holds) == 0 {
			return "regressed", []string{"protection_lost"}
		}
		return "open", []string{"actionable_successor"}
	}
	if before.Action == "investigate" || after.Action == "investigate" {
		return "held", []string{"review_disposition_required"}
	}
	if len(holds) != 0 {
		return "held", []string{}
	}
	if after.Action == "context" && before.Action != "context" {
		return "held", []string{"claim_newly_inapplicable"}
	}
	if after.Action == "preserve" && before.Action == "repair" {
		return "candidate_resolved", []string{"positive_protection"}
	}
	return "unchanged", []string{"context_preserved"}
}

func outcomeRank(outcome string) int {
	switch outcome {
	case "regressed":
		return 4
	case "open":
		return 3
	case "held":
		return 2
	case "candidate_resolved":
		return 1
	default:
		return 0
	}
}

func nextComparisonAction(outcome, relation string) string {
	switch outcome {
	case "regressed":
		return "investigate_regression"
	case "open":
		return "repair_and_rescan"
	case "held":
		if relation == "missing" {
			return "review_missing_operation"
		}
		return "reconcile_evidence"
	case "candidate_resolved":
		return "verify_behavior_and_protection"
	default:
		return "retain_control"
	}
}
