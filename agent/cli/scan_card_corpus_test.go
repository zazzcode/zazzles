package cli_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// cardCase is one case of the scanner's card corpus,
// scan/cli/testdata/shared-code-capture/rule2/cards/mutations.json.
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
	raw, err := os.ReadFile(filepath.Join("..", "..", "scan", "cli", "testdata", "shared-code-capture", "rule2", "cards", "mutations.json"))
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

// TestCardPacketNotes: a rule 2 report gets the notes of a rule 1 report of
// the same fixture, not the newer rule note, and its packet lists the places
// of the rule 1 report.
func TestCardPacketNotes(t *testing.T) {
	places := func(result map[string]any) []string {
		var out []string
		for _, p := range result["packets"].([]any) {
			for _, s := range p.(map[string]any)["shared_places"].([]any) {
				out = append(out, s.(map[string]any)["id"].(string))
			}
		}
		slices.Sort(out)
		return slices.Compact(out)
	}
	for _, name := range []string{"js", "py", "php", "next"} {
		old, _ := sharedPacket(t, sharedCodeCaptureBytes(t, name), nil)
		now, _ := sharedPacket(t, sharedCodeCaptureBytes(t, "rule2/"+name), nil)
		if !slices.Equal(notesOf(old), notesOf(now)) || slices.Contains(notesOf(now), sharedNewerNote) {
			t.Errorf("%s: notes %q, rule 1 %q", name, notesOf(now), notesOf(old))
		}
		if !slices.Equal(places(old), places(now)) {
			t.Errorf("%s: places differ from rule 1", name)
		}
	}
}
