package cli_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	agentcli "github.com/zazzcode/zazzles/agent/cli"
)

func runScanPlanCLI(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var out, errBuf bytes.Buffer
	code := agentcli.Run(append([]string{"scan-plan"}, args...), strings.NewReader(""), &out, &errBuf)
	return code, out.String(), errBuf.String()
}

func TestScanPlanMakeCLI(t *testing.T) {
	sample := filepath.Join("..", "..", "docs", "samples", "juice-shop", "findings.json")

	t.Run("help exits 0", func(t *testing.T) {
		code, stdout, stderr := runScanPlanCLI(t, "--help")
		if code != 0 || stderr != "" || stdout == "" {
			t.Fatalf("help: code=%d stdout=%q stderr=%q", code, stdout, stderr)
		}
		code, stdout, stderr = runScanPlanCLI(t, "make", "--help")
		if code != 0 || stderr != "" || stdout == "" {
			t.Fatalf("make --help: code=%d stdout=%q stderr=%q", code, stdout, stderr)
		}
		for _, sub := range []string{"show", "check", "set"} {
			code, stdout, stderr = runScanPlanCLI(t, sub, "--help")
			if code != 0 || stderr != "" || stdout == "" {
				t.Fatalf("%s --help: code=%d stdout=%q stderr=%q", sub, code, stdout, stderr)
			}
		}
	})

	t.Run("makes valid plan matching schema and refuses overwrite with exit 3", func(t *testing.T) {
		target := t.TempDir()
		code, stdout, stderr := runScanPlanCLI(t, "make", "--findings", sample, "--target", target, "--name", "juice-shop")
		if code != 0 || stderr != "" {
			t.Fatalf("make: code=%d stderr=%q stdout=%q", code, stderr, stdout)
		}

		var res struct {
			Kind        string `json:"kind"`
			Path        string `json:"path"`
			PlanSHA256  string `json:"plan_sha256"`
			Application string `json:"application"`
			Items       int    `json:"items"`
			Findings    int    `json:"findings"`
			ReviewItems int    `json:"review_items"`
		}
		if err := json.Unmarshal([]byte(stdout), &res); err != nil {
			t.Fatalf("decode stdout %q: %v", stdout, err)
		}
		canonTarget, err := filepath.EvalSymlinks(target)
		if err != nil {
			t.Fatal(err)
		}
		wantPath := filepath.Join(canonTarget, ".zazzles", "plans", "scan", "remediation-plan.json")
		if res.Path != wantPath || res.Application != "juice-shop" || res.Items == 0 {
			t.Fatalf("unexpected MakeResult: %+v", res)
		}

		planBytes, err := os.ReadFile(wantPath)
		if err != nil {
			t.Fatal(err)
		}
		doc := decodeSaved(t, planBytes)
		const schemaName = "zazzles.scan.remediation-plan.v1.schema.json"
		if schemas := agentSchemas(t); !schemas.valid(schemaName, schemas.file(schemaName), doc) {
			t.Fatalf("remediation-plan.json does not fit %s", schemaName)
		}

		// Second call refuses with exit 3 and keeps file unchanged.
		code2, _, stderr2 := runScanPlanCLI(t, "make", "--findings", sample, "--target", target)
		if code2 != 3 || stderr2 == "" {
			t.Fatalf("second make: code=%d stderr=%q, want exit 3", code2, stderr2)
		}
		afterBytes, err := os.ReadFile(wantPath)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(planBytes, afterBytes) {
			t.Fatal("second make altered existing remediation-plan.json")
		}
	})

	t.Run("missing --findings exits 1", func(t *testing.T) {
		code, _, stderr := runScanPlanCLI(t, "make", "--target", t.TempDir())
		if code != 1 || stderr == "" {
			t.Fatalf("missing findings: code=%d stderr=%q, want exit 1", code, stderr)
		}
	})

	t.Run("all 11 published sample plans fit schema", func(t *testing.T) {
		samples := []string{
			"ThreatByte",
			"capital",
			"juice-shop",
			"nodejs-goof",
			"oss-oopssec-store",
			"python-insecure-app",
			"vuln-nextjs",
			"vuln-symfony",
			"vulnapp-python",
			"vulnerable-flask-app",
			"vulnerable-typescript-app",
		}
		const schemaName = "zazzles.scan.remediation-plan.v1.schema.json"
		schemas := agentSchemas(t)
		schema := schemas.file(schemaName)
		for _, app := range samples {
			t.Run(app, func(t *testing.T) {
				outDir := t.TempDir()
				findings := filepath.Join("..", "..", "docs", "samples", app, "findings.json")
				code, _, stderr := runScanPlanCLI(t, "make", "--findings", findings, "--plans", outDir, "--name", app)
				if code != 0 || stderr != "" {
					t.Fatalf("make %s: code=%d stderr=%q", app, code, stderr)
				}
				raw, err := os.ReadFile(filepath.Join(outDir, "remediation-plan.json"))
				if err != nil {
					t.Fatal(err)
				}
				if !schemas.valid(schemaName, schema, decodeSaved(t, raw)) {
					t.Fatalf("%s remediation-plan.json does not fit %s", app, schemaName)
				}
			})
		}
	})
}

func TestScanPlanWorkCommandsCLI(t *testing.T) {
	sample := filepath.Join("..", "..", "docs", "samples", "python-insecure-app", "findings.json")
	plansDir := t.TempDir()

	// 1. make
	code, _, stderr := runScanPlanCLI(t, "make", "--findings", sample, "--plans", plansDir, "--name", "python-insecure-app")
	if code != 0 || stderr != "" {
		t.Fatalf("make: code=%d stderr=%q", code, stderr)
	}
	planBytes, err := os.ReadFile(filepath.Join(plansDir, "remediation-plan.json"))
	if err != nil {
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
	if err := json.Unmarshal(planBytes, &planDoc); err != nil {
		t.Fatal(err)
	}
	firstID := planDoc.Items[0].ID
	firstFID := planDoc.Items[0].Findings[0].ID

	// 2. show before phases/work
	code, stdout, stderr := runScanPlanCLI(t, "show", "--plans", plansDir)
	if code != 0 || stderr != "" {
		t.Fatalf("show: code=%d stderr=%q", code, stderr)
	}
	lines := strings.Split(strings.TrimSpace(stdout), "\n")
	if len(lines) < 2 {
		t.Fatalf("expected header + items from show, got %q", stdout)
	}
	var hdr struct {
		Kind       string `json:"kind"`
		PlanSHA256 string `json:"plan_sha256"`
		WorkSHA256 string `json:"work_sha256"`
	}
	if err := json.Unmarshal([]byte(lines[0]), &hdr); err != nil || hdr.Kind != "plan" || hdr.WorkSHA256 != "" {
		t.Fatalf("unexpected show header: %s", lines[0])
	}

	// 3. write remediation-phases.json and validate against schema
	phasesObj := map[string]any{
		"schema":      "zazzles.scan.plan-phases/v1",
		"application": "python-insecure-app",
		"plan_sha256": hdr.PlanSHA256,
		"phases":      []any{map[string]any{"phase": 1, "items": []any{firstID}}},
	}
	phasesRaw, _ := json.MarshalIndent(phasesObj, "", "  ")
	if err := os.WriteFile(filepath.Join(plansDir, "remediation-phases.json"), phasesRaw, 0o644); err != nil {
		t.Fatal(err)
	}
	schemas := agentSchemas(t)
	if !schemas.valid("zazzles.scan.plan-phases.v1.schema.json", schemas.file("zazzles.scan.plan-phases.v1.schema.json"), decodeSaved(t, phasesRaw)) {
		t.Fatal("remediation-phases.json does not fit schema")
	}

	// 4. set specification + answers + approve, validating step and work schemas
	stepDir := t.TempDir()
	specPath := filepath.Join(stepDir, "item.md")
	if err := os.WriteFile(specPath, []byte("# Spec\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runStep := func(step map[string]any, wantCode int) string {
		t.Helper()
		raw, _ := json.MarshalIndent(step, "", "  ")
		if !schemas.valid("zazzles.scan.plan-step.v1.schema.json", schemas.file("zazzles.scan.plan-step.v1.schema.json"), decodeSaved(t, raw)) {
			t.Fatalf("step does not fit schema: %s", raw)
		}
		p := filepath.Join(stepDir, "req.json")
		if err := os.WriteFile(p, raw, 0o644); err != nil {
			t.Fatal(err)
		}
		c, out, diag := runScanPlanCLI(t, "set", p, "--plans", plansDir)
		if c != wantCode {
			t.Fatalf("set(%v): code=%d want %d stderr=%q stdout=%q", step["step"], c, wantCode, diag, out)
		}
		if wantCode != 0 {
			return ""
		}
		var res struct {
			WorkSHA256 string `json:"work_sha256"`
			PagePath   string `json:"page_path"`
		}
		if err := json.Unmarshal([]byte(out), &res); err != nil {
			t.Fatal(err)
		}
		if !strings.HasSuffix(res.PagePath, "remediation-plan.html") {
			t.Fatalf("set(%v) missing remediation-plan.html page_path: %q", step["step"], res.PagePath)
		}
		if _, err := os.Stat(res.PagePath); err != nil {
			t.Fatalf("set(%v) did not write %s: %v", step["step"], res.PagePath, err)
		}
		return res.WorkSHA256
	}

	// Remove HTML created by make so we verify set redraws remediation-plan.html.
	_ = os.Remove(filepath.Join(plansDir, "remediation-plan.html"))

	wSHA := runStep(map[string]any{
		"schema": "zazzles.scan.plan-step/v1", "item": firstID, "work_sha256": "",
		"step": "specification", "spec_file": ".zazzles/specs/item.md",
		"state": "open", "url": "https://git.example/app/pull/1", "tests": "not_run", "note": "",
	}, 0)
	// Stale work_sha256 must exit 3.
	runStep(map[string]any{
		"schema": "zazzles.scan.plan-step/v1", "item": firstID, "work_sha256": "",
		"step": "answers", "answers": []any{map[string]any{"finding": firstFID, "answer": "repair", "by": "", "note": ""}},
	}, 3)
	// Valid answers for all findings of firstItem.
	var ansList []any
	for _, f := range planDoc.Items[0].Findings {
		ansList = append(ansList, map[string]any{"finding": f.ID, "answer": "no_repair", "by": "", "note": "accepted for test"})
	}
	wSHA = runStep(map[string]any{
		"schema": "zazzles.scan.plan-step/v1", "item": firstID, "work_sha256": wSHA,
		"step": "answers", "answers": ansList,
	}, 0)
	wSHA = runStep(map[string]any{
		"schema": "zazzles.scan.plan-step/v1", "item": firstID, "work_sha256": wSHA,
		"step": "approve", "date": "2027-01-04", "spec_path": specPath,
	}, 0)
	_ = wSHA

	workRaw, err := os.ReadFile(filepath.Join(plansDir, "remediation-work.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !schemas.valid("zazzles.scan.plan-work.v1.schema.json", schemas.file("zazzles.scan.plan-work.v1.schema.json"), decodeSaved(t, workRaw)) {
		t.Fatalf("remediation-work.json does not fit schema: %s", workRaw)
	}

	// 5. show --phase next and show --item
	code, stdout, stderr = runScanPlanCLI(t, "show", "--plans", plansDir, "--phase", "next")
	if code != 0 || stderr != "" || !strings.Contains(stdout, firstID) {
		t.Fatalf("show --phase next: code=%d stderr=%q stdout=%q", code, stderr, stdout)
	}
	code, stdout, stderr = runScanPlanCLI(t, "show", "--plans", plansDir, "--item", firstID)
	if code != 0 || stderr != "" || !strings.Contains(stdout, firstFID) {
		t.Fatalf("show --item: code=%d stderr=%q stdout=%q", code, stderr, stdout)
	}

	// 6. check
	code, stdout, stderr = runScanPlanCLI(t, "check", "--plans", plansDir)
	if code != 0 || stderr != "" || !strings.Contains(stdout, `"ok":true`) {
		t.Fatalf("check: code=%d stderr=%q stdout=%q", code, stderr, stdout)
	}

	// 7. make --replace (including schema check on the replaced plan)
	otherSample := filepath.Join("..", "..", "docs", "samples", "vulnerable-typescript-app", "findings.json")
	code, _, stderr = runScanPlanCLI(t, "make", "--findings", otherSample, "--plans", plansDir, "--name", "python-insecure-app", "--replace")
	if code != 0 || stderr != "" {
		t.Fatalf("make --replace: code=%d stderr=%q", code, stderr)
	}
	replacedRaw, err := os.ReadFile(filepath.Join(plansDir, "remediation-plan.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !schemas.valid("zazzles.scan.remediation-plan.v1.schema.json", schemas.file("zazzles.scan.remediation-plan.v1.schema.json"), decodeSaved(t, replacedRaw)) {
		t.Fatal("replaced remediation-plan.json does not fit schema")
	}
}

func TestScanPlanDrawCLI(t *testing.T) {
	code, stdout, stderr := runScanPlanCLI(t, "draw", "--help")
	if code != 0 || stderr != "" || stdout == "" {
		t.Fatalf("draw --help: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}

	target := t.TempDir()
	sample := filepath.Join("..", "..", "docs", "samples", "juice-shop", "findings.json")
	code, stdout, stderr = runScanPlanCLI(t, "make", "--findings", sample, "--target", target, "--name", "juice-shop")
	if code != 0 || stderr != "" {
		t.Fatalf("make: code=%d stderr=%q stdout=%q", code, stderr, stdout)
	}
	var makeOut struct {
		Path        string `json:"path"`
		PagePath    string `json:"page_path"`
		PlansFolder string `json:"plans_folder"`
		NextStep    string `json:"next_step"`
	}
	if err := json.Unmarshal([]byte(stdout), &makeOut); err != nil {
		t.Fatalf("decode make output: %v", err)
	}
	if !strings.HasSuffix(makeOut.PagePath, "remediation-plan.html") {
		t.Fatalf("unexpected page_path %q", makeOut.PagePath)
	}
	if makeOut.PlansFolder != ".zazzles/plans/scan" || !strings.Contains(makeOut.NextStep, "Initialize plan") || !strings.Contains(makeOut.NextStep, ".zazzles/plans/scan") {
		t.Fatalf("unexpected make guidance: %+v", makeOut)
	}
	firstHTML, err := os.ReadFile(makeOut.PagePath)
	if err != nil {
		t.Fatalf("remediation-plan.html not written by make: %v", err)
	}

	code, stdout, stderr = runScanPlanCLI(t, "draw", "--target", target)
	if code != 0 || stderr != "" || !strings.Contains(stdout, `"kind":"page"`) {
		t.Fatalf("draw: code=%d stderr=%q stdout=%q", code, stderr, stdout)
	}
	secondHTML, err := os.ReadFile(makeOut.PagePath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(firstHTML, secondHTML) {
		t.Fatal("draw produced different bytes than make for unchanged files")
	}
}
