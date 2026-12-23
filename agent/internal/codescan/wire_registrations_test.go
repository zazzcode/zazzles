package codescan

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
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
			var rows, digests []any
			for i := range n {
				// Rows in source order, each file a file that files does not list.
				file := fmt.Sprintf("budget/%d.ts", i/64)
				if i%64 == 0 {
					digests = append(digests, map[string]any{"file": file, "sha256": strings.Repeat("ab", 32)})
				}
				rows = append(rows, map[string]any{"site_kind": "value", "site": fmt.Sprintf("%s:1-1@%d-%d", file, i, i+1), "name": nil, "result_handed": false,
					"definition": fmt.Sprintf("1-1@%d-%d", i, i+1), "runs": nil, "object_id": nil, "object_tie": "none", "entry_ids": []any{}, "placement": nil, "limits": []any{}, "lines_left_out": 0})
			}
			s["registrations"], s["objects"], s["file_digests"] = rows, []any{}, digests
		})
		_, err := readCardReport(changed)
		if (err == nil) != (n == 512) {
			t.Errorf("%d untied rows: %v", n, err)
		}
	}
}

// TestSavedRegistrationIDs pins the Agent's recipe of the registration and object IDs to
// the vector of the scanner's TestRegistrationIDs (design 2.5; review pass 2 of PR 450,
// P1): the same rows give the same IDs, and result_handed and the object change them.
func TestSavedRegistrationIDs(t *testing.T) {
	t.Parallel()
	sum := func(text string) string {
		s := sha256.Sum256([]byte(text))
		return hex.EncodeToString(s[:])
	}
	sha := strings.Repeat("ab", 32)
	site := span{File: "src/app.js", StartLine: 3, EndLine: 3, StartByte: 40, EndByte: 61}
	definition := span{File: "src/auth.js", StartLine: 1, EndLine: 4, StartByte: 0, EndByte: 90}
	object := "obj:v1:" + strings.Repeat("0", 64)
	if got, want := savedRegistrationID("value", site, sha, &definition, false, nil), "reg:v1:"+sum(`["registration","value","src/app.js","`+sha+`",40,61,"src/auth.js",0,90,false,null]`); got != want {
		t.Errorf("row with a definition: %s, want %s", got, want)
	}
	if got, want := savedRegistrationID("value", site, sha, &definition, true, &object), "reg:v1:"+sum(`["registration","value","src/app.js","`+sha+`",40,61,"src/auth.js",0,90,true,"`+object+`"]`); got != want {
		t.Errorf("row of a result handed over, on an object: %s, want %s", got, want)
	}
	if got, want := savedObjectID(site, sha), "obj:v1:"+sum(`["object","src/app.js","`+sha+`",40,61]`); got != want {
		t.Errorf("object: %s, want %s", got, want)
	}
}

// TestRegistrationIDsBothReaders: on each capture of rule 4, the Agent's reader derives
// for each row the ID that the scanner's reader derives, which the corpus lists (ids):
// no saved byte holds an ID, so this is the proof that both read the writer's ID.
func TestRegistrationIDsBothReaders(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile(filepath.Join(registrationCaptureRoot, "mutations.json"))
	var corpus struct{ IDs map[string][]string }
	if err != nil || json.Unmarshal(raw, &corpus) != nil || len(corpus.IDs) != 10 {
		t.Fatalf("registration corpus: %v", err)
	}
	for capture, want := range corpus.IDs {
		raw, err := os.ReadFile(filepath.Join(registrationCaptureRoot, "capture", capture, "findings.json"))
		if err != nil {
			t.Fatal(err)
		}
		r, err := decodeReport(raw, new(budget))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := index(r); err != nil {
			t.Fatalf("%s: %v", capture, err)
		}
		var got []string
		for _, g := range r.SharedCode.Registrations {
			got = append(got, g.id)
		}
		if len(want) == 0 || !slices.Equal(got, want) {
			t.Errorf("%s: the Agent derives %q, the scanner %q", capture, got, want)
		}
	}
}
