//go:build darwin || linux

package nativecandidate

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestCandidateExactApplyQualifiedNPM(t *testing.T) {
	caseDir, binary := os.Getenv("ZAZZLES_NATIVE_NPM_EVIDENCE"), os.Getenv("ZAZZLES_AUDIT_BIN")
	if caseDir == "" || binary == "" || os.Getenv("ZAZZLES_NATIVE_NPM_IMAGE") == "" {
		t.Skip("requires a frozen npm capture matched to a clean synthetic Git target and the Audit CLI")
	}
	client := AuditClient{Binary: binary}
	scratch := t.TempDir()
	root := filepath.Join(scratch, "evidence")
	target := filepath.Join(scratch, "target")
	for _, name := range []string{"evidence", "target"} {
		if err := os.CopyFS(filepath.Join(scratch, name), os.DirFS(filepath.Join(caseDir, name))); err != nil {
			t.Fatal(err)
		}
	}
	// A reused capture can come from a prior acceptance run. The test always
	// starts at the immutable preimages with entirely new transaction state.
	if err := os.RemoveAll(filepath.Join(target, ".git/zazzles-native")); err != nil {
		t.Fatal(err)
	}
	original := artifactStore{t, root}.read("npm-v3-target-input-before/package-lock.json")
	if err := os.WriteFile(filepath.Join(target, "package-lock.json"), original, 0600); err != nil {
		t.Fatal(err)
	}
	const before, after = "npm-v3-target-before", "npm-v3-target-after"
	left, right := filepath.Join(root, before), filepath.Join(root, after)
	files := artifactStore{t, root}
	command := func(argv ...string) []byte {
		t.Helper()
		out, err := exec.CommandContext(t.Context(), argv[0], argv[1:]...).CombinedOutput()
		if err != nil {
			t.Fatalf("%s: %v: %s", argv[0], err, out)
		}
		return out
	}
	parent := strings.TrimSpace(string(command("git", "-C", target, "rev-parse", "HEAD")))
	tree := strings.TrimSpace(string(command("git", "-C", target, "rev-parse", "HEAD^{tree}")))
	req := fixtureRequest()
	req.InputRoot, req.Baseline, req.Objective = "npm-v3-target-input-before", before, "review-objective.json"
	req.Parent = parent
	req.Recipes = []string{"npm.bulk", "npm.target"}
	req.Image = os.Getenv("ZAZZLES_NATIVE_NPM_IMAGE")
	req.Tool.SHA256 = "8e5f6f3429f8cdbe693cdc29904e9d5a7b127a494bd15c804bd54c7403bfcbe7"
	req.Lineage, req.Runtime, req.Platform = "npm-v3-target", "node 24.21.0", "linux-arm64"
	beforeCapture, afterCapture := readQualificationCaptures(t, files, before, after)
	req.AssessmentTime = beforeCapture.Observed.AssessedAt
	req.PolicyID = digest(files.encode(beforeCapture.Declared.Origin))
	req.Inputs = []Input{}
	for _, input := range []Input{{Path: ".npmrc", Kind: "policy"}, {Path: "package.json", Kind: "manifest"},
		{Path: "package-lock.json", Kind: "lock"}} {
		input.SHA256 = digest(files.read(filepath.Join(req.InputRoot, input.Path)))
		req.Inputs = append(req.Inputs, input)
	}

	baseline := command(binary, "compare", "--before", left, "--after", left, "--format", "jsonl")
	req.BeforeID, req.Targets, req.ObjectiveSHA256 = npmFixtureObjective(t, files, baseline, req.Objective)
	pair := AuditPair{left, right, filepath.Join(root, req.Objective)}
	ref, err := client.Compare(t.Context(), pair, req.BeforeID)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("deciding comparison %+v", ref)
	patch := files.read("npm-v3-target-input-after/package-lock.json")
	review := fixtureItem()
	review.RequestID = "q-" + digest(files.encode(req))
	review.Parent, review.PolicyID = req.Parent, req.PolicyID
	review.BeforeID, review.AfterID, review.ComparisonID = ref.BeforeID, ref.AfterID, ref.ComparisonID
	review.Inputs = req.Inputs
	review.Changes = []Change{{"package-lock.json", "lock", req.Inputs[2].SHA256, digest(patch)}}
	review.Plan = files.write("proof-plan.md", []byte("Synthetic acceptance plan for one exact native patch\n"))
	review.Spec = files.write("proof-spec.md", []byte("Apply only the frozen npm fixture lock replacement\n"))
	review.Approval = files.write("proof-authorization.json", files.encode(map[string]string{
		"source":      "controlled synthetic test",
		"plan_sha256": review.Plan.SHA256,
		"spec_sha256": review.Spec.SHA256,
	}))
	review.Objective = Receipt{Path: req.Objective, SHA256: req.ObjectiveSHA256}
	review.Rollback = files.write("proof-rollback.md", []byte("Restore the original bytes from the private journal\n"))
	hash, err := client.binaryDigest()
	if err != nil {
		t.Fatal(err)
	}
	var native struct {
		Recipe []string `json:"recipe"`
		Exit   int      `json:"exit"`
		Corpus string   `json:"corpus_sha256"`
		Before string   `json:"before"`
		After  string   `json:"after"`
	}
	if err := json.Unmarshal(files.read("npm-v3-target-receipt.json"), &native); err != nil ||
		native.Before != review.Changes[0].Before || native.After != review.Changes[0].After {
		t.Fatalf("materialization receipt differs from the real patch: %+v, %v", native, err)
	}
	execution := files.write("proof-execution.json", files.encode(isolatedExecutionReceipt{
		Schema: "zazzles.native.execution/v1", RequestID: review.RequestID, Recipe: "npm.target",
		Target: "nc-fixture-alpha", Profile: req.Profile, Image: req.Image, Tool: req.Tool,
		BeforeID: review.BeforeID, AfterID: review.AfterID, CorpusSHA: native.Corpus, Argv: native.Recipe,
		Exit: native.Exit, Executed: true, Inputs: review.Inputs, Changes: review.Changes,
	}))
	proof := qualifiedPatch{
		Schema: "zazzles.native.qualification/v1", Recipe: "npm.target", Target: "nc-fixture-alpha",
		Request: files.write("proof-request.json", files.encode(req)), Execution: execution, AuditSHA256: hash,
		ParentTree: tree, Before: before, After: after, Comparison: ref,
		AfterAssessed: afterCapture.Observed.AssessedAt,
		Replacements:  []Receipt{files.write("proof-replacement", patch)},
	}
	review.CandidateID = proof.candidateID(review, req)
	resultDir, candidate := issueFixtureCandidates(t, client, scratch, files, req, review, proof, right, patch)
	if os.Getenv("ZAZZLES_NATIVE_DISPATCH_VERIFY") == "1" {
		t.Run("public proposal runs pinned trials", func(t *testing.T) {
			issued := filepath.Join(scratch, "materialized-result")
			args := []string{"propose", "--request", filepath.Join(root, proof.Request.Path), "--out", issued, "--materialize-target", target}
			var packet bytes.Buffer
			t.Setenv("ZAZZLES_NATIVE_OCI_IMAGE_ID", "")
			if code := Run(t.Context(), client, args, &packet); code != 3 {
				t.Fatalf("materialization accepted an unapproved image: %d %s", code, packet.String())
			}
			t.Setenv("ZAZZLES_NATIVE_OCI_IMAGE_ID", req.Image)
			wrongParent, err := filepath.EvalSymlinks(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			if err := os.CopyFS(wrongParent, os.DirFS(target)); err != nil {
				t.Fatal(err)
			}
			command("git", "-C", wrongParent, "-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid",
				"-c", "core.hooksPath=/dev/null", "commit", "--allow-empty", "-qm", "Different synthetic parent")
			wrongArgs := slices.Clone(args)
			wrongArgs[len(wrongArgs)-1] = wrongParent
			packet.Reset()
			if code := Run(t.Context(), client, wrongArgs, &packet); code != 3 {
				t.Fatalf("native dispatch accepted a different Git parent: %d %s", code, packet.String())
			}
			overlap := slices.Clone(args)
			overlap[4] = filepath.Join(target, "bad-output")
			packet.Reset()
			if code := Run(t.Context(), client, overlap, &packet); code != 3 {
				t.Fatalf("native dispatch accepted output in the target: %d %s", code, packet.String())
			}
			replacementFile := filepath.Join(wrongParent, "replacement")
			if err := os.WriteFile(replacementFile, []byte("Synthetic replacement tree"), 0600); err != nil {
				t.Fatal(err)
			}
			command("git", "-C", wrongParent, "add", "--", "replacement")
			command("git", "-C", wrongParent, "-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid",
				"-c", "core.hooksPath=/dev/null", "commit", "-qm", "Synthetic replacement tree")
			replacement := strings.TrimSpace(string(command("git", "-C", wrongParent, "rev-parse", "HEAD")))
			command("git", "-C", wrongParent, "reset", "--hard", parent)
			command("git", "-C", wrongParent, "replace", parent, replacement)
			if observed, err := checkMaterializationParent(t.Context(), req, wrongParent); err != nil || observed != tree {
				t.Fatalf("local replacement changed native parent binding: %q %v", observed, err)
			}
			command("git", "-C", wrongParent, "replace", "-d", parent)
			command("git", "-C", wrongParent, "rm", "--cached", "--", "package-lock.json")
			command("git", "-C", wrongParent, "-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid",
				"-c", "core.hooksPath=/dev/null", "commit", "-qm", "Synthetic missing tracked lock")
			if err := os.MkdirAll(filepath.Join(wrongParent, ".git/info"), 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(wrongParent, ".git/info/exclude"), []byte("package-lock.json\n"), 0600); err != nil {
				t.Fatal(err)
			}
			ignored := req
			ignored.Parent = strings.TrimSpace(string(command("git", "-C", wrongParent, "rev-parse", "HEAD")))
			if _, err := checkMaterializationParent(t.Context(), ignored, wrongParent); err == nil {
				t.Fatal("ignored lockfile was accepted as a tracked trial input")
			}
			calls := filepath.Join(scratch, "direct-audit-calls")
			wrapper := filepath.Join(scratch, "direct-audit")
			sh := func(path string) string { return "'" + strings.ReplaceAll(path, "'", "'\"'\"'") + "'" }
			script := "#!/bin/sh\ncase \"$5\" in */after) printf '%s\\n' \"$9\" >> " + sh(calls) +
				";; esac\nexec " + sh(binary) + " \"$@\"\n"
			if err := os.WriteFile(wrapper, []byte(script), 0700); err != nil {
				t.Fatal(err)
			}
			dispatch := AuditClient{Binary: wrapper}
			packet.Reset()
			if code := Run(t.Context(), dispatch, args, &packet); code != 0 {
				_, err := propose(t.Context(), client, root, issued, "", target, req)
				t.Fatalf("native dispatch %d: %s (%v)", code, packet.String(), err)
			}
			var result Result
			if err := json.Unmarshal(packet.Bytes(), &result); err != nil || len(result.Ranked) != 2 ||
				!hasDigest(result.TrialsSHA256, "") || result.Attempts[0].Invocations != 2 || result.Attempts[1].Invocations != 1 {
				t.Fatalf("native dispatch omitted a freshly qualified outcome: %s", packet.String())
			}
			if log := string((artifactStore{t, scratch}).read("direct-audit-calls")); log != "jsonl\njsonl\n" {
				t.Fatalf("expected one deciding Audit comparison per slot, got %q", log)
			}
			t.Setenv("ZAZZLES_NATIVE_TRIALS_SHA256", result.TrialsSHA256)
			packet.Reset()
			if code := Run(t.Context(), dispatch, []string{"inspect", "--result", issued, "--candidate", result.Ranked[0]}, &packet); code != 0 {
				t.Fatalf("native dispatch replay %d: %s", code, packet.String())
			}
			var issuedCandidate candidatePacket
			if err := json.Unmarshal(packet.Bytes(), &issuedCandidate); err != nil ||
				!slices.Equal(issuedCandidate.Changes, review.Changes) {
				t.Fatalf("native dispatch did not reproduce the exact lock postimage: %s", packet.String())
			}
			if log := string((artifactStore{t, scratch}).read("direct-audit-calls")); log != strings.Repeat("jsonl\n", 4) {
				t.Fatalf("inspection did not independently replay both deciding comparisons: %q", log)
			}
		})
	}
	if faultImage := os.Getenv("ZAZZLES_NATIVE_REJECT_WRITE_IMAGE"); faultImage != "" {
		t.Run("protected preview write holds only its slot", func(t *testing.T) {
			faulted := req
			faulted.Image = faultImage
			t.Setenv("ZAZZLES_NATIVE_OCI_IMAGE_ID", faultImage)
			request := files.write("preview-write-request.json", files.encode(faulted))
			var packet bytes.Buffer
			resultDir := filepath.Join(scratch, "preview-write-result")
			args := []string{"propose", "--request", filepath.Join(root, request.Path), "--out", resultDir, "--materialize-target", target}
			if code := Run(t.Context(), client, args, &packet); code != 0 {
				t.Fatalf("protected preview write stopped independent slot: %d %s", code, packet.String())
			}
			var result Result
			if err := json.Unmarshal(packet.Bytes(), &result); err != nil || len(result.Ranked) != 1 ||
				result.Attempts[0].Reason != trialWriteHold || result.Attempts[0].Invocations != 1 ||
				result.Attempts[1].Disposition != "eligible" {
				t.Fatalf("protected preview write did not hold only its own slot: %s", packet.String())
			}
		})
	}
	review.Qualification = &candidate.Qualification
	review.Objective = candidate.Objective
	resultFiles := artifactStore{t, resultDir}
	for _, receipt := range []Receipt{review.Plan, review.Spec, review.Approval, review.Rollback} {
		resultFiles.write(receipt.Path, files.read(receipt.Path))
	}
	itemFile := resultFiles.write("proof-item.json", resultFiles.encode(review))

	var packet bytes.Buffer
	args := []string{"apply", "--item", filepath.Join(resultDir, itemFile.Path), "--target", target}
	t.Setenv("ZAZZLES_NATIVE_APPROVED_ITEM_SHA256", strings.Repeat("0", 64))
	if code := Run(t.Context(), client, args, &packet); code != 3 {
		t.Fatalf("accepted unapproved item digest: %d", code)
	}
	t.Setenv("ZAZZLES_NATIVE_APPROVED_ITEM_SHA256", itemFile.SHA256)
	t.Setenv("ZAZZLES_NATIVE_EXECUTION_SHA256", "")
	if code := Run(t.Context(), client, args, &packet); code != 3 {
		t.Fatalf("approved item sufficed without a trusted execution receipt: %d", code)
	}
	t.Setenv("ZAZZLES_NATIVE_EXECUTION_SHA256", candidate.ExecutionSHA)

	// Test the Git gates before allowing the exact approved write.
	command("git", "-C", target, "config", "filter.fixture.clean", "/bin/false")
	if code := Run(t.Context(), client, args, &packet); code != 3 {
		t.Fatalf("accepted Git configuration with conversion filter: %d", code)
	}
	command("git", "-C", target, "config", "--unset", "filter.fixture.clean")
	for _, flag := range []string{"assume-unchanged", "skip-worktree"} {
		command("git", "-C", target, "update-index", "--"+flag, "package.json")
		if code := Run(t.Context(), client, args, &packet); code != 3 {
			t.Fatalf("accepted Git index flag %s: %d", flag, code)
		}
		command("git", "-C", target, "update-index", "--no-"+flag, "package.json")
	}
	if status := string(command("git", "-C", target, "status", "--porcelain")); status != "" {
		t.Fatalf("a refused item changed the target: %q", status)
	}
	for range 2 {
		packet.Reset()
		if code := Run(t.Context(), client, args, &packet); code != 0 {
			t.Fatalf("apply %d: %s", code, packet.String())
		}
	}
	got, err := os.ReadFile(filepath.Join(target, "package-lock.json"))
	if err != nil || !bytes.Equal(got, patch) {
		t.Fatal("the public apply command did not produce the materialized bytes")
	}
	if status := string(command("git", "-C", target, "status", "--porcelain")); status != " M package-lock.json\n" {
		t.Fatalf("apply wrote outside the exact patch: %q", status)
	}
	if os.Getenv("ZAZZLES_NATIVE_WORKFLOW_VERIFY") == "1" {
		t.Run("installed verification on applied bytes", func(t *testing.T) {
			verifyInstalledNPMEffect(t, client, target, resultDir, req, review, files.read("npm-v3-target-declaration.json"))
		})
	}
}

type artifactStore struct {
	t    *testing.T
	path string
}

func (s artifactStore) read(name string) []byte {
	s.t.Helper()
	b, err := os.ReadFile(filepath.Join(s.path, name))
	if err != nil {
		s.t.Fatal(err)
	}
	return b
}

func (s artifactStore) write(name string, data []byte) Receipt {
	s.t.Helper()
	if err := os.WriteFile(filepath.Join(s.path, name), data, 0600); err != nil {
		s.t.Fatal(err)
	}
	return Receipt{Path: name, SHA256: digest(data)}
}

func (s artifactStore) encode(value any) []byte {
	s.t.Helper()
	b, err := json.Marshal(value)
	if err != nil {
		s.t.Fatal(err)
	}
	return b
}

type qualificationCapture struct {
	Declared struct {
		Origin map[string]any `json:"evidence_origin"`
	} `json:"declared"`
	Observed struct {
		AssessedAt string `json:"assessed_at"`
	} `json:"observed"`
}

func readQualificationCaptures(t *testing.T, files artifactStore, before, after string) (qualificationCapture, qualificationCapture) {
	t.Helper()
	var left, right qualificationCapture
	for name, dest := range map[string]*qualificationCapture{before: &left, after: &right} {
		if err := json.Unmarshal(files.read(filepath.Join(name, "raw/comparison-context.json")), dest); err != nil {
			t.Fatal(err)
		}
	}
	return left, right
}

func npmFixtureObjective(t *testing.T, files artifactStore, jsonl []byte, path string) (string, []Target, string) {
	t.Helper()
	lines := bytes.Split(bytes.TrimSpace(jsonl), []byte{'\n'})
	var header struct {
		BeforeID string `json:"before_id"`
	}
	if err := json.Unmarshal(lines[0], &header); err != nil {
		t.Fatal(err)
	}
	for _, line := range lines[1:] {
		var row struct {
			ID, Kind, Subject string
			Before            struct{ Units []struct{ ID string } }
			Advisory          struct {
				Key    string
				Before struct{ Band string }
			}
		}
		if err := json.Unmarshal(line, &row); err != nil {
			t.Fatal(err)
		}
		if row.Kind != "advisory" || row.Subject != "nc-fixture-alpha" || len(row.Before.Units) != 1 {
			continue
		}
		objective := files.write(path, files.encode(map[string]any{
			"schema": "zazzles.audit.comparison-objective/v1", "kind": "bounded", "scope": "all", "before_id": header.BeforeID,
			"projects": []map[string]any{{"dir": ".", "ecosystem": "npm", "members": []string{"."}}},
			"targets":  []map[string]string{{"dir": ".", "ecosystem": "npm", "unit": "copy", "id": row.Before.Units[0].ID, "advisory": row.Advisory.Key}},
		}))
		return header.BeforeID, []Target{{Row: row.ID, Name: row.Subject, Band: row.Advisory.Before.Band}}, objective.SHA256
	}
	t.Fatal("missing deciding npm baseline row")
	return "", nil, ""
}

func issueFixtureCandidates(t *testing.T, client AuditClient, scratch string, files artifactStore, req Request, review Item, proof qualifiedPatch, after string, patch []byte) (string, candidatePacket) {
	t.Helper()
	trials := filepath.Join(scratch, "retained-trials")
	exact := artifactStore{t, trials}
	var targetExecution isolatedExecutionReceipt
	if err := json.Unmarshal(files.read(proof.Execution.Path), &targetExecution); err != nil {
		t.Fatal(err)
	}
	bulk := targetExecution
	var observed struct {
		Argv    []string            `json:"recipe"`
		Before  string              `json:"before"`
		After   string              `json:"after"`
		Corpus  string              `json:"corpus_sha256"`
		Exit    int                 `json:"exit"`
		Preview *commandObservation `json:"preview"`
	}
	if err := json.Unmarshal(files.read("npm-v3-bulk-receipt.json"), &observed); err != nil ||
		observed.Before != review.Changes[0].Before || observed.After != review.Changes[0].After ||
		observed.Corpus != targetExecution.CorpusSHA {
		t.Fatal("independent bulk attempt does not support the identical Audit pair")
	}
	if os.Getenv("ZAZZLES_NATIVE_WORKFLOW_VERIFY") == "1" && observed.Preview == nil {
		t.Fatal("rebuilt npm bulk fixture omitted its independent preview")
	}
	bulk.Recipe, bulk.Target, bulk.Argv, bulk.Exit, bulk.Preview = "npm.bulk", "", observed.Argv, observed.Exit, observed.Preview

	wanted := []string{review.CandidateID}
	manifest := trialManifest{Schema: "zazzles.native.trials/v1", RequestID: review.RequestID, ParentTree: proof.ParentTree}
	for i, execution := range []isolatedExecutionReceipt{bulk, targetExecution} {
		slot := fmt.Sprintf("trial-%d", i)
		if err := os.MkdirAll(filepath.Join(trials, slot, "postimages"), 0700); err != nil {
			t.Fatal(err)
		}
		receipt := exact.write(filepath.Join(slot, "execution.json"), exact.encode(execution))
		exact.write(filepath.Join(slot, "postimages/0"), patch)
		if err := copyBundle(after, filepath.Join(trials, slot, "after")); err != nil {
			t.Fatal(err)
		}
		manifest.Attempts = append(manifest.Attempts, trialSlot{Slot: i, ExecutionSHA: receipt.SHA256, Assessed: proof.AfterAssessed})
		if i == 0 && execution.Preview != nil {
			bulkProof := proof
			bulkProof.Recipe, bulkProof.Target, bulkProof.Execution = execution.Recipe, execution.Target, receipt
			wanted = append(wanted, bulkProof.candidateID(review, req))
		}
	}
	slices.Sort(wanted)
	receipt := exact.write("trials.json", exact.encode(manifest))
	result := filepath.Join(scratch, "result")
	args := []string{"propose", "--request", filepath.Join(files.path, proof.Request.Path), "--out", result,
		"--trials", filepath.Join(trials, receipt.Path)}
	t.Setenv("ZAZZLES_NATIVE_TRIALS_SHA256", strings.Repeat("0", 64))
	var packet bytes.Buffer
	if code := Run(t.Context(), client, args, &packet); code != 3 {
		t.Fatalf("proposal accepted a trial manifest without authority: %d %s", code, packet.String())
	}
	t.Setenv("ZAZZLES_NATIVE_TRIALS_SHA256", receipt.SHA256)
	for range 2 {
		packet.Reset()
		if code := Run(t.Context(), client, args, &packet); code != 0 {
			t.Fatalf("propose %d: %s", code, packet.String())
		}
		var indexed Result
		if err := json.Unmarshal(packet.Bytes(), &indexed); err != nil || !slices.Equal(indexed.Ranked, wanted) {
			t.Fatalf("proposal did not rank both independently observed alternatives: %s", packet.String())
		}
	}
	moved := filepath.Join(scratch, "relocated-result")
	if err := os.CopyFS(moved, os.DirFS(result)); err != nil {
		t.Fatal(err)
	}
	var candidate candidatePacket
	inspect := []string{"inspect", "--result", moved, "--candidate", review.CandidateID}
	packet.Reset()
	if code := Run(t.Context(), client, inspect, &packet); code != 0 {
		t.Fatalf("candidate replay %d: %s", code, packet.String())
	}
	if err := json.Unmarshal(packet.Bytes(), &candidate); err != nil || candidate.ComparisonID != proof.Comparison.ComparisonID ||
		candidate.Precision != "copy" || !slices.Equal(candidate.Changes, review.Changes) {
		t.Fatalf("candidate replay did not return deciding evidence: %s", packet.String())
	}
	relocated := artifactStore{t, moved}
	savedIndex := relocated.read("result.json")
	_, saved, err := readResult(moved)
	if err != nil {
		t.Fatal(err)
	}
	downgrade, err := expectedHeldResult(req, saved.Comparison, saved.AuditSHA256)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(moved, "result.json"), relocated.encode(downgrade), 0600); err != nil {
		t.Fatal(err)
	}
	if code := Run(t.Context(), client, []string{"inspect", "--result", moved}, &packet); code != 3 {
		t.Fatalf("held index concealed still-retained trial evidence: %d", code)
	}
	if err := os.WriteFile(filepath.Join(moved, "result.json"), savedIndex, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(moved, "evidence/trial-1/postimages/0"), []byte("tampered"), 0600); err != nil {
		t.Fatal(err)
	}
	if code := Run(t.Context(), client, inspect, &packet); code != 3 {
		t.Fatalf("accepted altered trial postimage: %d", code)
	}
	checkFailedSibling(t, client, files, proof, trials, manifest, bulk, review.CandidateID)
	return result, candidate
}

func checkFailedSibling(t *testing.T, client AuditClient, requestFiles artifactStore, proof qualifiedPatch, trials string, manifest trialManifest, failed isolatedExecutionReceipt, eligible string) {
	t.Helper()
	scratch := t.TempDir()
	origin := filepath.Join(scratch, "trials")
	if err := os.MkdirAll(filepath.Join(origin, "trial-0"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.CopyFS(filepath.Join(origin, "trial-1"), os.DirFS(filepath.Join(trials, "trial-1"))); err != nil {
		t.Fatal(err)
	}
	// A controlled solver-conflict receipt exercises scheduling without
	// changing the real pinned targeted materialization.
	failed.Exit, failed.AfterID, failed.Changes = 2, "", []Change{}
	exact := artifactStore{t, origin}
	execution := exact.write("trial-0/execution.json", exact.encode(failed))
	manifest.Attempts[0].ExecutionSHA, manifest.Attempts[0].Assessed = execution.SHA256, ""
	batch := exact.write("trials.json", exact.encode(manifest))
	t.Setenv("ZAZZLES_NATIVE_TRIALS_SHA256", batch.SHA256)
	var packet bytes.Buffer
	if code := Run(t.Context(), client, []string{"propose", "--request", filepath.Join(requestFiles.path, proof.Request.Path),
		"--out", filepath.Join(scratch, "result"), "--trials", filepath.Join(origin, batch.Path)}, &packet); code != 0 {
		t.Fatalf("failed slot blocked its sibling: %d %s", code, packet.String())
	}
	var result Result
	if err := json.Unmarshal(packet.Bytes(), &result); err != nil || !slices.Equal(result.Ranked, []string{eligible}) ||
		len(result.Attempts) != 2 || result.Attempts[0].Reason != "resolver_failed" {
		t.Fatalf("did not preserve the failed attempt and eligible sibling: %s", packet.String())
	}
	manifest.Attempts[0] = trialSlot{Slot: 0, Hold: trialWriteHold, Invocations: 2}
	batch = exact.write("write-hold.json", exact.encode(manifest))
	t.Setenv("ZAZZLES_NATIVE_TRIALS_SHA256", batch.SHA256)
	holdResult := filepath.Join(scratch, "write-hold")
	packet.Reset()
	if code := Run(t.Context(), client, []string{"propose", "--request", filepath.Join(requestFiles.path, proof.Request.Path),
		"--out", holdResult, "--trials", filepath.Join(origin, batch.Path)}, &packet); code != 0 {
		t.Fatalf("write hold blocked its sibling: %d %s", code, packet.String())
	}
	if err := json.Unmarshal(packet.Bytes(), &result); err != nil || !slices.Equal(result.Ranked, []string{eligible}) ||
		result.Attempts[0].Reason != trialWriteHold || result.Attempts[0].Invocations != 2 {
		t.Fatalf("did not retain rejected output alongside its eligible sibling: %s", packet.String())
	}
	packet.Reset()
	if code := Run(t.Context(), client, []string{"inspect", "--result", holdResult}, &packet); code != 0 {
		t.Fatalf("write hold replay failed: %d %s", code, packet.String())
	}

}
