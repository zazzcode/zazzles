package nativecandidate

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestVerifyWorkflowProposal(t *testing.T) {
	client, req, result, dir, marker := workflowProposalFixture(t)
	verify := func(dir, request, parent, audit string) (WorkflowProposal, error) {
		return VerifyWorkflowProposal(t.Context(), client, dir, request, parent, audit)
	}
	got, err := verify(dir, result.RequestID, req.Parent, result.AuditSHA256)
	if err != nil {
		t.Fatal(err)
	}
	if got.RequestID != result.RequestID || got.Parent != req.Parent || !hasDigest(got.EvidenceSHA256, "") ||
		!reflect.DeepEqual(got.Attempts, result.Attempts) || len(got.Attempts) != 1 ||
		got.Attempts[0].Disposition != "held" || got.Attempts[0].Reason != "pin_unqualified" || len(got.Ranked) != 0 {
		t.Fatalf("retained proposal did not preserve its hold: %+v", got)
	}
	moved := filepath.Join(t.TempDir(), "relocated")
	if err := os.CopyFS(moved, os.DirFS(dir)); err != nil {
		t.Fatal(err)
	}
	replayed, err := verify(moved, result.RequestID, req.Parent, result.AuditSHA256)
	if err != nil || !reflect.DeepEqual(got, replayed) {
		t.Fatalf("replay changed after relocation: %+v, %v", replayed, err)
	}
	if err := os.Remove(marker); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, request, parent, audit string
	}{
		{"wrong request", "q-" + strings.Repeat("b", 64), req.Parent, result.AuditSHA256},
		{"wrong parent", result.RequestID, strings.Repeat("2", 40), result.AuditSHA256},
		{"wrong Audit", result.RequestID, req.Parent, strings.Repeat("b", 64)},
		{"unpinned Audit", result.RequestID, req.Parent, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := verify(dir, tc.request, tc.parent, tc.audit); err == nil {
				t.Fatal("proposal passed with the wrong external binding")
			}
			if _, err := os.Stat(marker); !os.IsNotExist(err) {
				t.Fatal("invalid binding invoked Audit")
			}
		})
	}
}

func TestVerifyWorkflowProposalRejectsIncompleteEvidence(t *testing.T) {
	client, req, result, dir, _ := workflowProposalFixture(t)
	scratch := t.TempDir()
	if _, err := VerifyWorkflowProposal(t.Context(), client, filepath.Join(scratch, "missing"), result.RequestID, req.Parent, result.AuditSHA256); err == nil {
		t.Fatal("accepted missing proposal")
	}
	for _, name := range []string{"request.json", "result.json", "evidence/attempts.json", "evidence/objective.json"} {
		t.Run(name, func(t *testing.T) {
			truncated := filepath.Join(t.TempDir(), "incomplete")
			if err := os.CopyFS(truncated, os.DirFS(dir)); err != nil {
				t.Fatal(err)
			}
			if err := os.Remove(filepath.Join(truncated, name)); err != nil {
				t.Fatal(err)
			}
			got, err := VerifyWorkflowProposal(t.Context(), client, truncated, result.RequestID, req.Parent, result.AuditSHA256)
			if err == nil || !reflect.DeepEqual(got, WorkflowProposal{}) {
				t.Fatalf("incomplete proposal escaped verification: %+v, %v", got, err)
			}
		})
	}

	inside := filepath.Join(dir, "audit")
	program, err := os.ReadFile(client.Binary)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(inside, program, 0700); err != nil {
		t.Fatal(err)
	}
	if _, err := VerifyWorkflowProposal(t.Context(), AuditClient{Binary: inside}, dir, result.RequestID, req.Parent, result.AuditSHA256); err == nil {
		t.Fatal("accepted an executable within retained evidence")
	}
}

func TestVerifyWorkflowProposalRetainsQualifiedAndHeldTrials(t *testing.T) {
	client, req, held, dir, _ := workflowProposalFixture(t, "npm.bulk", "npm.target")
	afterReq := req
	afterReq.Inputs = slices.Clone(req.Inputs)
	postimage := []byte(`{"lockfileVersion":3}`)
	change := Change{Path: req.Inputs[1].Path, Kind: req.Inputs[1].Kind, Before: req.Inputs[1].SHA256, After: digest(postimage)}
	afterReq.Inputs[1].SHA256 = change.After
	trials := filepath.Join(t.TempDir(), "trials.json")
	slot := filepath.Join(filepath.Dir(trials), "trial-1")
	workflowProposalCapture(t, filepath.Join(slot, "after"), afterReq)
	writeWorkflowProposalFixture(t, slot, "postimages/0", postimage, 0600)
	attempt := PlanAttempts(req)[1]
	commands, reason := recipeCommands(req, attempt)
	if reason != "" {
		t.Fatal(reason)
	}
	execution := isolatedExecutionReceipt{
		Schema: "zazzles.native.execution/v1", RequestID: held.RequestID, Recipe: attempt.Recipe, Target: attempt.Target,
		Profile: req.Profile, Image: req.Image, Tool: req.Tool, BeforeID: req.BeforeID, AfterID: "s-" + strings.Repeat("b", 64),
		CorpusSHA: req.PolicyID, Argv: commands.Materialize, Executed: true, Inputs: req.Inputs, Changes: []Change{change},
	}
	executionBytes, err := json.Marshal(execution)
	if err != nil {
		t.Fatal(err)
	}
	writeWorkflowProposalFixture(t, slot, "execution.json", executionBytes, 0600)
	manifest := trialManifest{
		Schema:     "zazzles.native.trials/v1",
		RequestID:  held.RequestID,
		ParentTree: strings.Repeat("e", len(req.Parent)),
		Attempts: []trialSlot{
			{Slot: 0, Hold: trialWriteHold, Invocations: 1},
			{Slot: 1, ExecutionSHA: digest(executionBytes), Assessed: afterReq.AssessmentTime},
		},
	}
	if err := writeDocument(filepath.Dir(trials), filepath.Base(trials), manifest); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(trials)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("ZAZZLES_NATIVE_TRIALS_SHA256", digest(raw))
	scratch := filepath.Dir(dir)
	dir = filepath.Join(scratch, "trial-result")
	var output bytes.Buffer
	args := []string{"propose", "--request", filepath.Join(scratch, "request.json"), "--out", dir, "--trials", trials}
	if code := Run(t.Context(), client, args, &output); code != 0 {
		t.Fatalf("fixture propose exited %d: %s", code, output.String())
	}
	proposal, err := VerifyWorkflowProposal(t.Context(), client, dir, held.RequestID, req.Parent, held.AuditSHA256)
	if err != nil {
		t.Fatal(err)
	}
	if len(proposal.Attempts) != 2 || len(proposal.Ranked) != 1 {
		t.Fatalf("held and eligible alternatives were not both retained: %+v", proposal)
	}
	got := proposal.Attempts[0]
	if got.Disposition != "held" || got.Reason != trialWriteHold || got.Invocations != 1 {
		t.Fatalf("observed hold was lost: %+v", got)
	}
	candidate := proposal.Ranked[0]
	eligible := proposal.Attempts[1]
	if eligible.Disposition != "eligible" || eligible.Reason != "qualified" || eligible.CandidateID != candidate.ID ||
		eligible.ComparisonID != candidate.ComparisonID || candidate.Precision != "copy" ||
		candidate.ExecutionSHA256 != digest(executionBytes) || !hasDigest(candidate.QualificationSHA256, "") ||
		!slices.Equal(candidate.Changes, []Change{change}) || !slices.Equal(candidate.Rows, []string{req.Targets[0].Row}) {
		t.Fatalf("qualified alternative lost its deciding evidence: %+v, %+v", eligible, candidate)
	}
	if err := os.WriteFile(filepath.Join(dir, "evidence/trial-1/postimages/0"), []byte("changed"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := VerifyWorkflowProposal(t.Context(), client, dir, held.RequestID, req.Parent, held.AuditSHA256); err == nil {
		t.Fatal("accepted an altered qualified postimage")
	}
	writeWorkflowProposalFixture(t, dir, "evidence/trial-1/postimages/0", postimage, 0600)
	t.Setenv("ZAZZLES_NATIVE_TRIALS_SHA256", "")
	if _, err := VerifyWorkflowProposal(t.Context(), client, dir, held.RequestID, req.Parent, held.AuditSHA256); err == nil {
		t.Fatal("trial replay accepted the retained manifest without its external pin")
	}
}

func workflowProposalFixture(t *testing.T, recipes ...string) (AuditClient, Request, Result, string, string) {
	t.Helper()
	dir := t.TempDir()
	write := func(name string, data []byte, mode os.FileMode) {
		writeWorkflowProposalFixture(t, dir, name, data, mode)
	}
	req := fixtureRequest()
	if len(recipes) != 0 {
		req.Recipes = recipes
	}
	obj := []byte(`{"kind":"bounded","scope":"all","projects":[{"dir":".","ecosystem":"npm","members":["."]}]}`)
	req.ObjectiveSHA256 = digest(obj)
	req.PolicyID = digest([]byte("{}"))
	for i := range req.Inputs {
		data := []byte("{}")
		req.Inputs[i].SHA256 = digest(data)
		write(filepath.Join(req.InputRoot, req.Inputs[i].Path), data, 0600)
	}
	write(req.Objective, obj, 0600)
	workflowProposalCapture(t, filepath.Join(dir, req.Baseline), req)

	id := strings.Repeat("a", 64)
	summary := fmt.Sprintf(`{"schema":"zazzles.audit.comparison/v1","kind":"summary","algorithm":"audit-compare-1",
		"before_id":%q,"after_id":%q,"objective_id":%q,"comparison_id":%q,"detail_sha256":%q,
		"status":"complete","binding":{"status":"bound"},
		"objective_result":{"kind":"bounded","result":"open","regressions":0,"targets":[{"row_id":%q}]},
		"counts":{"advisory_transitions":{"whole":{"inconclusive":0}}}}`,
		req.BeforeID, req.BeforeID, "o-"+id, "x-"+id, id, req.Targets[0].Row)
	row := fmt.Sprintf(`{"schema":"zazzles.audit.comparison/v1","kind":"advisory","id":%q,"subject":%q,
		"project":{"dir":".","ecosystem":"npm"},"advisory":{"before":{"band":"high"}}}`, req.Targets[0].Row, req.Targets[0].Name)
	deciding := fmt.Sprintf(`{"schema":"zazzles.audit.comparison/v1","kind":"advisory","id":%q,"subject":%q,"project":{"dir":".","ecosystem":"npm"},"advisory":{"before":{"band":"high"}},"precision":"copy","outcome":"cleared","match_basis":"version+frozen_source"}`+"\n", req.Targets[0].Row, req.Targets[0].Name)
	cleared := fmt.Sprintf(`{"schema":"zazzles.audit.comparison/v1","kind":"summary","algorithm":"audit-compare-1","before_id":%q,"after_id":%q,"objective_id":%q,"comparison_id":%q,"detail_sha256":%q,"status":"complete","binding":{"status":"bound"},"objective_result":{"kind":"bounded","result":"met_in_compared_state","regressions":0,"collateral":0,"targets":[{"row_id":%q}]},"movement_counts":{"collateral":0,"unattributed":0},"counts":{"advisory_transitions":{"whole":{"inconclusive":0}}}}`,
		req.BeforeID, "s-"+strings.Repeat("b", 64), "o-"+id, "x-"+strings.Repeat("b", 64), digest([]byte(deciding)), req.Targets[0].Row)
	marker := filepath.Join(dir, "audit-called")
	quotedMarker := "'" + strings.ReplaceAll(marker, "'", "'\"'\"'") + "'"
	script := "#!/bin/sh\n: > " + quotedMarker + "\ncase \"$*\" in\n" +
		"*' --format summary') /bin/cat <<'SUMMARY'\n" + summary + "\nSUMMARY\n;;\n" +
		"*' --row '*) /bin/cat <<'ROW'\n" + row + "\nROW\n;;\n" +
		"*' --format jsonl') /bin/cat <<'DETAILS'\n" + cleared + "\n" + deciding + "DETAILS\n;;\n*) exit 1 ;;\nesac\n"
	write("audit", []byte(script), 0700)
	client := AuditClient{Binary: filepath.Join(dir, "audit")}
	if err := writeDocument(dir, "request.json", req); err != nil {
		t.Fatal(err)
	}
	resultDir := filepath.Join(dir, "result")
	var output bytes.Buffer
	if code := Run(t.Context(), client, []string{"propose", "--request", filepath.Join(dir, "request.json"), "--out", resultDir}, &output); code != 0 {
		t.Fatalf("fixture propose exited %d: %s", code, output.String())
	}
	_, result, err := readResult(resultDir)
	if err != nil {
		t.Fatal(err)
	}
	return client, req, result, resultDir, marker
}

func workflowProposalCapture(t *testing.T, dir string, req Request) {
	t.Helper()
	write := func(name string, data []byte, mode os.FileMode) {
		t.Helper()
		writeWorkflowProposalFixture(t, dir, name, data, mode)
	}
	write("findings.json", []byte("{}"), 0600)
	capture := fmt.Sprintf(`{"schema":"zazzles.audit.comparison-context/v1","kind":"capture",
		"declared":{"lineage":%q,"evidence_origin":{},"runtime":[{"runtime":%q,"platform":%q}]},
		"observed":{"assessed_at":%q,"feed_fixture_sha256":%q,"scope":"all","inputs_stable":true,
			"projects":[{"dir":".","ecosystem":"npm","passes":[{"scope":"all"},{"scope":"prod"}],"inputs":[
				{"path":"package.json","state":"present","sha256":%q},
				{"path":"package-lock.json","state":"present","sha256":%q}]}]}}`,
		req.Lineage, req.Runtime, req.Platform, req.AssessmentTime, req.PolicyID, req.Inputs[0].SHA256, req.Inputs[1].SHA256)
	write("raw/comparison-context.json", []byte(capture), 0600)
	write("raw/run.json", []byte(fmt.Sprintf(`{"target_revision":%q,"projects":[{"project":{"dir":".","ecosystem":"npm"}}],"context":{"path":"raw/comparison-context.json","sha256":%q}}`, req.Parent, digest([]byte(capture)))), 0600)

}

func writeWorkflowProposalFixture(t *testing.T, dir, name string, data []byte, mode os.FileMode) {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, mode); err != nil {
		t.Fatal(err)
	}
}
