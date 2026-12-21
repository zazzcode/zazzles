package analysis

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/internal/scanmeaning"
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
		"more mentions than are saved": func(e *EntryPoint) {
			e.Function = &FunctionEntryMetadata{Name: "resize", Mentions: many}
		},
		"a mention without a place": func(e *EntryPoint) {
			e.Function = &FunctionEntryMetadata{Name: "resize", Mentions: []Evidence{{Text: "x"}}}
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
	// The reason of a record whose assessment confirmed the disclosure.
	const judged = "The content reaches the output."
	p := func(v float64) *float64 { return &v }
	type answer struct {
		value           string
		chosen, outside *float64
	}
	for _, tc := range []struct {
		name, status, reason string
		answers              []answer
		left                 int
		noValue              bool
		valid                bool
	}{
		{"outside confirms", "confirmed_vulnerability", "", []answer{{value: "outside"}}, 0, false, true},
		{"a closing answer keeps a weakness that needs no outside value", "confirmed_vulnerability", "", []answer{{value: "operator"}}, 0, false, true},
		{"cannot_tell does not confirm", "confirmed_vulnerability", "", []answer{{value: "cannot_tell"}}, 0, false, false},
		{"no answer does not confirm", "confirmed_vulnerability", "", nil, 0, false, false},
		{"two answers", "confirmed_vulnerability", "", []answer{{value: "outside"}, {value: "operator"}}, 0, false, false},
		{"an unknown word does not confirm", "confirmed_vulnerability", "", []answer{{value: "somebody"}}, 0, false, false},
		{"an exposure by a scanner rule needs no answer", "confirmed_data_exposure", "", nil, 0, false, true},
		{"a judged exposure with outside", "confirmed_data_exposure", judged, []answer{{value: "outside"}}, 0, false, true},
		{"a judged exposure with a closing answer", "confirmed_data_exposure", judged, []answer{{value: "project_code_only"}}, 0, false, true},
		{"a judged exposure without an answer", "confirmed_data_exposure", judged, nil, 0, false, false},
		{"a judged exposure with cannot_tell", "confirmed_data_exposure", judged, []answer{{value: "cannot_tell"}}, 0, false, false},
		{"a judged exposure with an unknown word", "confirmed_data_exposure", judged, []answer{{value: "somebody"}}, 0, false, false},
		{"a judged exposure with two answers", "confirmed_data_exposure", judged, []answer{{value: "outside"}, {value: "outside"}}, 0, false, false},
		{"protected with outside", "protected_for_claim", "", []answer{{value: "outside"}}, 0, false, false},
		{"protected without an answer", "protected_for_claim", "", nil, 0, false, false},
		{"closed by operator", "not_applicable", closed, []answer{{value: "operator"}}, 0, false, true},
		{"closed by project_code_only", "not_applicable", closed, []answer{{"project_code_only", p(.9), p(.05)}}, 0, false, true},
		{"closed at the limits", "not_applicable", closed, []answer{{"operator", p(.5), p(.25)}}, 0, false, true},
		{"closed by outside", "not_applicable", closed, []answer{{value: "outside"}}, 0, false, false},
		{"closed by cannot_tell", "not_applicable", closed, []answer{{value: "cannot_tell"}}, 0, false, false},
		{"closed without an answer", "not_applicable", closed, nil, 0, false, false},
		{"closed twice", "not_applicable", closed, []answer{{value: "operator"}, {value: "operator"}}, 0, false, false},
		{"closed with calls left out", "not_applicable", closed, []answer{{value: "operator"}}, 1, false, false},
		{"closed below the floor", "not_applicable", closed, []answer{{"operator", p(.49), p(.1)}}, 0, false, false},
		{"closed with outside above its ceiling", "not_applicable", closed, []answer{{"operator", p(.5), p(.5)}}, 0, false, false},
		{"closed without a value", "not_applicable", closed, []answer{{value: "operator"}}, 0, true, false},
		{"a probability above one", "needs_evidence", "", []answer{{"cannot_tell", p(1.5), nil}}, 0, false, false},
		{"a negative probability", "needs_evidence", "", []answer{{"cannot_tell", p(.9), p(-.1)}}, 0, false, false},
		{"the family's own reason", "not_applicable", "The insert has no selector.", nil, 0, false, true},
		{"review without an answer", "needs_evidence", "", nil, 0, false, true},
		{"review with cannot_tell", "needs_evidence", "", []answer{{value: "cannot_tell"}}, 0, false, true},
	} {
		u := CandidateUse{Assessment: Assessment{Status: "completed", Reason: tc.reason}}
		if !tc.noValue {
			u.Dependencies = []Dependency{{Source: Evidence{Text: "job"}}}
		}
		for _, a := range tc.answers {
			u.Assessment.Resolutions = append(u.Assessment.Resolutions, Resolution{Question: FunctionOriginQuestion, Answer: a.value, Probability: a.chosen, OutsideProbability: a.outside})
		}
		if tc.reason == judged {
			u.Assessment.FindingStatus = "confirmed_vulnerability"
		}
		if err := validateFunctionResult(u, Finding{Status: tc.status}, &FunctionEntryMetadata{Name: "f", CallsLeftOut: tc.left}); (err == nil) != tc.valid {
			t.Errorf("%s: %v", tc.name, err)
		}
	}
	// A record that carries no uses of its function, as one of a route known only by its
	// form, cannot be closed; its other results stay valid (issue 328).
	u := CandidateUse{Assessment: Assessment{Status: "completed", Reason: closed, Resolutions: []Resolution{{Question: FunctionOriginQuestion, Answer: "operator"}}},
		Dependencies: []Dependency{{Source: Evidence{Text: "job"}}}}
	if validateFunctionResult(u, Finding{Status: "not_applicable"}, nil) == nil {
		t.Error("closed without the uses of the function")
	}
	u.Assessment.Reason = ""
	if err := validateFunctionResult(u, Finding{Status: "confirmed_vulnerability"}, nil); err != nil {
		t.Errorf("a closing answer that keeps a weakness, without the uses: %v", err)
	}
}

// TestFinalSupportRefusal: the saved reader accepts only the answer Supported
// of scanmeaning.FinalSupport. Every other value is refused with a message,
// the zero value and an answer that this build does not name included, so a
// refusal added to the rule can never pass here unseen.
func TestFinalSupportRefusal(t *testing.T) {
	messages := map[string]bool{}
	for n := range 256 {
		s := scanmeaning.Support(n)
		err := finalSupportError(s)
		if (err == nil) != (s == scanmeaning.Supported) {
			t.Errorf("answer %d: %v", n, err)
		}
		if err != nil {
			if !strings.HasPrefix(err.Error(), "status: ") {
				t.Errorf("answer %d: message %q", n, err)
			}
			messages[err.Error()] = true
		}
	}
	// The five named refusals and the general one.
	if len(messages) != 6 {
		t.Errorf("%d messages, want 6", len(messages))
	}
}
