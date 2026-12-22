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
	// Rule is the rule that refuses an invalid case; each reader test maps
	// it to the error of its own check.
	Rule string `json:"rule"`
	// Schema is "reject" when the published schema refuses the change too.
	Schema string `json:"schema"`
}

// functionRoot holds the scanner's function captures and corpus.
var functionRoot = filepath.Join("..", "..", "cli", "testdata", "operation-function")

// functionRuleErrors maps each rule of the corpus to the error of the
// scanner's check that enforces it. The span rules are the general rules of
// every saved span, which run before the table's own.
var functionRuleErrors = map[string]string{
	"null_member":      "non-null field is required",
	"missing_member":   "required field is missing",
	"empty_reference":  "non-empty string is required",
	"span_path":        "expected a normalized repository-relative file path",
	"span_lines":       "invalid span order or missing line coordinates",
	"row_span":         "a source range of a safe relative path is required",
	"row_digest":       "64 lowercase hexadecimal digits are required",
	"row_name":         "one line of 1 to 120 characters is required",
	"row_id":           "the ID must derive from the file, its digest and the range",
	"sorted":           "rows must be unique and sorted by ID",
	"files_digest":     "the row's digest differs from the file's in files",
	"overlap":          "two rows of one file overlap without one holding the other",
	"one_operation":    "two uses at one operation name different functions",
	"byte_range":       "only an operation with a byte range has a function",
	"table_required":   "a reference needs the report's functions table",
	"unknown_row":      "names no row of functions",
	"same_revision":    "the function is in another file or revision than the operation",
	"holds":            "the function's range does not hold the operation",
	"innermost":        "a smaller function of the table holds the operation",
	"returned_alone":   "only a function with a parent_id is returned by it",
	"unknown_parent":   "parent_id: names no row of functions",
	"parent_holds":     "the function around it does not hold it",
	"parent_innermost": "a smaller function of the table holds it",
	"parent_unnamed":   "a function with a name is part of no other one",
	"named_by_a_use":   "no use and no row names this row",
}

// TestFunctionReaders gives the scanner's saved-report reader each change of
// the shared corpus: the valid ones are read, the others refused by the
// check of the rule the case names, so that no case passes by another rule.
// The published v4 schema accepts every valid case and refuses the shape
// cases.
func TestFunctionReaders(t *testing.T) {
	schema := readSchemaJSON(t, "../../../docs/scan/schema/zazzles.scan.findings.v4.schema.json").(map[string]any)
	defs := schema["$defs"].(map[string]any)
	var corpus struct{ Valid, Invalid []functionMutation }
	raw, err := os.ReadFile(filepath.Join(functionRoot, "mutations.json"))
	if err != nil || json.Unmarshal(raw, &corpus) != nil || len(corpus.Invalid) == 0 {
		t.Fatalf("corpus: %v", err)
	}
	checkFunctionRules(t, corpus.Invalid, functionRuleErrors)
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
				if !valid && !strings.Contains(err.Error(), functionRuleErrors[m.Rule]) {
					t.Fatalf("refused by another rule than %s: %v", m.Rule, err)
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

// checkFunctionRules requires that every invalid case names a rule of the
// reader's map and every rule of the map has a case.
func checkFunctionRules(t *testing.T, invalid []functionMutation, rules map[string]string) {
	t.Helper()
	used := map[string]bool{}
	for _, m := range invalid {
		if _, ok := rules[m.Rule]; !ok {
			t.Fatalf("%s: unknown rule %q", m.Name, m.Rule)
		}
		used[m.Rule] = true
	}
	for rule := range rules {
		if !used[rule] {
			t.Errorf("rule %s has no case", rule)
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
	// outside is one past the given edge of the row that the use target
	// names: one before its start, one after its end.
	outside := func(use map[string]any, edge string) float64 {
		for _, f := range rows {
			if f := f.(map[string]any); f["id"] == use["function_id"] {
				if strings.HasPrefix(edge, "start_") {
					return f["span"].(map[string]any)[edge].(float64) - 1
				}
				return f["span"].(map[string]any)[edge].(float64) + 1
			}
		}
		t.Fatalf("no row named by %v", use["function_id"])
		return 0
	}
	unname := func() {
		for _, u := range uses {
			if u := u.(map[string]any); u["function_id"] == target["id"] {
				delete(u, "function_id")
			}
		}
	}
	oldID := target["id"]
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
		case k == "unlist_file":
			file := target["span"].(map[string]any)["file"]
			doc["files"] = slices.DeleteFunc(slices.Clone(doc["files"].([]any)), func(e any) bool {
				return e.(map[string]any)["span"].(map[string]any)["file"] == file
			})
		case strings.Contains(k, "."):
			path := strings.Split(k, ".")
			at := target
			for _, p := range path[:len(path)-1] {
				at = at[p].(map[string]any)
			}
			edge := path[len(path)-1]
			at[edge] = token(v)
			if v == "$OUT" {
				at[edge] = outside(target, edge)
			}
		default:
			target[k] = token(v)
		}
	}
	if m.Set["rehash"] != nil {
		s := target["span"].(map[string]any)
		target["id"] = analysis.FunctionID(s["file"].(string), target["sha256"].(string), int(s["start_byte"].(float64)), int(s["end_byte"].(float64)))
		for _, u := range uses {
			if u := u.(map[string]any); u["function_id"] == oldID {
				u["function_id"] = target["id"]
			}
		}
		slices.SortFunc(rows, func(a, b any) int {
			return strings.Compare(a.(map[string]any)["id"].(string), b.(map[string]any)["id"].(string))
		})
	}
	for _, k := range m.Delete {
		delete(target, k)
	}
	rekeyFunctionCards(doc, oldID, target["id"])
	out, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// rekeyFunctionCards keeps the saved cards of a rule 3 capture in step with
// a change of its function references, as the scanner saves them: a card
// whose function was renamed takes the new ID, and a card whose function no
// use names any more becomes one card for each of its places.
func rekeyFunctionCards(doc map[string]any, oldID, newID any) {
	shared, _ := doc["shared_code"].(map[string]any)
	cards, _ := shared["cards"].([]any)
	if cards == nil {
		return
	}
	named := map[any]bool{}
	for _, u := range doc["uses"].([]any) {
		if id, ok := u.(map[string]any)["function_id"]; ok {
			named[id] = true
		}
	}
	out := []any{}
	for _, c := range cards {
		c := c.(map[string]any)
		fn, ok := c["function_id"]
		switch {
		case !ok || named[fn]:
			out = append(out, c)
		case fn == oldID && named[newID]:
			c["function_id"], c["id"] = newID, analysis.CardID(newID.(string), "")
			out = append(out, c)
		default:
			// A card of one place keeps its sources. A card of several places splits into
			// cards of one place each, which count the entries that reach that place: the
			// captures hold no such card with another source than the roster.
			places := c["place_ids"].([]any)
			for _, place := range places {
				one := map[string]any{"id": analysis.CardID("", place.(string)), "place_ids": []any{place},
					"count_sources": c["count_sources"], "entries_by_source": c["entries_by_source"]}
				if len(places) > 1 {
					if len(c["count_sources"].([]any)) != 1 {
						panic("a card of several places with more sources than the roster")
					}
					one["entries_by_source"] = map[string]any{"roster": len(placeEntries(shared, place))}
				}
				out = append(out, one)
			}
		}
	}
	slices.SortFunc(out, func(a, b any) int {
		return strings.Compare(a.(map[string]any)["id"].(string), b.(map[string]any)["id"].(string))
	})
	shared["cards"] = out
}

// placeEntries gives the entries that a saved place row lists.
func placeEntries(shared map[string]any, id any) []any {
	for _, p := range shared["places"].([]any) {
		if p := p.(map[string]any); p["id"] == id {
			return p["entries"].([]any)
		}
	}
	return nil
}
