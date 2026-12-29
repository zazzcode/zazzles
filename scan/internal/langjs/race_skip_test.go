package langjs

import "testing"

// skipUnderRace skips two sorts of tests when the race detector is on. One measures how long
// a scan takes: the detector makes a scan several times slower and by a varying amount, so a
// time limit fails at random under it. The other compares the reading of hundreds of generated
// projects with a golden file: the reader starts no goroutine, so the detector only multiplies
// the cost. The concurrent code around the reader is raced by the tests of the package pipeline.
// CI runs every test that calls this again without -race; see tools/testselect.
// A test that calls it must be a top-level TestXxx function.
func skipUnderRace(t *testing.T) {
	t.Helper()
	if raceDetector {
		t.Skip("measures how long a scan takes, or reads many projects with no goroutines; CI runs it without -race")
	}
}
