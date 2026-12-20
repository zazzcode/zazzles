package analysis

import (
	"slices"
	"testing"
)

// TestLogEvidenceMissing holds the two blockers of a log claim whose own
// evidence is incomplete, with the kind, the detail and the order that the log
// policy saves in blocking_gaps.
func TestLogEvidenceMissing(t *testing.T) {
	binding := Gap{Kind: "logger_binding_missing", Detail: "verified logger or request-logging binding is required"}
	source := Gap{Kind: "log_source_missing", Detail: "request, literal personal-data or verified storage source evidence is required"}
	logger := []Evidence{{Kind: "logger_binding", Text: "log"}}
	from := func(kinds ...string) []Dependency {
		var deps []Dependency
		for _, kind := range kinds {
			deps = append(deps, Dependency{Source: Evidence{Kind: kind, Text: "value"}})
		}
		return deps
	}
	for _, tc := range []struct {
		name    string
		context []Evidence
		deps    []Dependency
		want    []Gap
	}{
		{"binding and request source", logger, from("input_source"), nil},
		{"literal personal-data source", logger, from("literal_sensitive_source"), nil},
		{"storage source", logger, from("storage_source"), nil},
		{"an accepted source among others", logger, from("unresolved_source", "storage_source"), nil},
		{"a binding among other context", []Evidence{{Kind: "sink_binding"}, {Kind: "logger_binding"}}, from("input_source"), nil},
		{"no binding", nil, from("input_source"), []Gap{binding}},
		{"other context than a binding", []Evidence{{Kind: "sink_binding", Text: "log"}}, from("input_source"), []Gap{binding}},
		{"no dependency", logger, nil, []Gap{source}},
		{"configuration source", logger, from(ConfigurationSource), []Gap{source}},
		{"external response source", logger, from("external_response_source"), []Gap{source}},
		{"unresolved source", logger, from("unresolved_source"), []Gap{source}},
		{"neither, binding first", nil, nil, []Gap{binding, source}},
	} {
		got := LogEvidenceMissing(CandidateUse{Kind: "log_sink_candidate", Context: tc.context, Dependencies: tc.deps})
		if !slices.Equal(got, tc.want) {
			t.Errorf("%s: %+v, want %+v", tc.name, got, tc.want)
		}
	}
}
