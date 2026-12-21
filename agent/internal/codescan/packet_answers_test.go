package codescan

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func answerDetail(choice string, confidence *float64, probabilities ...any) savedAnswerDetail {
	d := savedAnswerDetail{Choice: choice, Confidence: confidence}
	for n := 0; n+1 < len(probabilities); n += 2 {
		d.Probabilities = append(d.Probabilities, struct {
			Value       string  `json:"value"`
			Probability float64 `json:"probability"`
		}{probabilities[n].(string), probabilities[n+1].(float64)})
	}
	return d
}

// TestScanPacketModelAnswers covers AC-1 to AC-3: rows, their source and
// whether the answers set the item's status.
func TestScanPacketModelAnswers(t *testing.T) {
	judged := assessment{Status: "completed", FindingStatus: "confirmed_vulnerability", QuestionVersion: "contract-v1",
		Answers: map[string]string{"request_control": "operator", "injection_protection": "vulnerable", "operation": "read"},
		AnswerDetails: map[string]savedAnswerDetail{
			"request_control": answerDetail("operator", new(0.45), "operator", 0.47, "data_only", 0.41, "none", 0.12),
			// A detail without a saved answer is not a row.
			"orphan": answerDetail("x", new(0.9)),
		}}
	reused := judged
	reused.DeduplicatedFrom = "use-origin"
	groups := judged
	groups.PathGroups = []savedPathGroup{
		{Group: 0, Key: "path-a", Status: "completed", FindingStatus: "needs_evidence"},
		{Group: 1, Key: "path-b", Status: "not_run"},
		{Group: 2, Key: "path-c", Status: "completed", FindingStatus: "confirmed_vulnerability"},
		{Group: 3, Key: "path-d", Status: "completed", FindingStatus: "confirmed_vulnerability"},
	}
	groupsUnconfirmed := judged
	groupsUnconfirmed.FindingStatus = "needs_evidence"
	groupsUnconfirmed.PathGroups = []savedPathGroup{
		{Group: 0, Key: "path-a", Status: "failed"},
		{Group: 1, Key: "path-b", Status: "completed", FindingStatus: "needs_evidence"},
		{Group: 2, Key: "path-c", Status: "completed", FindingStatus: "protected_for_claim"},
	}
	failed := judged
	failed.Status = "failed"
	practice := assessment{Status: "completed", FindingStatus: "needs_evidence", QuestionVersion: "contract-v1",
		Answers: map[string]string{"validation": "uncertain"}}
	practiceJudged := practice
	practiceJudged.FindingStatus = "poor_practice"
	blocked := judged
	blocked.Blocking = []gap{{Kind: "unresolved_call"}}
	document := judged
	document.QuestionVersion = "document-operation-v3"
	documentV2 := judged
	documentV2.QuestionVersion = "document-operation-v2"
	sqlText := judged
	sqlText.QuestionVersion = "sql-text-operation-v1"
	shapes := assessment{Status: "completed", FindingStatus: "needs_evidence", QuestionVersion: "contract-v1",
		Answers: map[string]string{"a_confidence": "yes", "b_probabilities": "low", "c_neither": "x", "d_tie": "keep", "e_only_self": "self"},
		AnswerDetails: map[string]savedAnswerDetail{
			"a_confidence":    answerDetail("yes", new(0.8)),
			"b_probabilities": answerDetail("low", nil, "low", 0.5, "high", 0.3, "mid", 0.2),
			"d_tie":           answerDetail("keep", new(0.4), "zeta", 0.3, "keep", 0.42, "alpha", 0.3, "beta", 0.1),
			"e_only_self":     answerDetail("self", nil, "self", 1.0),
		}}
	recordFrom := `{"source":"record","group_key":null}`
	for _, tc := range []struct {
		name, status, rows, from string
		fromAssessment           bool
	}{
		{"judged", "confirmed_vulnerability",
			`[{"question":"injection_protection","answer":"vulnerable","meaning":null,"probability":null,"confidence":null,"runner_up":null},` +
				`{"question":"operation","answer":"read","meaning":null,"probability":null,"confidence":null,"runner_up":null},` +
				`{"question":"request_control","answer":"operator","meaning":null,"probability":0.47,"confidence":0.45,"runner_up":{"answer":"data_only","meaning":null,"probability":0.41}}]`,
			recordFrom, true},
		{"reused", "confirmed_vulnerability",
			`[{"question":"injection_protection","answer":"vulnerable","meaning":null,"probability":null,"confidence":null,"runner_up":null},` +
				`{"question":"operation","answer":"read","meaning":null,"probability":null,"confidence":null,"runner_up":null},` +
				`{"question":"request_control","answer":"operator","meaning":null,"probability":0.47,"confidence":0.45,"runner_up":{"answer":"data_only","meaning":null,"probability":0.41}}]`,
			recordFrom, true},
		{"path groups, first confirmed", "confirmed_vulnerability",
			`[{"question":"injection_protection","answer":"vulnerable","meaning":null,"probability":null,"confidence":null,"runner_up":null},` +
				`{"question":"operation","answer":"read","meaning":null,"probability":null,"confidence":null,"runner_up":null},` +
				`{"question":"request_control","answer":"operator","meaning":null,"probability":0.47,"confidence":0.45,"runner_up":{"answer":"data_only","meaning":null,"probability":0.41}}]`,
			`{"source":"path_group","group_key":"path-c"}`, true},
		{"path groups, first completed", "needs_evidence",
			`[{"question":"injection_protection","answer":"vulnerable","meaning":null,"probability":null,"confidence":null,"runner_up":null},` +
				`{"question":"operation","answer":"read","meaning":null,"probability":null,"confidence":null,"runner_up":null},` +
				`{"question":"request_control","answer":"operator","meaning":null,"probability":0.47,"confidence":0.45,"runner_up":{"answer":"data_only","meaning":null,"probability":0.41}}]`,
			`{"source":"path_group","group_key":"path-b"}`, true},
		{"not run", "needs_evidence", `[]`, recordFrom, false},
		{"failed with answers", "needs_evidence", `[]`, recordFrom, false},
		{"scanner rule with a completed assessment", "poor_practice",
			`[{"question":"validation","answer":"uncertain","meaning":null,"probability":null,"confidence":null,"runner_up":null}]`, recordFrom, false},
		{"scanner rule without an assessment", "poor_practice", `[]`, recordFrom, false},
		// An assessment never says confirmed_data_exposure: the completed
		// confirmation or poor practice without a blocking gap is its basis.
		{"judged exposure", "confirmed_data_exposure",
			`[{"question":"injection_protection","answer":"vulnerable","meaning":null,"probability":null,"confidence":null,"runner_up":null},` +
				`{"question":"operation","answer":"read","meaning":null,"probability":null,"confidence":null,"runner_up":null},` +
				`{"question":"request_control","answer":"operator","meaning":null,"probability":0.47,"confidence":0.45,"runner_up":{"answer":"data_only","meaning":null,"probability":0.41}}]`,
			recordFrom, true},
		{"exposure judged as poor practice", "confirmed_data_exposure",
			`[{"question":"validation","answer":"uncertain","meaning":null,"probability":null,"confidence":null,"runner_up":null}]`, recordFrom, true},
		{"exposure with a blocking gap", "confirmed_data_exposure",
			`[{"question":"injection_protection","answer":"vulnerable","meaning":null,"probability":null,"confidence":null,"runner_up":null},` +
				`{"question":"operation","answer":"read","meaning":null,"probability":null,"confidence":null,"runner_up":null},` +
				`{"question":"request_control","answer":"operator","meaning":null,"probability":0.47,"confidence":0.45,"runner_up":{"answer":"data_only","meaning":null,"probability":0.41}}]`,
			recordFrom, false},
		{"exposure by a scanner rule with a completed assessment", "confirmed_data_exposure",
			`[{"question":"validation","answer":"uncertain","meaning":null,"probability":null,"confidence":null,"runner_up":null}]`, recordFrom, false},
		{"exposure by a scanner rule without an assessment", "confirmed_data_exposure", `[]`, recordFrom, false},
		{"document operation", "confirmed_vulnerability",
			`[{"question":"operation","answer":"read","meaning":null,"probability":null,"confidence":null,"runner_up":null},` +
				`{"question":"request_control","answer":"operator","meaning":OPERATOR,"probability":0.47,"confidence":0.45,"runner_up":{"answer":"data_only","meaning":DATA_ONLY,"probability":0.41}}]`,
			recordFrom, true},
		{"older document operation", "confirmed_vulnerability",
			`[{"question":"operation","answer":"read","meaning":null,"probability":null,"confidence":null,"runner_up":null},` +
				`{"question":"request_control","answer":"operator","meaning":null,"probability":0.47,"confidence":0.45,"runner_up":{"answer":"data_only","meaning":null,"probability":0.41}}]`,
			recordFrom, true},
		// operator is no answer of the SQL text protocol, so it has no
		// meaning, while its runner-up has one.
		{"sql text operation", "confirmed_vulnerability",
			`[{"question":"operation","answer":"read","meaning":null,"probability":null,"confidence":null,"runner_up":null},` +
				`{"question":"request_control","answer":"operator","meaning":null,"probability":0.47,"confidence":0.45,"runner_up":{"answer":"data_only","meaning":SQL_DATA_ONLY,"probability":0.41}}]`,
			recordFrom, true},
		{"detail shapes", "needs_evidence",
			`[{"question":"a_confidence","answer":"yes","meaning":null,"probability":null,"confidence":0.8,"runner_up":null},` +
				`{"question":"b_probabilities","answer":"low","meaning":null,"probability":0.5,"confidence":null,"runner_up":{"answer":"high","meaning":null,"probability":0.3}},` +
				`{"question":"c_neither","answer":"x","meaning":null,"probability":null,"confidence":null,"runner_up":null},` +
				`{"question":"d_tie","answer":"keep","meaning":null,"probability":0.42,"confidence":0.4,"runner_up":{"answer":"alpha","meaning":null,"probability":0.3}},` +
				`{"question":"e_only_self","answer":"self","meaning":null,"probability":1,"confidence":null,"runner_up":null}]`,
			recordFrom, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := map[string]assessment{
				"judged": judged, "reused": reused, "path groups, first confirmed": groups,
				"path groups, first completed": groupsUnconfirmed, "not run": {Status: "not_run"},
				"failed with answers": failed, "scanner rule with a completed assessment": practice,
				"scanner rule without an assessment": {Status: "not_run"}, "document operation": document,
				"older document operation": documentV2, "sql text operation": sqlText, "detail shapes": shapes,
				"judged exposure": judged, "exposure judged as poor practice": practiceJudged, "exposure with a blocking gap": blocked,
				"exposure by a scanner rule with a completed assessment": practice, "exposure by a scanner rule without an assessment": {Status: "not_run"},
			}[tc.name]
			answers := packetAnswers(a, tc.status)
			meaning := func(version, answer string) string {
				raw, _ := json.Marshal(*answerMeaning(version, "request_control", answer))
				return string(raw)
			}
			rows := strings.NewReplacer("SQL_DATA_ONLY", meaning("sql-text-operation-v1", "data_only"),
				"OPERATOR", meaning("document-operation-v3", "operator"), "DATA_ONLY", meaning("document-operation-v3", "data_only")).Replace(tc.rows)
			for label, pair := range map[string][2]any{
				"model_answers": {answers.Rows, rows}, "model_answers_from": {answers.From, tc.from},
			} {
				raw, err := json.Marshal(pair[0])
				if err != nil {
					t.Fatal(err)
				}
				if string(raw) != pair[1] {
					t.Errorf("%s = %s\nwant %s", label, raw, pair[1])
				}
			}
			if answers.StatusFromAssessment != tc.fromAssessment {
				t.Errorf("status_from_assessment = %v, want %v", answers.StatusFromAssessment, tc.fromAssessment)
			}
		})
	}
	contract := judged
	contract.QuestionVersion = "contract-v1"
	if rows := packetAnswers(contract, "confirmed_vulnerability").Rows; len(rows) != 3 || rows[0].Question != "injection_protection" {
		t.Errorf("a contract record lost its injection_protection answer: %+v", rows)
	}
}

// TestConfidenceChangesNothingElse covers AC-4 for intake and packet: saved
// scores change the model_answers rows and nothing else. Work IDs name the
// findings digest, which any byte changes, so each variant is read from its own
// files and then projected under the base digest and manifest.
func TestConfidenceChangesNothingElse(t *testing.T) {
	findings := readAssessmentFixture(t, "before/findings.json")
	manifest := readAssessmentFixture(t, "before/scan-run.json")
	var base capture
	run := func(scores func() map[string]any) (intake []byte, packets map[string]any) {
		t.Helper()
		for _, v := range findings["uses"].([]any) {
			a := v.(map[string]any)["assessment"].(map[string]any)
			details := map[string]any{}
			for q, answer := range a["answers"].(map[string]any) {
				d := scores()
				d["choice"] = answer
				for _, p := range d["probabilities"].([]any) {
					if p.(map[string]any)["value"] == "" {
						p.(map[string]any)["value"] = answer
					}
				}
				details[q] = d
			}
			a["answer_details"] = details
		}
		dir := t.TempDir()
		raw, err := canonical(findings)
		if err != nil {
			t.Fatal(err)
		}
		artifact := manifest["artifact"].(map[string]any)
		artifact["bytes"], artifact["sha256"] = len(raw), digest(raw)
		m, err := canonical(manifest)
		if err != nil {
			t.Fatal(err)
		}
		for name, data := range map[string][]byte{"findings.json": raw, "scan-run.json": m} {
			if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
				t.Fatal(err)
			}
		}
		b := new(budget)
		c, prose, err := loadCaptureForPacket(dir, b)
		if err != nil {
			t.Fatal(err)
		}
		if base.manifest == nil {
			base = c
		} else {
			c.findingsDigest, c.manifestDigest, c.manifest.Artifact = base.findingsDigest, base.manifestDigest, base.manifest.Artifact
			if c.items, c.counts, err = project(c.report, c.index, c.manifest, c.findingsDigest, b); err != nil {
				t.Fatal(err)
			}
		}
		req := Request{Schema: Schema, Mode: "inspect", BundleDir: "bundle"}
		result, err := intakeFromCapture(req, c, false, b)
		if err != nil {
			t.Fatal(err)
		}
		if intake, err = encodeIntake(result, maxResponse); err != nil {
			t.Fatal(err)
		}
		var work []string
		for _, item := range c.items {
			work = append(work, item.WorkID)
		}
		slices.Sort(work)
		selected, _, err := selectPacketItems(c, packetRequest{WorkIDs: work})
		if err != nil {
			t.Fatal(err)
		}
		built, err := buildPackets(c, prose, selected, result.Holds, intakeJudgments(c.manifest.Judgment, c.index.uses), b)
		if err != nil {
			t.Fatal(err)
		}
		raw, err = encodePacket(packetResponse{Binding: result.Binding, Pins: result.Pins, PathBase: "scan_root", Holds: []captureHold{},
			JudgmentLedger: "present", EntriesWithoutItem: []string{}, Packets: built}, maxResponse)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(raw, &packets); err != nil {
			t.Fatal(err)
		}
		return intake, packets
	}
	score := func(confidence any, own, other float64) func() map[string]any {
		return func() map[string]any {
			d := map[string]any{"probabilities": []any{
				map[string]any{"value": "", "probability": own}, map[string]any{"value": "zz_other", "probability": other}}}
			if confidence != nil {
				d["confidence"] = confidence
			}
			return d
		}
	}
	baseIntake, basePackets := run(score(0.99, 0.99, 0.01))
	baseRows := stripModelAnswers(t, basePackets)
	for _, tc := range []struct {
		name   string
		scores func() map[string]any
	}{
		{"low", score(0.05, 0.05, 0.95)},
		{"confidence missing", score(nil, 0.5, 0.5)},
		{"probabilities equal", score(0.5, 0.5, 0.5)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			intake, packets := run(tc.scores)
			if !bytes.Equal(intake, baseIntake) {
				t.Errorf("intake changed with confidence:\n%s\n%s", intake, baseIntake)
			}
			rows := stripModelAnswers(t, packets)
			if !reflect.DeepEqual(packets, basePackets) {
				t.Error("packet changed beyond model_answers")
			}
			if reflect.DeepEqual(rows, baseRows) {
				t.Error("model_answers did not follow the saved scores")
			}
		})
	}
}

// stripModelAnswers removes and returns the model_answers rows of a packet
// response, leaving every other field for comparison.
func stripModelAnswers(t *testing.T, response map[string]any) []any {
	t.Helper()
	var rows []any
	for _, v := range response["packets"].([]any) {
		p := v.(map[string]any)
		rows = append(rows, p["model_answers"])
		delete(p, "model_answers")
	}
	if len(rows) == 0 {
		t.Fatal("no packets")
	}
	return rows
}
