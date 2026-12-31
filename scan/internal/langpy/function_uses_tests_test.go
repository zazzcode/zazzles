package langpy

import (
	"slices"
	"strings"
	"testing"
)

// A call that is not resolved is recorded for the model only from the application. Calls in
// test files that this reader reads (e2e/) take no place among the eight lines.
func TestUnresolvedCallsOfTestsTakeNoPlace(t *testing.T) {
	files := map[string]string{
		"box/pack.py":  "import os\nclass Press:\n    def fold(self, size):\n        os.system('fold ' + size)\n",
		"e2e/steps.py": strings.Repeat("find_press().fold('safe')\n", 9),
		"jobs/run.py":  "find_press().fold(queue.size)\n",
	}
	e := functionEntryNamed(t, pythonReport(t, files), "Press.fold")
	if got := evidenceTexts(e.Function.Mentions); !slices.Equal(got, []string{"find_press().fold(queue.size)"}) {
		t.Errorf("mentions %q", got)
	}
	// The call in the test still makes the method a root: which records exist does not change.
	delete(files, "jobs/run.py")
	if e := functionEntryNamed(t, pythonReport(t, files), "Press.fold"); len(e.Function.Mentions) != 0 {
		t.Errorf("mentions %q", evidenceTexts(e.Function.Mentions))
	}
}
