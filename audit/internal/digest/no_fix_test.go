package digest

import (
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
)

// A release that fixes the copy and cannot be taken is no reason to replace the package.
func TestBlockedFixIsNoReplacement(t *testing.T) {
	f, child := subjectFixture(t, false)
	f.rec("rec-d", "zz-d", "none-available")
	f.remain(child, "affected_release", facts.RecommendationStep{Action: "upgrade-blocked", Package: "zz-c", Location: child,
		Target: "1.4.0", Reason: "affected_release:GHSA-new"})
	r := byID(built(t, f.input()).Records)["dep:package.json:zz-d"]
	if r.Action == nil || r.Action.Class != ClassNone || r.Leaves.ByReason["affected_release"] != 1 {
		t.Errorf("record = %+v, action = %+v", r, r.Action)
	}
}
