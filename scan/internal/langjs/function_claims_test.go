package langjs

import (
	"os"
	"path/filepath"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// A kind of step that nobody has judged for a function entry is not read, also on a node that
// is plain syntax.
func TestStepsReadRefusesAnUnknownKind(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "app.js"), []byte("function job (m) { exec('ls ' + m.a) }\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	ps, err := newParsers()
	if err != nil {
		t.Fatal(err)
	}
	s := &moduleSet{root: root, parsers: ps, modules: map[string]*sourceModule{}, allowed: map[string]bool{"app.js": true}}
	m, err := s.load("app.js")
	if err != nil {
		t.Fatal(err)
	}
	var sum *sitter.Node
	walkNodes(m.tree.RootNode(), func(n *sitter.Node) {
		if n.Kind() == "binary_expression" {
			sum = n
		}
	})
	for kind, want := range map[string]bool{"expression": true, "property_read": true, "request_call": false, "string_conversion": false, "a_new_kind": false} {
		u := &analysis.CandidateUse{Dependencies: []analysis.Dependency{{Transfers: []analysis.Evidence{m.evidence(kind, sum)}}}}
		if got := s.stepsRead(u); got != want {
			t.Errorf("%s: got %v, want %v", kind, got, want)
		}
	}
}
