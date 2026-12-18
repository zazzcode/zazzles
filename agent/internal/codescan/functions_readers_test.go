package codescan

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// functionMutation is one change of the scanner's
// testdata/operation-function/mutations.json, which the scanner's reader test
// applies too.
type functionMutation struct {
	Name    string         `json:"name"`
	Capture string         `json:"capture"`
	At      string         `json:"at"`
	Set     map[string]any `json:"set"`
	Delete  []string       `json:"delete"`
}

// TestFunctionReaders gives the Agent's reader each change of the scanner's
// corpus: the valid ones are read, the others refused, as the scanner's
// reader does.
func TestFunctionReaders(t *testing.T) {
	root := filepath.Join("..", "..", "..", "scan", "cli", "testdata", "operation-function")
	var corpus struct{ Valid, Invalid []functionMutation }
	raw, err := os.ReadFile(filepath.Join(root, "mutations.json"))
	if err != nil || json.Unmarshal(raw, &corpus) != nil || len(corpus.Invalid) == 0 {
		t.Fatalf("corpus: %v", err)
	}
	for _, valid := range []bool{true, false} {
		list := corpus.Invalid
		if valid {
			list = corpus.Valid
		}
		for _, m := range list {
			t.Run(m.Name, func(t *testing.T) {
				capture, err := os.ReadFile(filepath.Join(root, "capture-"+m.Capture+".json"))
				if err != nil {
					t.Fatal(err)
				}
				r, err := decodeReport(mutateFunctionCapture(t, capture, m), new(budget))
				if err == nil {
					_, err = index(r)
				}
				if valid != (err == nil) {
					t.Fatalf("valid %v: %v", valid, err)
				}
				if testing.Verbose() && err != nil {
					t.Log(err)
				}
			})
		}
	}
}

// mutateFunctionCapture applies one change of the corpus to a capture.
func mutateFunctionCapture(t *testing.T, capture []byte, m functionMutation) []byte {
	t.Helper()
	var doc map[string]any
	if err := json.Unmarshal(capture, &doc); err != nil {
		t.Fatal(err)
	}
	rows, _ := doc["functions"].([]any)
	uses := doc["uses"].([]any)
	rowNamed := func(name string) map[string]any {
		for _, f := range rows {
			if f := f.(map[string]any); f["name"] == name {
				return f
			}
		}
		t.Fatalf("no row %s", name)
		return nil
	}
	var target map[string]any
	switch {
	case m.At == "strip":
		delete(doc, "functions")
		for _, u := range uses {
			delete(u.(map[string]any), "function_id")
		}
		target = doc
	case m.At == "report":
		target = doc
	case strings.HasPrefix(m.At, "fn:"):
		target = rowNamed(strings.TrimPrefix(m.At, "fn:"))
	case strings.HasPrefix(m.At, "use:"):
		id := rowNamed(strings.TrimPrefix(m.At, "use:"))["id"]
		for _, u := range uses {
			if u := u.(map[string]any); u["function_id"] == id {
				target = u
				break
			}
		}
	}
	if target == nil {
		t.Fatalf("nothing at %s", m.At)
	}
	token := func(v any) any {
		s, ok := v.(string)
		switch {
		case !ok:
			return v
		case strings.HasPrefix(s, "$ID:"):
			return rowNamed(strings.TrimPrefix(s, "$ID:"))["id"]
		case strings.HasPrefix(s, "$PAST:"):
			return rowNamed(strings.TrimPrefix(s, "$PAST:"))["span"].(map[string]any)["end_byte"].(float64) + 1
		case s == "$START":
			return target["span"].(map[string]any)["start_byte"]
		case s == "$LONG":
			return strings.Repeat("a", 121)
		}
		return s
	}
	unname := func() {
		for _, u := range uses {
			if u := u.(map[string]any); u["function_id"] == target["id"] {
				delete(u, "function_id")
			}
		}
	}
	for k, v := range m.Set {
		switch {
		case k == "rehash":
			// Applied after the new coordinates are set, below.
		case k == "unname":
			unname()
		case k == "drop":
			unname()
			doc["functions"] = slices.DeleteFunc(slices.Clone(rows), func(f any) bool { return f.(map[string]any)["id"] == target["id"] })
		case k == "reverse_functions":
			slices.Reverse(rows)
		case k == "repeat_function":
			doc["functions"] = append(rows, rows[0])
		case strings.HasPrefix(k, "span."):
			target["span"].(map[string]any)[strings.TrimPrefix(k, "span.")] = token(v)
		default:
			target[k] = token(v)
		}
	}
	if m.Set["rehash"] != nil {
		s := target["span"].(map[string]any)
		target["id"] = enclosingFunctionID(s["file"].(string), target["sha256"].(string), int(s["start_byte"].(float64)), int(s["end_byte"].(float64)))
		slices.SortFunc(rows, func(a, b any) int {
			return strings.Compare(a.(map[string]any)["id"].(string), b.(map[string]any)["id"].(string))
		})
	}
	for _, k := range m.Delete {
		delete(target, k)
	}
	out, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return out
}
