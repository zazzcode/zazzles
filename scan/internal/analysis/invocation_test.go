package analysis

import "testing"

func TestInvocationWireVersion(t *testing.T) {
	for _, tc := range []struct {
		name, kind, state, version string
		accept                     bool
	}{
		{"ordinary evidence", "sql_source", "finished", "evidence-v8", true},
		{"unexpected upgrade", "sql_source", "finished", "evidence-v9", false},
		{"invocation on second use", "sql_invocation", "finished", "evidence-v9", true},
		{"missing upgrade", "sql_invocation", "finished", "evidence-v8", false},
		{"unknown version", "sql_invocation", "finished", "evidence-v10", false},
		{"stopped with invocation", "sql_invocation", "stopped", "evidence-v9", true},
		{"disabled with invocation", "sql_invocation", "disabled", "", true},
		{"disabled with identity", "sql_invocation", "disabled", "evidence-v9", false},
		{"missing version", "sql_invocation", "finished", "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			report := &AnalysisReport{Uses: []CandidateUse{
				{ID: "a"},
				{ID: "b", Context: []Evidence{{Kind: "call_binding"}, {Kind: tc.kind}}},
			}}
			reason := "not_reached"
			j := Judgment{
				Provider: new("gemini"), ReusePolicy: JudgmentReusePolicy,
				Caps: JudgmentCaps{FollowUpPercent: 100}, Stop: JudgmentStop{State: tc.state},
				Guidelines: []GuidelinesRef{}, QuestionVersions: []string{}, Attempts: []JudgmentAttempt{},
			}
			switch tc.state {
			case "disabled":
				j.Provider = nil
				j.Caps = JudgmentCaps{}
				reason = "judge_disabled"
			case "stopped":
				reason = "judge_stopped"
				j.Stop.Reason = &reason
			}
			if tc.version != "" {
				j.WireVersion = &tc.version
			}
			for _, use := range report.Uses {
				j.Uses = append(j.Uses, JudgmentUse{UseID: use.ID, Outcome: "not_run", Reason: &reason, PrimaryPathGroups: []JudgmentPathGroup{}})
			}
			j.Counts = CountJudgment(j.Uses, j.Attempts)
			j.Reasons = JudgmentReasons(&j)
			if err := ValidateJudgment(&j, report, func(string) string { return "sql" }); (err == nil) != tc.accept {
				t.Fatalf("accepted = %t, want %t: %v", err == nil, tc.accept, err)
			}
		})
	}
}
