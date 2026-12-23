package facts

import (
	"fmt"
	"slices"
	"testing"
)

func releasesOf(n int) ReleaseSnapshot {
	s := ReleaseSnapshot{Releases: map[string]Release{}}
	for i := range n {
		s.Releases[fmt.Sprintf("%d.%d.%d", i%7, i%31, i)] = Release{}
	}
	return s
}

// A release list is sorted once for each snapshot, and never mixed up with another one.
func TestReleasesAreSortedOnce(t *testing.T) {
	compared := 0
	policy := fixturePolicy()
	compare := policy.Compare
	policy.Compare = func(a, b string) int { compared++; return compare(a, b) }
	s := &candidateSearch{policy: &policy}
	first, second := releasesOf(40), releasesOf(41)
	want := slices.Clone(s.versions(first))
	if !slices.IsSortedFunc(want, compare) || len(want) != 40 || len(s.versions(second)) != 41 {
		t.Fatalf("versions = %v", want)
	}
	before := compared
	if got := s.versions(first); !slices.Equal(got, want) || compared != before {
		t.Fatalf("sorted again: %d comparisons, %v", compared-before, got)
	}
	first.Releases["9.0.0"] = Release{}
	if got := s.versions(first); got[len(got)-1] != "9.0.0" {
		t.Fatal("a release that was added later is missing")
	}
}
