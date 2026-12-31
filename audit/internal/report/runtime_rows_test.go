package report

import (
	"strings"
	"testing"
)

// The gaps column names the evidence that is missing for a row, and says "none" only without any.
func TestRuntimeRowsMissingEvidence(t *testing.T) {
	for _, tc := range []struct {
		name string
		row  runtimeRowView
		want []string
	}{
		{"one", runtimeRowView{Limits: []string{"no_lockfile"}, Current: "22.0.0, exact"}, []string{"<td>22.0.0, exact</td>\n<td><code>no_lockfile</code></td>"}},
		{"two", runtimeRowView{Limits: []string{"a", "b"}}, []string{"<td><code>a</code>, <code>b</code></td>"}},
		{"none", runtimeRowView{}, []string{"<td>none</td></tr>"}},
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
