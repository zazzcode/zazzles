package codescan

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/internal/reportversion"
)

// registrationMutation is one case of the scanner's corpus of rule 4,
// scan/cli/testdata/registrations/mutations.json: edits at a path under shared_code.
type registrationMutation struct {
	Name    string `json:"name"`
	Capture string `json:"capture"`
	Edits   []struct {
		Op    string          `json:"op"`
		Path  []any           `json:"path"`
		Value json.RawMessage `json:"value"`
	} `json:"edits"`
	Rescan bool `json:"rescan"`
}

var registrationCaptureRoot = filepath.Join("..", "..", "..", "scan", "cli", "testdata", "registrations")

// applyRegistrationMutation applies the edits of one case to its capture, written again
// here from the corpus note so that the Agent does not share the scanner's test code.
func applyRegistrationMutation(t *testing.T, c registrationMutation) []byte {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(registrationCaptureRoot, "capture", c.Capture, "findings.json"))
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	for _, e := range c.Edits {
		var value any
		if len(e.Value) > 0 {
			if err := json.Unmarshal(e.Value, &value); err != nil {
				t.Fatal(err)
			}
		}
		parent := doc["shared_code"]
		for _, step := range e.Path[:len(e.Path)-1] {
			if key, ok := step.(string); ok {
				parent = parent.(map[string]any)[key]
			} else {
				parent = parent.([]any)[int(step.(float64))]
			}
		}
		last := e.Path[len(e.Path)-1]
		if list, ok := parent.([]any); ok {
			list[int(last.(float64))] = value
			continue
		}
		object, key := parent.(map[string]any), last.(string)
		switch e.Op {
		case "set":
			object[key] = value
		case "delete":
			delete(object, key)
		case "append":
			object[key] = append(object[key].([]any), value)
		default:
			t.Fatalf("%s: unknown edit %q", c.Name, e.Op)
		}
	}
	out, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// TestSharedCodeRegistrations is 06.5 for the Agent: each valid case of the corpus is
// read and each invalid one refused, as the scanner's reader does; only a report of
// another rule gets the rescan message.
func TestSharedCodeRegistrations(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile(filepath.Join(registrationCaptureRoot, "mutations.json"))
	var corpus struct{ Valid, Invalid []registrationMutation }
	if err != nil || json.Unmarshal(raw, &corpus) != nil || len(corpus.Valid) < 10 || len(corpus.Invalid) < 50 {
		t.Fatalf("registration corpus: %v", err)
	}
	for _, c := range corpus.Valid {
		if _, err := readCardReport(applyRegistrationMutation(t, c)); err != nil {
			t.Errorf("%s refused: %v", c.Name, err)
		}
	}
	for _, c := range corpus.Invalid {
		_, err := readCardReport(applyRegistrationMutation(t, c))
		switch {
		case err == nil:
			t.Errorf("%s accepted", c.Name)
		case reportversion.IsRescan(err) != c.Rescan:
			t.Errorf("%s: rescan message %v, want %v: %v", c.Name, !c.Rescan, c.Rescan, err)
		case testing.Verbose():
			t.Logf("%s: %v", c.Name, err)
		}
	}
}

// TestRegistrationScanBudget: a report keeps at most 512 untied rows, 64 in a file. The
// rows of other files are not listed in files, so only their spans are checked.
func TestRegistrationScanBudget(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile(filepath.Join(registrationCaptureRoot, "capture", "js", "findings.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range []int{512, 513} {
		changed := editSharedCode(t, raw, func(r map[string]any) {
			s := r["shared_code"].(map[string]any)
			var rows []any
			for i := range n {
				file, sha := fmt.Sprintf("budget/%d.ts", i/64), strings.Repeat("ab", 32)
				at := span{File: file, StartLine: 1, EndLine: 1, StartByte: i, EndByte: i + 1}
				rows = append(rows, map[string]any{"id": savedRegistrationID("value", at, sha, &at, false, nil),
					"site":       map[string]any{"kind": "value", "sha256": sha, "span": at},
					"definition": map[string]any{"name": nil, "result_handed": false, "sha256": sha, "span": at}, "object_id": nil, "object_tie": "none",
					"entry_ids": []any{}, "placement": nil, "limits": []any{}, "lines_left_out": 0})
			}
			sortRowsByID(rows)
			s["registrations"], s["objects"] = rows, []any{}
		})
		_, err := readCardReport(changed)
		if (err == nil) != (n == 512) {
			t.Errorf("%d untied rows: %v", n, err)
		}
	}
}

func sortRowsByID(rows []any) {
	for i := 1; i < len(rows); i++ {
		for j := i; j > 0 && rows[j].(map[string]any)["id"].(string) < rows[j-1].(map[string]any)["id"].(string); j-- {
			rows[j], rows[j-1] = rows[j-1], rows[j]
		}
	}
}
