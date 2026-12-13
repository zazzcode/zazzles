package evidence

import (
	"cmp"
	"errors"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/compare"
)

// Comparison limit codes beside the run evidence's own.
const (
	limitUnitsCap            = "units_cap"
	limitEvidenceUnavailable = "side_evidence_unavailable:"
	// movementUnit labels the comparator's movement tallies, which count package names.
	movementUnit = "package_name"
	// Count bases, so a reader can tell a comparator tally from a placement count.
	basisComparatorTally = "comparator_tally"
	basisComparatorRows  = "comparator_rows"
	basisLineage         = "lineage"
	basisPlacement       = "placement"
)

// unitsCap bounds units[]; tests lower it.
var unitsCap = 5000

// BuildComparison derives the evidence of one comparison the existing comparator computed. It
// copies the comparator's decisions and counts its rows; it never decides an outcome.
func BuildComparison(in ComparisonInput) (ComparisonView, error) {
	if in.Pair == nil || in.Delta == nil || in.Result == nil {
		return ComparisonView{}, errors.New("comparison evidence needs a bound pair, its delta and its result")
	}
	s := in.Result.Summary
	v := ComparisonView{Role: in.Role, ComparisonID: s.ComparisonID, Status: s.Status, StatusReasons: s.StatusReasons,
		Binding: s.Binding, MovementCounts: s.MovementCounts, MovementCountsUnit: movementUnit, Needs: []Need{}}
	v.Sides = Sides{Before: sideView(in.Pair.Before, in.Before), After: sideView(in.Pair.After, in.After)}
	v.GraphDelta = graphDelta(in.Pair, in.Delta)
	v.Associations = associations(s)
	v.BasisCounts = basisCounts(in.Result.Rows)
	aliases := newAliasIndex(in.Delta, in.Before.Findings, in.After.Findings)
	units, omitted := unitResults(in, aliases)
	v.Units, v.UnitsOmitted = units, omitted
	v.Inconclusive, v.InconclusiveRowsTotal = inconclusiveGroups(in.Result.Rows)
	v.SourceDisagreement = sourceDisagreement(in)
	v.Claim = clearanceClaim(in, v.GraphDelta)
	if in.After.Evidence != nil {
		v.Needs = append(v.Needs, in.After.Evidence.Needs...)
	}
	v.Tracking = tracking(in, aliases)
	return v, nil
}

// NewComparisonEvidence assembles the document of a pair or a chain from its comparisons and
// both sides' run evidence limits.
func NewComparisonEvidence(kind string, views []ComparisonView, sides ...*Evidence) ComparisonEvidence {
	e := ComparisonEvidence{Schema: ComparisonSchema, Kind: kind, Algorithm: ComparisonAlgorithm, Comparisons: views, Limits: []string{}}
	complete := true
	for i, side := range sides {
		if side == nil {
			e.Limits = append(e.Limits, limitEvidenceUnavailable+[]string{"before", "after", "parent"}[min(i, 2)])
			complete = false
			continue
		}
		e.Limits = append(e.Limits, side.Limits...)
		complete = complete && side.Complete
	}
	for _, v := range views {
		if v.UnitsOmitted > 0 {
			e.Limits = append(e.Limits, limitUnitsCap)
		}
	}
	slices.Sort(e.Limits)
	e.Limits = slices.Compact(e.Limits)
	e.Complete = complete && !slices.ContainsFunc(e.Limits, actionableLimit)
	return e
}

func sideView(side *compare.Side, cs ComparisonSide) SideView {
	f := cs.Findings
	v := SideView{SideID: side.ID, TargetRevision: optional(f.TargetRevision), GeneratedAt: f.GeneratedAt, Locks: []LockView{},
		Receipts: []Receipt{}, ExcludedLocks: []ExcludedLock{}, SourcesByState: map[string]int{}, OpenQualifications: []string{}}
	if side.Capture != nil {
		v.BaselineRevision = optional(side.Capture.Declared.BaselineRevision)
		v.LineagePresent = side.Capture.Declared.Lineage != ""
	}
	if fixture, digest, observed := side.FeedFixture(); digest != "" {
		v.FeedFixture = &FeedFixture{Fixture: fixture, SHA256: digest, Observed: observed}
	}
	for _, p := range side.Projects {
		key := compare.ProjectKey(p.Dir, p.Ecosystem)
		if p.Lock != nil {
			v.Locks = append(v.Locks, LockView{Project: key, Ecosystem: p.Ecosystem, Path: p.LockTarget, SHA256: p.Lock.SHA256})
		}
		v.Receipts = append(v.Receipts, receipts(p)...)
	}
	slices.SortFunc(v.Locks, func(a, b LockView) int { return cmp.Compare(a.Project, b.Project) })
	e := cs.Evidence
	if e == nil {
		v.EvidenceReason = optional("run_evidence_unavailable")
		return v
	}
	scopes := e.Exposure.Scopes
	v.Scopes = &scopes
	v.ExcludedLocks = append(v.ExcludedLocks, e.Exposure.ExcludedLocks...)
	for _, row := range e.Sources {
		v.SourcesByState[row.State]++
	}
	for _, d := range e.Disagreements {
		if strings.HasPrefix(d.Reason, "range_") {
			v.OpenQualifications = append(v.OpenQualifications, d.ID)
		}
	}
	slices.Sort(v.OpenQualifications)
	return v
}

// receipts lists a project's detector responses, one per pass scope, never merged.
func receipts(p compare.Project) []Receipt {
	out := []Receipt{}
	key := compare.ProjectKey(p.Dir, p.Ecosystem)
	for _, pass := range p.Passes {
		out = append(out, Receipt{Project: key, Scope: pass.Scope, ResponseSHA256: optional(pass.SHA256)})
	}
	slices.SortStableFunc(out, func(a, b Receipt) int { return cmp.Compare(a.Scope, b.Scope) })
	return out
}

func associations(s compare.Summary) Associations {
	a := Associations{Basis: basisComparatorTally, Whole: s.Counts.Transitions.Whole, Selected: s.Counts.Transitions.Selected}
	if a.Selected == nil {
		reason := "descriptive"
		if s.ObjectiveID != nil {
			reason = s.Counts.Copy.SelectedReason
			if reason == "" {
				reason = s.Counts.Record.SelectedReason
			}
		}
		a.SelectedReason = &reason
	}
	return a
}

// clearBases are the clearing bases basis_counts names: the three suffixes of a matched clear
// and the two removal bases.
var clearBases = []string{compare.BasisSuffixFrozenSource, compare.BasisSuffixCommonPredicate, compare.BasisSuffixBeforePredicate,
	compare.BasisRouteRemoved, compare.BasisRecordRemoved}

func basisCounts(rows []*compare.Row) BasisCounts {
	b := BasisCounts{Basis: basisComparatorRows, Counts: map[string]int{}}
	for _, basis := range clearBases {
		b.Counts[basis] = 0
	}
	for _, r := range rows {
		if r.Kind == compare.KindAdvisory && r.Outcome == compare.OutcomeCleared {
			if basis := clearBasis(r.MatchBasis); basis != "" {
				b.Counts[basis]++
			}
		}
	}
	return b
}

// clearBasis names the clearing basis of a cleared row's match basis.
func clearBasis(matchBasis string) string {
	for _, basis := range clearBases {
		if strings.HasSuffix(matchBasis, basis) {
			return basis
		}
	}
	return ""
}
