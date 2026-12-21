package codescan

import (
	"encoding/json"
	"testing"
)

// The reader of the scanner has the same table (TestFunctionResult).
func TestFunctionResult(t *testing.T) {
	const closed = "Not reachable from outside: only code of the project sets the values of this function."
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
		var u scanUse
		u.Assessment.Status, u.Assessment.Reason = "completed", tc.reason
		if !tc.noValue {
			u.Dependencies = append(u.Dependencies, struct {
				Source     evidence   `json:"source"`
				SinkSlot   string     `json:"sink_slot"`
				StorageKey string     `json:"storage_key"`
				Transfers  []evidence `json:"transfers"`
			}{Source: evidence{Text: "job"}})
		}
		for _, a := range tc.answers {
			u.Assessment.Resolutions = append(u.Assessment.Resolutions, savedResolution{Question: "resolve_function_origin", Answer: a.value, Probability: a.chosen, OutsideProbability: a.outside})
		}
		if tc.reason == judged {
			u.Assessment.FindingStatus = "confirmed_vulnerability"
		}
		if got := validFunctionResult(u, scanFinding{Status: tc.status}, &savedFunction{Name: "f", CallsLeftOut: tc.left}); got != tc.valid {
			t.Errorf("%s: %v", tc.name, got)
		}
	}
	// A record that carries no uses of its function, as one of a route known only by its
	// form, cannot be closed; its other results stay valid (issue 328).
	var u scanUse
	if err := json.Unmarshal([]byte(`{"dependencies": [{"source": {"text": "job"}}], "assessment": {"status": "completed", "reason": "`+closed+`",
		"resolutions": [{"question": "resolve_function_origin", "answer": "operator"}]}}`), &u); err != nil {
		t.Fatal(err)
	}
	if validFunctionResult(u, scanFinding{Status: "not_applicable"}, nil) {
		t.Error("closed without the uses of the function")
	}
	u.Assessment.Reason = ""
	if !validFunctionResult(u, scanFinding{Status: "confirmed_vulnerability"}, nil) {
		t.Error("a closing answer that keeps a weakness, without the uses")
	}
	if nativeEntryKind(entry{Kind: "function", Function: &savedFunction{}}) {
		t.Error("a function without a name is accepted")
	}
	if nativeEntryKind(entry{Kind: "function", Function: &savedFunction{Name: "f", CallsLeftOut: -1}}) {
		t.Error("a negative number of calls is accepted")
	}
	if nativeEntryKind(entry{Kind: "function", Function: &savedFunction{Name: "f", Mentions: []evidence{{Text: "x"}}}}) {
		t.Error("a mention without a place is accepted")
	}
}
