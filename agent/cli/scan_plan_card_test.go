package cli_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var (
	jsonFenceRe   = regexp.MustCompile("(?s)```json\\n(.*?)\\n```")
	scriptBlockRe = regexp.MustCompile(`(?is)<script\b[^>]*>.*?</script>`)
)

func visibleHTML(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return scriptBlockRe.ReplaceAllString(string(raw), "")
}

// TestScanPlanCardRuns extracts the step JSON templates documented in
// agent/assets/remediate/references/scan-plan.md and runs a full item of
// nodejs-goof through make, show --phase next, check --source, and every
// documented set step, asserting that each command succeeds and updates
// visible HTML in remediation-plan.html.
func TestScanPlanCardRuns(t *testing.T) {
	cardPath := filepath.Join("..", "assets", "remediate", "references", "scan-plan.md")
	rawCard, err := os.ReadFile(cardPath)
	if err != nil {
		t.Fatalf("read scan-plan.md: %v", err)
	}
	blocks := jsonFenceRe.FindAllStringSubmatch(string(rawCard), -1)
	if len(blocks) < 5 {
		t.Fatalf("expected at least 5 JSON step examples on scan-plan.md, got %d", len(blocks))
	}

	target := t.TempDir()
	sample := filepath.Join("..", "..", "docs", "samples", "nodejs-goof", "findings.json")

	// 1. make plan + page
	code, stdout, stderr := runScanPlanCLI(t, "make", "--findings", sample, "--target", target, "--name", "nodejs-goof")
	if code != 0 || stderr != "" {
		t.Fatalf("make: code=%d stderr=%q stdout=%q", code, stderr, stdout)
	}
	plansDir := filepath.Join(target, ".zazzles", "plans", "scan")
	planBytes, err := os.ReadFile(filepath.Join(plansDir, "remediation-plan.json"))
	if err != nil {
		t.Fatal(err)
	}
	var makeOut struct {
		PlanSHA256 string `json:"plan_sha256"`
		PagePath   string `json:"page_path"`
	}
	if err := json.Unmarshal([]byte(stdout), &makeOut); err != nil {
		t.Fatal(err)
	}

	var planDoc struct {
		Items []struct {
			ID       string `json:"id"`
			Findings []struct {
				ID string `json:"id"`
			} `json:"findings"`
		} `json:"items"`
	}
	if err := json.Unmarshal(planBytes, &planDoc); err != nil || len(planDoc.Items) == 0 {
		t.Fatalf("decode plan: %v", err)
	}
	item := planDoc.Items[0]

	// Save Phase 1 with first item.
	phasesRaw, _ := json.MarshalIndent(map[string]any{
		"schema":      "zazzles.scan.plan-phases/v1",
		"application": "nodejs-goof",
		"plan_sha256": makeOut.PlanSHA256,
		"phases":      []any{map[string]any{"phase": 1, "items": []string{item.ID}}},
	}, "", "  ")
	if err := os.WriteFile(filepath.Join(plansDir, "remediation-phases.json"), phasesRaw, 0o644); err != nil {
		t.Fatal(err)
	}

	// 2. show --phase next & check --source
	code, stdout, stderr = runScanPlanCLI(t, "show", "--target", target, "--phase", "next")
	if code != 0 || stderr != "" || !strings.Contains(stdout, item.ID) {
		t.Fatalf("show --phase next: code=%d stderr=%q stdout=%q", code, stderr, stdout)
	}
	code, stdout, stderr = runScanPlanCLI(t, "check", "--target", target, "--source", target)
	if code != 0 || stderr != "" || !strings.Contains(stdout, `"ok":true`) {
		t.Fatalf("check --source: code=%d stderr=%q stdout=%q", code, stderr, stdout)
	}

	// Create the specification file referenced by the card's examples.
	specPath := filepath.Join(target, ".zazzles", "specs", "item.md")
	if err := os.MkdirAll(filepath.Dir(specPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(specPath, []byte("# "+item.ID+"\n\nSpecification.\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// 3. Execute every JSON template from scan-plan.md in documented order and
	// verify the redrawn visible HTML reflects each step.
	wantAfterStep := map[string][]string{
		"specification": {"https://git.example/app/pull/10", "Specification open"},
		"answers":       {"repaired per spec"},
		"decision":      {"May redirects leave this origin?", "Relative paths only."},
		"approve":       {"Approved", "2027-01-04"},
		"fix":           {"https://git.example/app/pull/11", "Fix ready for your decision", "tests passed"},
	}

	t.Chdir(target)
	workSHA := ""
	stepDir := t.TempDir()
	for idx, m := range blocks {
		tpl := strings.ReplaceAll(m[1], "ITEM_ID", item.ID)
		tpl = strings.ReplaceAll(tpl, "WORK_SHA256", workSHA)
		var doc map[string]any
		if err := json.Unmarshal([]byte(tpl), &doc); err != nil {
			t.Fatalf("card JSON block %d invalid: %v\n%s", idx, err, tpl)
		}
		step, _ := doc["step"].(string)
		if step == "answers" {
			var answers []any
			for _, f := range item.Findings {
				answers = append(answers, map[string]any{
					"finding": f.ID, "answer": "repair", "by": "", "note": "repaired per spec",
				})
			}
			doc["answers"] = answers
		}
		reqPath := filepath.Join(stepDir, "step.json")
		reqBytes, _ := json.MarshalIndent(doc, "", "  ")
		if err := os.WriteFile(reqPath, reqBytes, 0o644); err != nil {
			t.Fatal(err)
		}
		code, stdout, stderr = runScanPlanCLI(t, "set", reqPath, "--target", target)
		if code != 0 || stderr != "" {
			t.Fatalf("card step %d (%s): code=%d stderr=%q stdout=%q", idx, step, code, stderr, stdout)
		}
		var res struct {
			WorkSHA256 string `json:"work_sha256"`
			PagePath   string `json:"page_path"`
		}
		if err := json.Unmarshal([]byte(stdout), &res); err != nil || res.WorkSHA256 == "" {
			t.Fatalf("decode set output: %q (%v)", stdout, err)
		}
		workSHA = res.WorkSHA256

		vis := visibleHTML(t, makeOut.PagePath)
		for _, want := range wantAfterStep[step] {
			if !strings.Contains(vis, want) {
				t.Errorf("after step %q, visible HTML missing %q", step, want)
			}
		}
	}
}
