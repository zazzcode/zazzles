package cli_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/agent/cli"
)

func TestScanInspectCorpus(t *testing.T) {
	t.Parallel()
	bundle := scanReference(t, "before")
	result := runScanInspect(t, map[string]any{
		"schema": "zazzles.agent.scan-intake/v1", "mode": "inspect", "bundle_dir": bundle,
	}, 0)
	items, _ := result["items"].([]any)
	if result["kind"] != "intake" || result["binding"] != "inspection" || len(items) != 2 {
		t.Fatalf("portable saved fixture must import both callers as unbound work, got binding %v and %d items", result["binding"], len(items))
	}
	_, reordered := savedScanObject(t, bundle, "findings.json")
	rows := reordered["findings"].([]any)
	rep, member := rows[0].(map[string]any), rows[1].(map[string]any)
	if rep["grouped_into"] != nil {
		rep, member = member, rep
	}
	delete(rep, "grouped_use_ids")
	delete(member, "grouped_into")
	rep["grouped_into"] = member["id"]
	member["grouped_use_ids"] = []any{rep["use_id"]}
	slices.Reverse(rows)
	slices.Reverse(reordered["uses"].([]any))
	check := func(dir string, want int) map[string]any {
		return runScanInspect(t, map[string]any{"schema": "zazzles.agent.scan-intake/v1", "mode": "inspect", "bundle_dir": dir}, want)
	}
	other := check(writeScanPair(t, scanJSON(t, reordered), nil), 0)
	if len(other["items"].([]any)) != 2 {
		t.Fatal("representative changed caller census")
	}
	for _, item := range items {
		row := item.(map[string]any)
		found := false
		for _, candidate := range other["items"].([]any) {
			v := candidate.(map[string]any)
			if v["finding_id"] == row["finding_id"] && v["use_id"] == row["use_id"] && v["invocation_context_id"] == row["invocation_context_id"] {
				found = true
			}
		}
		if !found {
			t.Fatal("record order or representative changed original caller identity")
		}
	}
	totals := map[string]int{}
	uses, reps, members := 0, 0, 0
	for _, name := range []string{"ThreatByte", "juice-shop", "nodejs-goof", "oss-oopssec-store", "python-insecure-app", "vuln-nextjs", "vuln-symfony", "vulnerable-flask-app", "vulnerable-typescript-app"} {
		t.Run(name, func(t *testing.T) {
			dir := filepath.Join("..", "..", "scan", "testdata", "saved-reports", name)
			raw, _ := savedScanObject(t, dir, "findings.json")
			if name == "oss-oopssec-store" {
				check(writeScanPair(t, raw, nil), 1)
				raw = repairedOopsSec(t, raw)
			}
			r := check(writeScanPair(t, raw, nil), 0)
			if r["binding"] != "inspection" {
				t.Fatal("historical report became bound")
			}
			c := r["counts"].(map[string]any)
			uses += int(c["contextual_uses"].(float64))
			reps += int(c["representatives"].(float64))
			members += int(c["folded_members"].(float64))
			for k, v := range c["findings_by_status"].(map[string]any) {
				totals[k] += int(v.(float64))
			}
		})
	}
	want := map[string]int{"confirmed_vulnerability": 174, "poor_practice": 5, "needs_review": 454, "needs_evidence": 48, "protected_for_claim": 86, "not_applicable": 5}
	if uses != 772 || reps != 591 || members != 181 || !reflect.DeepEqual(totals, want) {
		t.Fatalf("corpus totals uses=%d reps=%d folded=%d status=%v", uses, reps, members, totals)
	}
}

func TestScanInspectClaimCoverage(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, label, status, action string
		held                        bool
	}{
		{"blocker", "before", "confirmed_vulnerability", "repair", true},
		{"unclassified", "before", "confirmed_vulnerability", "repair", true},
		{"unresolved limit", "before", "confirmed_vulnerability", "repair", true},
		{"resolved limit", "before", "confirmed_vulnerability", "repair", true},
		{"unmeasured row only", "before", "confirmed_vulnerability", "repair", true},
		{"measured control", "before", "confirmed_vulnerability", "repair", false},
		{"protected control", "after", "protected_for_claim", "preserve", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bind := scanFixtureBinding(t, tc.label)
			base := bind["bundle_dir"].(string)
			_, report := savedScanObject(t, base, "findings.json")
			_, manifest := savedScanObject(t, base, "scan-run.json")
			claim := manifest["claims"].([]any)[0].(map[string]any)
			for _, row := range report["findings"].([]any) {
				finding := row.(map[string]any)
				if finding["id"] == claim["finding_id"] {
					editIntakeClaimCoverage(tc.name, finding, claim, report, manifest)
				}
			}
			dir := writeScanPair(t, scanJSON(t, report), manifest)
			for field, file := range map[string]string{"findings_sha256": "findings.json", "manifest_sha256": "scan-run.json"} {
				raw, _ := savedScanObject(t, dir, file)
				bind[field] = fmt.Sprintf("%x", sha256.Sum256(raw))
			}
			bind["bundle_dir"] = dir
			inspect := map[string]any{"schema": bind["schema"], "mode": "inspect", "bundle_dir": dir}
			for _, mode := range []struct {
				req     map[string]any
				binding string
			}{{inspect, "inspection"}, {bind, "bound"}} {
				t.Run(mode.binding, func(t *testing.T) {
					result := runScanInspect(t, mode.req, 0)
					if result["binding"] != mode.binding {
						t.Fatalf("binding = %v, want %q", result["binding"], mode.binding)
					}
					var workID string
					for _, value := range result["items"].([]any) {
						item := value.(map[string]any)
						if item["finding_id"] == claim["finding_id"] {
							if item["status"] != tc.status || item["action"] != tc.action || item["assessment_state"] != "completed" {
								t.Fatalf("diagnostic changed saved status, action or assessment")
							}
							workID = item["work_id"].(string)
						}
					}
					if !strings.HasPrefix(workID, "sc-") {
						t.Fatal("original claim has no work ID")
					}
					rowID := claim["coverage_row_ids"].([]any)[0].(string)
					var workHolds []string
					var rowHeld bool
					for _, value := range result["holds"].([]any) {
						hold := value.(map[string]any)
						subject := hold["subject"].(string)
						if hold["reason"] != "coverage_incomplete" {
							continue
						}
						if strings.HasPrefix(subject, "sc-") {
							workHolds = append(workHolds, subject)
						}
						rowHeld = rowHeld || subject == rowID
					}
					var want []string
					if tc.held {
						want = []string{workID}
					}
					if !slices.Equal(workHolds, want) {
						t.Errorf("claim evidence work holds = %v, want %v", workHolds, want)
					}
					if (strings.HasSuffix(tc.name, " limit") || tc.name == "unmeasured row only") && (!strings.HasPrefix(rowID, "row:") || !rowHeld) {
						t.Errorf("missing coverage row hold for %s", rowID)
					}
				})
			}
		})
	}
}

func editIntakeClaimCoverage(name string, finding, claim, report, manifest map[string]any) {
	for _, row := range report["uses"].([]any) {
		u := row.(map[string]any)
		if u["id"] != finding["use_id"] {
			continue
		}
		gaps := u["gaps"].([]any)
		sample := gaps[0].(map[string]any)
		gap := map[string]any{"kind": "fixture_evidence_gap", "detail": "Synthetic missing claim evidence", "at": sample["at"]}
		ref := func(ledger string, index int) map[string]any {
			return map[string]any{"ledger": ledger, "index": index}
		}
		switch name {
		case "blocker":
			finding["blocking_evidence"] = []any{gap}
			claim["blockers"] = []any{ref("finding_blocking_evidence", 0)}
			manifest["coverage"].(map[string]any)["counts"].(map[string]any)["blocked_claims"] = 1
		case "unclassified":
			gap["kind"] = sample["kind"]
			u["gaps"] = append(gaps, gap)
			claim["unclassified_gaps"] = []any{ref("use_gaps", len(gaps))}
			for _, value := range manifest["coverage"].(map[string]any)["rows"].([]any) {
				row := value.(map[string]any)
				if row["id"] == claim["coverage_row_ids"].([]any)[0] {
					row["gap_refs"] = append(row["gap_refs"].([]any), map[string]any{
						"ledger": "use", "use_id": u["id"], "index": len(gaps), "dispatch_binding_id": nil,
					})
				}
			}
		case "unresolved limit", "resolved limit", "unmeasured row only":
			coverage := manifest["coverage"].(map[string]any)
			for _, value := range coverage["rows"].([]any) {
				row := value.(map[string]any)
				if row["id"] != claim["coverage_row_ids"].([]any)[0] {
					continue
				}
				row["complete"] = false
				row["reasons"] = []any{"check_completion_unrecorded"}
				coverage["events"] = slices.DeleteFunc(coverage["events"].([]any), func(value any) bool {
					event := value.(map[string]any)
					return event["state"] == "completed" && event["invocation_context_id"] == row["invocation_context_id"] &&
						event["check_id"] == row["check_id"]
				})
			}
			if name == "unmeasured row only" {
				return
			}
			completeness := u["completeness"].(map[string]any)
			completeness["judged_limits"] = []any{gap}
			claim["coverage_gaps"] = append(claim["coverage_gaps"].([]any), ref("completeness_judged_limits", 0))
			if name == "resolved limit" {
				completeness["resolved_gaps"] = []any{gap}
				claim["resolved_gaps"] = []any{ref("completeness_resolved_gaps", 0)}
			}
		}
		return
	}
}

func scanReference(t *testing.T, label string) string {
	t.Helper()
	path, err := filepath.Abs(filepath.Join("..", "..", "scan", "testdata", "remediation", "shared-helper", "reference", label))
	if err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(filepath.Join(path, "findings.json")); err != nil || !info.Mode().IsRegular() {
		t.Fatalf("missing saved reference: %v", err)
	}
	return path
}

func runScanInspect(t *testing.T, request map[string]any, want int, flags ...string) map[string]any {
	t.Helper()
	raw := runScanInspectBytes(t, request, want, flags...)
	if want == 1 {
		return nil
	}
	var result map[string]any
	if err := json.Unmarshal(raw, &result); err != nil {
		t.Fatal(err)
	}
	return result
}

func runScanInspectBytes(t *testing.T, request map[string]any, want int, flags ...string) []byte {
	t.Helper()
	content, err := json.Marshal(request)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "request.json")
	if err := os.WriteFile(path, content, 0600); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	args := append([]string{"scan-inspect"}, flags...)
	code := cli.Run(append(args, path), strings.NewReader(""), &stdout, &stderr)
	if code != want {
		t.Fatalf("intake exit = %d, want %d (stdout %d bytes): %s", code, want, stdout.Len(), &stderr)
	}
	if want == 1 {
		if stdout.Len() != 0 {
			t.Fatalf("invalid request emitted %d bytes", stdout.Len())
		}
		return nil
	}
	return stdout.Bytes()
}

func TestScanIntakeAtomic(t *testing.T) {
	base := scanReference(t, "before")
	for _, name := range []string{"version", "duplicate", "broken_final_join", "mismatched_count", "attempt_digest", "missing_gate", "follow_up_budget", "null_claim_links", "wrong_operand", "wrong_row_state", "file_size", "symlink"} {
		t.Run(name, func(t *testing.T) {
			raw, f := savedScanObject(t, base, "findings.json")
			_, m := savedScanObject(t, base, "scan-run.json")
			switch name {
			case "version":
				f["schema_version"] = 99
			case "broken_final_join":
				f["findings"].([]any)[len(f["findings"].([]any))-1].(map[string]any)["use_id"] = "candidate:bad"
			case "mismatched_count":
				m["coverage"].(map[string]any)["counts"].(map[string]any)["contextual_uses"] = 1
			case "null_claim_links":
				f["findings"].([]any)[0].(map[string]any)["linked_use_ids"] = nil
			case "file_size":
				m["target"].(map[string]any)["inputs"].([]any)[1].(map[string]any)["bytes"] = 100000
			case "wrong_row_state":
				rows := m["coverage"].(map[string]any)["rows"].([]any)
				for _, raw := range rows {
					row := raw.(map[string]any)
					if len(row["use_ids"].([]any)) > 0 {
						row["state"] = "checked_zero"
						break
					}
				}
			case "wrong_operand":
				m["claims"].([]any)[0].(map[string]any)["descriptor"].(map[string]any)["operands"].([]any)[0].(map[string]any)["roles"] = []string{"sql_parameters"}
			case "missing_gate":
				delete(m["judgment"].(map[string]any)["uses"].([]any)[0].(map[string]any), "gate")
			case "follow_up_budget":
				m["judgment"].(map[string]any)["follow_up_base_requests"] = 100
			case "attempt_digest":
				m["judgment"].(map[string]any)["attempts"].([]any)[0].(map[string]any)["request_sha256"] = strings.Repeat("f", 64)
			}
			data := scanJSON(t, f)
			if name == "duplicate" {
				data = append([]byte(`{"schema_version":4,`), data[1:]...)
			}
			dir := writeScanPair(t, data, m)
			if name == "symlink" {
				file := filepath.Join(dir, "findings.json")
				if err := os.Remove(file); err != nil {
					t.Fatal(err)
				}
				origin := writeScanPair(t, raw, nil)
				if err := os.Symlink(filepath.Join(origin, "findings.json"), file); err != nil {
					t.Fatal(err)
				}
			}
			runScanInspect(t, map[string]any{"schema": "zazzles.agent.scan-intake/v1", "mode": "inspect", "bundle_dir": dir}, 1)
		})
	}
}

func TestScanBind(t *testing.T) {
	t.Parallel()
	for _, which := range []string{"before", "after"} {
		t.Run(which, func(t *testing.T) {
			req := scanFixtureBinding(t, which)
			if result := runScanInspect(t, req, 0); result["binding"] != "bound" {
				t.Fatal("valid Git capture did not bind")
			} else if which == "after" {
				requireScanHold(t, result, "caller_excluded")
			}
		})
	}
	for _, name := range []string{"wrong_repository", "stale_tree", "rehashed_report", "different_checks", "dirty", "missing_auxiliary", "untracked_directory", "wrong_applied", "missing_manifest"} {
		t.Run(name, func(t *testing.T) {
			req := scanFixtureBinding(t, "before")
			root := req["repository"].(string)
			bundle := req["bundle_dir"].(string)
			reason := map[string]string{"wrong_repository": "pin_mismatch", "stale_tree": "unbound_tree", "rehashed_report": "pin_mismatch", "different_checks": "scope_unknown", "dirty": "inputs_changed", "missing_auxiliary": "inputs_changed", "untracked_directory": "inputs_changed", "wrong_applied": "scope_unknown", "missing_manifest": "profile_incomplete"}[name]
			changeFile := func(path, data string) {
				if err := os.WriteFile(filepath.Join(root, path), []byte(data), 0600); err != nil {
					t.Fatal(err)
				}
			}
			switch name {
			case "wrong_repository":
				req["repository_id"] = "wrong-repository"
			case "stale_tree":
				req["tree"] = strings.Repeat("a", 40)
			case "dirty":
				changeFile("app.py", "# changed\n")
			case "missing_auxiliary":
				changeFile("package.json", "{}")
			case "untracked_directory":
				if err := os.Mkdir(filepath.Join(root, "untracked"), 0700); err != nil {
					t.Fatal(err)
				}
			case "different_checks", "wrong_applied":
				var s map[string]any
				if err := json.Unmarshal(req["expected_scope"].(json.RawMessage), &s); err != nil {
					t.Fatal(err)
				}
				if name == "different_checks" {
					s["checks_sha256"] = strings.Repeat("a", 64)
				} else {
					s["selected_entries"] = []string{}
				}
				req["expected_scope"] = s
			case "missing_manifest":
				raw, _ := savedScanObject(t, bundle, "findings.json")
				req["bundle_dir"] = writeScanPair(t, raw, nil)
			case "rehashed_report":
				_, f := savedScanObject(t, bundle, "findings.json")
				_, m := savedScanObject(t, bundle, "scan-run.json")
				f["root"] = "other"
				req["bundle_dir"] = writeScanPair(t, scanJSON(t, f), m)
			}
			requireScanHold(t, runScanInspect(t, req, 2), reason)
		})
	}
}

func TestScanCarryForward(t *testing.T) {
	origin := scanFixtureBinding(t, "before")
	before := runScanInspect(t, origin, 0)
	after := scanFixtureBinding(t, "after")
	item := before["items"].([]any)[0].(map[string]any)
	row := map[string]any{"origin_bundle_dir": origin["bundle_dir"], "origin": before["pins"], "ticket_ref": "ticket-7", "claim_kind": item["kind"]}
	for _, k := range []string{"work_id", "finding_id", "use_id", "entry_id", "invocation_context_id", "dispatch_binding_id"} {
		row[k] = item[k]
	}
	pins := before["pins"].(map[string]any)
	secondPins := map[string]any{}
	for k, v := range pins {
		secondPins[k] = v
	}
	secondPins["run_id"] = "second-origin"
	second := map[string]any{}
	for k, v := range row {
		second[k] = v
	}
	second["origin"] = secondPins
	after["carry_forward"] = []any{row, second}
	first := runScanInspect(t, after, 0)
	repeat := runScanInspect(t, after, 0)
	if !reflect.DeepEqual(first, repeat) {
		t.Fatal("repeat changed import")
	}
	rows := first["carry_forward"].([]any)
	if len(rows) != 2 {
		t.Fatal("same bytes in separate origin jobs merged")
	}
	for _, v := range rows {
		kept := v.(map[string]any)
		if kept["state"] != "retained" || !reflect.DeepEqual(kept["item"], item) {
			t.Fatal("origin work mutated")
		}
	}
	raw := scanJSON(t, first)
	for _, private := range []string{origin["repository"].(string), origin["bundle_dir"].(string), "app.py", "SELECT "} {
		if bytes.Contains(raw, []byte(private)) {
			t.Fatalf("intake leaked private source data")
		}
	}
	row["origin_bundle_dir"] = nil
	after["carry_forward"] = []any{row}
	pending := runScanInspect(t, after, 0)
	requireScanHold(t, pending, "origin_unavailable")
	row["origin_bundle_dir"] = origin["bundle_dir"]
	row["invocation_context_id"] = "invocation:foreign"
	runScanInspect(t, after, 1)
}

func scanFixtureBinding(t *testing.T, label string) map[string]any {
	t.Helper()
	bundle := scanReference(t, label)
	root := filepath.Join(t.TempDir(), "fixture")
	script := filepath.Join(filepath.Dir(filepath.Dir(bundle)), "materialize.sh")
	if b, err := exec.Command("sh", script, label, root).CombinedOutput(); err != nil {
		t.Fatalf("materialize synthetic Git fixture: %v %s", err, b)
	}
	read := func(name string) []byte {
		raw, err := os.ReadFile(filepath.Join(bundle, name))
		if err != nil {
			t.Fatal(err)
		}
		return raw
	}
	manifest := read("scan-run.json")
	var m struct {
		Producer struct {
			Binary string `json:"binary_sha256"`
		}
		Scope struct {
			Requested string `json:"requested_sha256"`
			Applied   json.RawMessage
		}
		Target struct {
			RepositoryID string `json:"repository_id"`
			Revision     string
			Tree         string
			Inputs       string `json:"inputs_sha256"`
		}
	}
	if err := json.Unmarshal(manifest, &m); err != nil {
		t.Fatal(err)
	}
	return map[string]any{
		"schema": "zazzles.agent.scan-intake/v1", "bundle_dir": bundle, "mode": "bind",
		"repository": root, "repository_id": m.Target.RepositoryID, "run_id": "synthetic-" + label, "revision": m.Target.Revision, "tree": m.Target.Tree,
		"findings_sha256": fmt.Sprintf("%x", sha256.Sum256(read("findings.json"))), "manifest_sha256": fmt.Sprintf("%x", sha256.Sum256(manifest)),
		"scanner_sha256": m.Producer.Binary, "scope_sha256": m.Scope.Requested, "inputs_sha256": m.Target.Inputs,
		"objective_sha256": strings.Repeat("a", 64), "expected_scope": m.Scope.Applied,
	}
}

func writeScanPair(t *testing.T, findings []byte, manifest map[string]any) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "findings.json"), findings, 0600); err != nil {
		t.Fatal(err)
	}
	if manifest != nil {
		artifact := manifest["artifact"].(map[string]any)
		artifact["bytes"] = len(findings)
		artifact["sha256"] = fmt.Sprintf("%x", sha256.Sum256(findings))
		var data bytes.Buffer
		enc := json.NewEncoder(&data)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(manifest); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "scan-run.json"), data.Bytes(), 0600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func savedScanObject(t *testing.T, dir, name string) ([]byte, map[string]any) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	var v map[string]any
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatal(err)
	}
	return raw, v
}

func scanJSON(t *testing.T, v any) []byte {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func requireScanHold(t *testing.T, result map[string]any, reason string) {
	t.Helper()
	for _, h := range result["holds"].([]any) {
		if h.(map[string]any)["reason"] == reason {
			return
		}
	}
	t.Errorf("missing hold %q", reason)
}

func repairedOopsSec(t *testing.T, raw []byte) []byte {
	t.Helper()
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		t.Fatal(err)
	}
	var findings []json.RawMessage
	if err := json.Unmarshal(fields["findings"], &findings); err != nil {
		t.Fatal(err)
	}
	for _, pair := range [][2]int{{13, 16}, {15, 17}} {
		var rep, member map[string]json.RawMessage
		if err := json.Unmarshal(findings[pair[0]], &rep); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(findings[pair[1]], &member); err != nil {
			t.Fatal(err)
		}
		var listed []string
		if err := json.Unmarshal(rep["grouped_use_ids"], &listed); err != nil {
			t.Fatal(err)
		}
		if len(listed) != 1 || string(scanJSON(t, listed[0])) != string(member["use_id"]) || string(rep["id"]) != string(member["grouped_into"]) {
			t.Fatal("pinned fold changed")
		}
		delete(rep, "grouped_use_ids")
		delete(member, "grouped_into")
		findings[pair[0]], findings[pair[1]] = scanJSON(t, rep), scanJSON(t, member)
	}
	fields["findings"] = scanJSON(t, findings)
	derived := scanJSON(t, fields)
	if got := fmt.Sprintf("%x", sha256.Sum256(derived)); got != "bdc77f9f7230ec84a6faf4ff684dfb9cba1ff740107883eb4f5a6792d6a22277" {
		t.Fatalf("derivative digest = %s", got)
	}
	return derived
}

func TestScanInspectJudgments(t *testing.T) {
	pair := scanReference(t, "before")
	raw, _ := savedScanObject(t, pair, "findings.json")
	inspect := func(dir string) map[string]any {
		return map[string]any{"schema": "zazzles.agent.scan-intake/v1", "mode": "inspect", "bundle_dir": dir}
	}
	for name, req := range map[string]map[string]any{
		"inspection": inspect(pair), "bound": scanFixtureBinding(t, "before"),
		"standalone": inspect(writeScanPair(t, raw, nil)),
	} {
		t.Run(name, func(t *testing.T) {
			plain := runScanInspect(t, req, 0)
			result := runScanInspect(t, req, 0, "--evidence")
			rows, present := result["judgments"].([]any)
			delete(result, "judgments")
			if !reflect.DeepEqual(result, plain) {
				t.Fatal("evidence changed the original intake")
			}
			if name == "standalone" {
				if present {
					t.Fatal("inferred judgment ledger from standalone assessments")
				}
				return
			}
			if len(rows) != 2 {
				t.Fatalf("expected both callers, got %d", len(rows))
			}
			uses := map[any]bool{}
			for _, raw := range rows {
				row := raw.(map[string]any)
				uses[row["use_id"]] = true
				if row["outcome"] != "completed" || row["transport_attempts"] != float64(1) || row["gate"] != nil ||
					row["api_model_id"] != "python-sqlite3-dbapi-v1" {
					t.Fatalf("unexpected direct judgment %v", row)
				}
			}
			for _, raw := range plain["items"].([]any) {
				if !uses[raw.(map[string]any)["use_id"]] {
					t.Fatal("lost a folded or representative use")
				}
			}
		})
	}
	_, manifest := savedScanObject(t, pair, "scan-run.json")
	manifest["judgment"].(map[string]any)["attempts"] = []any{}
	runScanInspect(t, inspect(writeScanPair(t, raw, manifest)), 1, "--evidence")
}

func TestScanInspectSelectionUsesOnlyNativeEvidence(t *testing.T) {
	pair := scanReference(t, "after")
	request := func(dir string) map[string]any {
		return map[string]any{"schema": "zazzles.agent.scan-intake/v1", "mode": "inspect", "bundle_dir": dir}
	}
	copyDir := t.TempDir()
	// Try to add work and to reclassify a protected caller.
	_, report := savedScanObject(t, pair, "findings.json")
	protected := report["uses"].([]any)[0].(map[string]any)["id"]
	labels := scanJSON(t, []any{
		map[string]any{"use_id": "unobserved", "action": "repair"},
		map[string]any{"use_id": protected, "action": "repair"},
	})
	if err := os.WriteFile(filepath.Join(copyDir, "labels.json"), labels, 0600); err != nil {
		t.Fatal(err)
	}
	runScanInspect(t, request(copyDir), 1, "--evidence")
	for _, name := range []string{"findings.json", "scan-run.json"} {
		data, err := os.ReadFile(filepath.Join(pair, name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(copyDir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}

	for _, flags := range [][]string{nil, {"--evidence"}} {
		plain := runScanInspectBytes(t, request(pair), 0, flags...)
		extra := runScanInspectBytes(t, request(copyDir), 0, flags...)
		if !bytes.Equal(plain, extra) {
			t.Fatal("unrelated labels changed the intake")
		}
		var result map[string]any
		if err := json.Unmarshal(plain, &result); err != nil {
			t.Fatal(err)
		}
		counts := result["counts"].(map[string]any)
		if counts["repair"] != float64(0) || counts["preserve"] != float64(1) {
			t.Fatal("added work or lost the protected control")
		}
		requireScanHold(t, result, "caller_excluded")
		injected := request(copyDir)
		injected["labels"] = json.RawMessage(labels)
		runScanInspect(t, injected, 1, flags...)
	}
}
