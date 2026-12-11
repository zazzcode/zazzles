//go:build darwin || linux

package nativecandidate

import (
	"archive/tar"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func verifyInstalledNPMEffect(t *testing.T, client AuditClient, target, result string, req Request, item Item, declaration []byte) {
	t.Helper()
	script := filepath.Join(target, ".agents/skills/zazzles-dependency-remediation/scripts/compare-batches.py")
	if _, err := os.Stat(script); err != nil {
		t.Fatal("rebuild the fixture with the installed skill set:", err)
	}
	docker, err := exec.LookPath("docker")
	if err != nil {
		t.Fatal(err)
	}
	executor := ociExecutor{docker: docker, image: req.Image, budget: req.Budget}

	post := req
	post.Inputs = slices.Clone(req.Inputs)
	for i, input := range post.Inputs {
		for _, change := range item.Changes {
			if input.Path == change.Path {
				post.Inputs[i].SHA256 = change.After
			}
		}
	}
	input, err := packTrialInputs(target, post)
	if err != nil {
		t.Fatal(err)
	}
	scratch := t.TempDir()
	err = executor.withTrial(t.Context(), func(ctx context.Context, id string) error {
		if _, err := executor.command(ctx, id, []string{"/bin/mkdir", "/trial/input"}); err != nil {
			return err
		}
		if _, err := executor.runExec(ctx, id, bytes.NewReader(input), req.Budget.LogBytes,
			[]string{"/bin/tar", "-xf", "-", "-C", "/trial/input"}); err != nil {
			return err
		}
		if _, err := executor.runExec(ctx, id, bytes.NewReader(declaration), req.Budget.LogBytes,
			[]string{"/bin/sh", "-c", "cat > /trial/declaration.json"}); err != nil {
			return err
		}
		captured, err := executor.runExec(ctx, id, nil, 8<<20,
			[]string{"node", "/opt/fixture/qualify.mjs", "--verify-applied", req.Parent})
		if err != nil {
			return err
		}
		unpackWorkflowEvidence(t, scratch, captured)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	store := artifactStore{t, filepath.Join(scratch, "evidence")}
	var behavior struct {
		Install, Alpha, Dev string
		LockSHA             string `json:"lock_sha256"`
	}
	if err := json.Unmarshal(store.read("behavior.json"), &behavior); err != nil ||
		behavior.Install != "passed" || behavior.Alpha != "1.0.1" || behavior.Dev != "1.0.0" ||
		behavior.LockSHA != item.Changes[0].After {
		t.Fatalf("fresh install did not verify the actual postimage: %+v, %v", behavior, err)
	}

	before := filepath.Join(result, "evidence/before")
	run := func(after, dest string) ([]byte, error) {
		return exec.CommandContext(t.Context(), "python3", script,
			"--audit", client.Binary, "--before", before, "--after", after,
			"--objective", filepath.Join(result, item.Objective.Path), "--objective-sha256", item.Objective.SHA256,
			"--before-id", req.BeforeID, "--out", dest).CombinedOutput()
	}
	verifiedDir := filepath.Join(scratch, "verified")
	after := filepath.Join(store.path, "installed-after")
	if out, err := run(after, verifiedDir); err != nil {
		t.Fatalf("installed phase verification: %v %s", err, out)
	}
	var receipt struct {
		Count int    `json:"target_count"`
		After string `json:"after_id"`
		Whole string `json:"whole_comparison_id"`
	}
	verified := artifactStore{t, verifiedDir}
	if err := json.Unmarshal(verified.read("receipt.json"), &receipt); err != nil ||
		receipt.Count != 1 || receipt.After == item.AfterID || !hasDigest(receipt.Whole, "x-") {
		t.Fatalf("phase verification omitted the fresh checked side: %+v, %v", receipt, err)
	}
	t.Logf("fresh installed verification %s", receipt.Whole)
	if out, err := run(before, filepath.Join(scratch, "negative")); err == nil ||
		!bytes.Contains(out, []byte("objective open, inconclusive or regressed")) {
		t.Fatalf("installed phase accepted the unpatched lock: %v %s", err, out)
	}
}

func unpackWorkflowEvidence(t *testing.T, out string, data []byte) {
	t.Helper()
	reader := tar.NewReader(bytes.NewReader(data))
	for {
		entry, err := reader.Next()
		if err == io.EOF {
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		name := strings.TrimSuffix(entry.Name, "/")
		if !validPath(name) || (name != "evidence" && !strings.HasPrefix(name, "evidence/")) {
			t.Fatalf("unexpected evidence path: %q", name)
		}
		dest := filepath.Join(out, name)
		switch entry.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(dest, 0700); err != nil {
				t.Fatal(err)
			}
		case tar.TypeReg:
			raw, err := io.ReadAll(reader)
			if err != nil {
				t.Fatal(err)
			}
			if err := writePrivate(filepath.Dir(dest), filepath.Base(dest), raw); err != nil {
				t.Fatal(err)
			}
		default:
			t.Fatalf("unexpected evidence node: %q", name)
		}
	}
}
