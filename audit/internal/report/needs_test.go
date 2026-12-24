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
