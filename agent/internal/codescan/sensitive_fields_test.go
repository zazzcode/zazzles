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

// A name that is taken out between two scans can look like a repair. Only a record
// that the name found is held, and nothing else in the comparison.
func TestComparisonHoldsARecordOfARemovedName(t *testing.T) {
	list := func(source, digit string, missing ...string) *sensitivefields.Summary {
		return &sensitivefields.Summary{Source: source, SHA256: strings.Repeat(digit, 64), Missing: missing}
	}
	foundation, project := list(sensitivefields.FromFoundation, "a"), list(sensitivefields.FromProject, "a")
	for _, tc := range []struct {
		name          string
		before, after *sensitivefields.Summary
		entries       []string
		held          bool
	}{
		{"same list", project, list(sensitivefields.FromProject, "a"), []string{"member_code"}, false},
		{"foundation list installed as a file", foundation, project, []string{"*_email_*"}, false},
		{"name added", foundation, list(sensitivefields.FromProject, "b"), []string{"*_email_*"}, false},
		{"another name taken out", foundation, list(sensitivefields.FromProject, "b", "*_phone_*"), []string{"*_email_*"}, false},
		{"name taken out", foundation, list(sensitivefields.FromProject, "b", "*_email_*"), []string{"*_email_*"}, true},
		{"one of two names taken out", foundation, list(sensitivefields.FromProject, "b", "*_email_*"), []string{"*password*", "*_email_*"}, true},
		{"project's own name in a changed file", project, list(sensitivefields.FromProject, "b"), []string{"member_code"}, true},
		{"record that no name found", project, list(sensitivefields.FromProject, "b", "*_email_*"), nil, false},
		{"list that is not recorded", foundation, nil, []string{"*_email_*"}, true},
		{"earlier builds", nil, nil, nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before, after := loadPortableComparisonCoverage(t, "before"), loadPortableComparisonCoverage(t, "after")
			before.report.SensitiveFields, after.report.SensitiveFields = tc.before, tc.after
			c := compareCoverageTest(t, before, after)
			if c.evaluatorChanged || hasComparisonCoverageHold(c.holds, "sensitive_fields_changed") {
				t.Errorf("the whole comparison is held: %v", c.holds)
			}
			item := before.items[0]
			use := c.before.index.uses[item.UseID]
			use.SensitiveFieldEntries = tc.entries
			c.before.index.uses[item.UseID] = use
			if got := hasComparisonCoverageHold(c.delta(item, nil), "sensitive_fields_changed"); got != tc.held {
				t.Errorf("held %t, want %t", got, tc.held)
			}
		})
	}
}
