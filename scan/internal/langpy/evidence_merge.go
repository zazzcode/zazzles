package langpy

import (
	"reflect"
	"slices"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func pythonMergeGaps(a, b []analysis.Gap) []analysis.Gap { return keepOnce(a, b) }

func pythonMergeEvidence(a, b []analysis.Evidence) []analysis.Evidence { return keepOnce(a, b) }

// keepOnce joins two lists and keeps the first of equal items.
func keepOnce[T comparable](a, b []T) []T {
	out := make([]T, 0, len(a)+len(b))
	seen := make(map[T]bool, len(a)+len(b))
	for _, list := range [][]T{a, b} {
		for _, item := range list {
			if !seen[item] {
				seen[item] = true
				out = append(out, item)
			}
		}
	}
	return out
}

// sameDependency reports dependencies that are saved alike. A value joins its paths at
// each branch, so this runs more often than anything else in the value flow: it must not
// build text.
func sameDependency(a, b *analysis.Dependency) bool {
	return a.SinkSlot == b.SinkSlot && a.StorageKey == b.StorageKey && a.Source == b.Source &&
		slices.Equal(a.Transfers, b.Transfers) &&
		slices.EqualFunc(a.Transforms, b.Transforms, func(x, y analysis.ValueTransform) bool {
			x.Regex, x.Tests, y.Regex, y.Tests = "", nil, "", nil // not saved
			return reflect.DeepEqual(x, y)
		})
}

// dependencyHash is equal for equal dependencies; only the places are used.
func dependencyHash(d *analysis.Dependency) uint64 {
	h := uint64(len(d.Transfers))
	add := func(s analysis.Span) {
		h = (h^uint64(s.StartByte))*1099511628211 ^ uint64(s.EndByte)
	}
	add(d.Source.Span)
	for i := range d.Transfers {
		add(d.Transfers[i].Span)
	}
	return h
}
