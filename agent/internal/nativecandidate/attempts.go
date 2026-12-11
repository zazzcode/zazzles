package nativecandidate

import (
	"cmp"
	"slices"
	"strings"
)

type Attempt struct {
	Recipe string `json:"recipe"`
	Target string `json:"target,omitempty"`
	Row    string `json:"row,omitempty"`
}

func PlanAttempts(r Request) []Attempt {
	targets := slices.Clone(r.Targets)
	severity := []string{"critical", "high", "moderate", "low", "info", "unknown"}
	slices.SortFunc(targets, func(a, b Target) int {
		return cmp.Or(cmp.Compare(slices.Index(severity, a.Band), slices.Index(severity, b.Band)), strings.Compare(a.Row, b.Row))
	})
	var attempts []Attempt
	ids := slices.Clone(r.Recipes)
	slices.Sort(ids)
	for _, id := range ids {
		if strings.HasSuffix(id, ".bulk") {
			attempts = append(attempts, Attempt{Recipe: id})
			break
		}
	}
	seen := map[string]bool{}
	for _, target := range targets {
		if len(seen) == 2 || len(attempts) >= r.Budget.Attempts {
			break
		}
		if seen[target.Name] {
			continue
		}
		for _, id := range ids {
			if strings.HasSuffix(id, ".bulk") {
				continue
			}
			seen[target.Name] = true
			attempts = append(attempts, Attempt{Recipe: id, Target: target.Name, Row: target.Row})
			break
		}
	}
	return attempts
}
