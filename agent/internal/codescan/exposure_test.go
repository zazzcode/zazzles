package codescan

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/internal/scanmeaning"
)

// The records of the cards capture by the last digits of their use ID.
const (
	likeConfirmed = "95bc0c" // completed, confirmed_vulnerability
	likePractice  = "323cee" // completed, protected_for_claim, with a recorded practice basis
	likeReview    = "7266e2" // not judged
	likeProtected = "dc2128" // completed, protected_for_claim
)

// exposeRecord gives the record whose use ID ends in like the final status
// confirmed_data_exposure, and the places that list it the same status.
func exposeRecord(t *testing.T, r map[string]any, like string) (use, finding map[string]any) {
	t.Helper()
	for i, v := range r["uses"].([]any) {
		if u := v.(map[string]any); strings.HasSuffix(u["id"].(string), like) {
			use, finding = u, r["findings"].([]any)[i].(map[string]any)
		}
	}
	if use == nil || finding["use_id"] != use["id"] {
		t.Fatalf("the capture has no record %s", like)
	}
	presentAs(r, finding, "confirmed_data_exposure", "finding")
	return use, finding
}

// presentAs changes the final status of one record wherever the report holds
// it.
func presentAs(r, finding map[string]any, status, recordType string) {
	finding["status"], finding["record_type"] = status, recordType
	statuses := map[string]string{}
	for _, v := range r["findings"].([]any) {
		f := v.(map[string]any)
		statuses[f["use_id"].(string)] = f["status"].(string)
	}
	restateSharedPlaces(r, statuses)
}

// TestReadExposure is 350.1 for the Agent's reader: the eighth final status is
// read with each basis of a repair, as a finding only, and never as the word
// of an assessment. The scanner's TestSavedExposure applies the same edits.
func TestReadExposure(t *testing.T) {
	t.Parallel()
	raw := sharedCodeCapture(t, "cards")
	assessment := func(use map[string]any) map[string]any { return use["assessment"].(map[string]any) }
	// A record without the fact that makes its SQL text a poor practice, and
	// without a saved strategy, which is optional.
	judgedOnly := func(use, finding map[string]any) {
		delete(finding, "strategy")
		use["gaps"] = slices.DeleteFunc(use["gaps"].([]any), func(g any) bool { return g.(map[string]any)["kind"] == "query_text_interpolated" })
	}
	for name, change := range map[string]func(r map[string]any){
		"completed confirmation":                   func(r map[string]any) { judgedOnly(exposeRecord(t, r, likeConfirmed)) },
		"completed confirmation with its strategy": func(r map[string]any) { exposeRecord(t, r, likeConfirmed) },
		"completed poor practice": func(r map[string]any) {
			use, finding := exposeRecord(t, r, likeConfirmed)
			judgedOnly(use, finding)
			assessment(use)["finding_status"] = "poor_practice"
		},
		"recorded practice beside another answer": func(r map[string]any) { exposeRecord(t, r, likePractice) },
		"recorded practice without a request": func(r map[string]any) {
			use, finding := exposeRecord(t, r, likePractice)
			use["assessment"], finding["assessment_state"] = map[string]any{"status": "not_run"}, "not_run"
		},
		"recorded practice after a failed request": func(r map[string]any) {
			use, finding := exposeRecord(t, r, likePractice)
			use["assessment"], finding["assessment_state"] = map[string]any{"status": "failed", "reason": "The request failed."}, "failed"
		},
	} {
		if _, err := readSharedCodeReport(editSharedCode(t, raw, change)); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	const unsupported, join = "lacks saved support", "join is inconsistent"
	for _, tc := range []struct {
		name, message string
		change        func(r map[string]any)
	}{
		{"no basis", unsupported, func(r map[string]any) { judgedOnly(exposeRecord(t, r, likeReview)) }},
		{"a protected claim", unsupported, func(r map[string]any) { exposeRecord(t, r, likeProtected) }},
		{"a confirmation with a blocking gap", unsupported, func(r map[string]any) {
			use, finding := exposeRecord(t, r, likeConfirmed)
			judgedOnly(use, finding)
			assessment(use)["blocking_gaps"] = []any{map[string]any{"kind": "work_limit", "detail": "limit", "at": use["sink"].(map[string]any)["span"]}}
		}},
		{"a failed confirmation", unsupported, func(r map[string]any) {
			use, finding := exposeRecord(t, r, likeConfirmed)
			judgedOnly(use, finding)
			assessment(use)["status"], finding["assessment_state"] = "failed", "failed"
		}},
		{"another record type", unsupported, func(r map[string]any) {
			_, finding := exposeRecord(t, r, likeConfirmed)
			finding["record_type"] = "analysis"
		}},
		{"a raw assessment word", "invalid saved assessment status", func(r map[string]any) {
			use, _ := exposeRecord(t, r, likeConfirmed)
			assessment(use)["finding_status"] = "confirmed_data_exposure"
		}},
		{"a raw word of a path group", "invalid assessment path group", func(r map[string]any) {
			use, _ := exposeRecord(t, r, likeConfirmed)
			assessment(use)["path_groups"] = []any{map[string]any{"group": 0.0, "key": "example", "dependencies": []any{0.0}, "status": "completed", "finding_status": "confirmed_data_exposure"}}
		}},
		{"a misspelt status", join, func(r map[string]any) {
			_, finding := exposeRecord(t, r, likeConfirmed)
			finding["status"] = "confirmed_exposure"
		}},
		{"another status beside a completed confirmation", unsupported, func(r map[string]any) {
			_, finding := exposeRecord(t, r, likeConfirmed)
			presentAs(r, finding, "needs_review", "analysis")
			finding["strategy"].(map[string]any)["established"] = false
		}},
	} {
		if _, err := readSharedCodeReport(editSharedCode(t, raw, tc.change)); err == nil || !strings.Contains(err.Error(), tc.message) {
			t.Errorf("%s: %v, want %q", tc.name, err, tc.message)
		}
	}
}

// TestExposureStatusTables holds the Agent's own reading of each final status:
// its strategy and its outcome in a saved packet. A status outside the list is
// never a repair.
func TestExposureStatusTables(t *testing.T) {
	repairs := []string{"confirmed_vulnerability", "confirmed_data_exposure", "poor_practice"}
	for _, status := range append(scanmeaning.FinalStatuses(), "a_new_status") {
		repair := slices.Contains(repairs, status)
		if strategyEstablished(status) != repair || savedOutcome(status).Repair() != repair {
			t.Errorf("%s: established %v, outcome %s", status, strategyEstablished(status), savedOutcome(status).Words())
		}
		primary, basis := "keep-secrets-out-of-output", "practice_rule"
		choice := &savedStrategy{Primary: &primary, Also: []string{}, Matched: map[string]string{}, Established: repair, Basis: &basis}
		if want := status == "poor_practice" || status == "confirmed_data_exposure"; validSavedStrategy(choice, scanUse{Kind: "log_sink_candidate"}, status) != want {
			t.Errorf("a practice rule beside %s: accepted %v", status, !want)
		}
		// When the assessment set the status, no rule did.
		for _, said := range []string{"confirmed_vulnerability", "poor_practice", "needs_evidence"} {
			want := (status == "poor_practice" || status == "confirmed_data_exposure") && !scanmeaning.StatusFromAssessment(status, "completed", said, false)
			if validSavedStrategy(choice, scanUse{Kind: "log_sink_candidate", Assessment: assessment{Status: "completed", FindingStatus: said}}, status) != want {
				t.Errorf("a practice rule beside %s, judged %s: accepted %v", status, said, !want)
			}
		}
	}
	// The writer names a practice rule exactly when the status asks for a
	// repair and the assessment did not set it. The reader holds both
	// directions for each basis, and a blocking gap counts as it does there.
	// Without a practice rule the basis is the one the selector table selects
	// for a log record: its answer when the assessment completed, else its
	// kind. The matched answers are the selected ones under every basis.
	primary := "keep-secrets-out-of-output"
	blocker := []gap{{Kind: "evidence_missing"}}
	answers := map[string]string{"log_exposure": "vulnerable"}
	for _, tc := range []struct {
		name, status string
		a            assessment
		rule         bool
	}{
		{"an exposure, not judged", "confirmed_data_exposure", assessment{Status: "not_run"}, true},
		{"an exposure, failed", "confirmed_data_exposure", assessment{Status: "failed", FindingStatus: "confirmed_vulnerability", Answers: answers}, true},
		{"an exposure, judged open", "confirmed_data_exposure", assessment{Status: "completed", FindingStatus: "needs_evidence", Answers: answers}, true},
		{"an exposure, confirmed", "confirmed_data_exposure", assessment{Status: "completed", FindingStatus: "confirmed_vulnerability", Answers: answers}, false},
		{"an exposure, judged a poor practice", "confirmed_data_exposure", assessment{Status: "completed", FindingStatus: "poor_practice", Answers: answers}, false},
		{"an exposure, confirmed with a blocker", "confirmed_data_exposure", assessment{Status: "completed", FindingStatus: "confirmed_vulnerability", Answers: answers, Blocking: blocker}, true},
		{"an exposure, judged a poor practice with a blocker", "confirmed_data_exposure", assessment{Status: "completed", FindingStatus: "poor_practice", Answers: answers, Blocking: blocker}, true},
		{"a poor practice, not judged", "poor_practice", assessment{Status: "not_run"}, true},
		{"a poor practice, judged protected", "poor_practice", assessment{Status: "completed", FindingStatus: "protected_for_claim", Answers: answers}, true},
		{"a poor practice, judged so", "poor_practice", assessment{Status: "completed", FindingStatus: "poor_practice", Answers: answers}, false},
		{"a poor practice, judged so with a blocker", "poor_practice", assessment{Status: "completed", FindingStatus: "poor_practice", Answers: answers, Blocking: blocker}, false},
		{"a vulnerability, confirmed", "confirmed_vulnerability", assessment{Status: "completed", FindingStatus: "confirmed_vulnerability", Answers: answers}, false},
		{"a review", "needs_review", assessment{Status: "not_run"}, false},
		{"a review, judged open", "needs_evidence", assessment{Status: "completed", FindingStatus: "needs_evidence", Answers: answers}, false},
	} {
		for _, basis := range []string{"practice_rule", "kind", "fact", "answer"} {
			choice := &savedStrategy{Primary: &primary, Also: []string{}, Matched: map[string]string{}, Established: strategyEstablished(tc.status), Basis: &basis}
			selected := "kind"
			if tc.a.Status == "completed" {
				choice.Matched, selected = answers, "answer"
			}
			want := basis == selected
			if tc.rule {
				want = basis == "practice_rule"
			}
			if validSavedStrategy(choice, scanUse{Kind: "log_sink_candidate", Assessment: tc.a}, tc.status) != want {
				t.Errorf("%s, basis %s: accepted %v", tc.name, basis, !want)
			}
		}
	}
}

// TestExposureManifest: the intake repairs an exposure and counts it under its
// own status, and the manifest's closed map holds that status, spelt as the
// report spells it and with the same total.
func TestExposureManifest(t *testing.T) {
	source := filepath.Join("..", "..", "..", "scan", "testdata", "remediation", "shared-helper", "reference", "before")
	findings := editSharedCode(t, readTestFile(t, source, "findings.json"), func(r map[string]any) {
		for _, v := range r["findings"].([]any) {
			presentAs(r, v.(map[string]any), "confirmed_data_exposure", "finding")
		}
	})
	inspectWith := func(statuses map[string]any) (Intake, error) {
		marker := editSharedCode(t, readTestFile(t, source, "scan-run.json"), func(m map[string]any) {
			artifact := m["artifact"].(map[string]any)
			artifact["sha256"], artifact["bytes"] = digest(findings), len(findings)
			m["coverage"].(map[string]any)["counts"].(map[string]any)["findings_by_status"] = statuses
		})
		var plain any
		if err := json.Unmarshal(marker, &plain); err != nil {
			t.Fatal(err)
		}
		marker, err := canonical(plain)
		if err != nil {
			t.Fatal(err)
		}
		dir := t.TempDir()
		for name, data := range map[string][]byte{"findings.json": findings, "scan-run.json": marker} {
			if err := os.WriteFile(filepath.Join(dir, name), data, 0o600); err != nil {
				t.Fatal(err)
			}
		}
		return Inspect(Request{Schema: Schema, Mode: "inspect", BundleDir: dir})
	}
	result, err := inspectWith(map[string]any{"confirmed_data_exposure": 2})
	if err != nil {
		t.Fatal(err)
	}
	if c := result.Counts; c.Repair != 2 || c.Investigate+c.Preserve+c.Context != 0 || !maps.Equal(c.FindingsByStatus, map[string]int{"confirmed_data_exposure": 2}) {
		t.Errorf("counts %+v", c)
	}
	for _, item := range result.Items {
		if item.Action != "repair" || item.Status != "confirmed_data_exposure" {
			t.Errorf("%s has the action %s", item.Status, item.Action)
		}
	}
	for name, statuses := range map[string]map[string]any{
		"the parent's totals": {"confirmed_vulnerability": 2},
		"a misspelt key":      {"confirmed_exposure": 2},
		"an outcome key":      {"exposed": 2},
		"a stale total":       {"confirmed_data_exposure": 1, "confirmed_vulnerability": 1},
		"a zero beside it":    {"confirmed_data_exposure": 2, "poor_practice": 0},
	} {
		if result, err := inspectWith(statuses); err == nil || len(result.Items) != 0 {
			t.Errorf("%s: read with %d items", name, len(result.Items))
		}
	}
}

// TestExposureProblemOrder is 350.5 for the problems of one item: a
// vulnerability and an exposure tie, so the place decides for a setting or an
// entry and the type decides at one place of a card. Both come before a poor
// practice.
func TestExposureProblemOrder(t *testing.T) {
	at := func(line int) evidence {
		return evidence{Span: span{File: "lib/a.js", StartLine: line, StartByte: 10 * line, EndByte: 10*line + 5}}
	}
	for _, exposedFirst := range []bool{false, true} {
		early, late := scanmeaning.OutcomeConfirmed, scanmeaning.OutcomeExposed
		if exposedFirst {
			early, late = late, early
		}
		a := &homeProblem{at: at(3), typ: "z-type", worst: early, records: []int{0}}
		b := &homeProblem{at: at(7), typ: "a-type", worst: late, records: []int{1}}
		poor := &homeProblem{at: at(1), typ: "a-type", worst: scanmeaning.OutcomePoorPractice, records: []int{2}}
		for _, kind := range []string{repairSetting, repairRoute} {
			if compareProblems(kind, a, b) >= 0 || compareProblems(kind, b, a) <= 0 || compareProblems(kind, b, poor) >= 0 || compareProblems(kind, poor, a) <= 0 {
				t.Errorf("%s at the first line of a %s: the problems do not tie on urgency before a poor practice", early.Words(), kind)
			}
		}
		// On a card the place stands first, then the urgency, then the type.
		same := &homeProblem{at: at(3), typ: "a-type", worst: late, records: []int{3}}
		below := &homeProblem{at: at(3), typ: "0-type", worst: scanmeaning.OutcomePoorPractice, records: []int{4}}
		if compareProblems(repairCard, same, a) >= 0 || compareProblems(repairCard, a, same) <= 0 || compareProblems(repairCard, a, below) >= 0 || compareProblems(repairCard, poor, a) >= 0 {
			t.Errorf("%s with the later type on a card: the type does not decide the tie", early.Words())
		}
	}
}
