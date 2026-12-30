package report

import (
	"strings"
	"testing"
)

// The blockers and missing-evidence column names each kind it holds and says "none" only
// when a row has neither.
func TestRuntimeRowsBlockersAndMissingEvidence(t *testing.T) {
	for _, tc := range []struct {
		name string
		row  runtimeRowView
		want []string
	}{
		{"both", runtimeRowView{Blockers: capShown([]string{"b1", "b2", "b3", "b4"}, blockersShown), Limits: []string{"no_lockfile"}},
			[]string{"Blockers: <code>b1</code>; <code>b2</code>; <code>b3</code>", "<summary>1 more</summary>", "<br>Gaps: <code>no_lockfile</code>"}},
		{"missing only", runtimeRowView{Limits: []string{"a", "b"}}, []string{"<td>Gaps: <code>a</code>, <code>b</code></td>"}},
		{"neither", runtimeRowView{}, []string{"<td>none</td></tr>"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var b strings.Builder
			if err := htmlReport.ExecuteTemplate(&b, "runtimeRows", []runtimeRowView{tc.row}); err != nil {
				t.Fatal(err)
			}
			for _, w := range tc.want {
				if !strings.Contains(b.String(), w) {
					t.Errorf("missing %q in %s", w, b.String())
				}
			}
			if strings.Count(b.String(), "<th>") != 8 {
				t.Error("want eight columns")
			}
		})
	}
}
