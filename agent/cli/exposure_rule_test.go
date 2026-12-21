package cli_test

import (
	"maps"
	"path/filepath"
	"strings"
	"testing"
)

// TestExposureRuleBesideAnswer reads the report that the scanner's test of
// the same name writes with a stub model: a scanner rule sets the exposure of
// a logged credential beside a completed assessment whose answer selects the
// strategy. The Agent sends it to repair, says that the assessment did not
// set the status, and carries the practice rule with the selecting answer and
// the installed card. It refuses each part of the choice that is changed.
func TestExposureRuleBesideAnswer(t *testing.T) {
	folder := filepath.Join(exposureFolder, "rule-beside-answer")
	raw, _ := savedScanObject(t, folder, "findings.json")
	_, manifest := savedScanObject(t, folder, "scan-run.json")
	dir := writeScanPair(t, raw, manifest)
	counts := runScanInspect(t, intakeRequest(dir), 0)["counts"].(map[string]any)["findings_by_status"].(map[string]any)
	if !maps.Equal(counts, map[string]any{"confirmed_data_exposure": 1.0, "needs_review": 1.0}) {
		t.Fatalf("findings_by_status = %v", counts)
	}
	ids := sortedValues(intakeWorkIDs(t, dir))
	members := rowsBy(askPacketV2(t, dir, "work_ids", ids...), "members", "work_id")
	found := false
	for _, v := range runScanPacket(t, packetRequest(intakeRequest(dir), "work_ids", ids...), 0)["packets"].([]any) {
		p := v.(map[string]any)
		if p["kind"] != "log_sink_candidate" {
			continue
		}
		found = true
		m := members[p["work_id"].(string)]
		if p["status"] != "confirmed_data_exposure" || p["action"] != "repair" || p["status_from_assessment"] != false || m["status_from_assessment"] != false || m["status"] != p["status"] {
			t.Errorf("the record is %v to %v, from the assessment %v and %v", p["status"], p["action"], p["status_from_assessment"], m["status_from_assessment"])
		}
		s := p["finding"].(map[string]any)["strategy"].(map[string]any)
		cards := s["cards"].([]any)
		if s["primary"] != "keep-secrets-out-of-output" || s["basis"] != "practice_rule" || s["established"] != true ||
			!maps.Equal(s["matched"].(map[string]any), map[string]any{"log_exposure": "vulnerable"}) || len(cards) != 1 ||
			cards[0].(map[string]any)["path"] != "references/strategies/keep-secrets-out-of-output.md" {
			t.Errorf("the strategy is %v", s)
		}
	}
	if !found {
		t.Fatal("no log record")
	}
	for name, edit := range map[string]func(strategy map[string]any){
		"without the selecting answer":       func(s map[string]any) { s["matched"] = map[string]any{} },
		"by its answer":                      func(s map[string]any) { s["basis"] = "answer" },
		"by its kind":                        func(s map[string]any) { s["basis"] = "kind" },
		"with another strategy of the table": func(s map[string]any) { s["primary"] = "bind-values" },
	} {
		_, changed := savedScanObject(t, folder, "findings.json")
		edit(capturedStrategy(changed, "log_sink_candidate"))
		code, stdout, stderr := runAgentRequest(t, []string{"scan-inspect"}, intakeRequest(writeScanPair(t, scanJSON(t, changed), manifest)))
		if code != 1 || len(stdout) != 0 || !strings.Contains(stderr, "finding strategy does not fit its status, answers and kind") {
			t.Errorf("%s: exit %d with %q", name, code, stderr)
		}
	}
}
