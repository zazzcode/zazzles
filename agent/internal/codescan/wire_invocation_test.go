package codescan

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
			r := report{Uses: []scanUse{
				{ID: "a"},
				{ID: "b", Context: []evidence{{Kind: "call_binding"}, {Kind: tc.kind}}},
			}}
			index := reportIndex{uses: map[string]scanUse{}}
			j := scanJudgment{
				Provider: nonempty("gemini"), WireVersion: nonempty(tc.version),
				ReusePolicy: "equivalent_completed_requests", FollowUpBase: new(int),
				Caps:       map[string]int{"use_limit": 0, "follow_up_percent": 100, "concurrency": 0, "max_retries": 0, "request_bytes": 0, "rpm": 0, "tpm": 0},
				Guidelines: []judgmentGuideline{}, QuestionVersions: []string{}, Attempts: []judgmentAttempt{},
				Reasons: []string{"component_digest_unrecorded", "guidelines_digest_unrecorded", "model_unrecorded", "question_version_unrecorded", "request_digest_unrecorded"},
				Counts: map[string]int{
					"completed": 0, "reused": 0, "failed": 0, "skipped": 0, "not_run": 2,
					"attempted_uses": 0, "transport_attempts": 0, "retries": 0,
					"assessment_attempts": 0, "split_attempts": 0, "follow_up_attempts": 0, "discovery_attempts": 0,
					"assessment_requests": 0, "split_requests": 0, "follow_up_requests": 0, "discovery_requests": 0,
				},
			}
			j.Stop.State = tc.state
			reason := "not_reached"
			switch tc.state {
			case "disabled":
				j.Provider = nil
				j.Caps["follow_up_percent"] = 0
				reason = "judge_disabled"
				j.Reasons[2] = reason
			case "stopped":
				reason = "judge_stopped"
				j.Stop.Reason = &reason
			}
			for _, use := range r.Uses {
				index.uses[use.ID] = use
				j.Uses = append(j.Uses, judgmentUse{UseID: use.ID, Outcome: "not_run", Reason: &reason, PrimaryGroups: []judgmentPathGroup{}})
			}
			if err := validateJudgment(j, index, r); (err == nil) != tc.accept {
				t.Fatalf("accepted = %t, want %t: %v", err == nil, tc.accept, err)
			}
		})
	}
}
