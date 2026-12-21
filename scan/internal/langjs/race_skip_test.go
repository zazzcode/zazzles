package langjs

import "testing"

// skipUnderRace skips a test that measures how long a scan takes. The race detector makes
// a scan several times slower and by a varying amount, so a time limit fails at random
// under it. CI runs every test that calls this again without -race; see tools/testselect.
// A test that calls it must be a top-level TestXxx function.
func skipUnderRace(t *testing.T) {
	t.Helper()
	if raceDetector {
		t.Skip("measures how long a scan takes; CI runs it without -race")
	}
}
