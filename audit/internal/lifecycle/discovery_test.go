package lifecycle

import (
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/platform"
)

func TestSetupMatrixUncertaintyAndConflicts(t *testing.T) {
	s := harness(t)
	step := platform.RuntimeStep{File: ".github/workflows/ci.yml", Job: "check", Input: "node-version", Runtime: "node", Line: 4}
	for _, c := range []struct {
		name    string
		values  []string
		literal string
		lines   []string
		status  string
		limits  []string
	}{
		{"mixed", []string{"24", "lts/*"}, "", []string{"24"}, "unknown", []string{"floating_tag"}},
		{"one matrix line and another literal", []string{"20.12.1", "20.12.2"}, "24", []string{"20", "24"}, "eol", nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			matrix := step
			matrix.Value, matrix.Matrix = "${{ matrix.node }}", c.values
			steps := []platform.RuntimeStep{matrix}
			if c.literal != "" {
				pin := step
				pin.Value, pin.Line = c.literal, step.Line+1
				steps = append(steps, pin)
			}
			in := Input{Projects: []model.Project{{Dir: ".", Ecosystem: "npm"}}, Steps: steps,
				Files: files(nil), Schedule: s, AssessedAt: assessed, CapturedBy: "run"}
			raw, err := Discover(in)
			if err != nil {
				t.Fatal(err)
			}
			got, err := Derive(raw, s)
			if err != nil {
				t.Fatal(err)
			}
			r := row(t, got, ".", "ci")
			var lines []string
			for _, line := range r.Lines {
				lines = append(lines, line.Line)
			}
			if r.Conflict || r.Status != c.status || !slices.Equal(lines, c.lines) ||
				!slices.Equal(r.Limits, c.limits) || raw.Declarations[0].Declaration != matrix.Value {
				t.Errorf("matrix row %+v", r)
			}
		})
	}
}

func TestDiscoveryBoundsCollectedDeclarations(t *testing.T) {
	s := harness(t)
	project := model.Project{Dir: ".", Ecosystem: "python"}
	in := Input{Projects: []model.Project{project}, Files: files(map[string]string{
		".python-version": strings.Repeat("3.12\n", 10000),
	}), Schedule: s, AssessedAt: assessed, CapturedBy: "run"}
	c := collector{in: in}
	c.python(project, nil)
	if n := len(c.declarations); n >= 2*declarationCap {
		t.Errorf("collector retained %d declarations before final sort", n)
	}
	raw, err := Discover(in)
	if err != nil {
		t.Fatal(err)
	}
	if len(raw.Declarations) != declarationCap || !slices.Contains(raw.Limits, "runtime_declaration_cap") ||
		raw.Declarations[0].Line != 1 || raw.Declarations[declarationCap-1].Line != declarationCap {
		t.Errorf("cap must preserve the first %d lines in canonical order: got %d, limits %v",
			declarationCap, len(raw.Declarations), raw.Limits)
	}
}
