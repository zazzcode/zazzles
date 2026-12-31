package langjs

import (
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// TestJSReceiverStringUses keeps three string decisions independent even when they
// share a method name.
func TestJSReceiverStringUses(t *testing.T) {
	for _, tc := range []struct {
		method                     string
		preserves, native, neutral bool
	}{
		{"join", true, false, true},
		{"concat", true, false, false},
		{"slice", true, true, false},
		{"trim", true, true, true},
		{"includes", false, false, false},
		{"Join", false, false, false},
	} {
		t.Run(tc.method, func(t *testing.T) {
			f, n := parsedReceiverCall(t, "text.js", "text."+tc.method+"('a')")
			m := f.module
			if contentPreservingCall(n, m.src) != tc.preserves || nativeStringOperation(m, n) != tc.native || neutralStringCall(m, n) != tc.neutral {
				t.Errorf("preserving = %t, native = %t, neutral = %t", contentPreservingCall(n, m.src), nativeStringOperation(m, n), neutralStringCall(m, n))
			}
		})
	}
}

// TestJSReceiverPredicates distinguishes an index checked in a helper from a boolean
// used directly.
func TestJSReceiverPredicates(t *testing.T) {
	for _, tc := range []struct {
		method          string
		boolean, helper bool
	}{
		{"includes", true, true},
		{"indexOf", false, true},
		{"startsWith", true, false},
		{"slice", false, false},
	} {
		t.Run(tc.method, func(t *testing.T) {
			expr := "text." + tc.method + "('a')"
			f, calls := independentCalls(t, "function select(text) { const found = "+expr+"; if (found) { show(text) } }")
			if len(calls) != 2 {
				t.Fatalf("expected two calls, got %d", len(calls))
			}
			u := analysis.CandidateUse{Dependencies: receiverInput("text").deps}
			u.Sink.Span = f.module.evidence("call", calls[1]).Span
			guards, _ := f.set.interpreterGuards(&u)
			matches := 0
			for _, guard := range guards {
				if guard.Kind == "enclosing_guard" && guard.Text == expr {
					matches++
				}
			}
			if (matches == 1) != tc.boolean || matches > 1 {
				t.Errorf("boolean = %t, got %v", tc.boolean, guards)
			}

			f, calls = independentCalls(t, "function matches(text) { return "+expr+" } if (matches(word)) { show(word) }")
			if len(calls) != 3 {
				t.Fatalf("expected three calls, got %d", len(calls))
			}
			m := f.module
			u = analysis.CandidateUse{Dependencies: receiverInput("word").deps,
				Context:  []analysis.Evidence{m.evidence("enclosing_guard", calls[1])},
				Redirect: &analysis.RedirectFacts{Paths: []analysis.CommandPath{{Controls: []int{0}}}},
			}
			u.Sink.Span = m.evidence("call", calls[2]).Span
			c := analysis.Completeness{Evidence: map[string][]analysis.Evidence{}}
			f.set.redirectHelperRestrictions(&u, &c)
			got := c.Evidence["redirect_raw_substring"]
			if tc.helper && (len(got) != 1 || got[0].Text != expr) || !tc.helper && len(got) != 0 {
				t.Errorf("helper = %t, got %v", tc.helper, got)
			}
		})
	}
}
