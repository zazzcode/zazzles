//go:build cgo

package cli_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	scancli "github.com/zazzcode/zazzles/scan/cli"
)

// limitedRunTransport answers every judge question with its first choice, so
// no request leaves the test.
type limitedRunTransport struct{ calls *int }

func (l limitedRunTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	*l.calls++
	var body struct {
		Questions []struct {
			Name    string
			Choices []struct{ Value string }
		}
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		return nil, err
	}
	answers := []map[string]string{}
	for _, q := range body.Questions {
		answers = append(answers, map[string]string{"type": "choice", "name": q.Name, "choice": q.Choices[0].Value})
	}
	raw, _ := json.Marshal(map[string]any{"model": "fixture-model", "answers": answers, "usage": map[string]int{"input_tokens": 10}})
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(bytes.NewReader(raw)), Header: http.Header{"Content-Type": []string{"application/json"}}, Request: r}, nil
}

// The Agent reader accepts real scanner output of a limited test run: the
// limit is recorded in existing fields only.
func TestLimitedScanRunInspects(t *testing.T) {
	for _, key := range []string{"SCAN_OPENAI_MODEL", "SCAN_FINDINGS_DIR", "JUDGE_RPM", "JUDGE_TPM", "JUDGE_CONCURRENCY", "JUDGE_SKIP_FAMILY", "JUDGE_ONLY_FAMILY", "JUDGE_LIMIT"} {
		t.Setenv(key, "")
	}
	t.Setenv("JUDGE_DECISION_MODEL", "fixture-model")
	t.Setenv("OPENAI_API_KEY", "synthetic-noncredential")
	calls := 0
	previous := http.DefaultTransport
	http.DefaultTransport = limitedRunTransport{&calls}
	t.Cleanup(func() { http.DefaultTransport = previous })
	root, out := t.TempDir(), t.TempDir()
	source := `import express from 'express';import fs from 'node:fs';const app=express();` +
		`app.get('/one',(req,res)=>{fs.readFileSync(req.query.a);});` +
		`app.get('/two',(req,res)=>{fs.readFileSync(req.query.b);});`
	if err := os.WriteFile(filepath.Join(root, "app.js"), []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	var log bytes.Buffer
	args := []string{"--analyze", "--run-manifest", "--judge", "openai", "--judge-concurrency", "1", "--judge-limit", "1", "--output-dir", out, root}
	if scancli.Run(args, &log, &log) != 0 || calls != 1 || !strings.Contains(log.String(), "limited test run") {
		t.Fatalf("calls=%d log=%s", calls, log.String())
	}
	files, err := filepath.Glob(filepath.Join(out, "*", "*", "findings.json"))
	if err != nil || len(files) != 1 {
		t.Fatal(err, files)
	}
	dir := filepath.Dir(files[0])
	_, manifest := savedScanObject(t, dir, "scan-run.json")
	judgment := manifest["judgment"].(map[string]any)
	if judgment["caps"].(map[string]any)["use_limit"] != float64(1) || !strings.Contains(scanJSONText(t, judgment["uses"]), `"request_cap"`) {
		t.Fatal("the limited run is not recorded in the run manifest")
	}
	_, report := savedScanObject(t, dir, "findings.json")
	if !strings.Contains(scanJSONText(t, report["limitations"]), "Limited test run:") {
		t.Fatal("the saved report does not say it is a limited test run")
	}
	runScanInspect(t, map[string]any{"schema": "zazzles.agent.scan-intake/v1", "mode": "inspect", "bundle_dir": dir}, 0)
}

func scanJSONText(t *testing.T, v any) string {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}
