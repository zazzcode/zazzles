//go:build darwin || linux

package nativecandidate

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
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
	qualification := files.write("proof-qualification.json", files.encode(proof))
	review.Qualification = &qualification
	itemFile := files.write("proof-item.json", files.encode(review))

	var packet bytes.Buffer
	args := []string{"apply", "--item", filepath.Join(root, itemFile.Path), "--target", target}
	t.Setenv("ZAZZLES_NATIVE_APPROVED_ITEM_SHA256", strings.Repeat("0", 64))
	if code := Run(t.Context(), client, args, &packet); code != 3 {
		t.Fatalf("accepted unapproved item digest: %d", code)
	}
	t.Setenv("ZAZZLES_NATIVE_APPROVED_ITEM_SHA256", itemFile.SHA256)
	t.Setenv("ZAZZLES_NATIVE_EXECUTION_SHA256", "")
	if code := Run(t.Context(), client, args, &packet); code != 3 {
		t.Fatalf("approved item sufficed without a trusted execution receipt: %d", code)
	}
	t.Setenv("ZAZZLES_NATIVE_EXECUTION_SHA256", execution.SHA256)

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
