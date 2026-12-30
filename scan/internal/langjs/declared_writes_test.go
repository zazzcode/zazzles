package langjs

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
)

// TestDeclaredWriteReceivers pins the three original lists independently.
// Each row runs on all three receivers, including the missing combinations.
func TestDeclaredWriteReceivers(t *testing.T) {
	for _, tt := range []struct {
		method, model, instance, collection string
		modelValues                         int
	}{
		{"update", "update", "update", "update", 1},
		{"destroy", "delete", "delete", "", 0},
		{"increment", "update", "", "", 2},
		{"decrement", "update", "", "", 2},
		{"save", "", "update", "", 0},
		{"remove", "", "", "delete", 0},
		{"Update", "", "", "", 0},
		{"updateOne", "", "", "", 0},
		{"missing", "", "", "", 0},
	} {
		t.Run(tt.method, func(t *testing.T) {
			for _, c := range []struct {
				name, args, op, subject string
				values                  int
			}{
				{"Card", "({title: label}, {where: {id: key}, by: 2})", tt.model, "model:Card", tt.modelValues},
				{"row", "({title: label})", tt.instance, "model:Card", map[string]int{"update": 1}[tt.method]},
				{"db.cards", "({id: key}, {title: label})", tt.collection, "collection:cards", map[string]int{"update": 1}[tt.method]},
			} {
				t.Run(c.name, func(t *testing.T) {
					s, m, call, read := writeMethodExample(t, c.name+"."+tt.method+c.args)
					fn := enclosingFunction(call)
					p := plainOrDestructuredParameters(fn, m.src)
					known := map[string]bool{authzSpanKey(m.evidence("x", call).Span): true}
					var collections map[string]bool
					if c.name == "db.cards" {
						if _, ok := s.authzSelectorOf(m, call, p, nil); ok {
							t.Error("unexpected unbound collection")
						}
						collections = known
					}
					sel, ok := s.authzSelectorOf(m, call, p, collections)
					if ok != (c.op != "") || sel.operation != c.op || ok && sel.subject != c.subject || len(sel.written) != c.values {
						t.Errorf("got %t, %q, %q, %d values, want operation %q on %q, %d values", ok, sel.operation, sel.subject, len(sel.written), c.op, c.subject, c.values)
					}
					if got := s.generatedStorageCall(m, call); got != (c.name == "Card" && c.op != "") {
						t.Errorf("generated storage = %t", got)
					}
					if got := instanceWritten(m, fn, read); got != (c.name == "row" && c.op != "") {
						t.Errorf("instance written = %t", got)
					}
					if c.name == "Card" && tt.method == "update" {
						both, ok := s.authzSelectorOf(m, call, p, known)
						if !ok || both.subject != "collection:Card" || !both.document {
							t.Error("collection lost precedence")
						}
					}
				})
			}
		})
	}
}

// TestDeclaredWritePositions checks both array positions, including the
// separate first-argument rule for aggregate.
func TestDeclaredWritePositions(t *testing.T) {
	const array = "[{ $set: {title: label} }]"
	for _, tt := range []struct {
		method   string
		position int
	}{
		{"update", 2}, {"updateOne", 2}, {"updateMany", 2}, {"findOneAndUpdate", 2},
		{"aggregate", 1}, {"UpdateOne", 0}, {"remove", 0}, {"missing", 0},
	} {
		t.Run(tt.method, func(t *testing.T) {
			for i, args := range []string{array, "{}, " + array} {
				_, m, call, _ := writeMethodExample(t, "db.cards."+tt.method+"("+args+")")
				got := expressionPositions(m, call, []operandValue{{callNames: []string{"label"}}})
				if i+1 != tt.position {
					if len(got) != 0 {
						t.Errorf("unexpected match on argument %d", i+1)
					}
					continue
				}
				want := "an update pipeline"
				if tt.position == 1 {
					want = "an aggregation pipeline"
				}
				if len(got) != 1 || !strings.Contains(got[0].text, want) {
					t.Errorf("expected %q on argument %d, got %v", want, i+1, got)
				}
			}
		})
	}
}

func writeMethodExample(t testing.TB, text string) (*moduleSet, *sourceModule, *sitter.Node, *sitter.Node) {
	t.Helper()
	root := t.TempDir()
	src := `import { Model } from 'sequelize'
class Card extends Model {}
function show(key, label) {
  const row = Card.findByPk(1)
  ` + text + `
}`
	if err := os.WriteFile(filepath.Join(root, "cards.js"), []byte(src), 0600); err != nil {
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
	var call, read *sitter.Node
	walkCalls(m.tree.RootNode(), func(n *sitter.Node) {
		switch n.Utf8Text(m.src) {
		case text:
			call = n
		case "Card.findByPk(1)":
			read = n
		}
	})
	if call == nil || read == nil {
		t.Fatalf("missing calls for %s", text)
	}
	return s, m, call, read
}

// BenchmarkJSModelWrite includes the existing receiver and argument work
// on pre-parsed calls. A separate table test checks lookup allocations.
func BenchmarkJSModelWrite(b *testing.B) {
	var cases []func()
	for _, text := range []string{
		"Card.update({}, {where: {id: key}})", "row.save()",
		"db.cards.remove({id: key})", "Card.missing({})",
	} {
		s, m, call, _ := writeMethodExample(b, text)
		p := plainOrDestructuredParameters(enclosingFunction(call), m.src)
		var collections map[string]bool
		if strings.HasPrefix(text, "db.cards.") {
			collections = map[string]bool{authzSpanKey(m.evidence("x", call).Span): true}
		}
		cases = append(cases, func() { s.authzSelectorOf(m, call, p, collections) })
	}
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		cases[i&3]()
		i++
	}
}
