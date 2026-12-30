package cli

import (
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
)

// A release that fixes the copy and has an advisory of its own does not "clear it".
func TestStepTextFixedReleaseWithAnAdvisory(t *testing.T) {
	for reason, want := range map[string]string{
		"affected_release:GHSA-1, GHSA-2": "zz-a → 2.0.0 fixes it but has an advisory of its own: GHSA-1, GHSA-2",
		"advisory_range_unknown:GHSA-1":   "zz-a → 2.0.0 may clear it: the text does not settle whether it is affected by GHSA-1",
		"runtime_unbound:ext-xml":         "zz-a → 2.0.0 clears it but is blocked: runtime unbound:ext-xml",
	} {
		if got := stepText(facts.RecommendationStep{Action: "upgrade-blocked", Package: "zz-a", Target: "2.0.0", Reason: reason}, nil); got != want {
			t.Errorf("%s: %q, want %q", reason, got, want)
		}
	}
}
