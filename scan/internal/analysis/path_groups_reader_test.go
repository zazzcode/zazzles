package analysis

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"testing"
)

// TestPathGroupLedgerAnyCount: the digest of a record's path groups covers
// every group, whatever their count. A record judged in seven groups
// validates, and so does one whose last two groups were not sent, digested
// over all seven. A digest over only the first five of seven groups is
// refused (352.10).
func TestPathGroupLedgerAnyCount(t *testing.T) {
	sha := func(i int) *string { s := fmt.Sprintf("%064x", i+1); return &s }
	aggregate := func(groups []JudgmentPathGroup, n int) string {
		parts := []string{}
		for _, g := range groups[:n] {
			parts = append(parts, inputString(g.RequestSHA256))
		}
		return fmt.Sprintf("%x", sha256.Sum256([]byte("path-groups:"+strings.Join(parts, ","))))
	}
	current := make([]JudgmentPathGroup, 7)
	unsent := make([]JudgmentPathGroup, 7)
	for i := range current {
		current[i] = JudgmentPathGroup{Group: i, RequestSHA256: sha(i), Status: "completed"}
		unsent[i] = JudgmentPathGroup{Group: i, Status: "not_run"}
		if i < 5 {
			unsent[i] = current[i]
		}
	}
	for _, tt := range []struct {
		name   string
		groups []JudgmentPathGroup
		digest string
		ok     bool
	}{
		{"seven groups", current, aggregate(current, 7), true},
		{"five sent of seven, digest over seven", unsent, aggregate(unsent, 7), true},
		{"seven sent, digest over the first five", current, aggregate(current, 5), false},
		{"five sent of seven, digest over the first five", unsent, aggregate(unsent, 5), false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			err := indexJudgmentPathGroups(map[judgmentRequestKey]judgmentRequest{}, judgmentRequestKey{use: "u", phase: "split"}, tt.groups, tt.digest, true, true)
			if (err == nil) != tt.ok {
				t.Fatalf("err=%v", err)
			}
		})
	}
	if slots := judgmentPrimarySlots(JudgmentUse{PrimaryPathGroups: current}); slots != 7 {
		t.Fatalf("slots %d", slots)
	}
}
