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
