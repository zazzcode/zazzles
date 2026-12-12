package cli

import (
	"errors"

	"github.com/zazzcode/zazzles/audit/internal/compare"
	"github.com/zazzcode/zazzles/audit/internal/evidence"
)

// formatEvidence prints the comparison evidence object (zazzles.audit.comparison-evidence/v1).
const formatEvidence = "evidence"

// comparisonEvidence builds the comparison evidence of one pair from the computed comparison
// and each side's saved files, and encodes it within its cap; with an advisory or library
// query it encodes the tracking lookup instead, computed from the uncut document. It reads the
// two bundles the comparison already validated and writes nothing.
func comparisonEvidence(beforeDir, afterDir string, pair *compare.Pair, delta *compare.Delta, result *compare.Result, advisory, library string) ([]byte, error) {
	before, err := comparisonSide(beforeDir)
	if err != nil {
		return nil, sideFailure("before", err)
	}
	after, err := comparisonSide(afterDir)
	if err != nil {
		return nil, sideFailure("after", err)
	}
	view, err := evidence.BuildComparison(evidence.ComparisonInput{Role: evidence.RolePair, Pair: pair, Delta: delta, Result: result,
		Before: before, After: after})
	if err != nil {
		return nil, bundleFailure("comparison_failed", entry{"message", err.Error()})
	}
	doc := evidence.NewComparisonEvidence("pair", []evidence.ComparisonView{view}, before.Evidence, after.Evidence)
	if advisory != "" || library != "" {
		return trackingLookup(doc, advisory, library)
	}
	data, err := evidence.MarshalComparison(doc)
	if errors.Is(err, evidence.ErrComparisonLimit) {
		return nil, bundleFailure("comparison_evidence_limit", entry{"limit", evidence.ComparisonLimit})
	}
	return data, err
}

// trackingLookup answers --advisory or --library from an uncut document. No match exits 2
// and prints nothing.
func trackingLookup(doc evidence.ComparisonEvidence, advisory, library string) ([]byte, error) {
	l, err := evidence.Lookup(doc, advisory, library)
	if err != nil {
		query := object{{"error", err.Error()}}
		if advisory != "" {
			query = append(query, entry{"advisory", truncateText(advisory, 80)})
		} else {
			query = append(query, entry{"library", truncateText(library, 80)})
		}
		messages := map[error]string{
			evidence.ErrUnknownAdvisory:    "no tracked advisory of this comparison has that ID or alias",
			evidence.ErrUnknownLibrary:     "no tracked library of this comparison has that name and ecosystem",
			evidence.ErrAliasesNotEnriched: "no tracked advisory matches, and a side lacks enrichment aliases: audit both states with advisory details",
		}
		return nil, &queryError{exit: exitUsage, object: append(query, entry{"message", messages[err]})}
	}
	data, err := evidence.MarshalLookup(l)
	if errors.Is(err, evidence.ErrComparisonLimit) {
		return nil, bundleFailure("comparison_evidence_limit", entry{"limit", evidence.LookupLimit})
	}
	return data, err
}

// comparisonSide reads what the comparison evidence needs of one validated bundle: its
// findings, its saved remediation facts and its run evidence, rebuilt as audit query
// evidence rebuilds it. A bundle whose run evidence cannot be built keeps a nil Evidence, and
// the document names that limit.
func comparisonSide(dir string) (evidence.ComparisonSide, error) {
	q, err := openQuery(dir)
	if err != nil {
		return evidence.ComparisonSide{}, err
	}
	defer q.close()
	f, err := q.loadFindings()
	if err != nil {
		return evidence.ComparisonSide{}, err
	}
	side := evidence.ComparisonSide{Findings: f}
	companion, err := q.loadCompanion()
	if err != nil {
		return evidence.ComparisonSide{}, err
	}
	if companion != nil && companion.Candidates != nil {
		side.Candidates = companion.Candidates
	}
	if e, err := q.evidence(""); err == nil {
		side.Evidence = &e
	}
	return side, nil
}
