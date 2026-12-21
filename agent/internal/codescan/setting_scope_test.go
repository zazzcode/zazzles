package codescan

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// settingMutation is one change of the scanner's
// testdata/setting-scope/mutations.json, which the scanner's reader test
// applies too.
type settingMutation struct {
	Name    string         `json:"name"`
	Capture string         `json:"capture"`
	At      string         `json:"at"`
	Set     map[string]any `json:"set"`
	Delete  []string       `json:"delete"`
}

// TestSettingScopeReaders gives the Agent's reader each change of the
// scanner's corpus: the valid ones are read, the others refused, as the
// scanner's reader does.
func TestSettingScopeReaders(t *testing.T) {
	t.Parallel()
	root := filepath.Join("..", "..", "..", "scan", "cli", "testdata", "setting-scope")
	var corpus struct{ Valid, Invalid []settingMutation }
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
				r, err := decodeReport(mutateSettingCapture(t, capture, m), new(budget))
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

// mutateSettingCapture applies one change of the corpus to a capture.
func mutateSettingCapture(t *testing.T, capture []byte, m settingMutation) []byte {
	t.Helper()
	var doc map[string]any
	if err := json.Unmarshal(capture, &doc); err != nil {
		t.Fatal(err)
	}
	var entries []string
	for _, e := range doc["entries"].([]any) {
		entries = append(entries, e.(map[string]any)["id"].(string))
	}
	slices.Sort(entries)
	entries = slices.Compact(entries)
	apps, _ := doc["applications"].([]any)
	var use, target map[string]any
	switch kind, ok := strings.CutPrefix(m.At, "use:"); {
	case m.At == "strip":
		delete(doc, "applications")
		for _, u := range doc["uses"].([]any) {
			delete(u.(map[string]any), "setting_scope")
		}
	case m.At == "report":
		target = doc
	case strings.HasPrefix(m.At, "app:"):
		n, _ := strconv.Atoi(strings.TrimPrefix(m.At, "app:"))
		target = apps[n].(map[string]any)
	case ok:
		for _, u := range doc["uses"].([]any) {
			u := u.(map[string]any)
			s, _ := u["setting_scope"].(map[string]any)
			if kind == "none" && u["configuration"] == nil || s != nil && s["kind"] == kind {
				use, target = u, s
				break
			}
		}
		if use == nil {
			t.Fatalf("no use for %s", m.At)
		}
		if target == nil {
			target = map[string]any{}
			use["setting_scope"] = target
		}
	}
	token := func(v any) any {
		s, ok := v.(string)
		if !ok {
			return v
		}
		switch s {
		case "$E0", "$E1":
			return entries[s[2]-'0']
		case "$OWN":
			return use["entry_id"]
		case "$OTHER":
			if entries[0] == use["entry_id"] {
				return entries[1]
			}
			return entries[0]
		case "$APP":
			return apps[0].(map[string]any)["id"]
		case "$RAW":
			return use["configuration"].(map[string]any)["scope"]
		case "$LONG":
			return strings.Repeat("a", 121)
		}
		return s
	}
	for k, v := range m.Set {
		switch k {
		case "null_scope":
			use["setting_scope"] = nil
		case "rehash":
			// Applied after the new root is set, below.
		case "reverse_applications":
			slices.Reverse(apps)
		case "repeat_application":
			doc["applications"] = append(apps, apps[0])
		case "copy_members_of":
			target["entry_ids"] = apps[int(v.(float64))].(map[string]any)["entry_ids"]
		default:
			if list, ok := v.([]any); ok {
				out := make([]any, len(list))
				for i := range list {
					out[i] = token(list[i])
				}
				v = out
			}
			target[k] = token(v)
		}
	}
	if m.Set["rehash"] != nil {
		root, _ := json.Marshal([]string{"application", target["root"].(string)})
		sum := sha256.Sum256(root)
		target["id"] = "app:v1:" + hex.EncodeToString(sum[:])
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
