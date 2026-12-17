package codescan

import "testing"

// The reader of the scanner has the same table (TestFunctionResult).
func TestFunctionResult(t *testing.T) {
	const closed = "Not reachable from outside: only code of the project sets the values of this function."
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
		var u scanUse
		u.Assessment.Status, u.Assessment.Reason = "completed", tc.reason
		for _, answer := range tc.answers {
			u.Assessment.Resolutions = append(u.Assessment.Resolutions, savedResolution{Question: "resolve_function_origin", Answer: answer})
		}
		if got := validFunctionResult(u, scanFinding{Status: tc.status}); got != tc.valid {
			t.Errorf("%s with %v: %v", tc.status, tc.answers, got)
		}
	}
	if nativeEntryKind(entry{Kind: "function", Function: &savedFunction{}}) {
		t.Error("a function without a name is accepted")
	}
	if nativeEntryKind(entry{Kind: "function", Function: &savedFunction{Name: "f", CallsLeftOut: -1}}) {
		t.Error("a negative number of calls is accepted")
	}
}
