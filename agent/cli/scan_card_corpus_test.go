package cli_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// cardCase is one case of the scanner's card corpus,
// scan/cli/testdata/shared-code-capture/rule3/cards/mutations.json.
type cardCase struct {
	Name    string         `json:"name"`
	Capture string         `json:"capture"`
	Strip   bool           `json:"strip"`
	Set     map[string]any `json:"set"`
	Delete  []string       `json:"delete"`
	Budget  bool           `json:"budget"`
}

func cardCaseBytes(t *testing.T, c cardCase) []byte {
	t.Helper()
	report := decodeSaved(t, sharedCodeCaptureBytes(t, c.Capture))
	if c.Strip {
		delete(report, "shared_code")
		return scanJSON(t, report)
	}
	s := report["shared_code"].(map[string]any)
	for _, key := range c.Delete {
		delete(s, key)
	}
	for key, value := range c.Set {
		s[key] = value
	}
	if c.Budget {
		card := s["cards"].([]any)[0].(map[string]any)
		ids := make([]any, 1_000_001)
		for n := range ids {
			ids[n] = card["place_ids"].([]any)[0]
		}
		card["place_ids"] = ids
	}
	return scanJSON(t, report)
}

// TestCardMutationCorpus runs the card corpus through scan-inspect and
// scan-packet: a valid case is read and its responses carry no card, an
// invalid one fails with empty output, as both readers decide.
func TestCardMutationCorpus(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile(filepath.Join("..", "..", "scan", "cli", "testdata", "shared-code-capture", "rule3", "cards", "mutations.json"))
	var corpus struct{ Valid, Invalid []cardCase }
	if err != nil || json.Unmarshal(raw, &corpus) != nil || len(corpus.Valid) == 0 || len(corpus.Invalid) == 0 {
		t.Fatalf("card corpus: %v", err)
	}
	for _, c := range corpus.Valid {
		t.Run(c.Name, func(t *testing.T) {
			dir := writeScanPair(t, cardCaseBytes(t, c), nil)
			inspect := runScanInspectBytes(t, intakeRequest(dir), 0)
			result, _ := sharedPacket(t, cardCaseBytes(t, c), nil)
			for _, out := range [][]byte{inspect, scanJSON(t, result)} {
				// Strategy cards are another thing; a saved card has a card:v1 ID.
				if bytes.Contains(out, []byte(`"card:v1:`)) || bytes.Contains(out, []byte(`"included_pages"`)) || bytes.Contains(out, []byte(`"place_ids"`)) {
					t.Fatal("a response carries the card index")
				}
			}
		})
	}
	work := map[string][]string{}
	for _, c := range corpus.Invalid {
		t.Run(c.Name, func(t *testing.T) {
			if work[c.Capture] == nil {
				work[c.Capture] = sortedValues(intakeWorkIDs(t, writeScanPair(t, sharedCodeCaptureBytes(t, c.Capture), nil)))
			}
			dir := writeScanPair(t, cardCaseBytes(t, c), nil)
			runScanInspectBytes(t, intakeRequest(dir), 1)
			runScanPacketBytes(t, packetRequest(intakeRequest(dir), "work_ids", work[c.Capture]...), 1)
		})
	}
}
