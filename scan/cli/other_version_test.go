package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// TestExportOtherVersion checks that both exports and --validate-run give
// the one message for a report of another version: exit 1, nothing on
// stdout, and on stderr exactly the message that names the version found.
// The report is not changed.
func TestExportOtherVersion(t *testing.T) {
	current, err := os.ReadFile("../testdata/saved-reports/python-insecure-app/findings.json")
	if err != nil {
		t.Fatal(err)
	}
	withMarks := func(marks map[string]any) []byte {
		var wire map[string]any
		if err := json.Unmarshal(current, &wire); err != nil {
			t.Fatal(err)
		}
		for key, value := range marks {
			if value == nil {
				delete(wire, key)
			} else {
				wire[key] = value
			}
		}
		data, err := json.Marshal(wire)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	schema := func(found string) analysis.OtherVersionError {
		return analysis.OtherVersionError{Field: "schema_version", Found: found, Want: "4"}
	}
	presentation := func(found string) analysis.OtherVersionError {
		return analysis.OtherVersionError{Field: "presentation_version", Found: found, Want: "7"}
	}
	source := func(found string) analysis.OtherVersionError {
		return analysis.OtherVersionError{Field: "source_schema_version", Found: found}
	}
	for _, tc := range []struct {
		name string
		data []byte
		want analysis.OtherVersionError
	}{
		{"schema 1", withMarks(map[string]any{"schema_version": 1}), schema("1")},
		{"schema 2", withMarks(map[string]any{"schema_version": 2}), schema("2")},
		{"schema 3", withMarks(map[string]any{"schema_version": 3}), schema("3")},
		{"schema 5", withMarks(map[string]any{"schema_version": 5}), schema("5")},
		{"presentation 6", withMarks(map[string]any{"presentation_version": 6}), presentation("6")},
		{"no presentation", withMarks(map[string]any{"presentation_version": nil}), presentation("")},
		{"source schema", withMarks(map[string]any{"source_schema_version": 2}), analysis.OtherVersionError{Field: "source_schema_version", Found: "2"}},
		{"source schema null", append([]byte(`{"source_schema_version":null,`), current[1:]...), source("")},
		{"source schema string", append([]byte(`{"source_schema_version":"1",`), current[1:]...), source("")},
		{"source schema float", append([]byte(`{"source_schema_version":1.0,`), current[1:]...), source("")},
		{"source schema 3", append([]byte(`{"source_schema_version":3,`), current[1:]...), source("3")},
		{"source schema control characters", append([]byte("{\"source_schema_version\":\"\u009b31m\u202eevil\","), current[1:]...), source("")},
		{"schema 1 with practice", []byte(`{"schema_version":1,"practice":[{"id":"python","version":"2"}],"entries":[],"uses":[],"files":[],"gaps":[]}`), schema("1")},
		{"schema 2 with guidelines", []byte(`{"schema_version":2,"analysis_guidelines":[{"id":"python","version":"3"}],"entries":[],"uses":[],"files":[],"gaps":[]}`), schema("2")},
		{"schema 1 route inventory", []byte(`{"schema_version":1,"routes":[]}`), schema("1")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "saved.json")
			if err := os.WriteFile(path, tc.data, 0600); err != nil {
				t.Fatal(err)
			}
			want := "scan: " + tc.want.Error() + "\n"
			for _, mode := range []string{"--export-html", "--export-sarif"} {
				var out, stderr bytes.Buffer
				if code := Run([]string{mode, path}, &out, &stderr); code != exitError || out.Len() != 0 || stderr.String() != want || strings.ContainsAny(stderr.String(), "\u009b\u202e") {
					t.Fatalf("%s: exit %d, stdout bytes %d, stderr %q; want %q", mode, code, out.Len(), stderr.String(), want)
				}
			}
			if after, err := os.ReadFile(path); err != nil || !bytes.Equal(after, tc.data) {
				t.Fatalf("export changed the report: %v", err)
			}
		})
	}
	// A run folder of another version gives the same message on every path:
	// --validate-run, the pair export and each export alone.
	for _, tc := range []struct {
		name, replacement string
		want              analysis.OtherVersionError
	}{
		{"run schema 3", `"schema_version": 3`, schema("3")},
		{"run source schema null", `"schema_version": 4, "source_schema_version": null`, source("")},
		{"run source schema string", `"schema_version": 4, "source_schema_version": "1"`, source("")},
		{"run source schema float", `"schema_version": 4, "source_schema_version": 1.0`, source("")},
		{"run source schema control characters", "\"schema_version\": 4, \"source_schema_version\": \"\u009b31m\u202eevil\"", source("")},
		{"run source schema 3", `"schema_version": 4, "source_schema_version": 3`, source("3")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			reference := "../testdata/remediation/shared-helper/reference/before"
			for _, name := range []string{analysis.RunFindingsName, analysis.RunManifestName} {
				raw, err := os.ReadFile(filepath.Join(reference, name))
				if err != nil {
					t.Fatal(err)
				}
				if name == analysis.RunFindingsName {
					if !bytes.Contains(raw, []byte(`"schema_version": 4`)) {
						t.Fatal("reference has no schema_version 4")
					}
					raw = bytes.Replace(raw, []byte(`"schema_version": 4`), []byte(tc.replacement), 1)
				}
				if err := os.WriteFile(filepath.Join(dir, name), raw, 0600); err != nil {
					t.Fatal(err)
				}
			}
			findings, manifest := filepath.Join(dir, analysis.RunFindingsName), filepath.Join(dir, analysis.RunManifestName)
			want := "scan: " + tc.want.Error() + "\n"
			for _, args := range [][]string{
				{"--validate-run", dir},
				{"--export-html", findings, "--run-manifest-file", manifest},
				{"--export-html", findings},
				{"--export-sarif", findings},
			} {
				var out, stderr bytes.Buffer
				if code := Run(args, &out, &stderr); code != exitError || out.Len() != 0 || stderr.String() != want || strings.ContainsAny(stderr.String(), "\u009b\u202e") {
					t.Fatalf("%s: exit %d, stdout bytes %d, stderr %q; want %q", strings.Join(args, " "), code, out.Len(), stderr.String(), want)
				}
			}
		})
	}
}
