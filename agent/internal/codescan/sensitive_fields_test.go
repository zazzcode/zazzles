package codescan

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/internal/sensitivefields"
	"github.com/zazzcode/zazzles/internal/sensitivefields/fieldstest"
)

func TestLoggingCheckUsesTheSharedList(t *testing.T) {
	for _, tc := range fieldstest.Cases(t) {
		t.Run(tc.Name, func(t *testing.T) {
			root := t.TempDir()
			tc.Write(t, root)
			settings := "version: 1\nlogging:\n  redaction_marker: \"[REDACTED]\"\n"
			if err := os.WriteFile(filepath.Join(root, ".zazzles", "settings.yaml"), []byte(settings), 0o600); err != nil {
				t.Fatal(err)
			}
			check := func(name string) error {
				request := filepath.Join(t.TempDir(), "event.json")
				text := `{"id":"logging-privacy:a","selector":{"kind":"http","method":"POST","path":"/a","registration_file":"app.js"},"fields":["NAME"],"template":"attempt value={{NAME}}"}`
				if err := os.WriteFile(request, []byte(strings.ReplaceAll(text, "NAME", name)), 0o600); err != nil {
					t.Fatal(err)
				}
				_, err := LoggingCheck(root, request)
				return err
			}
			for _, name := range slices.Concat(tc.Credentials, tc.Personal) {
				err := check(name)
				if tc.Problem == "" && err != nil {
					t.Errorf("%s: %v", name, err)
				}
				if tc.Problem != "" && (err == nil || !strings.HasSuffix(err.Error(), tc.Problem) || strings.Contains(err.Error(), fieldstest.Marker)) {
					t.Errorf("%s: want %q, got %v", name, tc.Problem, err)
				}
			}
			for _, name := range append(tc.NotFound, fieldstest.Marker) {
				if err := check(name); err == nil || tc.Problem == "" && !strings.Contains(err.Error(), sensitivefields.File) {
					t.Errorf("%s is accepted, or the message does not name the file: %v", name, err)
				}
			}
		})
	}
}

func TestSavedListOfSensitiveFields(t *testing.T) {
	raw := sharedCodeCapture(t, "js")
	summary := func(text string) func(map[string]any) {
		return func(r map[string]any) {
			var s any
			if err := json.Unmarshal([]byte(text), &s); err != nil {
				t.Fatal(err)
			}
			r["sensitive_fields"] = s
		}
	}
	entries := func(list any) func(map[string]any) {
		return func(r map[string]any) { r["uses"].([]any)[0].(map[string]any)["sensitive_field_entries"] = list }
	}
	digest := strings.Repeat("a", 64)
	for _, tc := range []struct {
		name string
		edit func(map[string]any)
		ok   bool
	}{
		{"report of an earlier build", func(r map[string]any) { delete(r, "sensitive_fields") }, true},
		{"foundation", summary(`{"source":"foundation","entries":3,"sha256":"` + digest + `","problem":"a later text"}`), true},
		{"project", summary(`{"source":"project_file","path":"` + sensitivefields.File + `","entries":3,"sha256":"` + digest + `","missing_foundation_entries":["*token"]}`), true},
		{"entries", entries([]any{"*token", "e-mail"}), true},
		{"null summary", summary(`null`), false},
		{"no digest", summary(`{"source":"foundation","entries":3}`), false},
		{"other path", summary(`{"source":"project_file","path":"x","entries":3,"sha256":"` + digest + `"}`), false},
		{"null entries", entries(nil), false},
		{"invalid entry", entries([]any{"<b>"}), false},
	} {
		if _, err := readSharedCodeReport(editSharedCode(t, raw, tc.edit)); (err == nil) != tc.ok {
			t.Errorf("%s: %v", tc.name, err)
		}
	}
}
