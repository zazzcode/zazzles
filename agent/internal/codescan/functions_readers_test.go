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
	// Rule is the rule that refuses an invalid case; each reader test maps
	// it to the error of its own check.
	Rule string `json:"rule"`
}

// functionRuleErrors maps each rule of the corpus to the error of the Agent's
// check that enforces it. The span rules are the general rules of every
// saved span, which run before the table's own.
var functionRuleErrors = map[string]string{
	"null_member":      "null required member",
	"missing_member":   "missing native findings member",
	"empty_reference":  "is left out when there is none",
	"span_path":        "saved source evidence disagrees with file inventory",
	"span_lines":       "saved source evidence disagrees with file inventory",
	"row_span":         "a function row needs a source range of a safe relative path",
	"row_digest":       "a function row needs 64 lowercase hexadecimal digits of digest",
	"row_name":         "a function row needs a name of one line of 1 to 120 characters",
	"row_id":           "a function row's ID must derive from the file, its digest and the range",
	"sorted":           "functions must be unique and sorted by ID",
	"files_digest":     "a function row's digest differs from the file's in files",
	"overlap":          "two function rows of one file overlap without one holding the other",
	"one_operation":    "two uses at one operation name different functions",
	"byte_range":       "only an operation with a byte range has a function",
	"table_required":   "a function reference needs the functions table",
	"unknown_row":      "function_id names no row of functions",
	"same_revision":    "the function is in another file or revision than the operation",
	"holds":            "the function's range does not hold the operation",
	"innermost":        "a smaller function of the table holds the operation",
	"returned_alone":   "only a function with a parent_id is returned by it",
	"unknown_parent":   "a function row's parent_id names no row of functions",
	"parent_holds":     "the function around a function does not hold it",
	"parent_innermost": "a smaller function of the table holds the function",
	"parent_unnamed":   "a function with a name is part of no other one",
	"named_by_a_use":   "a function row is named by no use and no row",
}

// TestFunctionReaders gives the Agent's reader each change of the scanner's
// corpus: the valid ones are read, the others refused by the check of the
// rule the case names, as the scanner's reader does.
func TestFunctionReaders(t *testing.T) {
	t.Parallel()
	root := filepath.Join("..", "..", "..", "scan", "cli", "testdata", "operation-function")
	var corpus struct{ Valid, Invalid []functionMutation }
	raw, err := os.ReadFile(filepath.Join(root, "mutations.json"))
	if err != nil || json.Unmarshal(raw, &corpus) != nil || len(corpus.Invalid) == 0 {
		t.Fatalf("corpus: %v", err)
	}
	used := map[string]bool{}
	for _, m := range corpus.Invalid {
		if _, ok := functionRuleErrors[m.Rule]; !ok {
			t.Fatalf("%s: unknown rule %q", m.Name, m.Rule)
		}
		used[m.Rule] = true
	}
	for rule := range functionRuleErrors {
		if !used[rule] {
			t.Errorf("rule %s has no case", rule)
		}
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
				if !valid && !strings.Contains(err.Error(), functionRuleErrors[m.Rule]) {
					t.Fatalf("refused by another rule than %s: %v", m.Rule, err)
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
		target["id"] = enclosingFunctionID(s["file"].(string), target["sha256"].(string), int(s["start_byte"].(float64)), int(s["end_byte"].(float64)))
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
			c["function_id"], c["id"] = newID, savedCardID(newID.(string), "")
			out = append(out, c)
		default:
			// A card of one place keeps its sources. A card of several places splits into
			// cards of one place each, which count the entries that reach that place: the
			// captures hold no such card with another source than the roster.
			places := c["place_ids"].([]any)
			for _, place := range places {
				one := map[string]any{"id": savedCardID("", place.(string)), "place_ids": []any{place},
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
