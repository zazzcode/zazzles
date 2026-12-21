package report

import (
	"html/template"
	"reflect"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// toolOccurrence is a locked version of a package that an advisory affects, with the audit
// tool's statement and no advisory database range.
func toolOccurrence(name, version, affected, patched string) occurrence {
	return occurrence{library: model.Library{Name: name, Version: version, Scope: "prod"},
		advisory: model.Advisory{IDs: []string{"GHSA-test"}, Affected: affected, Patched: patched}}
}

// Rule: the audit tool's "Version to patch" line is one per distinct statement of a package.
// Locked versions of one package that carry different affected and patched ranges for one
// advisory each get their line, naming the versions it is for; versions that share one
// statement keep one line naming only the package.
func TestPatchSourcesToolStatementPerVersion(t *testing.T) {
	for _, tc := range []struct {
		name        string
		occurrences []occurrence
		lines       []template.HTML
		tool        []string
		ranges      []string
	}{
		{
			name: "one statement",
			occurrences: []occurrence{
				toolOccurrence("pack", "1.2.0", ">=1.0.0 <1.4.0", ">=1.4.0"),
				toolOccurrence("pack", "1.3.0", ">=1.0.0 <1.4.0", ">=1.4.0"),
			},
			lines:  []template.HTML{"Audit tool (<code>pack</code>): affected <code>&gt;=1.0.0 &lt;1.4.0</code>; patched <code>&gt;=1.4.0</code>"},
			tool:   []string{"1.4.0"},
			ranges: []string{">=1.0.0 <1.4.0"},
		},
		{
			name: "two statements",
			occurrences: []occurrence{
				toolOccurrence("pack", "1.2.0", ">=1.0.0 <1.4.0", ">=1.4.0"),
				toolOccurrence("pack", "2.1.0", ">=2.0.0 <2.3.0", ">=2.3.0"),
				toolOccurrence("pack", "1.3.0", ">=1.0.0 <1.4.0", ">=1.4.0"),
			},
			lines: []template.HTML{
				"Audit tool (<code>pack 1.2.0</code>, <code>pack 1.3.0</code>): affected <code>&gt;=1.0.0 &lt;1.4.0</code>; patched <code>&gt;=1.4.0</code>",
				"Audit tool (<code>pack 2.1.0</code>): affected <code>&gt;=2.0.0 &lt;2.3.0</code>; patched <code>&gt;=2.3.0</code>",
			},
			tool:   []string{"1.4.0", "2.3.0"},
			ranges: []string{">=1.0.0 <1.4.0", ">=2.0.0 <2.3.0"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lines, v := patchSources(tc.occurrences)
			if !reflect.DeepEqual(lines, tc.lines) {
				t.Errorf("lines =\n%q\nwant\n%q", lines, tc.lines)
			}
			if !reflect.DeepEqual(v.tool["pack"], tc.tool) {
				t.Errorf("tool fixed versions = %v, want %v", v.tool["pack"], tc.tool)
			}
			var ranges []string
			for _, r := range v.ranges["pack"] {
				ranges = append(ranges, r.tool)
			}
			if !reflect.DeepEqual(ranges, tc.ranges) {
				t.Errorf("affected ranges = %v, want %v", ranges, tc.ranges)
			}
		})
	}
}

// Rule: a plan target is judged against every statement of its package, so a target of one
// locked version that lands in another version's affected range is a warning, and the fixed
// version named is the one of the target's own line.
func TestConfirmationsToolStatementPerVersion(t *testing.T) {
	_, v := patchSources([]occurrence{
		toolOccurrence("pack", "1.2.0", ">=1.0.0 <1.4.0", ">=1.4.0"),
		toolOccurrence("pack", "2.1.0", ">=2.0.0 <2.3.0", ">=2.3.0"),
	})
	for _, tc := range []struct {
		version, target, want string
		warning               bool
	}{
		{"1.2.0", "1.4.0", "outside every affected range; at or above the fixed version <code>1.4.0</code>", false},
		{"1.2.0", "2.1.0", "inside the affected range <code>&gt;=2.0.0 &lt;2.3.0</code>", true},
		{"2.1.0", "2.3.0", "outside every affected range; at or above the fixed version <code>2.3.0</code>", false},
	} {
		t.Run(tc.version+" to "+tc.target, func(t *testing.T) {
			copies := []digest.CopyState{{Name: "pack", Version: tc.version, Location: "pack@" + tc.version, ClearedBy: "row", Target: tc.target}}
			lines, warnings := confirmations(copies, v)
			got := lines
			if tc.warning {
				got = warnings
			}
			if len(lines)+len(warnings) != 1 || len(got) != 1 || !strings.Contains(string(got[0]), tc.want) {
				t.Fatalf("lines %q, warnings %q; want one %s containing %q", lines, warnings, map[bool]string{true: "warning", false: "line"}[tc.warning], tc.want)
			}
		})
	}
}
