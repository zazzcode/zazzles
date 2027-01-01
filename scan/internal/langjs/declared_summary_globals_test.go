package langjs

import (
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// The two callers have different reasons for refusing a free read.
// Repeating the name distinguishes the two source positions.
func TestJSSummaryGlobalReads(t *testing.T) {
	const prefix = "function f(x, y) { "
	for _, file := range []string{"reads.js", "reads.ts"} {
		for _, name := range strings.Fields("Math JSON Number String Boolean Array Object Date Infinity NaN Promise console Other math InfinityValue") {
			t.Run(file+"/"+name, func(t *testing.T) {
				src := prefix + name + "; " + name + "; return y }"
				f := independentModule(t, file, src)
				m := f.module
				fn := m.tree.RootNode().NamedChild(0)
				c := f.set.callableSummary(m, fn)
				p := f.set.jsWitnessPlan(m, fn)
				if !c.done || !p.done || c.reads != 2 || p.reads != 2 {
					t.Fatalf("summary done %t reads %d, witness done %t reads %d", c.done, c.reads, p.done, p.reads)
				}
				switch name {
				case "Promise", "console", "Other", "math", "InfinityValue":
					for kind, reasons := range map[string][]parse.SummaryReason{"free_variable": c.reasons, "ambient_binding": p.reasons} {
						if len(reasons) != 2 {
							t.Fatalf("%s reasons %+v, want two positions", kind, reasons)
						}
						for i, reason := range reasons {
							start := len(prefix) + i*(len(name)+2)
							want := analysis.Span{File: file, StartLine: 1, EndLine: 1, StartByte: start, EndByte: start + len(name)}
							if reason.Kind != kind || reason.At != want {
								t.Errorf("reason %d got %+v, want %s at %+v", i, reason, kind, want)
							}
						}
					}
				default:
					if len(c.reasons) != 0 || len(p.reasons) != 0 {
						t.Errorf("summary %+v, witness %+v", c.reasons, p.reasons)
					}
				}
			})
		}
	}
}

// Exercise classification directly. Both callers can exclude locals
// before the classifier would see a shadowed name.
func TestJSSummaryGlobalBindings(t *testing.T) {
	for _, tc := range []struct{ name, source, want string }{
		{"global", "Math.pick()", "constant"},
		{"import", "import Math from 'other'; Math.pick()", "imported"},
		{"json", "import Math from './values.json'; check(Math + 1)", "constant"},
		{"reassignedImport", "import Math from './values.json'; Math = other; check()", "imported"},
		{"declaration", "const Math = 1; check(Math + 1)", "constant"},
		{"standalone", "const Math = 1; Math; check()", "mutable"},
		{"mutable", "let Math = 1; Math = 2; check()", "mutable"},
		{"parameter", "function f(Math){ Math.pick() }", ""},
		{"block", "function f(){ const Math = other; Math.pick() }", ""},
		{"assigned", "Math.pick(); Math = other", ""},
		{"written", "Math.pick(); Math.other = 1", ""},
		{"unrelated", "Math.pick(); other.Math = 1", "constant"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, calls := independentCalls(t, tc.source)
			if len(calls) != 1 {
				t.Fatalf("got %d calls", len(calls))
			}
			if got := moduleBindingClass(f.set, f.module, calls[0], "Math"); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

// The list of conversion names is independent of local bindings.
// The witness and conversion readers also ask different binding questions.
func TestJSSummaryGlobalBoolean(t *testing.T) {
	for _, tc := range []struct {
		name, source, want string
		listed, native     bool
	}{
		{"native", "Boolean(x)", "boolean", true, true},
		{"longer", "BooleanValue(x)", "", false, false},
		{"local", "function f(){ const Boolean = other; Boolean(x) }", "", true, false},
		// The conversion reader treats a parameter differently from a local declaration.
		{"parameter", "function f(Boolean){ Boolean(x) }", "boolean", true, false},
		{"import", "import Boolean from 'other'; Boolean(x)", "", true, false},
		{"declaration", "const Boolean = other; Boolean(x)", "", true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, calls := independentCalls(t, tc.source)
			fn := calls[0].ChildByFieldName("function")
			name := fn.Utf8Text(f.module.src)
			if got := conversionCallees[name]; got != tc.listed {
				t.Errorf("%q listed %t, want %t", name, got, tc.listed)
			}
			c := jsWitnessCompiler{set: f.set, plan: &jsWitnessPlan{module: f.module}}
			if got := c.nativeCall(calls[0], fn); got != tc.native {
				t.Errorf("%q native %t, want %t", name, got, tc.native)
			}
			ev := f.module.evidence("call", calls[0])
			if got := f.set.convertedTo([]analysis.Evidence{ev}); got != tc.want {
				t.Errorf("got %q, want %q for %q", got, tc.want, ev.Text)
			}
		})
	}
}
