package codescan

import (
	"fmt"
	"strings"
	"testing"
)

// TestJudgmentGroupsAnyCount mirrors the scanner's reader: every group of a
// current report is digested; an older report's five-group digest with later
// unjudged groups stays readable.
func TestJudgmentGroupsAnyCount(t *testing.T) {
	sha := func(i int) *string { s := fmt.Sprintf("%064x", i+1); return &s }
	aggregate := func(groups []judgmentPathGroup, n int) string {
		parts := []string{}
		for _, g := range groups[:n] {
			parts = append(parts, str(g.Digest))
		}
		return digest([]byte("path-groups:" + strings.Join(parts, ",")))
	}
	current := make([]judgmentPathGroup, 7)
	legacy := make([]judgmentPathGroup, 7)
	for i := range current {
		current[i] = judgmentPathGroup{Group: i, Digest: sha(i), Status: "completed"}
		legacy[i] = judgmentPathGroup{Group: i, Status: "not_run"}
		if i < 5 {
			legacy[i] = current[i]
		}
	}
	forged := append([]judgmentPathGroup{}, legacy...)
	forged[5] = current[5]
	for _, tt := range []struct {
		name   string
		groups []judgmentPathGroup
		agg    string
		slots  int
	}{
		{"current, seven groups", current, aggregate(current, 7), 7},
		{"older, five judged of seven", legacy, aggregate(legacy, 5), 5},
		{"current digest over the older five", current, aggregate(current, 5), -1},
		{"sixth sent under the older digest", forged, aggregate(forged, 5), -1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			slots, err := indexJudgmentGroups(map[judgmentKey]observedRequest{}, "u", "split", tt.groups, tt.agg, true, true)
			if (err == nil) != (tt.slots >= 0) || err == nil && slots != tt.slots {
				t.Fatalf("slots=%d err=%v", slots, err)
			}
		})
	}
}
