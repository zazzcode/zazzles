package analysis

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"testing"
)

// TestPathGroupLedgerAnyCount: a current report digests every path group, so
// a record judged in seven groups validates; an older report digests only the
// first five and records later groups as not_run with a null digest, and it
// stays readable. A sixth group sent under the older digest is rejected.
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
	legacy := make([]JudgmentPathGroup, 7)
	for i := range current {
		current[i] = JudgmentPathGroup{Group: i, RequestSHA256: sha(i), Status: "completed"}
		legacy[i] = JudgmentPathGroup{Group: i, Status: "not_run"}
		if i < 5 {
			legacy[i] = current[i]
		}
	}
	forged := append([]JudgmentPathGroup{}, legacy...)
	forged[5] = current[5]
	for _, tt := range []struct {
		name   string
		groups []JudgmentPathGroup
		digest string
		ok     bool
	}{
		{"current, seven groups", current, aggregate(current, 7), true},
		{"older, five judged of seven", legacy, aggregate(legacy, 5), true},
		{"current digest over the older five", current, aggregate(current, 5), false},
		{"sixth sent under the older digest", forged, aggregate(forged, 5), false},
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
