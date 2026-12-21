package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/agent/cli"
)

// TestInstalledExposureRouting is R3 of result-outcomes/01: the Agent's reader
// gives an exposure the action repair whether a scanner rule or the assessment
// established it, its Review and Protected neighbors keep theirs, and both
// installed copies of the guides send the same statuses to repair and ask for
// the proof of a confirmed item.
func TestInstalledExposureRouting(t *testing.T) {
	want := map[string]map[string]string{
		"free":   {"confirmed_data_exposure": "repair", "poor_practice": "repair", "needs_review": "investigate", "protected_for_claim": "preserve"},
		"judged": {"confirmed_data_exposure": "repair", "confirmed_vulnerability": "repair", "needs_review": "investigate", "needs_evidence": "investigate"},
	}
	for run, actions := range want {
		bundle, err := filepath.Abs(filepath.Join("..", "..", "scan", "cli", "testdata", "data-exposure", run))
		if err != nil {
			t.Fatal(err)
		}
		request, err := json.Marshal(map[string]any{"schema": "zazzles.agent.scan-intake/v1", "mode": "inspect", "bundle_dir": bundle})
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(t.TempDir(), "request.json")
		if err := os.WriteFile(path, request, 0o600); err != nil {
			t.Fatal(err)
		}
		var out, stderr bytes.Buffer
		if code := cli.Run([]string{"scan-inspect", path}, strings.NewReader(""), &out, &stderr); code != 0 {
			t.Fatalf("%s: exit %d: %s", run, code, &stderr)
		}
		var result struct {
			Items []struct{ Status, Action string }
		}
		if err := json.Unmarshal(out.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		seen := map[string]bool{}
		for _, item := range result.Items {
			seen[item.Status] = true
			if item.Action != actions[item.Status] {
				t.Errorf("%s: %s has the action %q, want %q", run, item.Status, item.Action, actions[item.Status])
			}
		}
		if len(seen) != len(actions) {
			t.Errorf("%s: the capture holds %v, want every status of %v", run, seen, actions)
		}
	}

	target := fixtureTarget(t)
	invoke(t, filepath.Join("..", ".."), target, "install", "--detected")
	for _, dir := range []string{skillDir, guidesDir} {
		t.Run(dir, func(t *testing.T) {
			body := readFixture(t, target, dir+"/references/sources.md")
			requirePhrases(t, "routing", normalizedGuide(body),
				"`confirmed_vulnerability`, `confirmed_data_exposure` and `poor_practice` enter repair",
				"an exposure enters repair also when its `protection_answer` is `not_judged`: a scanner rule can establish it without a model answer",
				"`needs_review`, `needs_evidence` and `supported_potential` enter investigation",
				"preserve protected claims as controls")
			requirePhrases(t, "proof", normalizedGuide(guideSection(t, body, "### Prove the result")),
				"a confirmed vulnerability or a confirmed data exposure needs a behavior test that fails before",
				"the structural proof never settles a confirmed data exposure")
			card := readFixture(t, target, dir+"/references/strategies/keep-secrets-out-of-output.md")
			requirePhrases(t, "check", normalizedGuide(guideSection(t, card, "## Check that it is real")),
				"in this table a confirmed data exposure counts as confirmed",
				"show with a harmless marker, before and after, that the output no longer holds it, for each caller, and that the event or response still serves its purpose")
			requirePhrases(t, "report", normalizedGuide(guideSection(t, card, "## Prove it")),
				"report the source correction apart from any review of logs already written, their retention and credential rotation",
				"never state that those happened")
		})
	}
}
