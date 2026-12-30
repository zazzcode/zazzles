package langjs

import (
	"os"
	"path/filepath"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
)

// TestDeclaredSQLMethodNames checks each spelling against the original
// last-member reader. The query suffix is a separate, narrower comparison.
func TestDeclaredSQLMethodNames(t *testing.T) {
	for _, tt := range []struct {
		name              string
		statement, suffix bool
	}{
		{"db.query", true, true},
		{"db.run", true, false},
		{"db.all", true, false},
		{"db.get", true, false},
		{"db.exec", true, false},
		{"db.execute", true, false},
		{"db.raw", true, false},
		{"other.books.query", true, true},
		{"query", false, false},
		{"db.Query", false, false},
		{"db.subquery", false, false},
		{"db.prepare", false, false},
		{"db.unknown", false, false},
		{"db['query']", false, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			m, arg := statementArgument(t, tt.name+"(`card`)")
			if got := sqlStatement(m, arg); got != tt.statement {
				t.Errorf("statement = %t, want %t", got, tt.statement)
			}
			if got := queryKind(tt.name, nil, nil, nil); (got == "sql_query_candidate") != tt.suffix {
				t.Errorf("kind = %q, want query suffix %t", got, tt.suffix)
			}
		})
	}
}

// TestDeclaredSQLMethodArguments preserves the existing treatment of
// nested expressions, later arguments and values outside a call.
func TestDeclaredSQLMethodArguments(t *testing.T) {
	for _, tt := range []struct {
		text string
		want bool
	}{
		{"db.get(1, `card`)", true},
		{"db.all({title: `card`})", true},
		{"db.get(title(`card`))", false},
		{"const title = `card`", false},
	} {
		t.Run(tt.text, func(t *testing.T) {
			m, arg := statementArgument(t, tt.text)
			if got := sqlStatement(m, arg); got != tt.want {
				t.Errorf("statement = %t, want %t", got, tt.want)
			}
		})
	}
}

func statementArgument(t testing.TB, text string) (*sourceModule, *sitter.Node) {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "cards.js"), []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
	ps, err := newParsers()
	if err != nil {
		t.Fatal(err)
	}
	s := &moduleSet{root: root, parsers: ps, modules: map[string]*sourceModule{}, allowed: map[string]bool{"cards.js": true}}
	t.Cleanup(s.close)
	m, err := s.load("cards.js")
	if err != nil {
		t.Fatal(err)
	}
	var arg *sitter.Node
	walkNodes(m.tree.RootNode(), func(n *sitter.Node) {
		if n.Kind() == "template_string" {
			arg = n
		}
	})
	if arg == nil {
		t.Fatalf("missing template in %s", text)
	}
	return m, arg
}

// BenchmarkJSSQLMethod times the complete member check on pre-parsed calls.
// The table test measures lookup allocations alone.
func BenchmarkJSSQLMethod(b *testing.B) {
	var cases []func() bool
	for _, method := range []string{"query", "get", "exec", "execute", "Query", "missing", "prepare", "other"} {
		m, arg := statementArgument(b, "db."+method+"(`card`)")
		cases = append(cases, func() bool { return sqlStatement(m, arg) })
	}
	b.ReportAllocs()
	i, hits := 0, 0
	for b.Loop() {
		if cases[i&7]() {
			hits++
		}
		i++
	}
	if hits != b.N/8*4+min(b.N%8, 4) {
		b.Fatal(hits)
	}
}
