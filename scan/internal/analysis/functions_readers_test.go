package analysis_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// functionMutation is one change of testdata/operation-function/mutations.json.
// The Agent's reader test applies the same corpus.
type functionMutation struct {
	Name    string         `json:"name"`
	Capture string         `json:"capture"`
	At      string         `json:"at"`
	Set     map[string]any `json:"set"`
	Delete  []string       `json:"delete"`
	// Schema is "reject" when the published schema refuses the change too.
	Schema string `json:"schema"`
}

// functionRoot holds the scanner's function captures and corpus.
var functionRoot = filepath.Join("..", "..", "cli", "testdata", "operation-function")

// TestFunctionReaders gives the scanner's saved-report reader each change of
// the shared corpus: the valid ones are read, the others refused. The
// published v4 schema accepts every valid case and refuses the shape cases.
func TestFunctionReaders(t *testing.T) {
	schema := readSchemaJSON(t, "../../../docs/scan/schema/zazzles.scan.findings.v4.schema.json").(map[string]any)
	defs := schema["$defs"].(map[string]any)
	var corpus struct{ Valid, Invalid []functionMutation }
	raw, err := os.ReadFile(filepath.Join(functionRoot, "mutations.json"))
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
				capture, err := os.ReadFile(filepath.Join(functionRoot, "capture-"+m.Capture+".json"))
				if err != nil {
					t.Fatal(err)
				}
				changed := mutateFunctionCapture(t, capture, m)
				_, err = analysis.ReadSaved(changed)
				if valid != (err == nil) {
					t.Fatalf("valid %v: %v", valid, err)
				}
				var value any
				if err := json.Unmarshal(changed, &value); err != nil {
					t.Fatal(err)
				}
				schemaErr := checkSchemaValue(schema, value, defs, "$")
				if valid && schemaErr != nil || m.Schema == "reject" && schemaErr == nil {
					t.Fatalf("schema: valid %v, %q: %v", valid, m.Schema, schemaErr)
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
		target["id"] = analysis.FunctionID(s["file"].(string), target["sha256"].(string), int(s["start_byte"].(float64)), int(s["end_byte"].(float64)))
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
