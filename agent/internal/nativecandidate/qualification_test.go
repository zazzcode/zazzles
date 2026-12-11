package nativecandidate

import (
	"archive/tar"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"testing"
)

func qualifyFixture(t *testing.T, imageVar string, options ociFixture, argv []string, comparisons ...string) {
	t.Helper()
	image := os.Getenv(imageVar)
	if image == "" {
		t.Skipf("set %s to the built local frozen fixture image ID", imageVar)
	}
	docker, err := exec.LookPath("docker")
	if err != nil {
		t.Fatal(err)
	}
	executor := ociExecutor{docker: docker, image: image, budget: DefaultBudget(), fixture: options}
	want := make(map[string]bool, len(comparisons))
	for _, name := range comparisons {
		want["evidence/"+name+"-comparison.jsonl"] = true
	}
	err = executor.withTrial(t.Context(), func(ctx context.Context, id string) error {
		packet, err := executor.runExec(ctx, id, nil, 8<<20, argv)
		if err != nil {
			return err
		}
		tr := tar.NewReader(bytes.NewReader(packet))
		for {
			h, err := tr.Next()
			if err == io.EOF {
				break
			}
			if err != nil {
				t.Fatal(err)
			}
			if !want[h.Name] {
				continue
			}
			data, err := io.ReadAll(tr)
			if err != nil {
				t.Fatal(err)
			}
			first, _, ok := bytes.Cut(data, []byte{'\n'})
			var summary auditSummary
			if !ok || json.Unmarshal(first, &summary) != nil || summary.Binding.Status != "bound" ||
				!hasDigest(summary.ComparisonID, "x-") {
				t.Fatalf("%s has no bound Audit comparison", h.Name)
			}
			t.Logf("%s %s", h.Name, summary.ComparisonID)
			delete(want, h.Name)
		}
		if len(want) > 0 {
			t.Fatalf("missing deciding comparisons: %v", want)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
