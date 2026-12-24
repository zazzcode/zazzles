package analysis_test

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

const currentSample = "../../testdata/saved-reports/python-insecure-app/findings.json"

// withMarks returns the current sample with its version marks changed. A nil
// value removes the mark.
func withMarks(t *testing.T, marks map[string]any) []byte {
	t.Helper()
	raw, err := os.ReadFile(currentSample)
	if err != nil {
		t.Fatal(err)
	}
	var wire map[string]any
	if err := json.Unmarshal(raw, &wire); err != nil {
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

// withSourceMark returns the current sample with source_schema_version
// written as the given JSON text.
func withSourceMark(t *testing.T, raw string) []byte {
	t.Helper()
	data, err := os.ReadFile(currentSample)
	if err != nil {
		t.Fatal(err)
	}
	return append([]byte(`{"source_schema_version":`+raw+`,`), data[1:]...)
}

// otherVersionCases are the reports of another version: the current sample
// with one mark changed, and documents in the form of earlier builds.
func otherVersionCases(t *testing.T) []struct {
	name string
	data []byte
	want analysis.OtherVersionError
} {
	schema := func(found string) analysis.OtherVersionError {
		return analysis.OtherVersionError{Field: "schema_version", Found: found, Want: "4"}
	}
	presentation := func(found string) analysis.OtherVersionError {
		return analysis.OtherVersionError{Field: "presentation_version", Found: found, Want: "7"}
	}
	source := func(found string) analysis.OtherVersionError {
		return analysis.OtherVersionError{Field: "source_schema_version", Found: found}
	}
	return []struct {
		name string
		data []byte
		want analysis.OtherVersionError
	}{
		{"schema 1", withMarks(t, map[string]any{"schema_version": 1}), schema("1")},
		{"schema 2", withMarks(t, map[string]any{"schema_version": 2}), schema("2")},
		{"schema 3", withMarks(t, map[string]any{"schema_version": 3}), schema("3")},
		{"schema 5", withMarks(t, map[string]any{"schema_version": 5}), schema("5")},
		{"no schema", withMarks(t, map[string]any{"schema_version": nil}), schema("")},
		{"schema 0", withMarks(t, map[string]any{"schema_version": 0}), schema("0")},
		{"presentation 0", withMarks(t, map[string]any{"presentation_version": 0}), presentation("0")},
		{"presentation 6", withMarks(t, map[string]any{"presentation_version": 6}), presentation("6")},
		{"no presentation", withMarks(t, map[string]any{"presentation_version": nil}), presentation("")},
		{"source schema 2", withMarks(t, map[string]any{"source_schema_version": 2}), source("2")},
		{"source schema 0", withMarks(t, map[string]any{"source_schema_version": 0}), source("0")},
		{"source schema 3", withSourceMark(t, "3"), source("3")},
		{"source schema null", withSourceMark(t, "null"), source("")},
		{"source schema string", withSourceMark(t, `"1"`), source("")},
		{"source schema float", withSourceMark(t, "1.0"), source("")},
		{"source schema object", withSourceMark(t, `{"from":"an older build"}`), source("")},
		{"source schema string with control characters", withSourceMark(t, "\"\u009b31m\u202eevil\""), source("")},
		{"schema 1 route inventory", []byte(`{"schema_version":1,"routes":[]}`), schema("1")},
		{"schema 2 entries", []byte(`{"schema_version":2,"entries":[{"route":{"id":"e","method":"GET","path_pattern":"/saved"}}],"uses":[{"id":"u","route_id":"e","kind":"outbound_http_candidate","assessment":{"status":"completed"}}]}`), schema("2")},
		{"schema 3 without presentation", []byte(`{"schema_version":3,"uses":[]}`), schema("3")},
		{"converted schema 4", []byte(`{"schema_version":4,"presentation_version":7,"source_schema_version":1,"uses":[]}`), source("1")},
	}
}

func TestReadSavedOtherVersion(t *testing.T) {
	for _, tc := range otherVersionCases(t) {
		t.Run(tc.name, func(t *testing.T) {
			r, err := analysis.ReadSaved(tc.data)
			var other *analysis.OtherVersionError
			if r != nil || !errors.As(err, &other) || *other != tc.want {
				t.Fatalf("ReadSaved = %v, %v; want no report and %+v", r != nil, err, tc.want)
			}
			if err := analysis.CheckSavedVersion(tc.data); err == nil || err.Error() != tc.want.Error() {
				t.Fatalf("CheckSavedVersion = %v, want %q", err, tc.want.Error())
			}
			if strings.ContainsAny(err.Error(), "\u009b\u202e") {
				t.Fatalf("the message carries text of the file: %q", err.Error())
			}
		})
	}
	t.Run("message", func(t *testing.T) {
		for _, tc := range []struct {
			err  analysis.OtherVersionError
			want string
		}{
			{analysis.OtherVersionError{Field: "schema_version", Found: "3", Want: "4"},
				"this report has schema_version 3; this build reads schema_version 4: rescan the application with this build"},
			{analysis.OtherVersionError{Field: "presentation_version", Want: "7"},
				"this report has no presentation_version; this build reads presentation_version 7: rescan the application with this build"},
			{analysis.OtherVersionError{Field: "source_schema_version", Found: "2"},
				"this report has source_schema_version 2; this build reads reports without source_schema_version: rescan the application with this build"},
			{analysis.OtherVersionError{Field: "source_schema_version"},
				"this report has source_schema_version; this build reads reports without source_schema_version: rescan the application with this build"},
		} {
			if got := tc.err.Error(); got != tc.want {
				t.Fatalf("message %q, want %q", got, tc.want)
			}
		}
	})
	t.Run("this version", func(t *testing.T) {
		data := withMarks(t, nil)
		if _, err := analysis.ReadSaved(data); err != nil {
			t.Fatal(err)
		}
		if err := analysis.CheckSavedVersion(data); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("before any other check", func(t *testing.T) {
		// A report of another version that also breaks a detail gets the
		// version message, not the detail.
		_, err := analysis.ReadSaved([]byte(`{"schema_version":3,"presentation_version":7,"uses":null,"findings":{}}`))
		var other *analysis.OtherVersionError
		if !errors.As(err, &other) || other.Field != "schema_version" {
			t.Fatalf("got %v, want the version message", err)
		}
	})
	t.Run("in memory", func(t *testing.T) {
		r, err := analysis.ReadSaved(withMarks(t, nil))
		if err != nil {
			t.Fatal(err)
		}
		var other *analysis.OtherVersionError
		r.PresentationVersion = 6
		if err := analysis.ValidateSaved(r); !errors.As(err, &other) || *other != (analysis.OtherVersionError{Field: "presentation_version", Found: "6", Want: "7"}) {
			t.Fatalf("ValidateSaved = %v, want the version message", err)
		}
		// In memory, presentation 0 is what the writer leaves out.
		r.PresentationVersion = 0
		if err := analysis.ValidateSaved(r); !errors.As(err, &other) || *other != (analysis.OtherVersionError{Field: "presentation_version", Want: "7"}) {
			t.Fatalf("ValidateSaved = %v, want the message for an absent mark", err)
		}
	})
}

func TestDuplicateUseRefused(t *testing.T) {
	raw, err := os.ReadFile(currentSample)
	if err != nil {
		t.Fatal(err)
	}
	var wire map[string]any
	if err := json.Unmarshal(raw, &wire); err != nil {
		t.Fatal(err)
	}
	uses := wire["uses"].([]any)
	uses[1].(map[string]any)["id"] = uses[0].(map[string]any)["id"]
	data, err := json.Marshal(wire)
	if err != nil {
		t.Fatal(err)
	}
	if r, err := analysis.ReadSaved(data); r != nil || err == nil || !strings.Contains(err.Error(), "duplicate use ID") {
		t.Fatalf("ReadSaved = %v, %v; want a refused duplicate", r != nil, err)
	}

	r, err := analysis.ReadSaved(raw)
	if err != nil {
		t.Fatal(err)
	}
	r.Uses = append(r.Uses, r.Uses[0])
	if err := r.ValidateUses(); err == nil || !strings.Contains(err.Error(), "duplicate candidate ID") {
		t.Fatalf("ValidateUses = %v, want a refused duplicate", err)
	}
}

// TestReadSavedUnknownKeys: keys that no build of this version writes, among
// them names an earlier version used, are unknown keys, which the reader
// accepts (decision 6 of issue 352). The Agent's reader has the same row.
func TestReadSavedUnknownKeys(t *testing.T) {
	raw := editSharedCode(t, sharedCodeCapture(t, "rule3/js"), func(r map[string]any) {
		r["practice"], r["client_entries"] = []any{}, nil
		use := r["uses"].([]any)[0].(map[string]any)
		use["route_id"], use["client_id"] = "r", "c"
	})
	if _, err := analysis.ReadSaved(raw); err != nil {
		t.Fatal(err)
	}
}
