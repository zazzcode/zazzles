package nativecandidate

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestCandidateExactApply(t *testing.T) {
	evidence, target := t.TempDir(), t.TempDir()
	item := fixtureItem()
	item.Prerequisites = []Receipt{{Path: "prerequisite.json"}}
	receipts := []*Receipt{&item.Plan, &item.Spec, &item.Approval, &item.Objective, &item.Rollback, &item.Prerequisites[0]}
	write := func(t *testing.T, dir, name string, data []byte) {
		t.Helper()
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, ref := range receipts {
		content := []byte(ref.Path)
		ref.SHA256 = digest(content)
		write(t, evidence, ref.Path, content)
	}
	raw, err := json.Marshal(item)
	if err != nil {
		t.Fatal(err)
	}
	write(t, evidence, "item.json", raw)
	write(t, target, "package-lock.json", []byte("preserve target"))
	call := func(t *testing.T, want string) {
		t.Helper()
		var out bytes.Buffer
		args := []string{"apply", "--item", filepath.Join(evidence, "item.json"), "--target", target}
		if code := Run(context.Background(), AuditClient{}, args, &out); code != 3 || out.String() != "{\"error\":\""+want+"\"}\n" {
			t.Fatalf("apply exit %d: %s", code, out.String())
		}
	}
	call(t, "qualified_item_unavailable")
	for _, ref := range receipts {
		t.Run(ref.Path, func(t *testing.T) {
			write(t, evidence, ref.Path, []byte("stale or substituted evidence"))
			call(t, "item_evidence_mismatch")
			write(t, evidence, ref.Path, []byte(ref.Path))
		})
	}
	t.Run("linked receipt", func(t *testing.T) {
		write(t, evidence, "copy.md", []byte(item.Plan.Path))
		plan := filepath.Join(evidence, item.Plan.Path)
		if err := os.Remove(plan); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(filepath.Join(evidence, "copy.md"), plan); err != nil {
			t.Fatal(err)
		}
		call(t, "item_evidence_mismatch")
	})
	lock, err := os.ReadFile(filepath.Join(target, "package-lock.json"))
	entries, dirErr := os.ReadDir(target)
	if err != nil || string(lock) != "preserve target" || dirErr != nil || len(entries) != 1 {
		t.Fatal("refused apply changed the target")
	}
}
