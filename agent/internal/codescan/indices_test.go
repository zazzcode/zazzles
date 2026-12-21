package codescan

import (
	"path/filepath"
	"testing"
)

func TestIntakeNativeDependencyIndices(t *testing.T) {
	t.Parallel()
	source := filepath.Join("..", "..", "..", "scan", "testdata", "remediation", "shared-helper", "reference", "after")
	for _, tc := range []struct {
		name  string
		patch func(map[string]any)
	}{
		{"input_out_of_bounds", func(u map[string]any) { inputValue(u)["dependency"] = 1 }},
		{"input_negative", func(u map[string]any) { inputValue(u)["dependency"] = -1 }},
		{"input_missing", func(u map[string]any) { delete(inputValue(u), "dependency") }},
		{"input_null", func(u map[string]any) { inputValue(u)["dependency"] = nil }},
		{"input_string", func(u map[string]any) { inputValue(u)["dependency"] = "0" }},
		{"input_aliased", func(u map[string]any) { delete(inputValue(u), "dependency"); inputValue(u)["Dependency"] = 0 }},
		{"path_missing_dependency", func(u map[string]any) { setPathPayload(u, "path", map[string]any{"protection": "raw"}) }},
		{"xss_null_dependency", func(u map[string]any) {
			setPathPayload(u, "xss", map[string]any{"dependency": nil, "protection": "raw"})
		}},
		{"guard_missing_context", func(u map[string]any) {
			u["path"] = map[string]any{"guards": []any{map[string]any{"kind": "allowlist"}}}
		}},
		{"extractor_null_context", func(u map[string]any) { u["path"] = map[string]any{"extractor": map[string]any{"context": nil}} }},
		{"path_guard_index", func(u map[string]any) {
			setPathPayload(u, "path", map[string]any{"dependency": 0, "controls": []int{0}})
		}},
		{"path_operand_dependency", func(u map[string]any) { setOperandPayload(u, "path", map[string]any{"dependencies": []int{1}}) }},
		{"command_operand_null_index", func(u map[string]any) { setOperandPayload(u, "command", map[string]any{"dependencies": []any{nil}}) }},
		{"command_operand_context", func(u map[string]any) { setOperandPayload(u, "command", map[string]any{"context": []int{-1}}) }},
		{"upload_control_context", func(u map[string]any) {
			u["upload"] = map[string]any{"type_controls": []any{map[string]any{"context": -1}}}
		}},
		{"deserialization_control_context", func(u map[string]any) {
			u["deserialization"] = map[string]any{"controls": []any{map[string]any{"context": -1}}}
		}},
		{"code_path_control", func(u map[string]any) {
			setPathPayload(u, "code", map[string]any{"dependency": 0, "controls": []int{-1}})
		}},
		{"redirect_path_control", func(u map[string]any) {
			setPathPayload(u, "redirect", map[string]any{"dependency": 0, "controls": []int{-1}})
		}},
		{"upload_path_control", func(u map[string]any) {
			setPathPayload(u, "upload", map[string]any{"dependency": 0, "controls": []int{-1}})
		}},
		{"deserialization_path_control", func(u map[string]any) {
			setPathPayload(u, "deserialization", map[string]any{"dependency": 0, "controls": []int{-1}})
		}},
		{"pollution_path_control", func(u map[string]any) {
			setPathPayload(u, "pollution", map[string]any{"dependency": 0, "controls": []int{-1}})
		}},
		{"outbound_origin", func(u map[string]any) { u["outbound"] = map[string]any{"destination_origin": "unknown-origin"} }},
		{"outbound_path_slot", func(u map[string]any) {
			u["outbound"] = map[string]any{"destination_origin": "request", "paths": []any{map[string]any{"dependency": 0, "operand": "wrong", "protection": "raw"}}}
		}},
		{"outbound_path_protection", func(u map[string]any) {
			u["outbound"] = map[string]any{"destination_origin": "request", "paths": []any{map[string]any{"dependency": 0, "operand": "destination", "protection": "invented"}}}
		}},
		{"outbound_missing_operand", func(u map[string]any) {
			u["outbound"] = map[string]any{"destination_origin": "configuration", "destination_provenance": map[string]any{}}
		}},
		{"control_edge_without_target", func(u map[string]any) {
			u["control_edges"] = []any{map[string]any{"kind": "branch", "from": u["sink"]}}
		}},
	} {
		for _, paired := range []bool{false, true} {
			label := tc.name + "/standalone"
			if paired {
				label = tc.name + "/paired"
			}
			t.Run(label, func(t *testing.T) {
				dir := copyCoveragePair(t, source, func(map[string]any) {})
				rewriteEvidencePair(t, dir, paired, func(r map[string]any) { tc.patch(firstObject(r, "uses")) })
				assertInvalidCoveragePair(t, dir)
			})
		}
	}
}

func inputValue(u map[string]any) map[string]any {
	return firstObject(u["input_facts"].(map[string]any), "values")
}
func setPathPayload(u map[string]any, name string, path map[string]any) {
	u[name] = map[string]any{"paths": []any{path}}
}
func setOperandPayload(u map[string]any, name string, operand map[string]any) {
	u[name] = map[string]any{"operands": []any{operand}}
}

func TestIntakeOptionalDispatchStage(t *testing.T) {
	source := filepath.Join("..", "..", "..", "scan", "testdata", "remediation", "shared-helper", "reference", "before")
	for _, name := range []string{"missing", "null", "negative"} {
		t.Run(name, func(t *testing.T) {
			dir := copyCoveragePair(t, source, func(map[string]any) {})
			rewriteEvidencePair(t, dir, true, func(r map[string]any) {
				d := firstObject(r, "dispatch_bindings")
				switch name {
				case "missing":
					delete(d, "stage")
				case "null":
					d["stage"] = nil
				case "negative":
					d["stage"] = -1
				}
			})
			if name == "negative" {
				assertInvalidCoveragePair(t, dir)
				return
			}
			if _, err := Inspect(Request{Schema: Schema, Mode: "inspect", BundleDir: dir}); err != nil {
				t.Fatalf("optional stage did not retain zero semantics: %v", err)
			}
		})
	}
}
