package cli_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// strategyCapture is a judged report of the current scanner, pinned by the
// scanner's TestStrategyCapture, so the Agent reader reads real output.
func strategyCapture(t *testing.T) []byte {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "scan", "cli", "testdata", "strategy-capture", "findings.json"))
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

// editStrategyCapture edits the capture as a JSON object and returns its bytes.
func editStrategyCapture(t *testing.T, raw []byte, change func(report map[string]any)) []byte {
	t.Helper()
	var report map[string]any
	if err := json.Unmarshal(raw, &report); err != nil {
		t.Fatal(err)
	}
	change(report)
	return scanJSON(t, report)
}

// capturedStrategy returns the strategy object of the capture's finding of a
// kind, so an edit reaches the record it names.
func capturedStrategy(report map[string]any, kind string) map[string]any {
	for i, u := range report["uses"].([]any) {
		if u.(map[string]any)["kind"] == kind {
			return report["findings"].([]any)[i].(map[string]any)["strategy"].(map[string]any)
		}
	}
	return nil
}

// TestSavedStrategy is the Agent half of AC-6: the intake reader accepts the
// scanner's new report, an older report without strategies and an ID this
// build does not know, and rejects each malformed strategy. The scanner's
// TestSavedStrategy applies the same edits to its own reader.
func TestSavedStrategy(t *testing.T) {
	raw := strategyCapture(t)
	command := "command_execution_candidate"
	accepted := map[string][]byte{
		"new report": raw,
		"older report": editStrategyCapture(t, raw, func(report map[string]any) {
			for _, f := range report["findings"].([]any) {
				delete(f.(map[string]any), "strategy")
			}
		}),
		"unknown ID": editStrategyCapture(t, raw, func(report map[string]any) {
			capturedStrategy(report, command)["primary"] = "a-strategy-of-a-later-build"
		}),
	}
	for name, input := range accepted {
		t.Run(name, func(t *testing.T) {
			runScanInspect(t, intakeRequest(writeScanPair(t, input, nil)), 0)
		})
	}
	for _, tc := range []struct {
		name string
		edit func(map[string]any)
	}{
		{"ID with other characters", func(s map[string]any) { s["primary"] = "Constrain_the_process_call" }},
		{"ID over 64 characters", func(s map[string]any) { s["primary"] = strings.Repeat("a", 65) }},
		{"ID with a doubled hyphen", func(s map[string]any) { s["primary"] = "constrain--the-process-call" }},
		{"basis outside the list", func(s map[string]any) { s["basis"] = "guess" }},
		{"reason outside the list", func(s map[string]any) {
			s["primary"], s["basis"], s["matched"], s["reason"] = nil, nil, map[string]any{}, "because"
		}},
		{"three also", func(s map[string]any) { s["also"] = []any{"a-first-strategy", "a-second-strategy", "a-third-strategy"} }},
		{"another strategy of the table as primary", func(s map[string]any) { s["primary"] = "bind-values" }},
		{"another strategy of the table in also", func(s map[string]any) { s["also"] = []any{"bind-values"} }},
		{"also repeats the primary", func(s map[string]any) { s["also"] = []any{"constrain-the-process-call"} }},
		{"matched differs from the saved answer", func(s map[string]any) {
			s["matched"] = map[string]any{"shell_syntax_protection": "protected"}
		}},
		{"matched names an unsaved answer", func(s map[string]any) { s["matched"] = map[string]any{"executable_control": "unsafe"} }},
		{"established does not fit the status", func(s map[string]any) { s["established"] = false }},
		{"a primary beside a reason", func(s map[string]any) { s["reason"] = "no_strategy_for_kind" }},
		{"missing member", func(s map[string]any) { delete(s, "matched") }},
		{"null also", func(s map[string]any) { s["also"] = nil }},
		{"unknown member", func(s map[string]any) { s["note"] = "x" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := editStrategyCapture(t, raw, func(report map[string]any) { tc.edit(capturedStrategy(report, command)) })
			runScanInspect(t, intakeRequest(writeScanPair(t, input, nil)), 1)
		})
	}
	t.Run("null strategy", func(t *testing.T) {
		input := editStrategyCapture(t, raw, func(report map[string]any) {
			for i, u := range report["uses"].([]any) {
				if u.(map[string]any)["kind"] == command {
					report["findings"].([]any)[i].(map[string]any)["strategy"] = nil
				}
			}
		})
		runScanInspect(t, intakeRequest(writeScanPair(t, input, nil)), 1)
	})
}

// TestScanPacketStrategy is AC-9: the packet carries the saved strategy and
// the card of its primary and each also, null for an older report and a null
// card path for an unknown ID, and validates against the packet schema.
func TestScanPacketStrategy(t *testing.T) {
	schemas := &schemaSet{t: t, dir: filepath.Join("..", "..", "docs", "agent", "schema"), files: map[string]any{}}
	const schemaName = "zazzles.agent.scan-packet.v1.schema.json"
	root := schemas.file(schemaName)
	packets := func(findings []byte) map[string]map[string]any {
		dir := writeScanPair(t, findings, nil)
		result := runScanPacket(t, packetRequest(intakeRequest(dir), "work_ids", sortedValues(intakeWorkIDs(t, dir))...), 0)
		var doc any
		if err := json.Unmarshal(scanJSON(t, result), &doc); err != nil {
			t.Fatal(err)
		}
		if !schemas.valid(schemaName, root, doc) {
			t.Fatal("packet does not validate against its schema")
		}
		return packetsByFinding(result)
	}
	raw := strategyCapture(t)
	seen := map[string]bool{}
	for id, p := range packets(raw) {
		s, ok := p["finding"].(map[string]any)["strategy"].(map[string]any)
		if !ok {
			t.Fatalf("%s: no strategy in the packet of a new report", id)
		}
		primary, _ := s["primary"].(string)
		seen[primary] = true
		cards := s["cards"].([]any)
		if primary == "" || len(cards) != 1+len(s["also"].([]any)) {
			t.Fatalf("%s: strategy %v", id, s)
		}
		card := cards[0].(map[string]any)
		if card["id"] != primary || card["path"] != "references/strategies/"+primary+".md" || card["title"] == nil {
			t.Errorf("%s: card %v", id, card)
		}
		if p["kind"] == "command_execution_candidate" {
			matched := s["matched"].(map[string]any)
			if s["established"] != true || s["basis"] != "answer" || matched["shell_syntax_protection"] != "vulnerable" {
				t.Errorf("%s: %v", id, s)
			}
			// The confidence of a matched answer is in model_answers.
			found := false
			for _, row := range p["model_answers"].([]any) {
				found = found || row.(map[string]any)["question"] == "shell_syntax_protection" && row.(map[string]any)["confidence"] != nil
			}
			if !found {
				t.Errorf("%s: the matched answer has no confidence row", id)
			}
		}
	}
	if !seen["constrain-the-process-call"] || !seen["bind-values"] {
		t.Fatalf("strategies seen: %v", seen)
	}
	unknown := editStrategyCapture(t, raw, func(report map[string]any) {
		capturedStrategy(report, "command_execution_candidate")["primary"] = "a-strategy-of-a-later-build"
	})
	for id, p := range packets(unknown) {
		if p["kind"] != "command_execution_candidate" {
			continue
		}
		card := p["finding"].(map[string]any)["strategy"].(map[string]any)["cards"].([]any)[0].(map[string]any)
		if card["id"] != "a-strategy-of-a-later-build" || card["path"] != nil || card["title"] != nil {
			t.Errorf("%s: unknown card %v", id, card)
		}
	}
	older := editStrategyCapture(t, raw, func(report map[string]any) {
		for _, f := range report["findings"].([]any) {
			delete(f.(map[string]any), "strategy")
		}
	})
	for id, p := range packets(older) {
		if s, present := p["finding"].(map[string]any)["strategy"]; !present || s != nil {
			t.Errorf("%s: older report strategy = %v, want null", id, s)
		}
	}
}
