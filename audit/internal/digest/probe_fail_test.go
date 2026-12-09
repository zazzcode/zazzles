package digest

import "testing"

// PROBE: a deliberately failing test in a selected package (reverted before review).
func TestProbeDeliberateFailure(t *testing.T) {
	t.Fatal("deliberate failure: the selected audit job must fail")
}
