package analysis

import "testing"

func TestSameCallPath(t *testing.T) {
	at := func(kind string, start int) Evidence {
		return Evidence{Kind: kind, Span: Span{File: "app", StartByte: start, EndByte: start + 4}}
	}
	one, other := []Evidence{at("call_binding", 10)}, []Evidence{at("call_binding", 20)}
	deep := []Evidence{at("call_binding", 10), at("call_binding", 50)}
	if SameCallPath(one, other) || SameCallPath(one, deep) || SameCallPath(deep, []Evidence{deep[1], deep[0]}) {
		t.Error("call paths compare by their calls in order")
	}
	if !SameCallPath(nil, []Evidence{}) || !SameCallPath(deep, deep) {
		t.Error("equal paths, and an operation in the handler itself")
	}
	// The kind of the evidence differs by language; the call is the same.
	if !SameCallPath(one, []Evidence{at("helper_call", 10)}) {
		t.Error("the same call in two languages' kinds")
	}
}
