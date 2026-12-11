package nativecandidate

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestSolveRetryAndStops(t *testing.T) {
	for _, tc := range []struct {
		name, first, threshold, want, verified string
		attempts, calls                        int
		configure                              func(*solvePlan)
	}{
		{name: "new advisory then safe repair with open threshold", first: "new", threshold: "open",
			want: "production_threshold_open", verified: "second", attempts: 2, calls: 4},
		{name: "masked candidate failure retries", threshold: "met_in_compared_state",
			want: "objectives_verified", verified: "second", attempts: 2, calls: 4,
			configure: func(p *solvePlan) { p.Slots[0].Behavior[0].Candidate.StepExits = []int{9} }},
		{name: "budget exhausted", first: "new", want: "attempt_budget_exhausted", attempts: 1, calls: 2,
			configure: func(p *solvePlan) { p.MaxAttempts = 1 }},
		{name: "alternatives exhausted", first: "new", want: "alternatives_exhausted", attempts: 1, calls: 2,
			configure: func(p *solvePlan) { p.Slots = p.Slots[:1] }},
		{name: "owner approval stops before slot", first: "new", want: "owner_approval_required", attempts: 1, calls: 2,
			configure: func(p *solvePlan) { p.Slots[1] = solveSlot{ID: "pause", Approval: "owner_required"} }},
		{name: "bad tool response stops", first: "error", want: "repair_gate_unverified", attempts: 1, calls: 2},
		{name: "missing behavior evidence stops", want: "behavior_evidence_unverified", attempts: 1, calls: 2,
			configure: func(p *solvePlan) { p.Slots[0].Behavior = nil }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newSolveFixture(t)
			if tc.configure != nil {
				tc.configure(&f.plan)
			}
			var calls int
			baselineRef := ""
			audit := func(_ context.Context, pair AuditPair, beforeID, objectiveID string) (gateEvidence, error) {
				calls++
				if calls == 1 {
					baselineRef = pair.Before
				}
				if pair.Before != baselineRef || beforeID != f.plan.Baseline.ID {
					t.Fatalf("trial did not start from the original baseline: %+v", pair)
				}
				gate := gateEvidence{Raw: []byte("gate"), Status: "complete", Binding: "bound", BeforeID: beforeID, AfterID: beforeID}
				if pair.Objective == "" {
					if objectiveID != "" {
						t.Fatal("baseline gate received an objective ID")
					}
					return gate, nil
				}
				expected := f.plan.RepairObjective.ObjectiveID
				if filepath.Base(pair.Objective) == "production-objective.json" {
					expected = f.plan.ProductionObjective.ObjectiveID
				}
				if objectiveID != expected {
					t.Fatalf("gate objective ID = %q, want %q", objectiveID, expected)
				}
				first := filepath.Base(pair.After) == "attempt-1"
				if first {
					gate.AfterID = f.plan.Slots[0].Candidate.ID
				} else {
					gate.AfterID = f.plan.Slots[1].Candidate.ID
				}
				gate.ObjectiveKind, gate.ObjectiveResult = "bounded", "met_in_compared_state"
				switch {
				case first && tc.first == "error":
					return gateEvidence{}, errors.New("malformed gate")
				case first && tc.first == "new":
					gate.Reasons = []string{"new_advisories"}
				case filepath.Base(pair.Objective) == "production-objective.json":
					gate.ObjectiveKind, gate.ObjectiveResult = "threshold", tc.threshold
					if tc.threshold == "open" {
						gate.Reasons = []string{"objective_open"}
					}
				}
				gate.Diagnostic = []byte("hold")
				return gate, nil
			}
			run := solveRun{plan: f.plan, planRoot: f.root, out: t.TempDir(), audit: audit}
			got, err := run.execute(context.Background(), digest([]byte("plan")))
			if got.Reason != tc.want || len(got.Attempts) != tc.attempts || calls != tc.calls || got.RepairVerifiedSlot != tc.verified {
				t.Fatalf("reason=%s, attempts=%+v, gate calls=%d, repair=%s, err=%v", got.Reason, got.Attempts, calls, got.RepairVerifiedSlot, err)
			}
			if got.SelectedSlot != "" && tc.want != "objectives_verified" {
				t.Fatalf("held run selected %s", got.SelectedSlot)
			}
			if tc.name == "masked candidate failure retries" && !slices.Equal(got.Attempts[0].FailedChecks, []string{"test"}) {
				t.Fatalf("wrapped failure was lost: %+v", got.Attempts[0])
			}
		})
	}
}

func TestSolveEvidenceBinding(t *testing.T) {
	for _, tc := range []struct {
		name, want string
		exit       int
		change     func(*testing.T, *solveFixture)
	}{
		{name: "accepted", want: "objectives_verified"},
		{name: "different bounded objective", want: "repair_gate_unverified", exit: 3,
			change: func(t *testing.T, f *solveFixture) { f.replaceGateObjective(t, "bounded") }},
		{name: "weaker production threshold", want: "threshold_gate_unverified", exit: 3,
			change: func(t *testing.T, f *solveFixture) { f.replaceGateObjective(t, "threshold") }},

		{name: "missing repair objective ID", exit: 3,
			change: func(_ *testing.T, f *solveFixture) { f.plan.RepairObjective.ObjectiveID = "" }},
		{name: "missing production objective ID", exit: 3,
			change: func(_ *testing.T, f *solveFixture) { f.plan.ProductionObjective.ObjectiveID = "" }},
		{name: "invalid plan pin", exit: 3, change: func(_ *testing.T, f *solveFixture) { f.planPin = digest([]byte("wrong")) }},
		{name: "empty test selection", want: "behavior_evidence_unverified", exit: 3, change: func(_ *testing.T, f *solveFixture) {
			f.plan.Slots[0].Behavior[0].Candidate.Executed = 0
		}},
		{name: "changed frozen feed", want: "trial_capture_mismatch", exit: 3, change: func(t *testing.T, f *solveFixture) {
			f.capture(t, *f.plan.Slots[0].Candidate, digest([]byte("other feed")))
		}},
		{name: "disallowed write", want: "trial_write_unapproved", exit: 3, change: func(t *testing.T, f *solveFixture) {
			f.input(t, f.plan.Slots[0].Candidate, "package.json", "different manifest")
			f.capture(t, *f.plan.Slots[0].Candidate, f.plan.FeedSHA)
		}},
		{name: "changed input bytes", want: "trial_inputs_mismatch", exit: 3, change: func(t *testing.T, f *solveFixture) {
			side := f.plan.Slots[0].Candidate
			writeSourceFixture(t, filepath.Join(f.root, side.Tree, "package-lock.json"), []byte("bad"))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newSolveFixture(t)
			f.plan.Slots = f.plan.Slots[:1]
			if tc.change != nil {
				tc.change(t, f)
			}
			planPath := filepath.Join(f.root, "plan.json")
			raw := encodeSourceFixture(t, f.plan)
			writeSourceFixture(t, planPath, raw)
			if f.planPin == "" {
				f.planPin = digest(raw)
			}
			out := filepath.Join(filepath.Dir(f.root), "result")
			var stdout bytes.Buffer
			exit := Run(context.Background(), AuditClient{Binary: f.binary}, []string{
				"solve", "--plan", planPath, "--plan-sha256", f.planPin, "--out", out,
			}, &stdout)
			if exit != tc.exit || bytes.Contains(stdout.Bytes(), []byte(f.root)) {
				t.Fatalf("exit=%d stdout=%s", exit, stdout.String())
			}
			if tc.want == "" {
				if _, err := os.Stat(out); !errors.Is(err, os.ErrNotExist) {
					t.Fatal("rejected plan created evidence")
				}
				return
			}
			rawResult := readSourceFixture(t, filepath.Join(out, "result.json"))
			var result solveResult
			if err := json.Unmarshal(rawResult, &result); err != nil || result.Reason != tc.want || len(result.Attempts) != 1 {
				t.Fatalf("unexpected result %s: %v", rawResult, err)
			}
			if tc.exit != 0 && result.SelectedSlot != "" {
				t.Fatal("unverified evidence selected a candidate")
			}
			verifySolveReceipts(t, out, result)
		})
	}
}

func verifySolveReceipts(t *testing.T, out string, got solveResult) {
	t.Helper()
	root, err := os.OpenRoot(out)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	check := func(parent string, r *Receipt) {
		t.Helper()
		if r == nil {
			return
		}
		receipt := Receipt{filepath.ToSlash(filepath.Join(parent, r.Path)), r.SHA256}
		if _, err := readReceipt(root, receipt, documentLimit); err != nil {
			t.Fatalf("broken receipt %s: %v", receipt.Path, err)
		}
	}
	check(".", got.Residuals)
	check("baseline", got.Baseline.Inputs)
	check("baseline", &got.Baseline.Gate.Rows)
	for _, attempt := range got.Attempts {
		check(attempt.EvidenceDir, attempt.Inputs)
		check(attempt.EvidenceDir, attempt.Behavior)
		for _, lock := range attempt.Locks {
			check(attempt.EvidenceDir, &lock)
		}
		for _, gate := range []*solveGateReceipt{attempt.Repair, attempt.Threshold} {
			if gate != nil {
				check(attempt.EvidenceDir, &gate.Rows)
				check(attempt.EvidenceDir, gate.Diagnostic)
			}
		}
	}
}

type solveFixture struct {
	root, binary, planPin string
	plan                  solvePlan
}

func newSolveFixture(t *testing.T) *solveFixture {
	t.Helper()
	dir := t.TempDir()
	root := filepath.Join(dir, "plan")
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	f := &solveFixture{root: root, binary: filepath.Join(dir, "fake-audit")}
	base := solveSide{ID: "s-" + digest([]byte("before")), Bundle: "before-bundle", Tree: "before-tree", Inputs: map[string]string{}}
	first := solveSide{ID: "s-" + digest([]byte("first")), Bundle: "first-bundle", Tree: "first-tree", Inputs: map[string]string{}}
	second := solveSide{ID: "s-" + digest([]byte("second")), Bundle: "second-bundle", Tree: "second-tree", Inputs: map[string]string{}}
	script := solveGateScript(t, base.ID, first.ID)
	if err := os.WriteFile(f.binary, script, 0700); err != nil {
		t.Fatal(err)
	}
	for i, side := range []*solveSide{&base, &first, &second} {
		f.input(t, side, "package-lock.json", "lock:"+fmt.Sprint(i))
		f.input(t, side, "package.json", "manifest")
	}
	definition := digest([]byte("check"))
	observe := func(side solveSide) solveBehaviorResult {
		return solveBehaviorResult{InputsSHA: solveInputDigest(side.Inputs), StepExits: []int{0}, Executed: 1}
	}
	f.plan = solvePlan{
		Schema: solvePlanSchema, AuditSHA: digest(script), FeedSHA: digest([]byte("feed")), Baseline: base,
		AllowedPaths: []string{"package-lock.json"}, RequiredChecks: []solveCheck{{"test", definition, true}},
		MaxAttempts: 3, TotalSeconds: 30,
		Slots: []solveSlot{
			{ID: "first", Approval: "approved", BeforeID: base.ID, Candidate: &first,
				Behavior: []solveBehavior{{"test", definition, observe(base), observe(first)}}},
			{ID: "second", Approval: "approved", BeforeID: base.ID, Candidate: &second,
				Behavior: []solveBehavior{{"test", definition, observe(base), observe(second)}}},
			{ID: "never-open", Approval: "owner_required"},
		},
	}
	for _, side := range []solveSide{base, first, second} {
		f.capture(t, side, f.plan.FeedSHA)
	}
	f.plan.RepairObjective = f.objective(t, "repair.json", "bounded")
	f.plan.ProductionObjective = f.objective(t, "threshold.json", "threshold")
	return f
}

func (f *solveFixture) replaceGateObjective(t *testing.T, kind string) {
	t.Helper()
	raw := readSourceFixture(t, f.binary)
	script := strings.Replace(string(raw), "o-"+digest([]byte(kind)), "o-"+digest([]byte("different "+kind)), 1)
	if err := os.WriteFile(f.binary, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	f.plan.AuditSHA = digest([]byte(script))
	f.capture(t, f.plan.Baseline, f.plan.FeedSHA)
	f.capture(t, *f.plan.Slots[0].Candidate, f.plan.FeedSHA)
}

func (f *solveFixture) input(t *testing.T, side *solveSide, name, content string) {
	t.Helper()
	dir := filepath.Join(f.root, side.Tree)
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	raw := []byte(content)
	writeSourceFixture(t, filepath.Join(dir, name), raw)
	side.Inputs[name] = digest(raw)
}

func (f *solveFixture) capture(t *testing.T, side solveSide, feed string) {
	t.Helper()
	bundle := filepath.Join(f.root, side.Bundle)
	if err := os.MkdirAll(filepath.Join(bundle, "raw"), 0700); err != nil {
		t.Fatal(err)
	}
	inputs := []map[string]string{
		{"path": "package-lock.json", "role": "lock", "state": "present", "sha256": side.Inputs["package-lock.json"]},
		{"path": "package.json", "role": "root_manifest", "state": "present", "sha256": side.Inputs["package.json"]},
	}
	capture := encodeSourceFixture(t, map[string]any{
		"schema": "zazzles.audit.comparison-context/v1", "kind": "capture",
		"observed": map[string]any{
			"scope": "all", "inputs_stable": true, "feed_fixture_sha256": feed, "audit_build_sha256": f.plan.AuditSHA,
			"projects": []map[string]any{{"inputs": inputs}},
		},
	})
	writeSourceFixture(t, filepath.Join(bundle, "raw", "comparison-context.json"), capture)
	run := map[string]any{"capture": Receipt{"raw/comparison-context.json", digest(capture)}}
	writeSourceFixture(t, filepath.Join(bundle, "raw", "run.json"), encodeSourceFixture(t, run))
	writeSourceFixture(t, filepath.Join(bundle, "findings.json"), []byte(`{"projects":[{"dir":".","ecosystem":"npm","workspaces":["."]}]}`))
}

func (f *solveFixture) objective(t *testing.T, path, kind string) solveObjectiveReceipt {
	t.Helper()
	raw := encodeSourceFixture(t, solveObjective{Kind: kind, BeforeID: f.plan.Baseline.ID, Scope: "prod",
		Projects: []solveObjectiveProject{{".", "npm", []string{"."}}},
	})
	writeSourceFixture(t, filepath.Join(f.root, path), raw)
	return solveObjectiveReceipt{Receipt{path, digest(raw)}, "o-" + digest([]byte(kind))}
}

func solveGateScript(t *testing.T, before, after string) []byte {
	t.Helper()
	script := "#!/bin/sh\ncase \"$7\" in\n"
	for _, kind := range []string{"", "bounded", "threshold"} {
		id := after
		var objective, result any
		switch kind {
		case "":
			id = before
			script += "--format) "
		case "bounded":
			script += "*repair-objective.json*) "
		case "threshold":
			script += "*production-objective.json*) "
		}
		if kind != "" {
			objective = "o-" + digest([]byte(kind))
			result = map[string]any{"kind": kind, "result": "met_in_compared_state", "regressions": 0}
		}
		row := encodeSourceFixture(t, map[string]any{
			"schema": "zazzles.audit.comparison/v1", "id": "r-" + digest([]byte(kind)),
			"kind": "advisory", "outcome": "remaining",
		})
		summary := encodeSourceFixture(t, map[string]any{
			"schema": "zazzles.audit.comparison/v1", "kind": "summary", "algorithm": "audit-compare-1",
			"before_id": before, "after_id": id, "objective_id": objective, "objective_result": result,
			"comparison_id": "x-" + digest([]byte(kind)), "status": "complete",
			"binding":      map[string]string{"status": "bound", "before_provenance": "manifest", "after_provenance": "manifest"},
			"detail_count": 1, "detail_sha256": digest(append(slices.Clone(row), '\n')),
			"counts": map[string]any{"advisory_transitions": map[string]any{
				"whole": map[string]int{"cleared": 0, "new": 0, "inconclusive": 0, "remaining": 1},
			}},
		})
		script += "printf '%s\\n' '" + string(summary) + "' '" + string(row) + "'; exit 0;;\n"
	}
	return []byte(script + "esac\nexit 91\n")
}

// Cancel at the first context check after the run manifest is retained.
type cancelAfterManifest struct {
	context.Context
	manifest string
	cancel   context.CancelFunc
}

func (c cancelAfterManifest) Err() error {
	if _, err := os.Stat(c.manifest); err == nil {
		c.cancel()
	}
	return c.Context.Err()
}

func TestCopySolveBundleStopsBeforeNextMember(t *testing.T) {
	f := newSolveFixture(t)
	scratch := filepath.Join(t.TempDir(), "copy")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	limited := cancelAfterManifest{ctx, filepath.Join(scratch, "raw/run.json"), cancel}
	if _, err := copySolveBundle(f.root, f.plan.Baseline.Bundle, scratch, limited); !errors.Is(err, context.Canceled) {
		t.Fatalf("copy error = %v, want context.Canceled", err)
	}
	if _, err := os.Stat(filepath.Join(scratch, "findings.json")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unexpected findings file after cancellation: %v", err)
	}
	if _, err := os.Stat(filepath.Join(scratch, "raw/comparison-context.json")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unexpected capture file after cancellation: %v", err)
	}
}
