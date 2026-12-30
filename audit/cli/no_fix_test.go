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
		"release_not_listed:2026-01-02":   "zz-a → 2.0.0 clears it, as its advisory says, but Audit's list of releases does not have it (list read 2026-01-02); run Audit again",
		"set_ends_worse:zz-b 1.0.0":       "zz-a → 2.0.0 clears it, but the versions that fit it would bring back a conflict with or an affected version of zz-b 1.0.0",
		"runtime_unbound:ext-xml":         "zz-a → 2.0.0 clears it but is blocked: runtime unbound:ext-xml",
	} {
		if got := stepText(facts.RecommendationStep{Action: "upgrade-blocked", Package: "zz-a", Target: "2.0.0", Reason: reason}, nil); got != want {
			t.Errorf("%s: %q, want %q", reason, got, want)
		}
	}
}
