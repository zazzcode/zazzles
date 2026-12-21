package analysis_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// prefixUnreadCorpus is testdata/prefix-unread/mutations.json of the scanner's CLI. The
// Agent's reader test applies the same corpus.
type prefixUnreadCorpus struct {
	Capture, Path  string
	Valid, Invalid []prefixUnreadMutation
}

type prefixUnreadMutation struct {
	Name   string         `json:"name"`
	Remove bool           `json:"remove"`
	Set    map[string]any `json:"set"`
	Delete []string       `json:"delete"`
	Value  any            `json:"value"`
	Rule   string         `json:"rule"`
	Schema string         `json:"schema"`
}

// prefixUnreadRuleErrors maps each rule of the corpus to the error of the scanner's check.
var prefixUnreadRuleErrors = map[string]string{
	"handover_evidence": "http.prefix_unread: router_handover evidence with a place in the source is required",
	"missing_member":    "required field is missing",
	"file_bounds":       "exceeds known file bounds",
	"null":              "non-null field is required",
	"type":              "invalid JSON type",
}

// TestPrefixUnreadReaders gives the scanner's reader each change of the corpus: a report
// with the fact, at a line of the saved source, is read; the others are refused by the
// check that the case names. The published schema accepts the valid cases and refuses the
// shape cases.
func TestPrefixUnreadReaders(t *testing.T) {
	root := filepath.Join("..", "..", "cli", "testdata", "prefix-unread")
	schema := readSchemaJSON(t, "../../../docs/scan/schema/zazzles.scan.findings.v4.schema.json").(map[string]any)
	defs := schema["$defs"].(map[string]any)
	var corpus prefixUnreadCorpus
	raw, err := os.ReadFile(filepath.Join(root, "mutations.json"))
	if err != nil || json.Unmarshal(raw, &corpus) != nil || len(corpus.Invalid) == 0 {
		t.Fatalf("corpus: %v", err)
	}
	used := map[string]bool{}
	for _, m := range corpus.Invalid {
		if _, ok := prefixUnreadRuleErrors[m.Rule]; !ok {
			t.Fatalf("%s: unknown rule %q", m.Name, m.Rule)
		}
		used[m.Rule] = true
	}
	for rule := range prefixUnreadRuleErrors {
		if !used[rule] {
			t.Errorf("rule %s has no case", rule)
		}
	}
	capture, err := os.ReadFile(filepath.Join(root, corpus.Capture))
	if err != nil {
		t.Fatal(err)
	}
	for _, valid := range []bool{true, false} {
		list := corpus.Invalid
		if valid {
			list = corpus.Valid
		}
		for _, m := range list {
			t.Run(m.Name, func(t *testing.T) {
				changed := mutatePrefixUnread(t, capture, corpus.Path, m)
				r, err := analysis.ReadSaved(changed)
				if valid != (err == nil) {
					t.Fatalf("valid %v: %v", valid, err)
				}
				if !valid && !strings.Contains(err.Error(), prefixUnreadRuleErrors[m.Rule]) {
					t.Fatalf("refused by another rule than %s: %v", m.Rule, err)
				}
				if valid {
					for _, e := range r.Entries {
						if e.HTTP != nil && e.HTTP.Path == corpus.Path && (e.HTTP.PrefixUnread != nil) == m.Remove {
							t.Fatalf("the fact read as %+v", e.HTTP.PrefixUnread)
						}
					}
				}
				var value any
				if err := json.Unmarshal(changed, &value); err != nil {
					t.Fatal(err)
				}
				schemaErr := checkSchemaValue(schema, value, defs, "$")
				if valid && schemaErr != nil || m.Schema == "reject" && schemaErr == nil {
					t.Fatalf("schema: valid %v, %q: %v", valid, m.Schema, schemaErr)
				}
			})
		}
	}
}

// mutatePrefixUnread gives the route of the path the fact, at its own registration line
// with the kind router_handover, and applies one change of the corpus to it.
func mutatePrefixUnread(t *testing.T, capture []byte, path string, m prefixUnreadMutation) []byte {
	t.Helper()
	var doc map[string]any
	if err := json.Unmarshal(capture, &doc); err != nil {
		t.Fatal(err)
	}
	var route map[string]any
	for _, e := range doc["entries"].([]any) {
		if e := e.(map[string]any); e["http"] != nil && e["http"].(map[string]any)["path"] == path {
			route = e
		}
	}
	if route == nil {
		t.Fatalf("no route %s", path)
	}
	var fact map[string]any
	location, _ := json.Marshal(route["location"])
	if err := json.Unmarshal(location, &fact); err != nil {
		t.Fatal(err)
	}
	fact["kind"] = "router_handover"
	for key, v := range m.Set {
		at := fact
		parts := strings.Split(key, ".")
		for _, part := range parts[:len(parts)-1] {
			at = at[part].(map[string]any)
		}
		at[parts[len(parts)-1]] = v
	}
	for _, key := range m.Delete {
		delete(fact, key)
	}
	http := route["http"].(map[string]any)
	switch {
	case m.Remove:
		delete(http, "prefix_unread")
	case m.Value == "null":
		http["prefix_unread"] = nil
	case m.Value != nil:
		http["prefix_unread"] = m.Value
	default:
		http["prefix_unread"] = fact
	}
	out, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return out
}
