package maven

import (
	"path/filepath"
	"slices"
	"testing"
)

// The order in which Java 25 walks hash sets of numbers, and the hashes that it gives texts:
// printed by a small program on the Java of the Maven image.
func TestHashSetWalksAsJavas(t *testing.T) {
	var java struct {
		Sets []struct {
			Added, Order []int
		} `json:"sets"`
		Hashes map[string]int32 `json:"hashes"`
	}
	readJSON(t, filepath.Join("testdata", "versions", "javaorder.json"), &java)
	if len(java.Sets) < 50 || len(java.Hashes) < 10 {
		t.Fatalf("the saved answers are incomplete: %d sets, %d hashes", len(java.Sets), len(java.Hashes))
	}
	for i, c := range java.Sets {
		var set hashSet[int]
		for _, number := range c.Added {
			if !set.add(number, int32(number)) {
				t.Fatalf("set %d: %d was added twice", i, number)
			}
		}
		if got := set.ordered(); !slices.Equal(got, c.Order) {
			t.Errorf("set %d: added %v, walked %v, Java walks %v", i, c.Added, got, c.Order)
		}
	}
	for text, want := range java.Hashes {
		if got := javaStringHash(text); got != want {
			t.Errorf("%q hashes to %d, in Java to %d", text, got, want)
		}
	}
}
