package agent_test

import (
	"os/exec"
	"testing"
)

func TestBoundedComparisonBatches(t *testing.T) {
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("Python 3 is required by the optional bounded comparison verifier")
	}
	cmd := exec.Command(python, "testdata/compare-batches/test_batches.py")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}
