package codescan

import "testing"

func TestJudgmentSavedProvenance(t *testing.T) {
	origin, err := loadCapture("../../../scan/testdata/remediation/shared-helper/reference/before", new(budget))
	if err != nil {
		t.Fatal(err)
	}
	if len(origin.manifest.Judgment.Guidelines) == 0 || len(origin.manifest.Judgment.QuestionVersions) == 0 {
		t.Fatal("fixture lacks saved judgment provenance")
	}
	for _, tc := range []struct {
		name string
		edit func(*scanJudgment)
	}{
		{"removed reasons", func(j *scanJudgment) { j.Reasons = j.Reasons[:0] }},
		{"invented question version", func(j *scanJudgment) { j.QuestionVersions = []string{"invented"} }},
		{"discarded guidelines", func(j *scanJudgment) { j.Guidelines = j.Guidelines[:0] }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			j := *origin.manifest.Judgment
			tc.edit(&j)
			if err := validateJudgment(j, origin.index, origin.report); err == nil {
				t.Fatal("accepted contradictory saved judgment provenance")
			}
		})
	}
}

func TestJudgmentGateAndStop(t *testing.T) {
	origin, err := loadCapture("../../../scan/testdata/remediation/shared-helper/reference/before", new(budget))
	if err != nil {
		t.Fatal(err)
	}
	id := origin.manifest.Judgment.Uses[0].UseID
	for _, tc := range []struct {
		name, outcome, reason, basis string
		available, required          int64
		skipSQL, reject              bool
	}{
		{"valid scheduler gate", "skipped", "request_cap", "use_slots", 0, 1, false, false},
		{"contradictory gate quantity", "skipped", "request_cap", "use_slots", 1, 1, false, true},
		{"invented gate basis", "skipped", "request_cap", "invented", 0, 1, false, true},
		{"wrong family gate", "skipped", "request_cap", "use_slots", 0, 1, true, true},
		{"finished judge claims stop", "not_run", "judge_stopped", "", 0, 0, false, true},
		{"failed without transport or failed assessment", "failed", "assessment_failed", "", 0, 0, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			u := origin.index.uses[id]
			u.Assessment = assessment{Status: "not_run"}
			r := origin.report
			r.Uses = []scanUse{u}
			if tc.skipSQL {
				r.Skipped = []string{"sql"}
			}
			idx := reportIndex{uses: map[string]scanUse{id: u}}
			j := *origin.manifest.Judgment
			j.Attempts = []judgmentAttempt{}
			base := 0
			j.FollowUpBase = &base
			row := judgmentUse{UseID: id, Outcome: tc.outcome, Reason: nonempty(tc.reason),
				ComponentDigest: nonempty(u.Components.Digest), PrimaryGroups: []judgmentPathGroup{}}
			if tc.outcome == "skipped" {
				row.Gate = &judgmentGate{Code: tc.reason, Basis: nonempty(tc.basis), Available: &tc.available, Required: &tc.required}
			}
			j.Uses = []judgmentUse{row}
			j.QuestionVersions = []string{}
			j.Reasons = []string{"guidelines_digest_unrecorded", "question_version_unrecorded", "request_digest_unrecorded"}
			counters := map[string]int{}
			for key := range j.Counts {
				counters[key] = 0
			}
			counters[tc.outcome] = 1
			j.Counts = counters
			if err := validateJudgment(j, idx, r); (err != nil) != tc.reject {
				t.Fatalf("expected rejection %v, got %v", tc.reject, err)
			}
		})
	}
}
