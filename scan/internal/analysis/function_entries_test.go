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
		"more lines than are saved": func(e *EntryPoint) {
			e.Function = &FunctionEntryMetadata{Name: "resize", ProjectCalls: many}
		},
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

// The reader of the Agent has the same table (TestFunctionResult).
func TestFunctionResult(t *testing.T) {
	const closed = NotFromOutside + ": only code of the project sets the values of this function."
	for _, tc := range []struct {
		status, reason string
		answers        []string
		valid          bool
	}{
		{"confirmed_vulnerability", "", []string{"outside"}, true},
		{"confirmed_vulnerability", "", []string{"operator"}, false},
		{"confirmed_vulnerability", "", nil, false},
		{"confirmed_vulnerability", "", []string{"outside", "operator"}, false},
		{"protected_for_claim", "", []string{"outside"}, false},
		{"protected_for_claim", "", nil, false},
		{"not_applicable", closed, []string{"operator"}, true},
		{"not_applicable", closed, []string{"project_code_only"}, true},
		{"not_applicable", closed, []string{"outside"}, false},
		{"not_applicable", closed, []string{"cannot_tell"}, false},
		{"not_applicable", closed, nil, false},
		{"not_applicable", closed, []string{"operator", "operator"}, false},
		{"not_applicable", "The insert has no selector.", nil, true},
		{"needs_evidence", "", nil, true},
		{"needs_evidence", "", []string{"cannot_tell"}, true},
	} {
		u := CandidateUse{Assessment: Assessment{Status: "completed", Reason: tc.reason}}
		for _, answer := range tc.answers {
			u.Assessment.Resolutions = append(u.Assessment.Resolutions, Resolution{Question: FunctionOriginQuestion, Answer: answer})
		}
		if err := validateFunctionResult(u, Finding{Status: tc.status}); (err == nil) != tc.valid {
			t.Errorf("%s with %v: %v", tc.status, tc.answers, err)
		}
	}
}
