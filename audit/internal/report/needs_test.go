package report

import (
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// Text of a bundle is never markup in the reports.
func TestNeedsAreEscaped(t *testing.T) {
	const bad = "<img src=x>`**b**"
	project := model.Project{Dir: bad, RequiresMoves: []model.TargetNeeds{{Inputs: []string{bad}, Package: "a", Version: "1", Target: "2", Status: model.NeedsKnown,
		Moves: []model.NeedsMove{{Package: "b", Range: ">=2", Pinned: "1", Constraint: bad, Marker: "extra == '" + bad + "'"}}}}}
	for _, p := range needsProjects([]model.Project{project}) {
		if len(p.Moves) != 1 || strings.Contains(string(p.Moves[0]), "<img") {
			t.Errorf("%s", p.Moves)
		}
	}
	text := summaryNeeds(model.Findings{Projects: []model.Project{project}}, false)
	for _, line := range strings.Split(text, "\n") {
		if strings.Count(line, "`")%2 != 0 {
			t.Errorf("a code span stays open: %s", line)
		}
	}
	if !strings.Contains(text, "img") {
		t.Error("no list")
	}
}

// When summary.md has no room for the list, its one line names the file that has it.
func TestCollapsedNeedsNameTheFile(t *testing.T) {
	f := model.Findings{Projects: []model.Project{{Dir: ".", RequiresMoves: []model.TargetNeeds{{Inputs: []string{"requirements.txt"}, Package: "a", Version: "1", Target: "2",
		Status: model.NeedsKnown, Moves: []model.NeedsMove{{Package: "b", Range: ">=2", Pinned: "1"}}}}}}}
	if line := summaryNeeds(f, true); !strings.HasSuffix(line, " See `findings.json`.\n\n") || strings.Contains(line, "report.html") {
		t.Errorf("the line does not lead to findings.json: %q", line)
	}
	if full := summaryNeeds(f, false); !strings.Contains(full, "`b`") || strings.Contains(full, "findings.json") || strings.Contains(full, "report.html") {
		t.Errorf("the list itself changed: %q", full)
	}
}
