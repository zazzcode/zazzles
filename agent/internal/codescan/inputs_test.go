package codescan

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestSavedWireBounds(t *testing.T) {
	for _, tt := range []struct{ label, wire, class string }{
		{"empty native", `{"schema_version":4,"presentation_version":7,"uses":[]}`, ""},
		{"optional native entries absent", `{"schema_version":4,"presentation_version":7,"uses":[],"entries":null}`, ""},
		{"present findings null", `{"schema_version":4,"presentation_version":7,"uses":[],"findings":null}`, "invalid_schema"},
		{"legacy null discriminator", `{"schema_version":4,"presentation_version":7,"uses":[],"findings":[],"source_schema_version":null}`, "invalid_schema"},
		{"legacy field present", `{"schema_version":4,"presentation_version":7,"uses":[],"findings":[],"client_entries":null}`, "invalid_schema"},
		{"unknown extension", `{"schema_version":4,"presentation_version":7,"uses":[],"extension":{"value":1e88}}`, ""},
		{"nullable use element", `{"schema_version":4,"presentation_version":7,"uses":[null],"findings":[]}`, "invalid_schema"},
		{"nullable entry element", `{"schema_version":4,"presentation_version":7,"uses":[],"findings":[],"entries":[null]}`, "invalid_schema"},
		{"entry missing location", `{"schema_version":4,"presentation_version":7,"uses":[],"findings":[],"entries":[{"id":"entry:x","kind":"http","instance_id":"fixture"}]}`, "invalid_schema"},
		{"use missing sink", `{"schema_version":4,"presentation_version":7,"findings":[],"uses":[{"id":"use:x","entry_id":"entry:x","invocation_context_id":"invocation:x","kind":"sql_query_candidate","assessment":{"status":"not_run"}}]}`, "invalid_schema"},
		{"numeric version exponent", `{"schema_version":4e0,"presentation_version":7,"uses":[],"findings":[]}`, "invalid_schema"},
		{"numeric version overflow", `{"schema_version":9999999999999999999999,"presentation_version":7,"uses":[],"findings":[]}`, "invalid_schema"},
		{"case alias", `{"Schema_version":4,"presentation_version":7,"uses":[],"findings":[]}`, "invalid_json"},
		{"escaped duplicate key", `{"schema_version":4,"presentation_version":7,"uses":[],"findings":[],"\u0075ses":[]}`, "invalid_json"},
		{"unpaired high surrogate", `{"schema_version":4,"presentation_version":7,"uses":[],"findings":[],"extension":"\uD800"}`, "invalid_json"},
		{"unpaired low surrogate key", `{"schema_version":4,"presentation_version":7,"uses":[],"findings":[],"\uDC00":0}`, "invalid_json"},
		{"valid pair and escaped backslash", `{"schema_version":4,"presentation_version":7,"uses":[],"findings":[],"extension":"\uD83D\uDE00 \\uD800"}`, ""},
	} {
		t.Run(tt.label, func(t *testing.T) {
			_, err := decodeReport([]byte(tt.wire), new(budget))
			requireInputError(t, err, tt.class)
		})
	}
	t.Run("reference ceiling", func(t *testing.T) {
		exact := []byte(`{"extension":[0]}`)
		requireInputError(t, uniqueJSON(exact, &budget{references: maxReferences - 1}), "")
		requireInputError(t, uniqueJSON(exact, &budget{references: maxReferences}), "size_limit")
	})
	t.Run("depth ceiling", func(t *testing.T) {
		wire := []byte(strings.Repeat("[", 82) + "0" + strings.Repeat("]", 82))
		requireInputError(t, uniqueJSON(wire, new(budget)), "size_limit")
	})
}

func TestTargetInputObservations(t *testing.T) {
	dir := filepath.Join("..", "..", "..", "scan", "testdata", "remediation", "shared-helper", "reference", "before")
	raw, err := os.ReadFile(filepath.Join(dir, "scan-run.json"))
	if err != nil {
		t.Fatal(err)
	}
	findings, err := os.ReadFile(filepath.Join(dir, "findings.json"))
	if err != nil {
		t.Fatal(err)
	}
	r, err := decodeReport(findings, new(budget))
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		label, class string
		edit         func(*target, *[]string)
	}{
		{"original clean", "", func(*target, *[]string) {}},
		{"clean changed limit", "invalid_reference", func(_ *target, l *[]string) { *l = append(*l, "input_changed") }},
		{"clean redacted scope", "invalid_reference", func(_ *target, l *[]string) { *l = append(*l, "scope_value_redacted") }},
		{"duplicate observation", "invalid_schema", func(x *target, _ *[]string) { x.Inputs = append(x.Inputs, x.Inputs[len(x.Inputs)-1]) }},
		{"duplicate with different roles", "invalid_schema", func(x *target, _ *[]string) {
			i := x.Inputs[len(x.Inputs)-1]
			i.Roles = []string{"zz_other_role"}
			x.Inputs = append(x.Inputs, i)
		}},
		{"unordered", "invalid_schema", func(x *target, _ *[]string) { slices.Reverse(x.Inputs) }},
		{"missing reason", "invalid_schema", func(x *target, _ *[]string) { x.Inputs[0].Reason = nil }},
		{"invalid role", "invalid_schema", func(x *target, _ *[]string) { x.Inputs[0].Roles = []string{"private/root"} }},
		{"missing incomplete limit", "invalid_schema", func(x *target, _ *[]string) {
			appendInputProbe(x, "path_type_nondirectory")
		}},
		{"compatible probe", "", func(x *target, l *[]string) {
			appendInputProbe(x, "path_type_nondirectory")
			x.Worktree = "unknown"
			*l = append(*l, "input_partial", "worktree_unrecorded")
		}},
		{"conflicting probe", "invalid_reference", func(x *target, l *[]string) {
			appendInputProbe(x, "path_type_directory")
			x.Worktree = "unknown"
			*l = append(*l, "input_partial", "worktree_unrecorded")
		}},
		{"recorded conflicting probe", "", func(x *target, l *[]string) {
			appendInputProbe(x, "path_type_directory")
			x.Worktree = "changed"
			*l = append(*l, "input_partial", "input_changed", "git_target_changed")
		}},
		{"unlisted clean read", "invalid_reference", func(x *target, _ *[]string) {
			x.RootChildren = x.RootChildren[:1]
		}},
		{"clean unexpected sibling", "invalid_reference", func(x *target, _ *[]string) {
			x.RootChildren = append(x.RootChildren, directoryChild{"z-unobserved", "file"})
		}},
	} {
		t.Run(tt.label, func(t *testing.T) {
			m, err := decodeManifest(raw, new(budget))
			if err != nil {
				t.Fatal(err)
			}
			tt.edit(m.Target, &m.Limits)
			slices.Sort(m.Limits)
			requireInputError(t, validateTarget(*m.Target, r, m.Limits), tt.class)
		})
	}
}

func appendInputProbe(x *target, reason string) {
	i := slices.IndexFunc(x.Inputs, func(o inputObservation) bool { return o.State == "read" })
	probe := inputObservation{Path: x.Inputs[i].Path, State: "partial", Reason: &reason, Roles: []string{"path_type"}}
	x.Inputs = slices.Insert(x.Inputs, i, probe)
}

func requireInputError(t *testing.T, err error, class string) {
	t.Helper()
	if class == "" && err != nil || class != "" && (err == nil || !strings.HasPrefix(err.Error(), class+":")) {
		t.Errorf("want diagnostic class %q, got %v", class, err)
	}
}
