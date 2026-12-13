package intake_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/agent/cli"
	"github.com/zazzcode/zazzles/agent/internal/intake"
)

// TestStrictCheckPassesLockedMinimum: inspect --require-recommendations exits 0 when the only gap
// is recommended_below_locked_minimum. Choosing a higher maintained line is a planning
// decision, so an unattended loop never holds on it.
func TestStrictCheckPassesLockedMinimum(t *testing.T) {
	request, err := json.Marshal(intake.LockedMinimumRequest(t))
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "request.json")
	if err := os.WriteFile(file, request, 0600); err != nil {
		t.Fatal(err)
	}
	var out, diag bytes.Buffer
	if code := cli.Run([]string{"inspect", "--require-recommendations", file}, strings.NewReader(""), &out, &diag); code != 0 {
		t.Fatalf("strict check exited %d: %s %s", code, diag.String(), out.String())
	}
	if !strings.Contains(out.String(), `"recommended_below_locked_minimum"`) || !strings.Contains(out.String(), `"review_gaps"`) {
		t.Errorf("the limit is no longer visible: %s", out.String())
	}
}
