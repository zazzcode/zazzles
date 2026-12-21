package cli

import (
	"bytes"
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	reportpkg "github.com/zazzcode/zazzles/scan/internal/report"
)

// exposureRuleFolder holds a one-route application and the pinned report,
// with its receipt, of a scan whose stub model says that the logged
// credential is exposed and that it cannot tell whether it is redacted.
var exposureRuleFolder = filepath.Join(exposureRoot, "rule-beside-answer")

// TestExposureRuleBesideAnswer is the one record of the strategy index that
// no other scan writes: a scanner rule sets the exposure beside a completed
// assessment whose answer selects the strategy. The log policy does not
// accept the answers, so the assessment asks for evidence; the rule proves
// the disclosure by itself. The strategy names the practice rule as its basis
// and the selecting answer as matched, and the scanner's reader holds both.
// The Agent's TestExposureRuleBesideAnswer reads the same capture.
func TestExposureRuleBesideAnswer(t *testing.T) {
	stub := exposureStubAnswers(t, map[string]string{"data_class": "credential", "content_exposure": "yes", "redaction": "unknown", "log_exposure": "vulnerable"})
	findings, manifest := scanExposureApp(t, exposureRuleFolder, stub, "--judge", "openai", "--judge-model", "gpt-6-luna", "--only-family", "logging")
	for name, got := range map[string][]byte{analysis.RunFindingsName: findings, analysis.RunManifestName: manifest} {
		path := filepath.Join(exposureRuleFolder, name)
		if *updateDataExposure {
			if err := os.WriteFile(path, got, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		pinned, err := os.ReadFile(path)
		if err != nil || !bytes.Equal(pinned, got) {
			t.Fatalf("%s differs from the scanner's output (%v); run go test ./scan/cli -run TestExposureRuleBesideAnswer -update-data-exposure", name, err)
		}
	}
	saved, err := analysis.ReadSaved(findings)
	if err != nil {
		t.Fatal(err)
	}
	if err := reportpkg.ValidateSavedGroups(saved); err != nil {
		t.Fatal(err)
	}
	index := -1
	for i, u := range saved.Uses {
		if u.Kind == "log_sink_candidate" {
			if index >= 0 {
				t.Fatal("more than one log record")
			}
			index = i
		}
	}
	if index < 0 {
		t.Fatal("no log record")
	}
	f, a := saved.Findings[index], saved.Uses[index].Assessment
	s := f.Strategy
	if f.Status != "confirmed_data_exposure" || f.RecordType != "finding" || a.Status != "completed" || a.FindingStatus != "needs_evidence" || a.Answers["log_exposure"] != "vulnerable" {
		t.Fatalf("the record is %s (%s) beside an assessment %s with %s and the answers %v", f.Status, f.RecordType, a.Status, a.FindingStatus, a.Answers)
	}
	if s == nil || s.Primary == nil || *s.Primary != "keep-secrets-out-of-output" || len(s.Also) != 0 || !s.Established || s.Basis == nil || *s.Basis != analysis.StrategyBasisPracticeRule ||
		!maps.Equal(s.Matched, map[string]string{"log_exposure": "vulnerable"}) {
		raw, _ := json.Marshal(s)
		t.Fatalf("the strategy is %s", raw)
	}
	dir := t.TempDir()
	writeCoverageFixture(t, dir, analysis.RunFindingsName, string(findings))
	validateCoveragePair(t, dir, manifest, "")
	checkSavedExports(t, findings, true)

	// The reader holds each part of the choice on the scanner's own record.
	for _, tc := range []struct {
		name, refusal string
		edit          func(strategy map[string]any)
	}{
		{"without the selecting answer", "strategy.matched: not the answers that select the strategy", func(s map[string]any) { s["matched"] = map[string]any{} }},
		{"by its answer", "strategy.basis: a scanner rule, not the assessment, set the status", func(s map[string]any) { s["basis"] = "answer" }},
		{"by its kind", "strategy.basis: a scanner rule, not the assessment, set the status", func(s map[string]any) { s["basis"] = "kind" }},
		{"with another strategy of the table", "strategy.primary: not the strategy that the answers, codes and kind select", func(s map[string]any) { s["primary"] = "bind-values" }},
	} {
		var doc map[string]any
		decodeCoverageFixture(t, findings, &doc)
		tc.edit(doc["findings"].([]any)[index].(map[string]any)["strategy"].(map[string]any))
		changed, err := json.Marshal(doc)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := analysis.ReadSaved(changed); err == nil || !bytes.Contains([]byte(err.Error()), []byte(tc.refusal)) {
			t.Errorf("%s: %v, want the refusal %q", tc.name, err, tc.refusal)
		}
	}
}
