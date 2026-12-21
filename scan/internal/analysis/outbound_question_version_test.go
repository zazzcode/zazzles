package analysis_test

import (
	"bytes"
	"encoding/json"
	"reflect"
	"testing"

	"github.com/zazzcode/zazzles/internal/scanmeaning"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/report"
)

func TestOutboundEarlierQuestionVersion(t *testing.T) {
	// A report of this build that holds an answer of an earlier question
	// version keeps it: the word is kept and read, never rewritten.
	a := analysis.Assessment{Status: "completed", QuestionVersion: "candidate-use-v10", Answers: map[string]string{"validation": "sufficient", "protection": "insufficient"}, Protection: "insufficient"}
	c := modelCatalog()
	u := analysis.CandidateUse{ID: "old-outbound", EntryID: c.Entries[0].ID, InvocationContextID: c.InvocationContexts[0].ID, Kind: "outbound_http_candidate", Sink: origin("old.html", 20), Assessment: a}
	data, _ := json.Marshal(analysis.AnalysisReport{SchemaVersion: analysis.ReportSchemaVersion, Entries: c.Entries, Registrations: c.Registrations, DispatchBindings: c.DispatchBindings, Callables: c.Callables, InvocationContexts: c.InvocationContexts, Uses: []analysis.CandidateUse{u}})
	var saved analysis.AnalysisReport
	if err := json.Unmarshal(data, &saved); err != nil {
		t.Fatal(err)
	}
	var html bytes.Buffer
	if err := report.HTML(&html, &saved); err != nil {
		t.Fatal(err)
	}
	report.SARIF(&saved)
	// The report is prepared as one of this run: the one derived key is the
	// answer of its check (350 C2). Nothing else of the assessment changes.
	a.ProtectionAnswer, _ = scanmeaning.ProtectionAnswer(a.Status, a.Protection, analysis.OutcomeOf(saved.Findings[0]))
	if !reflect.DeepEqual(a, saved.Uses[0].Assessment) || saved.Uses[0].Components != nil || saved.Uses[0].Assessment.RequestDigest != "" {
		t.Fatal("answer of an earlier question version rewritten")
	}
	round, _ := json.Marshal(saved)
	var again analysis.AnalysisReport
	if err := json.Unmarshal(round, &again); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(a, again.Uses[0].Assessment) {
		t.Fatal("answer changed on roundtrip")
	}
}
