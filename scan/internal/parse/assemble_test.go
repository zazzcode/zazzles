package parse

import (
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// TestAssembleListsAFileOnce: readers of several languages can read the same file. A file that
// changed between two reads stays twice, so that the saved report is refused.
func TestAssembleListsAFileOnce(t *testing.T) {
	report := func(files ...string) *analysis.AnalysisReport {
		r := &analysis.AnalysisReport{}
		for _, f := range files {
			r.Files = append(r.Files, analysis.Evidence{SHA256: f[len(f)-1:], Span: analysis.Span{File: f[:len(f)-1]}})
		}
		return r
	}
	out, err := Assemble("", report("a.js1", "page.php1", "changed.html1"), report("a.py1", "page.php1", "both.php1", "changed.html2"), report("page.php1", "both.php1"))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, f := range out.Files {
		got = append(got, f.Span.File+f.SHA256)
	}
	if want := []string{"a.js1", "page.php1", "changed.html1", "a.py1", "both.php1", "changed.html2"}; !slices.Equal(got, want) {
		t.Errorf("%v", got)
	}
}
