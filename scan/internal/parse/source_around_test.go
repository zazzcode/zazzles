package parse

import (
	"fmt"
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func TestRelevantSourceLimits(t *testing.T) {
	// names binds n names, and run reads each: n+1 statements.
	names := func(n int) string {
		var b strings.Builder
		var args []string
		for i := range n {
			fmt.Fprintf(&b, "v%d = %d\n", i, i)
			args = append(args, fmt.Sprintf("v%d", i))
		}
		return b.String() + "run(" + strings.Join(args, ", ") + ")\n"
	}
	sized := func(n int) string { return "run('" + strings.Repeat("x", n-len("run('')")) + "')" }
	for _, tt := range []struct {
		name, src, place string
		ok               bool
	}{
		{"statement at the size limit", "a = 1\n" + sized(SQLTextExcerptWholeFileLimit), "run(", true},
		{"statement over the size limit", "a = 1\n" + sized(SQLTextExcerptWholeFileLimit+1), "run(", false},
		{"line over the size limit", "a = 1; b = " + sized(SQLTextExcerptWholeFileLimit), "a = 1", false},
		{"binding over the size limit", "a = " + sized(SQLTextExcerptWholeFileLimit) + "\nuse(a)\n", "use(a)", false},
		{"statements at the limit", names(relevantSourceStatementLimit - 1), "run(", true},
		{"statements over the limit", names(relevantSourceStatementLimit), "run(", false},
		{"syntax error", "def (:\n\nrun(1)\n", "run(1)", false},
		{"no statement holds the place", "a = 1\nrun(a)\n", "a = 1\nrun(a)", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got, ok := relevantAt(t, relevantFile(t, tt.src), tt.place); ok != tt.ok || !ok && len(got) != 0 {
				t.Errorf("selected %v with %d blocks, want %v", ok, len(got), tt.ok)
			}
		})
	}
	f := relevantFile(t, "a = 1\n\nb = 2\n")
	for _, sp := range []analysis.Span{{}, {StartByte: 3, EndByte: 3}, {StartByte: 6, EndByte: 7}, {StartByte: 40, EndByte: 41}} {
		if _, ok := RelevantClosure(f, sp); ok {
			t.Errorf("selected for %+v", sp)
		}
	}
	var none *sitter.Node
	if _, ok := RelevantClosure(SourceFile{Root: none}, analysis.Span{EndByte: 1}); ok {
		t.Error("selected without a tree")
	}
}
