package pipeline

import (
	"fmt"
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// The application and its tests both name the two functions: pack_box in Python files and in a
// Dockerfile, and Press.fold in a call on an object that is not known. The Python reader records
// that call before the search. Only the lines of the application stay.
func TestPipelineLeavesTestsOutOfTheMentions(t *testing.T) {
	root := writeFixture(t, map[string]string{
		"box/pack.py":         "import os\n\ndef pack_box(size):\n    os.system('pack ' + size)\n\nclass Press:\n    def fold(self, size):\n        os.system('fold ' + size)\n",
		"jobs/run.py":         "registry.start('pack_box', queue.size)\nfind_press().fold(queue.size)\n",
		"tests/check_pack.py": "runner.check('pack_box', 'safe')\n",
		"box/tests.py":        "runner.check('pack_box', 'safe')\n",
		"e2e/steps.py":        "find_press().fold('safe')\n",
		"Dockerfile":          "FROM python:3.13\nCMD [\"start\", \"pack_box\"]\n",
		"tests/Dockerfile":    "FROM python:3.13\nCMD [\"check\", \"pack_box\"]\n",
	})
	r, err := Analyze(root, "")
	if err != nil {
		t.Fatal(err)
	}
	got := map[string][]string{}
	for _, e := range r.Entries {
		if e.Kind == analysis.FunctionEntryKind {
			got[e.Function.Name] = []string{}
			for _, m := range e.Function.Mentions {
				got[e.Function.Name] = append(got[e.Function.Name], fmt.Sprintf("%s:%d", m.Span.File, m.Span.StartLine))
			}
			slices.Sort(got[e.Function.Name])
		}
	}
	for name, want := range map[string][]string{"pack_box": {"Dockerfile:2", "jobs/run.py:1"}, "Press.fold": {"jobs/run.py:2"}} {
		if !slices.Equal(got[name], want) {
			t.Errorf("%s: mentions %q, want %q", name, got[name], want)
		}
	}
}
