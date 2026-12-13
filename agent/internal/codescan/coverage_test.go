package codescan

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestIntakeCoverageReceipt(t *testing.T) {
	before := filepath.Join("..", "..", "..", "scan", "testdata", "remediation", "shared-helper", "reference", "before")
	after := filepath.Join("..", "..", "..", "scan", "testdata", "remediation", "shared-helper", "reference", "after")
	for _, dir := range []string{before, after} {
		if _, err := Inspect(Request{Schema: Schema, Mode: "inspect", BundleDir: dir}); err != nil {
			t.Fatalf("positive pair: %v", err)
		}
	}
	for _, name := range []string{"erase_completed_use", "erase_all", "erase_all_after", "erase_claim_partition", "omit_context_event", "omit_check_event", "forged_unknown_state", "clean_private_id", "dirty_private_revision", "unknown_private_tree", "unknown_private_format"} {
		t.Run(name, func(t *testing.T) {
			source := before
			if name == "erase_all_after" {
				source = after
			}
			dir := copyCoveragePair(t, source, func(m map[string]any) {
				c := m["coverage"].(map[string]any)
				rows, events := c["rows"].([]any), c["events"].([]any)
				claims := m["claims"].([]any)
				target := m["target"].(map[string]any)
				switch name {
				case "erase_completed_use":
					for _, v := range rows {
						row := v.(map[string]any)
						if !row["complete"].(bool) {
							continue
						}
						id := row["id"]
						row["use_ids"] = []any{}
						for _, v := range claims {
							claim := v.(map[string]any)
							if len(claim["coverage_row_ids"].([]any)) > 0 && claim["coverage_row_ids"].([]any)[0] == id {
								claim["coverage_row_ids"] = []any{}
							}
						}
						break
					}
				case "erase_claim_partition":
					claims[0].(map[string]any)["coverage_gaps"] = []any{}
				case "erase_all", "erase_all_after":
					c["rows"], c["events"] = []any{}, []any{}
					c["counts"].(map[string]any)["rows"] = 0
					for _, v := range claims {
						v.(map[string]any)["coverage_row_ids"] = []any{}
					}
				case "omit_context_event", "omit_check_event":
					for i, v := range events {
						e := v.(map[string]any)
						if e["state"] == "context_observed" && (e["check_id"] != nil) == (name == "omit_check_event") {
							c["events"] = append(events[:i:i], events[i+1:]...)
							break
						}
					}
				case "forged_unknown_state":
					for _, v := range rows {
						row := v.(map[string]any)
						if row["state"] == "unknown" {
							row["reasons"] = []any{}
							break
						}
					}
				case "clean_private_id":
					target["repository_id"] = "/private/canary/project"
				case "dirty_private_revision":
					target["worktree"], target["revision"] = "dirty", "/private/canary/revision"
				case "unknown_private_tree":
					target["worktree"], target["tree"] = "unknown", "/private/canary/tree"
				case "unknown_private_format":
					target["worktree"], target["object_format"] = "unknown", "/private/canary/format"
				}
			})
			request := filepath.Join(t.TempDir(), "intake.json")
			raw, err := canonical(Request{Schema: Schema, Mode: "inspect", BundleDir: dir})
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(request, raw, 0600); err != nil {
				t.Fatal(err)
			}
			var out bytes.Buffer
			code, err := Run(request, &out)
			if code != 1 || err == nil || out.Len() != 0 {
				t.Fatalf("invalid coverage receipt exit=%d stdout=%d err=%v", code, out.Len(), err)
			}
			if strings.Contains(err.Error(), "/private/canary/") {
				t.Fatal("diagnostic disclosed private input")
			}
		})
	}
}

func copyCoveragePair(t *testing.T, source string, mutate func(map[string]any)) string {
	t.Helper()
	dir := t.TempDir()
	for _, name := range []string{"scan-run.json", "findings.json"} {
		raw, err := os.ReadFile(filepath.Join(source, name))
		if err != nil {
			t.Fatal(err)
		}
		if name == "scan-run.json" {
			var m map[string]any
			if err := json.Unmarshal(raw, &m); err != nil {
				t.Fatal(err)
			}
			mutate(m)
			raw, err = canonical(m)
			if err != nil {
				t.Fatal(err)
			}
		}
		if err := os.WriteFile(filepath.Join(dir, name), raw, 0600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestIntakeSavedResultProof(t *testing.T) {
	source := filepath.Join("..", "..", "..", "scan", "testdata", "remediation", "shared-helper", "reference", "before")
	for _, scenario := range []string{"downgrade_confirmation", "invent_unjudged_protection", "negative_registration", "negative_definition", "unrelated_claim_link", "transposed_completed_witness"} {
		for _, paired := range []bool{false, true} {
			if !paired && oneOf(scenario, "unrelated_claim_link", "transposed_completed_witness") {
				continue
			}
			t.Run(fmt.Sprintf("%s/paired=%t", scenario, paired), func(t *testing.T) {
				dir := copyCoveragePair(t, source, func(m map[string]any) {
					if scenario == "unrelated_claim_link" {
						claims := m["claims"].([]any)
						claims[0].(map[string]any)["linked_finding_ids"] = []any{claims[1].(map[string]any)["finding_id"]}
					}
				})
				fpath := filepath.Join(dir, "findings.json")
				fraw, err := os.ReadFile(fpath)
				if err != nil {
					t.Fatal(err)
				}
				var r map[string]any
				if err := json.Unmarshal(fraw, &r); err != nil {
					t.Fatal(err)
				}
				findings, uses := r["findings"].([]any), r["uses"].([]any)
				switch scenario {
				case "downgrade_confirmation", "invent_unjudged_protection":
					for _, v := range findings {
						f := v.(map[string]any)
						f["status"], f["record_type"] = "not_applicable", "analysis"
						if scenario == "invent_unjudged_protection" {
							f["status"], f["record_type"], f["assessment_state"] = "protected_for_claim", "protection", "not_run"
						}
					}
					if scenario == "invent_unjudged_protection" {
						for _, v := range uses {
							u := v.(map[string]any)
							u["assessment"] = map[string]any{"status": "not_run"}
							delete(u, "completeness")
						}
					}
				case "negative_registration", "negative_definition":
					list, key := "registrations", "origin"
					if scenario == "negative_definition" {
						list, key = "callables", "definition"
					}
					r[list].([]any)[0].(map[string]any)[key].(map[string]any)["span"].(map[string]any)["start_byte"] = -1
				case "transposed_completed_witness":
					role := func(idx int) map[string]any {
						return uses[idx].(map[string]any)["completeness"].(map[string]any)["evidence"].(map[string]any)
					}
					role(0)["invoked_callable"] = role(1)["invoked_callable"]
				}
				edited, err := canonical(r)
				if err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(fpath, edited, 0600); err != nil {
					t.Fatal(err)
				}
				mpath := filepath.Join(dir, "scan-run.json")
				if paired {
					raw, err := os.ReadFile(mpath)
					if err != nil {
						t.Fatal(err)
					}
					var m map[string]any
					if err := json.Unmarshal(raw, &m); err != nil {
						t.Fatal(err)
					}
					artifact := m["artifact"].(map[string]any)
					artifact["sha256"], artifact["bytes"] = digest(edited), len(edited)
					if scenario == "downgrade_confirmation" || scenario == "invent_unjudged_protection" {
						counts := m["coverage"].(map[string]any)["counts"].(map[string]any)
						counts["findings_by_status"] = map[string]int{findings[0].(map[string]any)["status"].(string): len(findings)}
					}
					updated, err := canonical(m)
					if err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(mpath, updated, 0600); err != nil {
						t.Fatal(err)
					}
				} else if err := os.Remove(mpath); err != nil {
					t.Fatal(err)
				}
				assertInvalidCoveragePair(t, dir)
			})
		}
	}
}

func assertInvalidCoveragePair(t *testing.T, dir string) {
	t.Helper()
	request := filepath.Join(t.TempDir(), "intake.json")
	raw, err := canonical(Request{Schema: Schema, Mode: "inspect", BundleDir: dir})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(request, raw, 0600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	code, err := Run(request, &out)
	if code != 1 || err == nil || out.Len() != 0 {
		t.Fatalf("invalid pair exit=%d stdout=%d err=%v", code, out.Len(), err)
	}
}

func TestIntakeProducerAlphabet(t *testing.T) {
	source := filepath.Join("..", "..", "..", "scan", "testdata", "remediation", "shared-helper", "reference", "before")
	for _, tag := range []string{"v1.2.3+build", "x:y"} {
		t.Run(tag, func(t *testing.T) {
			dir := copyCoveragePair(t, source, func(m map[string]any) {
				m["producer"].(map[string]any)["scanner_version"] = tag
				limits := m["limits"].([]any)
				m["limits"] = slices.DeleteFunc(limits, func(v any) bool { return v == "scanner_version_unknown" })
			})
			if tag == "x:y" {
				assertInvalidCoveragePair(t, dir)
				return
			}
			if _, err := Inspect(Request{Schema: Schema, Mode: "inspect", BundleDir: dir}); err != nil {
				t.Fatal(err)
			}
		})
	}
}
