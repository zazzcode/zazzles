package nativecandidate

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestCandidateAuditContractMovementCounts(t *testing.T) {
	id := strings.Repeat("a", 64)
	for _, tc := range []struct {
		name, objective, movement string
		valid                     bool
	}{
		{"zero", `,"collateral":0`, `,"movement_counts":{"collateral":0,"unattributed":0}`, true},
		{"missing objective collateral", "", `,"movement_counts":{"collateral":0,"unattributed":0}`, false},
		{"null objective collateral", `,"collateral":null`, `,"movement_counts":{"collateral":0,"unattributed":0}`, false},
		{"missing movement counts", `,"collateral":0`, "", false},
		{"missing collateral count", `,"collateral":0`, `,"movement_counts":{"unattributed":0}`, false},
		{"null unattributed count", `,"collateral":0`, `,"movement_counts":{"collateral":0,"unattributed":null}`, false},
		{"negative collateral count", `,"collateral":0`, `,"movement_counts":{"collateral":-1,"unattributed":0}`, false},
		{"positive unattributed count", `,"collateral":0`, `,"movement_counts":{"collateral":0,"unattributed":1}`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			doc := strings.NewReplacer("@", id, "OBJECTIVE", tc.objective, "MOVEMENT", tc.movement).Replace(`{
				"schema":"zazzles.audit.comparison/v1","kind":"summary","algorithm":"audit-compare-1",
				"before_id":"s-@","after_id":"s-@","objective_id":"o-@","comparison_id":"x-@","detail_sha256":"@",
				"objective_result":{"kind":"bounded","result":"met_in_compared_state","regressions":0 OBJECTIVE},
				"counts":{"advisory_transitions":{"whole":{"inconclusive":0}}} MOVEMENT
			}`)
			_, err := decodeComparison([]byte(doc), "s-"+id, true)
			if (err == nil) != tc.valid {
				t.Fatalf("exact apply eligibility = %v, want %v (%v)", err == nil, tc.valid, err)
			}
			if _, err := decodeComparison([]byte(doc), "s-"+id, false); err != nil {
				t.Fatalf("existing held replay changed: %v", err)
			}
		})
	}
}

// The synthetic nested copy stays vulnerable in base, upgrades in fix-one, and
// loses its feed entry without changing version in feed-drop. The fixed state
// also introduces an unrelated advisory; the phase must hold even if met.
func TestCandidateAuditContract(t *testing.T) {
	binary := os.Getenv("ZAZZLES_AUDIT_BIN")
	if binary == "" {
		t.Skip("set ZAZZLES_AUDIT_BIN to the built Audit CLI")
	}
	dir := t.TempDir()
	fixtures := "../../../audit/testdata"
	write := func(t *testing.T, path string, data []byte, mode os.FileMode) {
		t.Helper()
		if err := os.WriteFile(path, data, mode); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(dir, "bin"), 0700); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, "bin/npm-cli.js"), nil, 0600)
	script, err := os.ReadFile(filepath.Join(fixtures, "fake-tools/tool.sh"))
	if err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, "npm"), script, 0700)
	run := func(t *testing.T, args ...string) []byte {
		t.Helper()
		cmd := exec.Command(binary, args...)
		cmd.Env = []string{"PATH=" + dir, "HOME=" + dir, "FAKE_LOG=" + filepath.Join(dir, "calls")}
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("fixture Audit %s: %v: %s", args[0], err, out)
		}
		return out
	}
	capture := func(t *testing.T, name, target, contextFile string) string {
		t.Helper()
		// This synthetic detached HEAD lets the lower CLI record a parent revision.
		if err := os.Mkdir(filepath.Join(target, ".git"), 0700); err != nil {
			t.Fatal(err)
		}
		write(t, filepath.Join(target, ".git", "HEAD"), []byte(fixtureRequest().Parent+"\n"), 0600)
		out := filepath.Join(dir, "bundle-"+name)
		run(t, "run", "--offline", "--no-input", "--target", target, "--out", out, "--comparison-context", contextFile)
		return out
	}
	bundle := func(t *testing.T, name string) string {
		t.Helper()
		target := filepath.Join(dir, "input-"+name)
		if err := os.CopyFS(target, os.DirFS(filepath.Join(fixtures, "compare/npm", name))); err != nil {
			t.Fatal(err)
		}
		return capture(t, name, target, filepath.Join(fixtures, "compare/contexts/npm.json"))
	}
	base := bundle(t, "base")
	var header struct {
		BeforeID string `json:"before_id"`
	}
	if err := json.Unmarshal(run(t, "compare", "--before", base, "--after", base), &header); err != nil {
		t.Fatal(err)
	}
	objective := filepath.Join(dir, "objective.json")
	doc, err := json.Marshal(map[string]any{
		"schema": "zazzles.audit.comparison-objective/v1", "kind": "bounded", "scope": "all", "before_id": header.BeforeID,
		"projects": []map[string]any{{"dir": ".", "ecosystem": "npm", "members": []string{"."}}},
		"targets":  []map[string]string{{"dir": ".", "ecosystem": "npm", "unit": "copy", "id": "c-b28e7c700a", "advisory": "GHSA-aaaa-aaaa-aaaa"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	write(t, objective, doc, 0600)
	client := AuditClient{Binary: binary}
	t.Run("source bases", func(t *testing.T) {
		checkAuditSourceBases(t, client, filepath.Join(fixtures, "compare"), capture, run)
	})
	for _, tc := range []struct {
		name, result           string
		regressions, undecided int
	}{
		{"base", "open", 0, 0}, {"fix-one", "met_in_compared_state", 1, 0}, {"feed-drop", "inconclusive", 0, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			after := base
			if tc.name != "base" {
				after = bundle(t, tc.name)
			}
			pair := AuditPair{Before: base, After: after, Objective: objective}
			ref, err := client.Compare(context.Background(), pair, header.BeforeID)
			if err != nil {
				t.Fatal(err)
			}
			if ref.Result != tc.result || ref.Regressions != tc.regressions || ref.Inconclusive != tc.undecided {
				t.Fatalf("compared state = %+v", ref)
			}
			if err := client.Verify(context.Background(), pair, ref); err != nil {
				t.Fatal(err)
			}
			if len(ref.Rows) != 1 {
				t.Fatalf("target rows: %v", ref.Rows)
			}
			row, err := client.Row(context.Background(), pair, ref.Rows[0])
			if err != nil || row.ID != ref.Rows[0] {
				t.Fatalf("row with public Audit ID: %+v %v", row, err)
			}
			if tc.name == "base" {
				req := fixtureRequest()
				req.InputRoot, req.Baseline, req.Objective = "input-base", "bundle-base", "objective.json"
				req.ObjectiveSHA256, req.BeforeID = digest(doc), header.BeforeID
				req.Targets[0].Row, req.Targets[0].Name = row.ID, "vuln"
				req.Runtime, req.Platform, req.Lineage = "node 24", "linux-x64", "lineage-compare-npm"
				req.PolicyID = digest([]byte(`{"class":"saved_outputs"}`))
				captureTime := func(folder string) string {
					t.Helper()
					b, err := os.ReadFile(filepath.Join(folder, "raw/comparison-context.json"))
					var c struct {
						Observed struct {
							Time string `json:"assessed_at"`
						} `json:"observed"`
					}
					if err != nil || json.Unmarshal(b, &c) != nil || c.Observed.Time == "" {
						t.Fatal("missing capture time")
					}
					return c.Observed.Time
				}
				req.AssessmentTime = captureTime(base)

				for i, in := range req.Inputs {
					b, err := os.ReadFile(filepath.Join(dir, req.InputRoot, in.Path))
					if err != nil {
						t.Fatal(err)
					}
					req.Inputs[i].SHA256 = digest(b)
				}
				reqPath := filepath.Join(dir, "request.json")
				encoded, err := json.Marshal(req)
				if err != nil {
					t.Fatal(err)
				}
				write(t, reqPath, encoded, 0600)
				output := filepath.Join(dir, "proposal")
				var packet bytes.Buffer
				for range 2 {
					packet.Reset()
					if code := Run(context.Background(), client, []string{"propose", "--request", reqPath, "--out", output}, &packet); code != 0 {
						t.Fatalf("propose exit %d: %s", code, packet.String())
					}
				}
				var index Result
				if err := json.Unmarshal(packet.Bytes(), &index); err != nil || len(index.Attempts) != 1 || len(index.Ranked) != 0 || index.Attempts[0].Reason != "pin_unqualified" {
					t.Fatalf("unqualified fixture: %s", packet.String())
				}
				var prepared []PreparedAttempt
				raw, err := os.ReadFile(filepath.Join(output, "evidence", "attempts.json"))
				if err != nil || json.Unmarshal(raw, &prepared) != nil || len(prepared) != 1 || prepared[0].Executed || prepared[0].Attempt.Recipe != "npm.target" || !slices.Contains(prepared[0].Commands.Materialize, "--ignore-scripts") {
					t.Fatal("missing private held recipe manifest")
				}
				t.Run("one verification per publication", func(t *testing.T) {
					// Only fixed test paths enter this operator-owned wrapper.
					w := t.TempDir()
					log := filepath.Join(w, "calls")
					sh := func(s string) string { return "'" + strings.ReplaceAll(s, "'", "'\"'\"'") + "'" }
					wrapper := filepath.Join(w, "audit")
					write(t, wrapper, []byte("#!/bin/sh\nprintf '%s\\n' \"$*\" >> "+sh(log)+"\nexec "+sh(binary)+" \"$@\"\n"), 0700)
					output := filepath.Join(w, "out")
					for range 2 {
						write(t, log, nil, 0600)
						if code := Run(context.Background(), AuditClient{Binary: wrapper}, []string{"propose", "--request", reqPath, "--out", output}, &packet); code != 0 {
							t.Fatal("publication failed")
						}
						calls, err := os.ReadFile(log)
						if err != nil || strings.Count(string(calls), "--format summary") != 2 {
							t.Fatal("duplicate publication replay")
						}
					}
				})
				t.Run("standalone replay respects retained budget", func(t *testing.T) {
					checkReplayDeadline(t, client, pair, req, index, output)
				})
				t.Run("missing current command manifest", func(t *testing.T) {
					dir := filepath.Join(t.TempDir(), "result")
					if err := os.CopyFS(dir, os.DirFS(output)); err != nil {
						t.Fatal(err)
					}
					if err := os.Remove(filepath.Join(dir, "evidence/attempts.json")); err != nil {
						t.Fatal(err)
					}
					if code := Run(context.Background(), client, []string{"inspect", "--result", dir}, &packet); code != 3 {
						t.Fatal("accepted missing current manifest")
					}
					if code := Run(context.Background(), client, []string{"propose", "--request", reqPath, "--out", dir}, &packet); code != 3 {
						t.Fatal("retried incomplete current manifest")
					}
				})
				t.Run("legacy evidence without manifest", func(t *testing.T) {
					dir := filepath.Join(t.TempDir(), "legacy")
					if err := os.CopyFS(dir, os.DirFS(output)); err != nil {
						t.Fatal(err)
					}
					legacy := index
					legacy.AttemptsSHA256, legacy.EvidenceFormat = "", ""
					b, err := json.Marshal(legacy)
					if err != nil {
						t.Fatal(err)
					}
					write(t, filepath.Join(dir, "result.json"), b, 0600)
					if err := os.Remove(filepath.Join(dir, "evidence/attempts.json")); err != nil {
						t.Fatal(err)
					}
					for _, args := range [][]string{{"inspect", "--result", dir}, {"propose", "--request", reqPath, "--out", dir}} {
						if code := Run(context.Background(), client, args, &packet); code != 0 {
							t.Fatalf("legacy %s failed", args[0])
						}
					}
				})
				t.Run("reject target Audit executable", func(t *testing.T) {
					program := filepath.Join(dir, req.InputRoot, "audit")
					marker := filepath.Join(dir, "target-called")
					write(t, program, []byte("#!/bin/sh\n: > '"+marker+"'\nexit 1\n"), 0700)
					alias := filepath.Join(dir, "alias-audit")
					if err := os.Symlink(program, alias); err != nil {
						t.Fatal(err)
					}
					for _, p := range []string{program, alias} {
						if code := Run(context.Background(), AuditClient{Binary: p}, []string{"propose", "--request", reqPath, "--out", output}, &packet); code != 3 {
							t.Fatal("admitted target executable")
						}
						if _, err := os.Stat(marker); !os.IsNotExist(err) {
							t.Fatal("invoked target-controlled Audit binary")
						}
					}
				})
				t.Run("reject linked output parent", func(t *testing.T) {
					real := t.TempDir()
					link := filepath.Join(dir, "output-link")
					if err := os.Symlink(real, link); err != nil {
						t.Fatal(err)
					}
					if code := Run(context.Background(), client, []string{"propose", "--request", reqPath, "--out", filepath.Join(link, "run")}, &packet); code != 3 {
						t.Fatal("accepted redirected output")
					}
					entries, _ := os.ReadDir(real)
					if len(entries) != 0 {
						t.Fatal("wrote outside intended output parent")
					}
				})
				t.Run("objective member binding", func(t *testing.T) {
					bad := req
					bad.Members = []string{"sibling"}
					data, _ := json.Marshal(bad)
					f := filepath.Join(dir, "member-request.json")
					write(t, f, data, 0600)
					if code := Run(context.Background(), client, []string{"propose", "--request", f, "--out", filepath.Join(dir, "wrong-member")}, &packet); code != 3 {
						t.Fatal("accepted unrelated objective member")
					}
				})
				t.Run("inspect retained Audit evidence", func(t *testing.T) {
					relocated := filepath.Join(t.TempDir(), "relocated")
					if err := os.CopyFS(relocated, os.DirFS(output)); err != nil {
						t.Fatal(err)
					}
					if code := Run(context.Background(), client, []string{"inspect", "--result", relocated}, &packet); code != 0 {
						t.Fatal("could not inspect relocated result")
					}
					program := filepath.Join(t.TempDir(), "audit")
					marker := filepath.Join(t.TempDir(), "invoked")
					write(t, program, []byte("#!/bin/sh\n: > '"+marker+"'\nexit 1\n"), 0700)
					if code := Run(context.Background(), AuditClient{Binary: program}, []string{"inspect", "--result", relocated}, &packet); code != 3 {
						t.Fatal("accepted replacement Audit program")
					}
					if _, err := os.Stat(marker); !os.IsNotExist(err) {
						t.Fatal("invoked a substituted Audit binary on inspect")
					}
					evidence := filepath.Join(relocated, "evidence")
					isInvalid := func() {
						t.Helper()
						if code := Run(context.Background(), client, []string{"inspect", "--result", relocated}, &packet); code != 3 {
							t.Fatal("inspect accepted substituted evidence")
						}
					}
					for _, name := range []string{"objective.json", "before/raw/projects/1/npm-prod.json"} {
						path := filepath.Join(evidence, name)
						original, err := os.ReadFile(path)
						if err != nil {
							t.Fatal(err)
						}
						write(t, path, []byte("{}"), 0600)
						isInvalid()
						write(t, path, original, 0600)
					}
					if err := os.RemoveAll(evidence); err != nil {
						t.Fatal(err)
					}
					if code := Run(context.Background(), client, []string{"inspect", "--result", relocated}, &packet); code != 3 {
						t.Fatal("inspect accepted missing deciding evidence")
					}
				})
				t.Run("inspect rejects rewritten request identity", func(t *testing.T) {
					for _, field := range []string{"parent", "selector", "before side"} {
						t.Run(field, func(t *testing.T) {
							result := filepath.Join(t.TempDir(), "result")
							forged := req
							forged.Targets = slices.Clone(req.Targets)
							switch field {
							case "parent":
								forged.Parent = strings.Repeat("b", 40)
							case "selector":
								forged.Targets[0].Name = "unrelated"
							case "before side":
								forged.BeforeID = "s-" + strings.Repeat("b", 64)
							}
							rewritten, err := expectedHeldResult(forged, index.Comparison, index.AuditSHA256)
							if err != nil {
								t.Fatal(err)
							}
							_, err = publishHeldResult(result, forged, rewritten, func(tmp string) error {
								store := filepath.Join(tmp, "evidence")
								if err := os.CopyFS(store, os.DirFS(filepath.Join(output, "evidence"))); err != nil {
									return err
								}
								data, err := json.Marshal(preparedAttempts(forged))
								if err != nil {
									return err
								}
								if err := os.Remove(filepath.Join(store, "attempts.json")); err != nil {
									return err
								}
								return writePrivate(store, "attempts.json", data)
							})
							if err != nil {
								t.Fatal(err)
							}
							packet.Reset()
							if code := Run(context.Background(), client, []string{"inspect", "--result", result}, &packet); code != 3 {
								t.Fatalf("accepted self-consistent rewritten %s: %s", field, packet.String())
							}
						})
					}
				})
				t.Run("inconclusive objective retains lower reason", func(t *testing.T) {
					bad := req
					bad.InputRoot = "input-conflict"
					bad.Baseline = "bundle-conflict"
					src := filepath.Join(dir, bad.InputRoot)
					if err := os.CopyFS(src, os.DirFS(filepath.Join(fixtures, "compare/npm/base"))); err != nil {
						t.Fatal(err)
					}
					if err := os.Mkdir(filepath.Join(src, ".git"), 0700); err != nil {
						t.Fatal(err)
					}
					write(t, filepath.Join(src, ".git/HEAD"), []byte(bad.Parent+"\n"), 0600)
					for _, name := range []string{"all.json", "prod.json"} {
						path := filepath.Join(src, name)
						raw, err := os.ReadFile(path)
						if err != nil {
							t.Fatal(err)
						}
						var report map[string]any
						if err := json.Unmarshal(raw, &report); err != nil {
							t.Fatal(err)
						}
						v := report["vulnerabilities"].(map[string]any)["vuln"].(map[string]any)
						via := v["via"].([]any)
						second := map[string]any{}
						for k, val := range via[0].(map[string]any) {
							second[k] = val
						}
						second["url"] = "https://github.com/advisories/GHSA-bbbb-bbbb-bbbb"
						v["via"] = append(via, second)
						raw, _ = json.Marshal(report)
						write(t, path, raw, 0600)
					}
					side := filepath.Join(dir, bad.Baseline)
					run(t, "run", "--offline", "--no-input", "--target", src, "--out", side, "--comparison-context", filepath.Join(fixtures, "compare/contexts/npm.json"))
					var head struct {
						BeforeID string `json:"before_id"`
					}
					if err := json.Unmarshal(run(t, "compare", "--before", side, "--after", side), &head); err != nil {
						t.Fatal(err)
					}
					bad.BeforeID = head.BeforeID
					bad.AssessmentTime = captureTime(side)
					unknown := bytes.Replace(doc, []byte(header.BeforeID), []byte(head.BeforeID), 1)
					bad.ObjectiveSHA256 = digest(unknown)
					bad.Objective = "conflict-objective.json"
					write(t, filepath.Join(dir, bad.Objective), unknown, 0600)
					control, err := client.Compare(context.Background(), AuditPair{side, side, filepath.Join(dir, bad.Objective)}, head.BeforeID)
					if err != nil || control.Result != "inconclusive" || len(control.Rows) == 0 {
						t.Fatalf("bad control %+v: %v", control, err)
					}
					bad.Targets = slices.Clone(req.Targets)
					bad.Targets[0].Row = control.Rows[0]
					path := filepath.Join(dir, "uncertain-request.json")
					data, _ := json.Marshal(bad)
					write(t, path, data, 0600)
					packet.Reset()
					if code := Run(context.Background(), client, []string{"propose", "--request", path, "--out", filepath.Join(dir, "uncertain")}, &packet); code != 0 || !bytes.Contains(packet.Bytes(), []byte("target_inconclusive")) {
						t.Fatalf("lost inconclusive evidence: %d %s", code, packet.String())
					}
				})
				req.Targets[0].Name = "unrelated"
				invalid, _ := json.Marshal(req)
				write(t, reqPath, invalid, 0600)
				if code := Run(context.Background(), client, []string{"propose", "--request", reqPath, "--out", filepath.Join(dir, "wrong-target")}, &packet); code != 3 {
					t.Fatalf("accepted unrelated requested package for an objective row: %d", code)
				}
				write(t, reqPath, encoded, 0600)
				write(t, filepath.Join(dir, req.InputRoot, "package-lock.json"), []byte("changed source"), 0600)
				if code := Run(context.Background(), client, []string{"propose", "--request", reqPath, "--out", output}, &packet); code != 3 {
					t.Fatalf("accepted stale retry: %d", code)
				}
			}
			if tc.name == "feed-drop" && !slices.Contains(row.Reasons, "feed_omission_same_version") {
				t.Fatalf("lost inherited hold: %+v", row)
			}
			for _, mutate := range []func(*ComparisonRef){
				func(r *ComparisonRef) { r.BeforeID = "s-wrong" },
				func(r *ComparisonRef) { r.DetailSHA256 = "wrong" },
				func(r *ComparisonRef) { r.Rows = []string{"r-wrong"} },
				func(r *ComparisonRef) { r.Schema = "zazzles.audit.comparison/v2" },
			} {
				bad := ref
				mutate(&bad)
				if client.Verify(context.Background(), pair, bad) == nil {
					t.Fatal("accepted substituted evidence")
				}
			}
		})
	}
}

func TestComparisonDiagnosticKeepsPublicLimitReason(t *testing.T) {
	var out auditDiagnostic
	limit := []byte("{\"error\":\"comparison_limit\",\"message\":\"details\"}\n")
	if n, err := out.Write(limit); n != len(limit) || err != nil || !out.comparisonLimit() {
		t.Fatal("expected recognized comparison limit")
	}
	out.Reset()
	oversize := bytes.Repeat([]byte("x"), 8192)
	if n, err := out.Write(oversize); n != len(oversize) || err != nil || out.Len() != 4096 || out.comparisonLimit() {
		t.Fatal("unexpected diagnostic handling")
	}
}

func TestSummaryOverflowOnly(t *testing.T) {
	for _, tc := range []struct {
		message string
		want    bool
	}{
		{"the reconciled summary is 21026 bytes, over its 16384-byte cap", true},
		{"the reconciled summary is 16384 bytes, over its 16384-byte cap", false},
		{"the detail stream exceeds its 67108864-byte limit", false},
		{"the reconciled summary is 21026 bytes, over its 16384-byte cap!", false},
	} {
		var diagnostic auditDiagnostic
		diagnostic.Write([]byte(`{"error":"comparison_limit","message":"` + tc.message + `"}`))
		if diagnostic.summaryOverflow() != tc.want {
			t.Errorf("wrong split decision for %q", tc.message)
		}
	}
}

func TestAuditProcessSummaryOverflow(t *testing.T) {
	for _, tc := range []struct {
		name, output, exit string
		split              bool
	}{
		{"overflow", "", "3", true},
		{"partial output", "echo partial", "3", false},
		{"wrong exit", "", "2", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			binary := filepath.Join(t.TempDir(), "audit")
			script := "#!/bin/sh\n" + tc.output + "\n" + `echo '{"error":"comparison_limit","message":"the reconciled summary is 21026 bytes, over its 16384-byte cap"}' >&2
exit ` + tc.exit + "\n"
			if err := os.WriteFile(binary, []byte(script), 0700); err != nil {
				t.Fatal(err)
			}
			data, err := (AuditClient{Binary: binary}).CompareDetails(t.Context(), AuditPair{})
			if len(data) != 0 || err == nil || (err == ErrSummaryOverflow) != tc.split {
				t.Fatalf("unexpected process result: %v", err)
			}
		})
	}
}
