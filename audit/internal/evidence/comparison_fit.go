package evidence

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
)

// ComparisonLimit is the largest comparison evidence document; tests lower it.
var ComparisonLimit = 4 << 20

// ErrComparisonLimit is a document that cannot fit its cap even after every allowed cut.
var ErrComparisonLimit = errors.New("comparison_evidence_limit")

// comparisonCuts are the sections MarshalComparison shortens, in order. Example keys and row-ID
// lists go first, then disagreement rows, then units, then tracking entries. Tallies, deltas and
// claims are never cut, and a lookup reads the uncut tracking.
var comparisonCuts = []struct {
	name string
	rows func(v ComparisonView) int
	keep func(v *ComparisonView, keep, total int)
}{
	{"examples", func(v ComparisonView) int { return exampleCount(v) }, func(v *ComparisonView, keep, total int) {
		if keep < total {
			dropExamples(v)
		}
	}},
	{"source_disagreement", func(v ComparisonView) int { return len(v.SourceDisagreement.Rows) }, func(v *ComparisonView, keep, total int) {
		v.SourceDisagreement.Rows, v.SourceDisagreement.RowsCut = v.SourceDisagreement.Rows[:keep], v.SourceDisagreement.RowsCut+total-keep
	}},
	{"units", func(v ComparisonView) int { return len(v.Units) }, func(v *ComparisonView, keep, total int) {
		v.Units, v.UnitsCut = v.Units[:keep], total-keep
	}},
	{"tracking", func(v ComparisonView) int { return len(v.Tracking.Advisories) + len(v.Tracking.Libraries) }, keepTracking},
}

// keepTracking keeps the first keep tracking entries, advisories before libraries, and counts
// the rest.
func keepTracking(v *ComparisonView, keep, _ int) {
	t := v.Tracking
	advisories, libraries := len(t.Advisories)+t.AdvisoriesCut, len(t.Libraries)+t.LibrariesCut
	t.Advisories = t.Advisories[:min(keep, len(t.Advisories))]
	t.Libraries = t.Libraries[:min(max(keep-len(t.Advisories), 0), len(t.Libraries))]
	t.AdvisoriesCut, t.LibrariesCut = advisories-len(t.Advisories), libraries-len(t.Libraries)
	v.Tracking = t
}

// MarshalComparison encodes the document as compact JSON with one trailing LF, cut to
// ComparisonLimit in the fixed order. A document that cannot fit fails with
// ErrComparisonLimit and nothing is printed.
func MarshalComparison(e ComparisonEvidence) ([]byte, error) {
	_, data, err := fitComparison(e)
	return data, err
}

// fitComparison returns the document as MarshalComparison writes it, with its encoding.
func fitComparison(e ComparisonEvidence) (ComparisonEvidence, []byte, error) {
	data, err := encodeAny(e)
	if err != nil || len(data) <= ComparisonLimit {
		return e, data, err
	}
	e.Complete = false
	e.Comparisons = slices.Clone(e.Comparisons)
	for _, section := range comparisonCuts {
		for i := range e.Comparisons {
			total := section.rows(e.Comparisons[i])
			if total == 0 {
				continue
			}
			e.Limits = sortedAppend(e.Limits, limitSectionCut+section.name)
			trial := func(keep int) ([]byte, bool, error) {
				cut := e
				cut.Comparisons = slices.Clone(e.Comparisons)
				section.keep(&cut.Comparisons[i], keep, total)
				data, err := encodeAny(cut)
				return data, err == nil && len(data) <= ComparisonLimit, err
			}
			if _, ok, err := trial(0); err != nil {
				return e, nil, err
			} else if !ok {
				section.keep(&e.Comparisons[i], 0, total)
				continue
			}
			low, high := 0, total
			for low < high {
				mid := (low + high + 1) / 2
				if _, ok, err := trial(mid); err != nil {
					return e, nil, err
				} else if ok {
					low = mid
				} else {
					high = mid - 1
				}
			}
			section.keep(&e.Comparisons[i], low, total)
			data, err := encodeAny(e)
			return e, data, err
		}
	}
	data, err = encodeAny(e)
	if err == nil && len(data) > ComparisonLimit {
		return e, nil, fmt.Errorf("%w: the document is %d bytes after every cut, over its %d-byte cap", ErrComparisonLimit, len(data), ComparisonLimit)
	}
	return e, data, err
}

func sortedAppend(list []string, v string) []string {
	out := append(slices.Clone(list), v)
	slices.Sort(out)
	return slices.Compact(out)
}

func exampleCount(v ComparisonView) int {
	n := 0
	for _, pd := range v.GraphDelta {
		for _, cats := range []map[string]Category{advisoryCategories(pd), wholeCategories(pd)} {
			for _, c := range cats {
				n += len(c.Examples)
			}
		}
	}
	for _, g := range v.Inconclusive {
		n += len(g.RowIDs)
	}
	for _, a := range v.Tracking.Advisories {
		n += len(a.RowIDs)
	}
	return n
}

// dropExamples empties every example key and row-ID list, keeping their counts.
func dropExamples(v *ComparisonView) {
	deltas := slices.Clone(v.GraphDelta)
	for i, pd := range deltas {
		if pd.AdvisoryUnits != nil {
			a := *pd.AdvisoryUnits
			a.Categories = emptied(a.Categories)
			deltas[i].AdvisoryUnits = &a
		}
		if pd.WholeLock != nil {
			w := *pd.WholeLock
			w.Categories = emptied(w.Categories)
			deltas[i].WholeLock = &w
		}
	}
	v.GraphDelta = deltas
	groups := slices.Clone(v.Inconclusive)
	for i := range groups {
		groups[i].RowIDsOmitted += len(groups[i].RowIDs)
		groups[i].RowIDs = []string{}
	}
	v.Inconclusive = groups
	advisories := slices.Clone(v.Tracking.Advisories)
	for i := range advisories {
		advisories[i].RowIDsOmitted += len(advisories[i].RowIDs)
		advisories[i].RowIDs = []string{}
	}
	v.Tracking.Advisories = advisories
}

func emptied(categories map[string]Category) map[string]Category {
	out := map[string]Category{}
	for name, c := range categories {
		out[name] = Category{Count: c.Count, Examples: []string{}}
	}
	return out
}

// encodeAny encodes v as compact JSON without HTML escaping, with one trailing LF.
func encodeAny(v any) ([]byte, error) {
	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	encoder.SetEscapeHTML(false)
	err := encoder.Encode(v)
	return buf.Bytes(), err
}
