package langjs

import (
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// TestDeclaredFinderSuffixes pins the boundary before a method. Keep the
// expected names independent of the production table.
func TestDeclaredFinderSuffixes(t *testing.T) {
	for _, name := range []string{"findAll", "findOne", "findAndCountAll", "count", "findOrCreate"} {
		for _, prefix := range []string{".", "Model.", "v.Model.", "a.."} {
			if !sequelizeFinderName(prefix + name) {
				t.Errorf("lost %q", prefix+name)
			}
		}
		for _, other := range []string{name, "X" + name, "x." + name + "x", "x." + name + ".", "x." + strings.ToUpper(name)} {
			if sequelizeFinderName(other) {
				t.Errorf("unexpected match for %q", other)
			}
		}
	}
	for _, name := range []string{"", ".", "x.find", "x.findById", "x.findByPk", "x.findOne.call", "x.findOne()"} {
		if sequelizeFinderName(name) {
			t.Errorf("unexpected match for %q", name)
		}
	}
}

// TestDeclaredFinderSubsets distinguishes a spelling in the middleware
// list from a suffix in the collection test.
func TestDeclaredFinderSubsets(t *testing.T) {
	for _, tt := range []struct {
		name                   string
		middleware, collection bool
	}{
		{"find", true, true}, {"findOne", true, true}, {"findById", true, true},
		{"findByPk", true, false}, {"findAll", true, false},
		{"findAndCountAll", false, false}, {"findOrCreate", false, false},
		{"count", false, false}, {"FindById", false, false}, {"missing", false, false},
	} {
		if got := sensitiveMiddlewareCallees[tt.name]; got != tt.middleware {
			t.Errorf("middleware %s = %t, want %t", tt.name, got, tt.middleware)
		}
		if got := collectionWrite("rows." + tt.name); got != tt.collection || collectionWrite(tt.name) {
			t.Errorf("collection %s = %t, want %t with a dot and false without", tt.name, got, tt.collection)
		}
	}
}

// TestDeclaredFinderModelReads uses the same arguments across two models
// so reading the first argument instead of its where field is observable.
func TestDeclaredFinderModelReads(t *testing.T) {
	const both = "{label: req.query.a, where: {shade: req.query.b}}"
	for _, tt := range []struct {
		model, method, arg string
		key                string
		account, generated bool
	}{
		{"Card", "findOne", both, "shade", true, true},
		{"Card", "findAll", both, "shade", true, true},
		{"Card", "findByPk", both, "primary key", true, true},
		{"Card", "findById", both, "", false, false},
		{"Card", "find", both, "", true, false},
		{"Card", "findOne", "{label: req.query.a}", "", true, true},
		{"Card", "findByPk", "7", "primary key", false, true},
		{"Card", "findOne", "", "", false, true},
		{"Card", "FindOne", both, "", false, false},
		{"Note", "findById", both, "primary key", false, false},
		{"Note", "findOne", both, "label,where", true, false},
		{"Note", "findAll", both, "", true, false},
		{"Note", "findByPk", both, "", true, false},
		{"Note", "find", both, "", true, false},
		{"Note", "findOne", "7", "", false, false},
		{"Note", "findAndCountAll", both, "", false, false},
		{"Unknown", "findOne", both, "", false, false},
	} {
		text := tt.model + "." + tt.method + "(" + tt.arg + ")"
		t.Run(text, func(t *testing.T) {
			s, m, call := finderCall(t, text)
			handler := enclosingFunction(call)
			p := plainOrDestructuredParameters(handler, m.src)
			read, got := s.authzReadOf(m, handler, call, p)
			if keys := strings.Join(read.selector.order, ","); got != (tt.key != "") || keys != tt.key {
				t.Errorf("model read = %t %q, want %q", got, keys, tt.key)
			}
			lookup, ok := s.enumerationLookupOf(m, call, p)
			if ok != tt.account || ok && lookup.method != tt.method {
				t.Errorf("account lookup = %t %q, want membership %t for %s", ok, lookup.method, tt.account, tt.method)
			}
			if ok := s.generatedStorageCall(m, call); ok != tt.generated {
				t.Errorf("generated dispatch = %t, want %t", ok, tt.generated)
			}
		})
	}
}

// finderCall sets up two already owned models. This isolates the method
// choices from the reader's separate inference of ownership.
func finderCall(t *testing.T, text string) (*moduleSet, *sourceModule, *sitter.Node) {
	t.Helper()
	root := t.TempDir()
	writeSource(t, root, "models.js", `import {Model} from 'sequelize'
import mongoose from 'mongoose'
class Card extends Model {}
const Note=mongoose.model('Note',{})
function show(req,res){
  const row=`+text+`
  res.json(row)
}`)
	ps, err := newParsers()
	if err != nil {
		t.Fatal(err)
	}
	s := &moduleSet{root: root, parsers: ps, modules: map[string]*sourceModule{}, allowed: map[string]bool{"models.js": true}}
	t.Cleanup(s.close)
	m, err := s.load("models.js")
	if err != nil {
		t.Fatal(err)
	}
	s.owned = map[string]analysis.Evidence{"sequelize:models.js:Card": {}, "mongoose:Note": {}}
	var call *sitter.Node
	walkCalls(m.tree.RootNode(), func(n *sitter.Node) {
		if n.Utf8Text(m.src) == text {
			call = n
		}
	})
	if call == nil {
		t.Fatalf("missing call %q", text)
	}
	return s, m, call
}

// BenchmarkJSFinderSuffix measures the whole suffix check with and
// without a match, including calls with no receiver.
func BenchmarkJSFinderSuffix(b *testing.B) {
	names := []string{"Card.findAll", "Card.findOrCreate", "x.y.count", "Note.findOne", "Card.findByPk", "findOne", "rows.map", "x.get"}
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		sequelizeFinderName(names[i&7])
		i++
	}
}
