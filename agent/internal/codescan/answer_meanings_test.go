package codescan

import (
	"encoding/json"
	"testing"
)

// TestScanPacketAnswerMeanings: a row carries what the model claimed by its
// answer and by its runner-up. An unknown question version, question or
// answer gives null and no error. The response names each known question
// that has a row once, under its version, with the fixed note.
func TestScanPacketAnswerMeanings(t *testing.T) {
	const sql = "sql-components-v4"
	detail := answerDetail("vulnerable", new(0.6), "vulnerable", 0.6, "protected", 0.3, "unknown", 0.1)
	known := assessment{Status: "completed", FindingStatus: "confirmed_vulnerability", QuestionVersion: sql,
		Answers:       map[string]string{"injection_protection": "vulnerable", "protection": "insufficient", "invented": "x"},
		AnswerDetails: map[string]savedAnswerDetail{"injection_protection": detail}}
	older := known
	older.QuestionVersion = "sql-components-v1"
	strange := known
	strange.Answers = map[string]string{"injection_protection": "vulnerable_now"}
	strange.AnswerDetails = map[string]savedAnswerDetail{"injection_protection": answerDetail("vulnerable_now", nil, "vulnerable_now", 0.5, "protected", 0.5)}

	rows := packetAnswers(known, "confirmed_vulnerability")
	if rows.Version == nil || *rows.Version != sql {
		t.Fatalf("question_version = %v", rows.Version)
	}
	byQuestion := map[string]packetModelAnswer{}
	for _, r := range rows.Rows {
		byQuestion[r.Question] = r
	}
	injection := byQuestion["injection_protection"]
	if injection.Meaning == nil || *injection.Meaning != answerMeanings.Versions[sql]["injection_protection"].Answers["vulnerable"] {
		t.Errorf("answer meaning = %v", injection.Meaning)
	}
	if injection.RunnerUp == nil || injection.RunnerUp.Meaning == nil || *injection.RunnerUp.Meaning != answerMeanings.Versions[sql]["injection_protection"].Answers["protected"] {
		t.Errorf("runner-up meaning = %+v", injection.RunnerUp)
	}
	if byQuestion["protection"].Meaning == nil {
		t.Error("an answer without details lost its meaning")
	}
	if byQuestion["invented"].Meaning != nil {
		t.Errorf("an unknown question got a meaning: %q", *byQuestion["invented"].Meaning)
	}
	for name, a := range map[string]assessment{"older version": older, "unknown answer": strange} {
		for _, r := range packetAnswers(a, "confirmed_vulnerability").Rows {
			if r.Question == "injection_protection" && r.Meaning != nil {
				t.Errorf("%s: got meaning %q", name, *r.Meaning)
			}
		}
	}
	if r := packetAnswers(strange, "confirmed_vulnerability").Rows[0]; r.RunnerUp == nil || r.RunnerUp.Meaning == nil {
		t.Error("a known runner-up of an unknown answer lost its meaning")
	}
	if v := packetAnswers(assessment{Status: "failed", QuestionVersion: sql}, "needs_evidence").Version; v != nil {
		t.Errorf("an incomplete assessment names question_version %q", *v)
	}

	packets := []packet{
		{QuestionVersion: rows.Version, ModelAnswers: rows.Rows},
		{QuestionVersion: packetAnswers(older, "confirmed_vulnerability").Version, ModelAnswers: packetAnswers(older, "confirmed_vulnerability").Rows},
		{},
	}
	raw, err := json.Marshal(responseAnswerMeanings(packets))
	if err != nil {
		t.Fatal(err)
	}
	q := answerMeanings.Versions[sql]
	want, _ := json.Marshal(packetAnswerMeanings{Note: answerMeanings.Note, Questions: map[string]map[string]packetQuestion{sql: {
		"injection_protection": {Asks: q["injection_protection"].Asks, GeneralForm: true},
		"protection":           {Asks: q["protection"].Asks, GeneralForm: true},
	}}})
	if string(raw) != string(want) {
		t.Errorf("answer_meanings = %s\nwant %s", raw, want)
	}
	if empty, _ := json.Marshal(responseAnswerMeanings(nil)); string(empty) != `{"note":`+mustJSON(t, answerMeanings.Note)+`,"questions":{}}` {
		t.Errorf("empty answer_meanings = %s", empty)
	}
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}
