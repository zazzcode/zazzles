package cli_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/agent/cli"
)

func TestScanLocate(t *testing.T) {
	t.Parallel()
	before := scanFixtureBinding(t, "before")
	full := scanFixtureBinding(t, "before")
	full["run_id"] = "fresh-inventory"
	scoped := scanFixtureBinding(t, "after")
	req := map[string]any{"schema": "zazzles.agent.scan-location/v1", "before": before, "after": full}
	run := func(want int) map[string]any {
		t.Helper()
		path := filepath.Join(t.TempDir(), "locate.json")
		if err := os.WriteFile(path, scanJSON(t, req), 0600); err != nil {
			t.Fatal(err)
		}
		var out, diag bytes.Buffer
		if got := cli.Run([]string{"scan-locate", path}, strings.NewReader(""), &out, &diag); got != want {
			t.Fatalf("exit %d, want %d: %s", got, want, diag.String())
		}
		if want == 1 {
			if out.Len() != 0 {
				t.Fatal("invalid request published a partial result")
			}
			return nil
		}
		assertCanonicalComparisonReceipt(t, out.Bytes(), "entry navigation")
		if strings.Contains(out.String(), "app.py") || strings.Contains(out.String(), "/one") || strings.Contains(out.String(), before["repository"].(string)) {
			t.Fatal("leaked input metadata")
		}
		var result map[string]any
		if err := json.Unmarshal(out.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		return result
	}
	intake := runScanInspect(t, before, 0)
	work := map[any]any{}
	for _, raw := range intake["items"].([]any) {
		i := raw.(map[string]any)
		work[i["entry_id"]] = i["work_id"]
	}
	result := run(0)
	if result["kind"] != "navigation" || len(result["entries"].([]any)) != 2 || len(work) != 2 {
		t.Fatal("missing original caller")
	}
	for _, raw := range result["entries"].([]any) {
		row := raw.(map[string]any)
		id := row["entry_id"]
		if row["current_entry_id"] != id || len(row["work_ids"].([]any)) != 1 || row["work_ids"].([]any)[0] != work[id] {
			t.Fatal("lost original work or incorrect locator")
		}
		delete(work, id)
	}
	if len(work) != 0 {
		t.Fatal("omitted folded work")
	}
	req["after"] = scoped
	held := run(2)
	requireScanHold(t, held, "inventory_incomplete")
	for _, raw := range held["entries"].([]any) {
		if raw.(map[string]any)["current_entry_id"] != nil {
			t.Fatal("narrowed input offered a hint")
		}
	}
	req["after"] = before
	requireScanHold(t, run(2), "execution_reused")
	req["after"] = full
	full["objective_sha256"] = strings.Repeat("b", 64)
	requireScanHold(t, run(2), "objective_changed")
	full["objective_sha256"] = before["objective_sha256"]
	full["findings_sha256"] = strings.Repeat("f", 64)
	diag := run(2)
	requireScanHold(t, diag, "pin_mismatch")
	if _, ok := diag["entries"]; ok {
		t.Fatal("unbound evidence leaked hints")
	}
	full["findings_sha256"] = before["findings_sha256"]
	full["carry_forward"] = []any{}
	run(1)
	delete(full, "carry_forward")
	req["work_ids"] = []string{}
	run(1)
	delete(req, "work_ids")
	req["schema"] = comparisonSchema
	run(1)
}
