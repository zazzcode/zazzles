package nativecandidate

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestCandidateCLIRefusals(t *testing.T) {
	dir := t.TempDir()
	var out bytes.Buffer
	call := func(expected int, args ...string) {
		t.Helper()
		out.Reset()
		if got := Run(context.Background(), AuditClient{}, args, &out); got != expected {
			t.Fatalf("%q: code %d, %s", args[0], got, out.String())
		}
		if expected != 0 && (!json.Valid(out.Bytes()) || out.Len() > 512) {
			t.Fatal("unbounded or invalid error")
		}
	}
	call(2, "propose", "--command", "not-permitted")
	call(2, "inspect", "--result")
	call(3, "inspect", "--result", dir)
	call(2, "apply", "--shell", "other")
	req := fixtureRequest()
	b, _ := json.Marshal(req)
	path := filepath.Join(dir, "request.json")
	if err := os.WriteFile(path, b, 0600); err != nil {
		t.Fatal(err)
	}
	call(3, "propose", "--request", path, "--out", filepath.Join(dir, "out"))
	res, _ := heldResult(req, PlanAttempts(req), "pin_unqualified")
	resultDir := filepath.Join(dir, "valid")
	if _, err := publishHeldResult(resultDir, req, res); err != nil {
		t.Fatal(err)
	}
	call(3, "inspect", "--result", resultDir)
	call(3, "inspect", "--result", resultDir, "--candidate", "n-forged")
	call(2, "apply", "--item", filepath.Join(dir, "invalid.json"), "--target", dir)
	if err := os.WriteFile(filepath.Join(dir, "invalid.json"), []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	call(2, "apply", "--item", filepath.Join(dir, "invalid.json"), "--target", dir)
}
