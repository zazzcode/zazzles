package langjs

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
)

func independentCalls(t testing.TB, source string) (*flow, []*sitter.Node) {
	t.Helper()
	f := independentModule(t, "calls.js", source)
	m := f.module
	var calls []*sitter.Node
	walkKinds(m.tree.RootNode(), map[string]bool{"call_expression": true}, func(n *sitter.Node) { calls = append(calls, n) })
	if len(calls) == 0 {
		t.Fatal("no calls in test source")
	}
	return f, calls
}

func independentModule(t testing.TB, file, source string) *flow {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, file), []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	ps, err := newParsers()
	if err != nil {
		t.Fatal(err)
	}
	s := &moduleSet{root: root, parsers: ps, modules: map[string]*sourceModule{}, allowed: map[string]bool{file: true}}
	t.Cleanup(s.close)
	m, err := s.load(file)
	if err != nil {
		t.Fatal(err)
	}
	return &flow{set: s, module: m}
}

// TestDeclaredIndependentPairs holds the original pairs independently of the
// production table. Feed the existing call index every combination, including
// the same method on each wrong receiver.
func TestDeclaredIndependentPairs(t *testing.T) {
	groups := []struct {
		kind              callKind
		receiver, methods string
	}{
		{callPackageMember, "module:os", "hostname type release platform arch cpus totalmem freemem uptime homedir tmpdir endianness loadavg networkInterfaces userInfo"},
		{callPackageMember, "module:config", "get has"},
		{callBuiltinMethod, "builtin:JSON", "stringify"},
		{callBuiltinMethod, "builtin:Math", "abs ceil floor round trunc max min pow random sqrt sign log exp"},
		{callBuiltinMethod, "builtin:Date", "now UTC"},
		{callBuiltinMethod, "builtin:Date#instance", "toISOString toString toJSON toDateString toTimeString toLocaleString toLocaleDateString toLocaleTimeString toUTCString getTime valueOf getFullYear getMonth getDate getDay getHours getMinutes getSeconds getMilliseconds"},
		{callKnownClass, "sequelize_model", "count"},
	}
	f, calls := independentCalls(t, "sample.member(1)")
	call := calls[0]
	f.module.calls = make(map[uintptr]callResolution)
	check := func(kind callKind, receiver, method string, want bool) {
		f.module.calls[call.Id()] = callResolution{Kind: kind, Receiver: receiver, Method: method}
		if got := f.independentCall(call); got != want {
			t.Errorf("%v %q.%q independent = %v, want %v", kind, receiver, method, got, want)
		}
	}
	for _, g := range groups {
		for _, other := range groups {
			for _, method := range strings.Fields(other.methods) {
				check(g.kind, g.receiver, method, g.receiver == other.receiver)
			}
		}
		check(g.kind, g.receiver, "missing", false)
		check(g.kind, g.receiver, "", false)
	}
	for _, k := range []callKind{callDirect, callImported, callUnresolved} {
		check(k, "builtin:Date", "now", false)
	}
	check(callBuiltinMethod, "builtin:date", "now", false)
	check(callBuiltinMethod, "builtin:Date", "Now", false)
	check(callBuiltinMethod, "", "now", false)
}

// TestDeclaredIndependentBindings checks real syntax in both the witness
// compiler and flow. Only flow may populate the call index.
func TestDeclaredIndependentBindings(t *testing.T) {
	f, calls := independentCalls(t, `import os from 'node:os'
import cfg from 'config'
import { Model } from 'sequelize'
class Item extends Model {}
os.hostname()
os.get()
cfg.get('label')
cfg.has('label')
cfg.GET('label')
JSON.stringify(3)
Math.random()
Math.now()
Date.now()
Date.getTime()
new Date(3).getTime()
new Date(3).now()
Item.count()
Item.Count()
other.count()
function local(Math) { Math.random() }
`)
	checks := []struct {
		text string
		want bool
	}{
		{"os.hostname()", true}, {"os.get()", false},
		{"cfg.get('label')", true}, {"cfg.has('label')", true}, {"cfg.GET('label')", false},
		{"JSON.stringify(3)", true}, {"Math.random()", true}, {"Math.now()", false},
		{"Date.now()", true}, {"Date.getTime()", false},
		{"new Date(3).getTime()", true}, {"new Date(3).now()", false},
		{"Item.count()", true}, {"Item.Count()", false}, {"other.count()", false},
		{"Math.random()", false},
	}
	if len(calls) != len(checks) {
		t.Fatalf("got %d calls, want %d", len(calls), len(checks))
	}
	m := f.module
	compiler := jsWitnessCompiler{set: f.set, plan: &jsWitnessPlan{module: m}}
	for i, check := range checks {
		call := calls[i]
		if got := call.Utf8Text(m.src); got != check.text {
			t.Fatalf("call %d = %q, want %q", i, got, check.text)
		}
		if got := compiler.nativeCall(call, call.ChildByFieldName("function")); got != check.want {
			t.Errorf("witness %d %s = %v, want %v", i, check.text, got, check.want)
		}
		if _, ok := m.calls[call.Id()]; ok {
			t.Errorf("witness cached %s", check.text)
		}
		if got := f.independentCall(call); got != check.want {
			t.Errorf("flow %d %s = %v, want %v", i, check.text, got, check.want)
		}
		if r, ok := m.calls[call.Id()]; !ok || check.text == "Item.count()" && r.Receiver != "sequelize_model" {
			t.Errorf("unexpected call index for %s: %+v, present %t", check.text, r, ok)
		}
		if got, want := inlineRandom(m, call), check.want && check.text == "Math.random()"; got != want {
			t.Errorf("inlineRandom at call %d %s = %v, want %v", i, check.text, got, want)
		}
	}
}

// TestDeclaredIndependentSummary checks that a known call still evaluates
// both the receiver and the argument. A familiar method on the wrong receiver
// keeps the original reason.
func TestDeclaredIndependentSummary(t *testing.T) {
	for _, tt := range []struct {
		expr, reason string
		reads        uint64
	}{
		{"Math.max(a, b)", "", 3},
		{"new Date(a).getTime()", "", 1},
		{"JSON.stringify(b)", "", 2},
		{"Date.getTime()", "unmodeled_call", 0},
		{"Math.Now()", "unmodeled_call", 0},
		{"Math.max(other.pick(), 2)", "unmodeled_call", 0},
	} {
		files := map[string]string{"lib.js": "function f(a,b) { return " + tt.expr + " }"}
		c := summaryOf(t, files, "lib.js", "f")
		if c.firstReason() != tt.reason || c.reads != tt.reads {
			t.Errorf("%s: reason %q, reads %b, want %q and %b", tt.expr, c.firstReason(), c.reads, tt.reason, tt.reads)
		}
	}
}

// BenchmarkJSIndependentCall measures the ordinary cached call site across
// hits, wrong receivers, unknown methods and an unresolved name.
func BenchmarkJSIndependentCall(b *testing.B) {
	f, calls := independentCalls(b, `import os from 'node:os'
os.hostname(); Math.round(3); Date.now(); new Date().getTime()
os.round(3); Date.getTime(); Math.missing(); other.now()`)
	hits := 0
	for _, c := range calls {
		if f.independentCall(c) {
			hits++
		}
	}
	if len(calls) != 8 || hits != 4 {
		b.Fatalf("calls %d, hits %d", len(calls), hits)
	}
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		f.independentCall(calls[i&7])
		i++
	}
}

// TestDeclaredIndependentCache distinguishes a summary's read-only cache
// access from the witness compiler's fresh resolution.
func TestDeclaredIndependentCache(t *testing.T) {
	f, calls := independentCalls(t, "Math.max(1, 2)")
	m, call := f.module, calls[0]
	c := &callableSummary{module: m}
	w := summaryWalker{set: f.set, c: c}
	w.call(call)
	if len(c.local) != 0 || len(m.calls) != 0 {
		t.Fatalf("fresh summary recorded reasons %v or cached %d calls", c.local, len(m.calls))
	}

	// Pretend flow resolved a different method. A fresh read and a cache
	// hit should now disagree, and neither reader should rewrite the entry.
	entry := callResolution{Kind: callBuiltinMethod, Receiver: "builtin:Math", Method: "now"}
	m.calls = map[uintptr]callResolution{call.Id(): entry}
	w.call(call)
	if len(c.local) != 1 || c.local[0].Kind != "unmodeled_call" {
		t.Errorf("summary ignored cached miss: %v", c.local)
	}
	compiler := jsWitnessCompiler{set: f.set, plan: &jsWitnessPlan{module: m}}
	if !compiler.nativeCall(call, call.ChildByFieldName("function")) {
		t.Error("witness reused the cached miss")
	}
	if m.calls[call.Id()] != entry {
		t.Error("cached resolution changed")
	}
}

// BenchmarkJSCallKind isolates the syntax check that precedes the lookup.
func BenchmarkJSCallKind(b *testing.B) {
	_, calls := independentCalls(b, "Date.now()")
	b.ReportAllocs()
	for b.Loop() {
		calls[0].Kind()
	}
}
