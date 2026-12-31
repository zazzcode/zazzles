package langjs

import (
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// TestJSCallbackGlobals checks the full set because only some callback names also
// identify globals.
func TestJSCallbackGlobals(t *testing.T) {
	want := strings.Fields("JSON Object Array String Number Math Promise console process Buffer URL URLSearchParams Date RegExp Map Set WeakMap Reflect Symbol Error Intl BigInt encodeURIComponent encodeURI escape require fetch setTimeout parseInt parseFloat Boolean structuredClone")
	if len(want) != len(languageGlobals) {
		t.Errorf("got %d globals, want %d", len(languageGlobals), len(want))
	}
	for _, name := range want {
		if !languageGlobals[name] {
			t.Errorf("missing %s", name)
		}
	}
}

// TestJSCallbackWrapper varies forwarding and shadowing independently because the
// spelling alone cannot identify a wrapper.
func TestJSCallbackWrapper(t *testing.T) {
	for _, tc := range []struct {
		name, prefix, first, body string
		ok                        bool
	}{
		{"forward", "", "a", "Promise.resolve(fn(a,b,c))", true},
		{"catch", "", "a", "Promise.resolve(fn(a,b,c)).catch(c)", true},
		{"case", "", "a", "promise.resolve(fn(a,b,c))", false},
		{"argument", "", "a", "Promise.resolve(fn(b,a,c))", false},
		{"handler", "", "a", "Promise.resolve(fn(a,b,c)).catch(a)", false},
		{"then", "", "a", "Promise.resolve(fn(a,b,c)).then(c)", false},
		{"shadow", "", "Promise", "Promise.resolve(fn(Promise,b,c))", false},
		{"variable", "const Promise=local;", "a", "Promise.resolve(fn(a,b,c))", false},
		{"definition", "function Promise(){} ", "a", "Promise.resolve(fn(a,b,c))", false},
		{"import", "import Promise from 'local';", "a", "Promise.resolve(fn(a,b,c))", false},
		{"assignment", "Promise=local;", "a", "Promise.resolve(fn(a,b,c))", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := independentModule(t, "wrapper.js", tc.prefix+"function wrap(fn){return ("+tc.first+",b,c)=>"+tc.body+"} wrap(other)")
			m := f.module
			root := m.tree.RootNode()
			call := root.NamedChild(root.NamedChildCount() - 1).NamedChild(0)
			if root.HasError() || call.Utf8Text(m.src) != "wrap(other)" || m.funcs["wrap"] == nil {
				t.Fatal(root.ToSexp())
			}
			ev, ok := f.set.transparentWrapper(m, call)
			if ok != tc.ok || ok && (ev.Kind != "wrapper_definition" || ev.Span != parse.Span(m.file, m.funcs["wrap"])) {
				t.Errorf("got %+v %t, want %t", ev, ok, tc.ok)
			}
		})
	}
}

// TestJSCallbackContinuation checks the result and the argument position separately
// because the two rules use different suffixes.
func TestJSCallbackContinuation(t *testing.T) {
	for _, tc := range []struct {
		expr                string
		continuation, first bool
	}{
		{"rows.then", true, true}, {"rows.catch", true, false}, {"rows.finally", true, false}, {"rows.map", false, true}, {"rows['then']", false, false}, {"rows.Then", false, false}, {"then", false, false}, {"rows.rethen", false, false}, {"rows.thenOne", false, false},
	} {
		t.Run(tc.expr, func(t *testing.T) {
			for _, name := range []string{"first", "second"} {
				f, call := parsedReceiverCall(t, "continuation.js", tc.expr+"((first,second)=>{return "+name+"})")
				if continuationCall(calleeOf(call), f.module.src) != tc.continuation {
					t.Error("continuation changed")
				}
				fn := call.ChildByFieldName("arguments").NamedChild(0)
				v := f.modelCallback(fn, receiverInput("rows"), tc.expr)
				want := ""
				if (name == "first") == tc.first {
					want = "rows"
				}
				checkReceiverInput(t, v, want)
			}
		})
	}
}

// TestJSCallbackTimers distinguishes the timer argument from a delay and keeps the
// broader substring check for assignments.
func TestJSCallbackTimers(t *testing.T) {
	for _, name := range []string{"setTimeout", "setImmediate", "setInterval", "nextTick", "queueMicrotask", "setTimeOut"} {
		t.Run(name, func(t *testing.T) {
			timer := name == "setTimeout" || name == "setImmediate" || name == "setInterval"
			f, call := parsedReceiverCall(t, "timer.ts", "import * as timers from 'node:timers'; timers."+name+"(fn, delay)")
			args := call.ChildByFieldName("arguments")
			for i := uint(0); i < 2; i++ {
				if f.set.nodeCompletion(f.module, call, args.NamedChild(i)) != (timer && i == 0) {
					t.Errorf("timer argument %d", i)
				}
			}
			key := "group.pre" + name + "Item"
			m := independentModule(t, "assign.js", key+"=fn").module
			if m.tree.RootNode().HasError() || interpreterMemberMutated(m, key) != timer {
				t.Errorf("wrong assignment for %s", key)
			}
		})
	}
}

// TestJSCallbackReplace keeps single and global replacements distinct where the
// caller relies on that difference.
func TestJSCallbackReplace(t *testing.T) {
	for _, tc := range []struct {
		method, mode             string
		literal, pattern, native bool
	}{
		{"replace", "strip_tags", false, true, true}, {"replaceAll", "delete_angles", true, true, false}, {"other", "", false, false, false},
	} {
		t.Run(tc.method, func(t *testing.T) {
			for _, pair := range []struct {
				args string
				want bool
			}{{`"'", "''"`, tc.literal}, {`/'/g, "''"`, tc.pattern}} {
				f, c := parsedReceiverCall(t, "words.js", "text."+tc.method+"("+pair.args+")")
				if isQuoteDoubling(f.module, c) != pair.want || nativeStringOperation(f.module, c) != tc.native {
					t.Errorf("wrong comparison for %s", pair.args)
				}
			}
			f, c := parsedReceiverCall(t, "letters.js", "text."+tc.method+"('<','')")
			if mode := replacementMode(f.module, c); mode != tc.mode {
				t.Errorf("got %q, want %q", mode, tc.mode)
			}
			f.env = map[string]value{"text": {outputHTML: true}}
			_, ok := f.templateCall(c, calleeOf(c), c.ChildByFieldName("arguments"))
			if ok != tc.native {
				t.Errorf("template handled = %t", ok)
			}
		})
	}
}

// TestJSCallbackConsumers holds the method fixed across callers because each accepts
// a different subset of names.
func TestJSCallbackConsumers(t *testing.T) {
	for _, tc := range []struct {
		name                         string
		fields, source, client, sent bool
	}{
		{"then", false, false, true, true},
		{"catch", true, true, false, false},
		{"finally", true, true, false, false},
		{"bind", true, false, false, false},
		{"subscribe", false, false, true, false},
		{"Then", false, false, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Only the item field points to an imported package. Dropping the
			// field on the way back changes which value the trace reaches.
			f, c := parsedReceiverCall(t, "fields.js", "import db from 'mongodb'; ({item:db})."+tc.name+"(fn)")
			trace := originTrace{set: f.set, seen: map[string]bool{}}
			if got := trace.call(f.module, c, []string{"item"}); got != tc.fields || got && trace.pkg != "mongodb" {
				t.Errorf("package = %q, found %t", trace.pkg, got)
			}
			f, c = parsedReceiverCall(t, "source.js", "import {PGlite} from '@electric-sql/pglite'; (new PGlite())."+tc.name+"(fn)")
			origin := f.set.pgliteSource(f.module, c, 0)
			if len(origin) > 1 || (len(origin) == 1) != tc.source || tc.source && origin[0].Text != "new PGlite()" {
				t.Errorf("source %+v", origin)
			}
			for _, arg := range []string{"x=>x", "{next:x=>x}", "{next:other}"} {
				f, c = parsedReceiverCall(t, "client.js", "rows."+tc.name+"("+arg+")")
				f.env = map[string]value{"rows": receiverInput("rows")}
				f.client = receiverClient()
				v, ok := f.clientCall(c, calleeOf(c), c.ChildByFieldName("arguments"))
				if ok != (tc.client && arg != "{next:other}") {
					t.Errorf("client handled %s = %t", arg, ok)
				}
				if ok {
					checkReceiverInput(t, v, "rows")
				}
			}
			for _, param := range []string{"row", "row,index"} {
				f := independentModule(t, "body.ts", "function read(req,res){ list()."+tc.name+"(("+param+")=>{ res.json(row) }) }")
				m := f.module
				var from, to *sitter.Node
				walkCalls(m.tree.RootNode(), func(n *sitter.Node) {
					switch n.Utf8Text(m.src) {
					case "list()":
						from = n
					case "res.json(row)":
						to = n
					}
				})
				if m.tree.RootNode().HasError() || from == nil || to == nil {
					t.Fatal("missing call")
				}
				result, comparisons := sentResult(m, m.funcs["read"], from, handlerParams{response: map[string]bool{"res": true}})
				if !tc.sent || param != "row" {
					to = nil
				}
				if len(comparisons) != 0 || to == nil && result != nil || to != nil && (result == nil || result.Id() != to.Id()) {
					t.Errorf("unexpected response for %s", param)
				}
			}
		})
	}
}

// TestJSCallbackClock distinguishes timer spelling, receiver and argument position
// from the narrower browser client check.
func TestJSCallbackClock(t *testing.T) {
	for _, name := range []string{"setTimeout", "setInterval", "setImmediate", "nextTick", "setTimeOut"} {
		for _, prefix := range []string{"", "window.", "other."} {
			expr := prefix + name
			t.Run(expr, func(t *testing.T) {
				f, call := parsedReceiverCall(t, "clock.js", expr+"(label, delay)")
				f.client = receiverClient()
				f.env = map[string]value{"label": receiverInput("label"), "delay": receiverInput("delay")}
				fn, args := calleeOf(call), call.ChildByFieldName("arguments")
				f.interpreterCall(call, fn, args)
				timer := name == "setTimeout" || name == "setInterval"
				if prefix != "other." && (timer || name == "setImmediate") {
					if len(f.uses) != 1 {
						t.Fatalf("timer records = %d", len(f.uses))
					}
					u := f.uses[0]
					if u.Code == nil || u.Code.ContractID != "js-timer-string-v1" || u.Code.Operation != expr || u.Code.ExecutionContext != "browser" || len(u.Dependencies) != 1 || u.Dependencies[0].Source.Text != "label" || u.Sink.Span != parse.Span(f.module.file, call) {
						t.Errorf("wrong timer record %+v", u)
					}
				} else if len(f.uses) != 0 {
					t.Errorf("unexpected timer record for %s", expr)
				}
				if prefix == "" {
					f.env = nil
					if _, ok := f.clientCall(call, fn, args); ok != timer {
						t.Errorf("client handled %s = %t", expr, ok)
					}
				}
			})
		}
	}
}

// TestJSCallbackSelection uses a syntax error to observe which modules get past
// the browser text filter before processing any calls.
func TestJSCallbackSelection(t *testing.T) {
	for _, word := range []string{"setTimeout", "resetTimeoutLater", "setInterval", "setImmediate", "settimeout"} {
		t.Run(word, func(t *testing.T) {
			f := independentModule(t, "clock.js", word+"(")
			if !f.module.tree.RootNode().HasError() {
				t.Fatal("expected an unfinished call")
			}
			var report analysis.AnalysisReport
			if err := f.set.browser(&report); err != nil {
				t.Fatal(err)
			}
			if word == "setTimeout" || word == "resetTimeoutLater" {
				if len(report.Gaps) != 1 || report.Gaps[0].Kind != "client_parse_error" || report.Gaps[0].At.File != "clock.js" {
					t.Errorf("unexpected selection %+v", report.Gaps)
				}
			} else if len(report.Gaps) != 0 {
				t.Errorf("unexpected selection %+v", report.Gaps)
			}
		})
	}
}

// TestJSCallbackPatterns checks two different subsets of the replacement methods.
func TestJSCallbackPatterns(t *testing.T) {
	for _, name := range []string{"replace", "replaceAll", "replaceOnce", "Replace"} {
		t.Run(name, func(t *testing.T) {
			for _, pattern := range []string{"/<item>/g", "/item/g"} {
				f, calls := independentCalls(t, "function wrap(v){return v."+name+"("+pattern+",'')} wrap(label)")
				if len(calls) != 2 || calls[1].Utf8Text(f.module.src) != "wrap(label)" {
					t.Fatal("expected inner and outer calls")
				}
				if got := f.set.htmlSanitizerCall(f.module, calls[1], 0); got != (name == "replace" && pattern == "/<item>/g") {
					t.Errorf("wrapper %s = %t", pattern, got)
				}
			}
			if got := separatorStrippingReplace("v." + name + "(/[^a-z]+/g, '_')"); got != (name == "replace" || name == "replaceAll") {
				t.Errorf("replacement match = %t", got)
			}
		})
	}
}
