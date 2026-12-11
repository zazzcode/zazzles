package nativecandidate

import (
	"slices"
	"strings"
	"testing"
)

func TestCandidateBudgetAndReplay(t *testing.T) {
	r := fixtureRequest()
	r.Recipes = []string{"npm.target", "npm.bulk"}
	r.Targets = []Target{{"r-" + strings.Repeat("b", 64), "low", "low"}, {"r-" + strings.Repeat("a", 64), "high", "critical"}, {"r-" + strings.Repeat("c", 64), "middle", "high"}}
	original := slices.Clone(r.Targets)
	got := PlanAttempts(r)
	if len(got) != 3 || got[0].Recipe != "npm.bulk" || got[1].Target != "high" || got[2].Target != "middle" {
		t.Fatalf("attempts: %+v", got)
	}
	if !slices.Equal(original, r.Targets) {
		t.Fatal("request mutated")
	}
	r.Budget.Attempts = 1
	if got := PlanAttempts(r); len(got) != 1 || got[0].Recipe != "npm.bulk" {
		t.Fatalf("budget ignored: %+v", got)
	}
}
