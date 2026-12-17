package analysis

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"testing"
)

func TestFunctionEntry(t *testing.T) {
	at := func(line int, text string) Evidence {
		return Evidence{Kind: "source", Text: text, SHA256: fmt.Sprintf("%x", sha256.Sum256([]byte(text))),
			Span: Span{File: "worker.js", StartLine: line, EndLine: line, EndByte: len(text)}}
	}
	many := make([]Evidence, 12)
	for i := range many {
		many[i] = at(i+20, "queue.process(resize)")
	}
	e := NewFunctionEntry("entry:1", "app", "resize", at(3, "function resize(job) {}"), many, nil)
	if e.Kind != "function" || e.Name != "function resize (worker.js:3)" || len(e.Function.HandedOver) != maxFunctionLines ||
		len(e.Gaps) != 1 || e.Gaps[0].Kind != FunctionOriginGap || !AroundHandler(e.Gaps[0]) {
		t.Fatalf("entry %+v", e)
	}
	if err := validateEntryPoint(e, entryCatalogIndex{}); err != nil {
		t.Fatal(err)
	}
	claim := claimEntry(e, e.ID)
	if inputString(claim.Operation) != "resize" || inputString(claim.SourcePath) != "worker.js" || !completeClaimEntry(claim) {
		t.Errorf("claim %+v", claim)
	}
	unnamed := NewFunctionEntry("entry:2", "app", "", at(3, "(job) => {}"), nil, nil)
	if completeClaimEntry(claimEntry(unnamed, unnamed.ID)) || !strings.Contains(unnamed.Name, "(no name)") {
		t.Error("a function without a name is no complete identity")
	}
	for name, broken := range map[string]func(*EntryPoint){
		"no metadata":         func(e *EntryPoint) { e.Function = nil },
		"no name":             func(e *EntryPoint) { e.Function = &FunctionEntryMetadata{} },
		"metadata of a route": func(e *EntryPoint) { e.HTTP = &HTTPEntryMetadata{} },
		"a line without a place": func(e *EntryPoint) {
			e.Function = &FunctionEntryMetadata{Name: "resize", HandedOver: []Evidence{{Text: "x"}}}
		},
	} {
		v := e
		if broken(&v); validateEntryPoint(v, entryCatalogIndex{}) == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	if !KnownEntryKind("function") {
		t.Error("the kind cannot be selected")
	}
}
