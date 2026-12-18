//go:build darwin || linux

package report

import (
	"bytes"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// TestRunOtherVersion checks that --validate-run and the HTML of a run pair
// give the one message for a run whose report has another version, before
// any other check of the pair.
func TestRunOtherVersion(t *testing.T) {
	for _, tc := range []struct {
		name, file, old, replacement string
		want                         analysis.OtherVersionError
	}{
		{"findings schema 3", analysis.RunFindingsName, `"schema_version": 4`, `"schema_version": 3`,
			analysis.OtherVersionError{Field: "schema_version", Found: "3", Want: "4"}},
		{"findings schema 5", analysis.RunFindingsName, `"schema_version": 4`, `"schema_version": 5`,
			analysis.OtherVersionError{Field: "schema_version", Found: "5", Want: "4"}},
		{"findings presentation 6", analysis.RunFindingsName, `"presentation_version": 7`, `"presentation_version": 6`,
			analysis.OtherVersionError{Field: "presentation_version", Found: "6", Want: "7"}},
		{"findings without presentation", analysis.RunFindingsName, `"presentation_version": 7,`, ``,
			analysis.OtherVersionError{Field: "presentation_version", Want: "7"}},
		{"findings with source schema", analysis.RunFindingsName, `"schema_version": 4`, `"schema_version": 4, "source_schema_version": 2`,
			analysis.OtherVersionError{Field: "source_schema_version", Found: "2"}},
		{"findings with source schema null", analysis.RunFindingsName, `"schema_version": 4`, `"schema_version": 4, "source_schema_version": null`,
			analysis.OtherVersionError{Field: "source_schema_version"}},
		{"findings with source schema string", analysis.RunFindingsName, `"schema_version": 4`, `"schema_version": 4, "source_schema_version": "1"`,
			analysis.OtherVersionError{Field: "source_schema_version"}},
		{"findings with source schema float", analysis.RunFindingsName, `"schema_version": 4`, `"schema_version": 4, "source_schema_version": 1.0`,
			analysis.OtherVersionError{Field: "source_schema_version"}},
		{"findings with source schema control characters", analysis.RunFindingsName, `"schema_version": 4`, "\"schema_version\": 4, \"source_schema_version\": \"\u009b31m\u202eevil\"",
			analysis.OtherVersionError{Field: "source_schema_version"}},
		{"findings with source schema 3", analysis.RunFindingsName, `"schema_version": 4`, `"schema_version": 4, "source_schema_version": 3`,
			analysis.OtherVersionError{Field: "source_schema_version", Found: "3"}},
		{"manifest of another schema", analysis.RunManifestName, `"schema_version":4`, `"schema_version":3`,
			analysis.OtherVersionError{Field: "schema_version", Found: "3", Want: "4"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir, err := WriteRunBundle(t.TempDir(), newRunTestReport(), fixedRunTestManifest())
			if err != nil {
				t.Fatal(err)
			}
			changeRunFile(t, dir, tc.file, tc.old, tc.replacement)
			_, err = ValidateRun(dir)
			var other *analysis.OtherVersionError
			if !errors.As(err, &other) || err.Error() != tc.want.Error() || strings.ContainsAny(err.Error(), "\u009b\u202e") {
				t.Fatalf("ValidateRun = %v, want %q", err, tc.want.Error())
			}
			var page bytes.Buffer
			err = HTMLRunPair(&page, filepath.Join(dir, analysis.RunFindingsName), filepath.Join(dir, analysis.RunManifestName))
			if err == nil || err.Error() != tc.want.Error() || page.Len() != 0 {
				t.Fatalf("HTMLRunPair = %v with %d bytes, want %q", err, page.Len(), tc.want.Error())
			}
		})
	}
	t.Run("before a malformed manifest", func(t *testing.T) {
		dir, err := WriteRunBundle(t.TempDir(), newRunTestReport(), fixedRunTestManifest())
		if err != nil {
			t.Fatal(err)
		}
		changeRunFile(t, dir, analysis.RunFindingsName, `"schema_version": 4`, `"schema_version": 3`)
		writeRunTestFile(t, dir, analysis.RunManifestName, []byte(`{`))
		want := analysis.OtherVersionError{Field: "schema_version", Found: "3", Want: "4"}
		if _, err := ValidateRun(dir); err == nil || err.Error() != want.Error() {
			t.Fatalf("ValidateRun = %v, want %q", err, want.Error())
		}
	})
}
