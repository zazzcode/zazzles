package langjs

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

const logImports = `import winston from 'winston';
import pino from 'pino';
const w = winston.createLogger({});
const p = pino({name: 'blue'});
`

// logExample selects the call itself, independently of any factory calls.
func logExample(t testing.TB, source, text string) (*flow, *sitter.Node) {
	t.Helper()
	f, calls := independentCalls(t, source)
	var found *sitter.Node
	for _, call := range calls {
		if call.Utf8Text(f.module.src) == text {
			if found != nil {
				t.Fatalf("repeated call %q", text)
			}
			found = call
		}
	}
	if found == nil {
		t.Fatalf("missing call %q", text)
	}
	return f, found
}

// Expect the selected binding at its original byte position, including
// the file digest. A comment-free binding has no separate model text.
func checkLogBinding(t *testing.T, f *flow, call *sitter.Node, source, text string) {
	t.Helper()
	got, ok := f.logSink(call, call.ChildByFieldName("function"))
	want := analysis.Evidence{}
	if text != "" {
		start := strings.Index(source, text)
		if start < 0 || strings.Count(source, text) != 1 {
			t.Fatalf("need one occurrence of %q", text)
		}
		line := strings.Count(source[:start], "\n") + 1
		want = analysis.Evidence{Kind: "logger_binding", Text: text,
			SHA256: fmt.Sprintf("%x", sha256.Sum256([]byte(source))),
			Span:   analysis.Span{File: "calls.js", StartByte: start, EndByte: start + len(text), StartLine: line, EndLine: line}}
	}
	if got != want || ok != (text != "") {
		t.Errorf("got %+v, %t, want %+v, %t", got, ok, want, text != "")
	}
}

// TestJSLogMethods checks the original subsets against all three receivers.
// A shared method on p must still try Pino after Winston misses.
func TestJSLogMethods(t *testing.T) {
	for _, tc := range []struct {
		method                 string
		console, winston, pino bool
	}{
		{"debug", true, true, true},
		{"error", true, true, true},
		{"info", true, true, true},
		{"warn", true, true, true},
		{"log", true, true, false},
		{"trace", true, false, true},
		{"http", false, true, false},
		{"silly", false, true, false},
		{"verbose", false, true, false},
		{"fatal", false, false, true},
		{"Info", false, false, false},
		{"traceMore", false, false, false},
		{"unknown", false, false, false},
	} {
		for _, r := range []struct {
			name, binding string
			ok            bool
		}{
			{"console", "console." + tc.method, tc.console},
			{"w", "winston.createLogger({})", tc.winston},
			{"p", "pino({name: 'blue'})", tc.pino},
		} {
			method := r.name + "." + tc.method
			t.Run(method, func(t *testing.T) {
				source := logImports + method + "()"
				f, call := logExample(t, source, method+"()")
				want := ""
				if r.ok {
					want = r.binding
				}
				checkLogBinding(t, f, call, source, want)
			})
		}
	}
}

func TestJSLogBindings(t *testing.T) {
	for _, tc := range []struct{ name, source, call, want string }{
		{"shadow", "function run(console){console.log()}", "console.log()", ""},
		{"module", "const console={}; console.trace()", "console.trace()", ""},
		{"nested", "obj.console.info()", "obj.console.info()", ""},
		{"computed", "console['info']()", "console['info']()", ""},
		{"bare", "info()", "info()", ""},
		{"unbound", "unknown.info()", "unknown.info()", ""},
		{"factory", logImports + "pino.info()", "pino.info()", ""},
		{"reassigned", logImports + "p = other; p.info()", "p.info()", ""},
		{"local", logImports + "function run(w){w.warn()}", "w.warn()", ""},
		{"import", "import winston from 'winston'; winston.verbose()", "winston.verbose()", "import winston from 'winston';"},
		{"child", logImports + "const c = p.child({}); c.trace()", "c.trace()", "p.child({})"},
		{"sibling", logImports + "const other = pino({name: 'red'}); other.info()", "other.info()", "pino({name: 'red'})"},
		{"grandchild", logImports + "const a=p.child({}); const b=a.child({}); b.fatal()", "b.fatal()", "a.child({})"},
		{"tooDeep", logImports + "const a=p.child({}); const b=a.child({}); const c=b.child({}); c.fatal()", "c.fatal()", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, call := logExample(t, tc.source, tc.call)
			checkLogBinding(t, f, call, tc.source, tc.want)
		})
	}
	t.Run("noSet", func(t *testing.T) {
		for _, tc := range []struct{ call, want string }{
			{"console.info()", "console.info"}, {"w.info()", ""}, {"p.debug()", ""},
		} {
			source := logImports + tc.call
			f, call := logExample(t, source, tc.call)
			f.set = nil
			checkLogBinding(t, f, call, source, tc.want)
		}
	})
}
