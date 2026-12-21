package cli_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/agent/cli"
)

const verificationSchema = "zazzles.agent.scan-verification/v1"

func TestScanIntegratedHistory(t *testing.T) {
	a, b := scanFixtureBinding(t, "before"), scanFixtureBinding(t, "after")
	req := journeyRequest(t, "final", "source_only", a, b)
	result := runScanVerify(t, req, 2, "final preserves the excluded caller")
	old := runScanInspect(t, a, 0)
	work := fixtureWorkID(t, old, "finding:candidate:v1:b6bbad2d0a8a480af43f9b7554d1d799ac2601ca56ddb0b07ed1c35be127f0b8")
	if result["kind"] != "verification" || result["mode"] != "final" {
		t.Fatalf("expected final verification, got %v", result)
	}
	for _, raw := range result["history"].([]any) {
		row := raw.(map[string]any)
		if row["work_id"] == work {
			observations := row["observations"].([]any)
			if row["state"] != "held" || len(observations) != 2 || len(observations[1].(map[string]any)["candidate_ids"].([]any)) != 0 {
				t.Fatalf("excluded caller acquired evidence: %v", row)
			}
			return
		}
	}
	t.Fatalf("excluded caller %s disappeared from history", work)
}

func runScanVerify(t *testing.T, request map[string]any, want int, assertion string) map[string]any {
	t.Helper()
	file := filepath.Join(t.TempDir(), "verify.json")
	if err := os.WriteFile(file, scanJSON(t, request), 0600); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	if code := cli.Run([]string{"scan-verify", file}, strings.NewReader(""), &stdout, &stderr); code != want {
		t.Fatalf("%s: verification exit = %d, want %d (stdout %d bytes): %s", assertion, code, want, stdout.Len(), &stderr)
	}
	if want == 1 {
		if stdout.Len() != 0 {
			t.Fatalf("invalid verification emitted %d bytes", stdout.Len())
		}
		return nil
	}
	assertCanonicalComparisonReceipt(t, stdout.Bytes(), assertion)
	var result map[string]any
	if err := json.Unmarshal(stdout.Bytes(), &result); err != nil || result == nil {
		t.Fatalf("decode verification receipt: %v", err)
	}
	return result
}

func TestScanDependencyFirst(t *testing.T) {
	t.Parallel()
	a, b := scanFixtureBinding(t, "before"), scanFixtureBinding(t, "before")
	b["run_id"] = "synthetic-fresh-final"
	for _, tc := range []struct {
		name, workflow, evidence, wantReason string
		wantRefs                             int
	}{
		{"absent", "combined", "absent", "integrated_dependency_handoff_required", 0},
		{"integrated handoff", "combined", "integrated", "final_dependency_proof_required", 1},
		{"complete", "combined", "exact", "", 2},
		{"obsolete", "combined", "obsolete", "final_dependency_proof_required", 1},
		{"wrong tree", "combined", "wrong-tree", "final_dependency_proof_required", 1},
		{"reissued run", "combined", "same-run", "fresh_dependency_execution_required", 1},
		{"source only", "source_only", "exact", "", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := journeyRequest(t, "final", tc.workflow, a, b)
			refs := req["capture_refs"].([]string)
			catalog := req["catalog_dir"].(string)
			if tc.evidence != "absent" {
				dependencyRefs := []string{journeyAudit(t, catalog, a, "integrated", refs[0], refs[0], "audit-integrated", a["tree"], []string{"dependency-a"})}
				if tc.evidence != "integrated" {
					auditPin, run, tree := refs[1], "audit-final", b["tree"]
					switch tc.evidence {
					case "obsolete":
						auditPin = refs[0]
					case "wrong-tree":
						tree = strings.Repeat("a", 40)
					case "same-run":
						run = "audit-integrated"
					}
					dependencyRefs = append(dependencyRefs, journeyAudit(t, catalog, b, "final", refs[1], auditPin, run, tree, []string{}))
				}
				slices.Sort(dependencyRefs)
				req["dependency_refs"] = dependencyRefs
			}
			result := runScanVerify(t, req, 2, "original source work remains open")
			combined := result["combined"].(map[string]any)
			source := result["source"].(map[string]any)
			var dependencyReasons []string
			for _, item := range combined["reasons"].([]any) {
				hold := item.(map[string]any)
				if hold["subject"] == "dependency" {
					dependencyReasons = append(dependencyReasons, hold["reason"].(string))
				}
			}
			if source["state"] != "held" || len(result["dependency_refs"].([]any)) != tc.wantRefs {
				t.Fatalf("source readiness %v, dependency refs %v", source, result["dependency_refs"])
			}
			switch {
			case tc.workflow == "source_only":
				if combined["state"] != "unavailable" || !slices.Equal(dependencyReasons, []string{"source_only_objective"}) {
					t.Fatalf("source-only claimed dependency readiness: %v", combined)
				}
			case tc.wantReason != "":
				if !slices.Contains(dependencyReasons, tc.wantReason) {
					t.Fatalf("missing dependency reason %s: %v", tc.wantReason, combined)
				}
			default:
				if len(dependencyReasons) != 0 || len(result["dependency_open"].([]any)) != 0 ||
					len(result["dependency_baseline_open"].([]any)) != 1 {
					t.Fatalf("exact accepted dependency proof lost its baseline or current status: %v", result)
				}
			}
		})
	}
}

func journeyAudit(t *testing.T, catalog string, binding map[string]any, phase, captureRef, auditPin, run string, tree any, open []string) string {
	t.Helper()
	scopes := []string{"all_dependencies", "production"}
	artifact := journeyBytes(t, catalog, []byte(run+" accepted Audit result\n"))
	audit := journeyRecord(t, catalog, map[string]any{
		"kind": "audit_result", "capture_ref": auditPin, "run_id": run, "repository_id": binding["repository_id"],
		"revision": binding["revision"], "tree": tree, "scopes": scopes, "open_work_ids": open, "result_sha256": artifact,
	})
	acceptance := journeyRecord(t, catalog, map[string]any{
		"kind": "audit_acceptance", "capture_ref": auditPin, "audit_sha256": audit, "phase": phase, "reviewer": "audit-reviewer",
	})
	return journeyRecord(t, catalog, map[string]any{
		"kind": "dependency", "capture_ref": captureRef, "audit_sha256": audit, "acceptance_sha256": acceptance,
		"phase": phase, "reviewer": "audit-reviewer", "repository_id": binding["repository_id"],
		"revision": binding["revision"], "tree": tree, "scopes": scopes, "open_work_ids": open,
	})
}

func TestScanRepairRescan(t *testing.T) {
	a, b := scanFixtureBinding(t, "before"), scanFixtureBinding(t, "after")
	req := journeyRequest(t, "batch", "source_only", a, b)
	const finding = "finding:candidate:v1:f074c6edfaff1ca72d07804ef9248186796414ae09a005f21aa3a8f8e55976b2"
	work := fixtureWorkID(t, runScanInspect(t, a, 0), finding)
	req["work_ids"] = []string{work}
	result := runScanVerify(t, req, 2, "a protected rescan without independent behavior proof is held")
	for _, raw := range result["history"].([]any) {
		row := raw.(map[string]any)
		if row["work_id"] == work && row["state"] == "held" {
			return
		}
	}
	t.Fatalf("missing behavior proof advanced selection: %v", result)
}

func TestScanChangeGate(t *testing.T) {
	a, b := scanFixtureBinding(t, "before"), scanFixtureBinding(t, "before")
	b["run_id"] = "synthetic-distinct-change-run"
	req := journeyRequest(t, "change", "source_only", a, b)
	first := runScanVerify(t, req, 0, "unchanged measured coverage allows existing debt")
	second := runScanVerify(t, req, 0, "same request reproduces the result")
	if string(scanJSON(t, first)) != string(scanJSON(t, second)) || len(first["regressed"].([]any)) != 0 || len(first["debt"].([]any)) != 2 {
		t.Fatalf("same-tree change lost existing debt or produced a regression: %v", first)
	}
}

func journeyRequest(t *testing.T, mode, workflow string, bindings ...map[string]any) map[string]any {
	t.Helper()
	catalog := t.TempDir()
	refs := journeyCaptures(t, catalog, bindings, mode)
	a := bindings[0]
	return map[string]any{"schema": verificationSchema, "mode": mode, "repository_id": a["repository_id"], "captures": bindings, "capture_refs": refs, "catalog_dir": catalog,
		"objective_ref": journeyObjective(t, catalog, a, refs, workflow, []any{})}
}

func journeyCaptures(t *testing.T, catalog string, bindings []map[string]any, purposes ...string) []string {
	t.Helper()
	refs := make([]string, 0, len(bindings))
	prior := ""
	for n, binding := range bindings {
		record := map[string]any{"kind": "capture"}
		if prior != "" {
			record["prior_ref"] = prior
		}
		if n == 0 {
			record["purpose"] = "baseline"
		} else if n == len(bindings)-1 && len(purposes) != 0 {
			record["purpose"] = purposes[0]
		}
		for _, key := range []string{"run_id", "repository_id", "revision", "tree", "manifest_sha256", "findings_sha256", "scanner_sha256", "scope_sha256", "inputs_sha256", "objective_sha256"} {
			record[key] = binding[key]
		}
		prior = journeyRecord(t, catalog, record)
		refs = append(refs, prior)
	}
	return refs
}

func journeyObjective(t *testing.T, catalog string, a map[string]any, refs []string, workflow string, work []any) string {
	t.Helper()
	return journeyRecord(t, catalog, map[string]any{
		"kind": "objective", "repository_id": a["repository_id"], "workflow": workflow,
		"baseline_ref": refs[0], "capture_refs": refs, "scope_sha256": a["scope_sha256"],
		"objective_sha256": a["objective_sha256"], "expected_history_head": "", "predecessor_ref": "",
		"review_at": "2026-12-13T00:00:00Z", "work": work})
}

func journeyRecord(t *testing.T, catalog string, record map[string]any) string {
	t.Helper()
	return journeyBytes(t, catalog, scanJSON(t, record))
}

func journeyBytes(t *testing.T, catalog string, raw []byte) string {
	t.Helper()
	ref := fmt.Sprintf("%x", sha256.Sum256(raw))
	if err := os.WriteFile(filepath.Join(catalog, ref+".json"), raw, 0600); err != nil {
		t.Fatal(err)
	}
	return ref
}

func TestScanVerificationTerminalPurposeAndActions(t *testing.T) {
	a, b := scanFixtureBinding(t, "before"), scanFixtureBinding(t, "before")
	b["run_id"] = "same-tree-batch"
	req := journeyRequest(t, "batch", "source_only", a, b)
	req["mode"] = "final"
	result := runScanVerify(t, req, 2, "batch replay requires a trusted final execution")
	holds, _ := result["holds"].([]any)
	actions, _ := result["next_actions"].([]any)
	if len(holds) != 1 || holds[0].(map[string]any)["reason"] != "final_capture_required" ||
		!bytes.Equal(scanJSON(t, holds), scanJSON(t, actions)) {
		t.Errorf("batch replay omitted the required final capture action: holds %v, actions %v", holds, actions)
	}

	b["run_id"] = "same-tree-fresh-final"
	final := journeyRequest(t, "final", "source_only", a, b)
	result = runScanVerify(t, final, 2, "distinct final execution reaches source verification")
	if len(result["history"].([]any)) == 0 {
		t.Fatalf("trusted final capture did not reach source verification: %v", result["holds"])
	}
	final["mode"] = "change"
	result = runScanVerify(t, final, 2, "final capture cannot be used as a change execution")
	holds = result["holds"].([]any)
	if len(holds) != 1 || holds[0].(map[string]any)["reason"] != "final_capture_not_allowed" {
		t.Fatalf("change mode accepted a trusted final capture: %v", holds)
	}

	delete(req, "catalog_dir")
	result = runScanVerify(t, req, 2, "missing catalog requires a recovery action")
	holds, _ = result["holds"].([]any)
	actions, _ = result["next_actions"].([]any)
	if len(holds) != 1 || !bytes.Equal(scanJSON(t, holds), scanJSON(t, actions)) {
		t.Fatalf("missing catalog omitted the trusted records action: holds %v, actions %v", holds, actions)
	}
}

func TestScanVerificationResidualCheckpoint(t *testing.T) {
	t.Parallel()
	const first = "2026-12-13T00:00:00.123456780Z"
	const equivalent = "2026-12-12T19:00:00.123456780-05:00"
	const later = "2026-12-14T00:00:00.123456780Z"
	const finding = "finding:candidate:v1:f074c6edfaff1ca72d07804ef9248186796414ae09a005f21aa3a8f8e55976b2"
	a := scanFixtureBinding(t, "before")
	b := scanFixtureBinding(t, "before")
	b["run_id"] = "residual-review-b"
	c := scanFixtureBinding(t, "before")
	c["run_id"] = "residual-review-c"
	work := fixtureWorkID(t, runScanInspect(t, a, 0), finding)
	comparison := func(after map[string]any) any {
		return runScanCompare(t, map[string]any{"schema": comparisonSchema, "before": a, "after": after}, 0,
			"same-tree open work needs independent residual acceptance")["comparison_id"]
	}
	ab, ac := comparison(b), comparison(c)

	for _, tc := range []struct {
		name, timing, captureTime, want string
		extend                          bool
	}{
		{"retained trigger", "trigger", equivalent, "residual", true},
		{"retained expiry", "expiry", equivalent, "residual", true},
		{"missing execution time", "trigger", "", "open", false},
		{"conflicting terminal review", "trigger", later, "invalid", false},
		{"excess capture precision", "trigger", "2026-12-13T00:00:00.1234567801Z", "unavailable", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			catalog := t.TempDir()
			capture := func(binding map[string]any, purpose, prior, reviewAt string) string {
				record := map[string]any{"kind": "capture", "purpose": purpose}
				if prior != "" {
					record["prior_ref"] = prior
				}
				if reviewAt != "" {
					record["review_at"] = reviewAt
				}
				for _, key := range []string{"run_id", "repository_id", "revision", "tree", "manifest_sha256", "findings_sha256", "scanner_sha256", "scope_sha256", "inputs_sha256", "objective_sha256"} {
					record[key] = binding[key]
				}
				return journeyRecord(t, catalog, record)
			}
			aRef := capture(a, "baseline", "", "")
			bRef := capture(b, "batch", aRef, tc.captureTime)
			refs := []string{aRef, bRef}
			objective := map[string]any{
				"kind": "objective", "repository_id": a["repository_id"], "workflow": "source_only", "baseline_ref": aRef,
				"capture_refs": refs, "scope_sha256": a["scope_sha256"], "objective_sha256": a["objective_sha256"],
				"review_at": first, "work": []any{},
			}
			disposition := func(after string, cmp any) string {
				record := map[string]any{
					"kind": "disposition", "decision": "residual", "work_id": work, "comparison_id": cmp,
					"before_ref": aRef, "after_ref": after, "reviewer": "independent-reviewer", "behavior_refs": []string{},
					"owner": "maintainer", "reason": "reviewed risk", "scope": "same tree and original work",
				}
				if tc.timing == "trigger" {
					record["review_trigger"], record["trigger_checked_at"] = "risk review", first
				} else {
					record["expires_at"] = later
				}
				return journeyRecord(t, catalog, record)
			}
			dispositions := []string{disposition(bRef, ab)}
			req := map[string]any{"schema": verificationSchema, "mode": "batch", "repository_id": a["repository_id"],
				"captures": []map[string]any{a, b}, "capture_refs": refs, "catalog_dir": catalog,
				"objective_ref": journeyRecord(t, catalog, objective), "disposition_refs": dispositions}
			if tc.want == "invalid" {
				runScanVerify(t, req, 1, "terminal review time conflicts with objective")
				return
			}
			result := runScanVerify(t, req, 2, "other original work remains open")
			if tc.want == "unavailable" {
				requireScanHold(t, result, "capture_record_unavailable")
				return
			}
			if got := residualCheckpointStates(t, result, work); !slices.Equal(got, []string{"open", tc.want}) {
				t.Fatalf("original review states %v, want [open %s], holds %v", got, tc.want, result["holds"])
			}
			if !tc.extend {
				return
			}
			history := []string{}
			for _, record := range result["history_records"].([]any) {
				history = append(history, journeyBytes(t, catalog, append(scanJSON(t, record), '\n')))
			}
			head := result["history_head"]
			if len(history) != 2 || history[1] != head {
				t.Fatalf("invalid retained checkpoint: %v, head %v", history, head)
			}
			cRef := capture(c, "batch", bRef, later)
			refs = append(refs, cRef)
			dispositions = append(dispositions, disposition(cRef, ac))
			slices.Sort(dispositions)
			objective["capture_refs"], objective["review_at"], objective["expected_history_head"] = refs, later, head
			req["captures"], req["capture_refs"] = []map[string]any{a, b, c}, refs
			req["objective_ref"], req["disposition_refs"], req["history_refs"] = journeyRecord(t, catalog, objective), dispositions, history
			result = runScanVerify(t, req, 2, "stale residual holds new execution without invalidating trusted history")
			if got := residualCheckpointStates(t, result, work); !slices.Equal(got, []string{"open", "residual", "open"}) || result["history_head"] == "" {
				t.Fatalf("extended review states %v, head %v, holds %v", got, result["history_head"], result["holds"])
			}
		})
	}
}

func residualCheckpointStates(t *testing.T, result map[string]any, work string) []string {
	t.Helper()
	for _, item := range result["history"].([]any) {
		row := item.(map[string]any)
		if row["work_id"] != work {
			continue
		}
		var states []string
		for _, obs := range row["observations"].([]any) {
			states = append(states, obs.(map[string]any)["state"].(string))
		}
		return states
	}
	t.Fatalf("work %s absent from verified history: %v", work, result["holds"])
	return nil
}

func TestScanVerificationNestedAuditLimitIsAtomic(t *testing.T) {
	a, b := scanFixtureBinding(t, "before"), scanFixtureBinding(t, "before")
	b["run_id"] = "audit-limit-candidate"
	request := journeyRequest(t, "final", "combined", a, b)
	catalog, refs := request["catalog_dir"].(string), request["capture_refs"].([]string)
	// Compact malformed members reach the shared relation limit before typed decoding.
	raw := []byte(`{"kind":"audit_result","open_work_ids":[` + strings.Repeat("0,", 1_000_000) + "0]}")
	audit := journeyBytes(t, catalog, raw)
	request["dependency_refs"] = []string{journeyRecord(t, catalog, map[string]any{
		"kind": "dependency", "phase": "integrated", "capture_ref": refs[0],
		"repository_id": a["repository_id"], "revision": a["revision"], "tree": a["tree"],
		"audit_sha256": audit, "acceptance_sha256": strings.Repeat("b", 64),
		"reviewer": "audit-reviewer", "scopes": []string{"all_dependencies", "production"}, "open_work_ids": []string{},
	})}
	file := filepath.Join(t.TempDir(), "verify.json")
	if err := os.WriteFile(file, scanJSON(t, request), 0600); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	code := cli.Run([]string{"scan-verify", file}, strings.NewReader(""), &stdout, &stderr)
	if code != 1 || stdout.Len() != 0 || !strings.Contains(stderr.String(), "size_limit:") {
		t.Fatalf("nested Audit limit returned exit %d, stdout %d bytes, stderr %s", code, stdout.Len(), &stderr)
	}
}
