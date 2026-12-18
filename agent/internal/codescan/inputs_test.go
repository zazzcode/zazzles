package codescan

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// decodeReport decodes saved findings as the intake does, reading the header
// once.
func decodeReport(raw []byte, b *budget) (report, error) {
	return decodeCheckedReport(raw, reportHeaderError(raw), b)
}

func TestSavedWireBounds(t *testing.T) {
	for _, tt := range []struct{ label, wire, class string }{
		{"empty native", `{"schema_version":4,"presentation_version":7,"uses":[]}`, ""},
		{"optional native entries absent", `{"schema_version":4,"presentation_version":7,"uses":[],"entries":null}`, ""},
		{"present findings null", `{"schema_version":4,"presentation_version":7,"uses":[],"findings":null}`, "invalid_schema"},
		{"legacy null discriminator", `{"schema_version":4,"presentation_version":7,"uses":[],"findings":[],"source_schema_version":null}`, "invalid_schema"},
		{"keys no build writes are unknown keys", `{"schema_version":4,"presentation_version":7,"uses":[],"findings":[],"client_entries":null,"practice":[]}`, ""},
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
			requireInputError(t, validateTarget(*m.Target, r, m.Limits, str(m.Scope.Applied.Entry)), tt.class)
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

func TestCleanRegistrationInputs(t *testing.T) {
	for _, tc := range []struct {
		name, class string
	}{
		{"registration scope", ""},
		{"registration and runner cuts", ""},
		{"unscoped entry limit", "invalid_reference"},
		{"redacted registration", "invalid_reference"},
		{"unread selector", "invalid_reference"},
		{"mismatched selector", "invalid_reference"},
		{"mismatched native selector", "invalid_reference"},
		{"unread scoped exclusion", "invalid_reference"},
		{"scoped incomplete source", "invalid_reference"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := comparisonFixtureCapture(t, "before").capture
			m, r := c.manifest, c.report
			m.Limits = append(m.Limits, "entry_inventory_unrecorded")
			switch tc.name {
			case "unscoped entry limit":
			case "redacted registration":
				r.SelectedScope.File = "/private/app.py"
				m.Limits = append(m.Limits, "scope_value_redacted")
			default:
				selected := "app.py"
				if tc.name == "unread selector" {
					selected = "absent.py"
				}
				m.Scope.Requested.Entry, m.Scope.Applied.Entry = &selected, &selected
				r.SelectedScope.File = selected
				m.Scope.Applied.Runners = []string{"python"}
				if tc.name == "mismatched selector" {
					m.Scope.Requested.Entry = nonempty("other.py")
				}
				if tc.name == "mismatched native selector" {
					r.SelectedScope.File = "other.py"
				}
			}
			if tc.name == "registration and runner cuts" || tc.name == "unread scoped exclusion" {
				fields := []string{"scan-inputs/v1", "app.py", str(m.Target.Inputs[1].Digest)}
				for _, cut := range []struct{ path, stage, reason string }{
					{"worker.js", "runner", "runner_not_selected"},
					{"worker.py", "registration", "entry_not_selected"},
				} {
					m.Target.Inputs = append(m.Target.Inputs, inputObservation{
						Path: cut.path, State: "excluded", Reason: &cut.reason, Roles: []string{cut.stage},
					})
					m.Scope.Applied.Exclusions = append(m.Scope.Applied.Exclusions, Exclusion{Path: &cut.path, Stage: cut.stage, Reason: cut.reason})
					if tc.name != "unread scoped exclusion" {
						m.Target.RootChildren = append(m.Target.RootChildren, directoryChild{cut.path, "file"})
						read := m.Target.Inputs[1]
						read.Path = cut.path
						m.Target.Inputs = append(m.Target.Inputs, read)
						fields = append(fields, cut.path, str(read.Digest))
					}
				}
				m.Target.InputsSHA256 = framedDigest(fields...)
				slices.SortFunc(m.Scope.Applied.Exclusions, compareManifestExclusion)
			}
			if tc.name == "scoped incomplete source" {
				m.Limits = append(m.Limits, "worktree_unrecorded")
			}
			raw, err := canonical(m.Scope.Requested)
			if err != nil {
				t.Fatal(err)
			}
			m.Scope.Digest = digest(bytes.TrimSuffix(raw, []byte("\n")))
			slices.Sort(m.Limits)
			requireInputError(t, validateManifest(*m, r, c.index, c.counts), tc.class)
		})
	}
}

// Receipts saved before the store probe completed keep their truncation cut
// and limit, and newer receipts carry tree identity reads. Both stay valid.
func TestLegacyProbeAndTreeIdentityInputs(t *testing.T) {
	path, reason := "src/module.js", "store_package_already_found"
	cut := inputObservation{Path: path, State: "excluded", Roles: []string{"source_store_probe"}, Reason: &reason}
	scope := AppliedScope{Runners: []string{"javascript"}, Exclusions: []Exclusion{{Stage: "source_store_probe", Path: &path, Reason: reason}}}
	if err := verifyManifestExclusions([]inputObservation{cut}, scope, []string{"source_probe_truncated"}, false, false); err != nil {
		t.Fatalf("legacy store probe cut rejected: %v", err)
	}
	if err := verifyManifestExclusions([]inputObservation{cut}, scope, nil, false, false); err == nil {
		t.Fatal("legacy store probe cut accepted without its limit")
	}
	digest, size := strings.Repeat("a", 64), int64(9)
	identity := inputObservation{Path: "README.md", State: "read", Roles: []string{"tree_identity"}, Digest: &digest, Size: &size}
	if err := validateInputShape(identity, nil); err != nil {
		t.Fatalf("tree identity read rejected: %v", err)
	}
}

// TestReadUnknownKeys: keys that no build of this version writes, among them
// names an earlier version used, are unknown keys, which the reader accepts
// (decision 6 of issue 352). The scanner's TestReadSavedUnknownKeys has the
// same edit.
func TestReadUnknownKeys(t *testing.T) {
	raw := editSharedCode(t, sharedCodeCapture(t, "js"), func(r map[string]any) {
		r["practice"], r["client_entries"] = []any{}, nil
		use := r["uses"].([]any)[0].(map[string]any)
		use["route_id"], use["client_id"] = "r", "c"
	})
	if _, err := readSharedCodeReport(raw); err != nil {
		t.Fatal(err)
	}
}
