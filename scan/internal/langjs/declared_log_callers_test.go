package langjs

import (
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// TestJSLogCallers exercises each consumer directly. Math.log is native
// for the independent result check alone. The separate source file on the
// candidate keeps the later same-function fallback out of the gap decision.
func TestJSLogCallers(t *testing.T) {
	for _, tc := range []struct {
		name, source, call      string
		logger, native, covered bool
	}{
		{"console", "", "console.trace()", true, true, true},
		{"winston", logImports, "w.http()", true, true, true},
		{"pino", logImports, "p.fatal()", true, true, true},
		{"fallback", logImports, "p.info()", true, true, true},
		{"wrongConsole", "", "console.fatal()", false, false, false},
		{"wrongWinston", logImports, "w.trace()", false, false, false},
		{"wrongPino", logImports, "p.log()", false, false, false},
		{"math", "", "Math.log(1)", false, true, false},
		{"unknown", "", "other.info()", false, false, false},
		{"written", "console = other; ", "console.log()", true, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, call := logExample(t, tc.source+tc.call, tc.call)
			m := f.module
			fn := call.ChildByFieldName("function")
			compiler := jsWitnessCompiler{set: f.set, plan: &jsWitnessPlan{module: m}}
			if got := compiler.nativeSink(call, fn); got != tc.logger {
				t.Errorf("nativeSink = %t, want %t", got, tc.logger)
			}
			if got := compiler.nativeCall(call, fn); got != tc.native {
				t.Errorf("nativeCall = %t, want %t", got, tc.native)
			}
			at := parse.Span(m.file, call)
			u := analysis.CandidateUse{Pollution: &analysis.PollutionFacts{}}
			u.Sink.Span.File = "other.js"
			gap := analysis.Gap{Kind: "input_helper_unresolved", At: at}
			if got := f.set.pollutionHelperGapCovered(&u, gap); got != tc.covered {
				t.Errorf("helper gap covered = %t, want %t", got, tc.covered)
			}
			caller := jsWitnessCaller(f.set, m, 10)
			got := caller.evalCall(call)
			want := analysis.Gap{Kind: "unknown_call_result", Detail: "logger return value is not modeled", At: at}
			if logger := len(got.gaps) == 1 && got.gaps[0] == want; logger != tc.logger {
				t.Errorf("evalCall gaps = %+v, want logger result %t", got.gaps, tc.logger)
			}
		})
	}
}

// TestJSLogMiddleware checks the narrower name set on its own. These
// calls have neither a logger binding nor any other calls to follow.
func TestJSLogMiddleware(t *testing.T) {
	for _, tc := range []struct {
		method string
		want   bool
	}{
		{"debug", true}, {"error", true}, {"info", true}, {"warn", true},
		{"verbose", true}, {"silly", true}, {"createLogger", true},
		{"log", false}, {"trace", false}, {"http", false}, {"fatal", false},
		{"Info", false}, {"unknown", false},
	} {
		for _, prefix := range []string{"", "obj."} {
			name := prefix + tc.method
			t.Run(name, func(t *testing.T) {
				f := independentModule(t, "middleware.ts", "function stage() { "+name+"() }")
				fn := f.module.tree.RootNode().NamedChild(0)
				if fn == nil || fn.Kind() != "function_declaration" {
					t.Fatal("missing middleware function")
				}
				if got := f.set.mayContainPathSink(f.module, fn); got != tc.want {
					t.Errorf("middleware %s = %t, want %t", name, got, tc.want)
				}
			})
		}
	}
}
