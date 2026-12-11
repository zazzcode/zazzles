package nativecandidate

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// Exercise the real producer and consumer with a deterministic detector response.
// The target and operator tool directories are separate.
func TestPythonCapturedProposal(t *testing.T) {
	binary := os.Getenv("ZAZZLES_AUDIT_BIN")
	if binary == "" {
		t.Skip("requires built Audit CLI")
	}
	dir := t.TempDir()
	write := func(path string, data []byte, mode os.FileMode) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, path), data, mode); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"tools", "input", "input/.git"} {
		if err := os.Mkdir(filepath.Join(dir, name), 0700); err != nil {
			t.Fatal(err)
		}
	}
	req := fixtureRequest()
	req.Ecosystem, req.Tool.Name, req.Tool.Version = "python", "pip-audit", "2.10.1"
	req.Recipes = []string{"python.pins"}
	req.Runtime, req.Platform = "python 3.12", "linux-x64"
	req.Groups = []string{"prod:requirements.txt"}
	pins := []byte("Flask==2.2.5\n")
	req.Inputs = []Input{{"requirements.txt", "pins", digest(pins)}}
	req.AllowedPaths = []string{"requirements.txt"}
	write("input/requirements.txt", pins, 0600)
	write("input/.git/HEAD", []byte(req.Parent+"\n"), 0600)
	response, err := os.ReadFile("../../../audit/testdata/pip-audit/outputs/no-fix.json")
	if err != nil {
		t.Fatal(err)
	}
	write("tools/pip-audit", []byte("#!/bin/sh\ncase \"$1\" in\n--version) echo 'pip-audit 2.10.1';;\n--help) echo '--requirement --no-deps --disable-pip --format --progress-spinner';;\n--requirement) /bin/cat <<'RESPONSE'\n"+string(response)+"\nRESPONSE\nexit 1;;\n*) exit 2;;\nesac\n"), 0700)
	origin := map[string]string{"class": "saved_outputs"}
	policy, _ := json.Marshal(origin)
	req.PolicyID = digest(policy)
	declaration := map[string]any{"schema": "zazzles.audit.comparison-context/v1", "kind": "declaration", "lineage": req.Lineage, "baseline_revision": req.Parent, "project_roots": []string{"."}, "resolver": map[string]string{"executable": req.Tool.Name, "version": req.Tool.Version}, "runtime": []map[string]string{{"runtime": req.Runtime, "platform": req.Platform}}, "evidence_origin": origin}
	encode := func(v any) []byte {
		t.Helper()
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	write("context.json", encode(declaration), 0600)
	run := func(args ...string) []byte {
		t.Helper()
		c := exec.Command(binary, args...)
		c.Dir = dir
		c.Env = []string{"HOME=" + dir, "PATH=" + filepath.Join(dir, "tools")}
		b, err := c.CombinedOutput()
		if err != nil {
			t.Fatalf("Audit %s: %v %s", args[0], err, b)
		}
		return b
	}
	run("run", "--no-input", "--offline", "--target", "input", "--out", "before", "--comparison-context", "context.json")
	var capture struct {
		Observed struct {
			Time string `json:"assessed_at"`
		} `json:"observed"`
	}
	b, err := os.ReadFile(filepath.Join(dir, "before/raw/comparison-context.json"))
	if err != nil || json.Unmarshal(b, &capture) != nil {
		t.Fatal("invalid capture")
	}
	req.AssessmentTime = capture.Observed.Time
	lines := bytes.Split(bytes.TrimSpace(run("compare", "--before", "before", "--after", "before", "--format", "jsonl")), []byte("\n"))
	var header struct {
		ID string `json:"before_id"`
	}
	if err := json.Unmarshal(lines[0], &header); err != nil {
		t.Fatal(err)
	}
	req.BeforeID = header.ID
	var target map[string]string
	for _, line := range lines[1:] {
		var row struct {
			ID, Kind, Subject string
			Before            struct{ Units []struct{ ID string } }
			Advisory          struct {
				Key    string
				Before struct{ Band string }
			}
		}
		if err := json.Unmarshal(line, &row); err != nil {
			t.Fatal(err)
		}
		if row.Kind != "advisory" || len(row.Before.Units) != 1 {
			continue
		}

		target = map[string]string{"dir": ".", "ecosystem": "python", "unit": "record", "id": row.Before.Units[0].ID, "advisory": row.Advisory.Key}
		req.Targets = []Target{{row.ID, row.Subject, row.Advisory.Before.Band}}
		break
	}
	if target == nil {
		t.Fatal("missing Python advisory")
	}
	objective := encode(map[string]any{"schema": "zazzles.audit.comparison-objective/v1", "kind": "bounded", "scope": "all", "before_id": req.BeforeID, "projects": []map[string]any{{"dir": ".", "ecosystem": "python", "members": req.Members}}, "targets": []map[string]string{target}})
	req.ObjectiveSHA256 = digest(objective)
	write(req.Objective, objective, 0600)
	if err := req.validate(); err != nil {
		t.Fatalf("captured request: %v; target=%+v groups=%v", err, req.Targets, req.Groups)
	}
	write("request.json", encode(req), 0600)
	var packet bytes.Buffer
	code := Run(context.Background(), AuditClient{Binary: binary}, []string{"propose", "--request", filepath.Join(dir, "request.json"), "--out", filepath.Join(dir, "result")}, &packet)
	if code != 0 {
		t.Fatalf("real Python capture refused: %d %s", code, packet.String())
	}
}
