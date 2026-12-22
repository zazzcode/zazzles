package codescan

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// prefixUnreadMutation is one change of the scanner's testdata/prefix-unread/mutations.json,
// which the scanner's reader test applies too.
type prefixUnreadMutation struct {
	Name   string         `json:"name"`
	Remove bool           `json:"remove"`
	Set    map[string]any `json:"set"`
	Delete []string       `json:"delete"`
	Value  any            `json:"value"`
	Rule   string         `json:"rule"`
}

// prefixUnreadRuleErrors maps each rule of the corpus to the error of the Agent's check.
var prefixUnreadRuleErrors = map[string]string{
	"handover_evidence": "invalid entry source or metadata",
	"missing_member":    "missing native findings member",
	"file_bounds":       "saved source evidence disagrees with file inventory",
	"null":              "null required member",
	"type":              "findings fields are malformed",
}

// TestPrefixUnreadReaders gives the Agent's reader each change of the scanner's corpus: the
// valid ones are read, the others refused by the check of the rule the case names, as the
// scanner's reader does.
func TestPrefixUnreadReaders(t *testing.T) {
	t.Parallel()
	root := filepath.Join("..", "..", "..", "scan", "cli", "testdata", "prefix-unread")
	var corpus struct {
		Capture, Path  string
		Valid, Invalid []prefixUnreadMutation
	}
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
				r, err := decodeReport(mutatePrefixUnread(t, capture, corpus.Path, m), new(budget))
				if err == nil {
					_, err = index(r)
				}
				if valid != (err == nil) {
					t.Fatalf("valid %v: %v", valid, err)
				}
				if !valid && !strings.Contains(err.Error(), prefixUnreadRuleErrors[m.Rule]) {
					t.Fatalf("refused by another rule than %s: %v", m.Rule, err)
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
	fact["kind"] = routerHandover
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
