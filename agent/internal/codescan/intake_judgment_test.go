package codescan

import (
	"bytes"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func TestIntakeJudgmentExecution(t *testing.T) {
	gate := &judgmentGate{Code: "request_cap", Basis: new("use_slots"), Available: new(int64(0)), Required: new(int64(1))}
	j := scanJudgment{
		Uses: []judgmentUse{
			{UseID: "a", Outcome: "reused", ReusedFrom: new("b"), InheritedOutcome: new("completed")},
			{UseID: "b", Outcome: "completed"},
			{UseID: "c", Outcome: "skipped", Reason: new("request_cap"), Gate: gate},
			{UseID: "d", Outcome: "failed", Reason: new("assessment_failed")},
			{UseID: "e", Outcome: "not_run", Reason: new("not_reached")},
		},
		Attempts: []judgmentAttempt{
			{Phase: "discovery"},
			{UseID: new("b"), Phase: "split"},
			{UseID: new("b"), Phase: "split", AttemptIndex: 1},
			{UseID: new("b"), Phase: "split", RequestIndex: 1},
			{UseID: new("b"), Phase: "follow_up"},
			{UseID: new("d"), Phase: "assessment"},
		},
	}
	want := []intakeJudgment{
		{UseID: "a", Outcome: "reused", ReusedFrom: new("b")},
		{UseID: "b", Outcome: "completed", Requests: 3, TransportAttempts: 4, Retries: 1},
		{UseID: "c", Outcome: "skipped", Reason: new("request_cap"), Gate: gate},
		{UseID: "d", Outcome: "failed", Reason: new("assessment_failed"), Requests: 1, TransportAttempts: 1},
		{UseID: "e", Outcome: "not_run", Reason: new("not_reached")},
	}
	for _, tc := range []struct {
		name          string
		group, follow string
		complete      bool
	}{
		{"all attempts accounted for", "completed", "completed", true},
		{"partial split", "not_run", "completed", false},
		{"failed follow-up", "completed", "failed", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			j.Uses[1].PrimaryGroups = []judgmentPathGroup{{Status: "completed"}, {Group: 1, Status: tc.group}}
			j.Uses[1].FollowUp = &judgmentFollowUp{Status: tc.follow}
			got := intakeJudgments(&j, nil)
			for i := range got {
				if got[i].ExecutionComplete != (i < 2 && tc.complete) {
					t.Errorf("incorrect execution state for %s", got[i].UseID)
				}
				got[i].ExecutionComplete = false
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("unexpected execution rows: %+v", got)
			}
		})
	}
}

func TestIntakeJudgmentResponseLimit(t *testing.T) {
	for _, uses := range [][]judgmentUse{{}, {{UseID: "a", Outcome: "not_run", Reason: new("judge_disabled")}}} {
		result := Intake{Judgments: intakeJudgments(&scanJudgment{Uses: uses}, nil), Items: []Item{}, Holds: []Hold{}, CarryForward: []CarryResult{}, NextSteps: []string{}}
		want, err := canonical(result)
		if err != nil || !bytes.Contains(want, []byte(`"judgments":[`)) {
			t.Fatal("missing recorded ledger", err)
		}
		if raw, err := encodeIntake(result, len(want)); err != nil || !bytes.Equal(raw, want) {
			t.Fatalf("exact bound: %v", err)
		}
		if raw, err := encodeIntake(result, len(want)-1); err == nil || raw != nil || !strings.Contains(err.Error(), "size_limit") {
			t.Fatalf("over limit returned %d bytes and %v", len(raw), err)
		}
	}
}

// Two uses of one kind can name different operation contracts. Each row carries
// its own use's saved contract, and an absent or unsafe contract stays null.
func TestIntakeJudgmentOperationContract(t *testing.T) {
	var uses map[string]scanUse
	if err := json.Unmarshal([]byte(`{
		"document": {"id": "document", "kind": "nosql_query_candidate", "api_model": {"id": "mongodb-document-query-v1", "library": "mongodb"}},
		"filter": {"id": "filter", "kind": "nosql_query_candidate", "api_model": {"id": "prisma-filter-object-v1", "library": "prisma"}},
		"unmodeled": {"id": "unmodeled", "kind": "nosql_query_candidate"},
		"unsafe": {"id": "unsafe", "kind": "nosql_query_candidate", "api_model": {"id": "../model", "library": "x"}}
	}`), &uses); err != nil {
		t.Fatal(err)
	}
	j := scanJudgment{Uses: []judgmentUse{
		{UseID: "document", Outcome: "completed"}, {UseID: "filter", Outcome: "completed"},
		{UseID: "unmodeled", Outcome: "completed"}, {UseID: "unsafe", Outcome: "completed"},
	}}
	want := map[string]*string{
		"document": new("mongodb-document-query-v1"), "filter": new("prisma-filter-object-v1"),
		"unmodeled": nil, "unsafe": nil,
	}
	for _, row := range intakeJudgments(&j, uses) {
		if !reflect.DeepEqual(row.APIModelID, want[row.UseID]) {
			t.Errorf("%s api_model_id = %v, want %v", row.UseID, row.APIModelID, want[row.UseID])
		}
	}
	raw, err := canonical(intakeJudgments(&j, uses)[2])
	if err != nil || !bytes.Contains(raw, []byte(`"api_model_id":null`)) {
		t.Fatalf("unmodeled row must keep an explicit null: %s %v", raw, err)
	}
}
