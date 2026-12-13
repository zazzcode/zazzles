package lifecycle

import (
	"slices"
	"testing"
)

func TestPythonDiscoveryAppliesFullConstraint(t *testing.T) {
	for _, tc := range []struct{ source, text, line string }{
		{"requires_python", ">=3.12,<3.12", ""},
		{"requires_python", ">=3.20,>=3.12", "3.20"},
		{"requires_python", ">=3.12,>=3.20", "3.20"},
		{"environment_marker", "python_version > '3.11'", "3.12"},
		{"environment_marker", "python_version >= '3.11' and python_version != '3.11'", "3.12"},
		{"environment_marker", "python_full_version > '3.11'", "3.11"},
		{"environment_marker", "python_version >= '3.30'", "3.30"},
		{"environment_marker", "python_version >= '3.12' and python_full_version < '3.12'", ""},
	} {
		t.Run(tc.text, func(t *testing.T) {
			s := harness(t)
			n := pythonSpecifier(tc.text, s)
			if tc.source == "environment_marker" {
				n = environmentMarker(tc.text, s)
			}
			var want []string
			if tc.line != "" {
				want = []string{tc.line}
			}
			conflict := tc.source == "environment_marker" && tc.line == ""
			if !slices.Equal(n.lines, want) || slices.Contains(n.limits, "marker_conflict") != conflict {
				t.Errorf("normalized %+v, want lines %v conflict %t", n, want, conflict)
			}
		})
	}
}
