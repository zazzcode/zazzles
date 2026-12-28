package langjava

import (
	_ "embed"
	"fmt"
	"slices"
	"strings"
	"testing"

	java "github.com/tree-sitter/tree-sitter-java/bindings/go"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// ConstantResults.java beside the file says how a real JDK made it.
//
//go:embed testdata/constant-results/results.tsv
var constantResults string

// shown writes a value as the results file does.
func (c fixed) shown() (kind, text string) {
	if !c.known {
		return "none", ""
	}
	for name, k := range fixedKinds {
		if k == c.kind && !strings.Contains(name, ".") {
			kind = name
		}
	}
	if c.kind != fixedString && c.kind != fixedBoolean {
		return kind, fmt.Sprint(c.n)
	}
	text, _ = c.text()
	var out strings.Builder
	for _, r := range text {
		if r < ' ' || r == 0xFFFF {
			fmt.Fprintf(&out, `\u%04x`, r)
		} else {
			out.WriteRune(r)
		}
	}
	return kind, out.String()
}

func TestJavaConstantResults(t *testing.T) {
	parser, err := parse.OpenParser(java.Language())
	if err != nil {
		t.Fatal(err)
	}
	defer parser.Close()
	rows := strings.Split(strings.TrimSuffix(constantResults, "\n"), "\n")
	if len(rows) < 10000 {
		t.Fatalf("only %d rows", len(rows))
	}
	failures := 0
	var unread []string // Java that the grammar does not read. A file with it has no record at all.
	for _, row := range rows {
		part := strings.Split(row, "\t")
		if len(part) != 3 {
			t.Fatalf("row %q", row)
		}
		// An expression is the first value of x, and statements are as they stand.
		body := part[0]
		statements := strings.HasSuffix(body, ";")
		if !statements {
			body = "Object x = " + body + ";"
		}
		s := &source{raw: []byte("class C { void m() { " + body + " } }"), remaining: maxExpansion}
		tree := parser.Parse(s.raw, nil)
		if tree.RootNode().HasError() {
			tree.Close()
			unread = append(unread, part[0])
			continue
		}
		m := codeChildren(codeChildren(tree.RootNode())[0].ChildByFieldName("body"))[0]
		w := &valueWalk{src: s, out: &analysis.AnalysisReport{}, written: &written{uses: map[string]bool{}, gaps: map[gapPlace]bool{}}}
		f := &flow{valueWalk: w, account: newAccount(&method{class: &class{src: s}, body: m.ChildByFieldName("body")}), env: map[string]*value{}}
		var got fixed
		if nodes := codeChildren(m.ChildByFieldName("body")); statements {
			for _, n := range nodes {
				f.statement(n)
			}
			got = f.env["x"].fixed
		} else {
			got = f.constant(codeChildren(nodes[0])[1].ChildByFieldName("value"))
		}
		tree.Close()
		if kind, text := got.shown(); kind != part[1] || text != part[2] {
			if failures++; failures <= 20 {
				t.Errorf("%s is %s %q, and Java gives %s %q", part[0], kind, text, part[1], part[2])
			}
		}
	}
	// An octal number with an underscore after its first zero.
	if !slices.Equal(unread, []string{"0_17"}) {
		t.Errorf("%d rows are not read by the grammar: %q", len(unread), unread)
	}
	if failures > 0 {
		t.Errorf("%d of %d rows differ", failures, len(rows))
	}
}
