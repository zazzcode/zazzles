//go:build cgo

package cli_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	scancli "github.com/zazzcode/zazzles/scan/cli"
)

// documentJudgeTransport sends judge requests for the provider host to a local
// stub server; any other host is an error.
type documentJudgeTransport struct {
	target *url.URL
	next   http.RoundTripper
	t      *testing.T
}

func (s documentJudgeTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.URL.Host != "api.openai.com" {
		s.t.Errorf("unexpected request host %s", r.URL.Host)
		return nil, fmt.Errorf("unexpected host")
	}
	clone := r.Clone(r.Context())
	u := *r.URL
	u.Scheme, u.Host = s.target.Scheme, s.target.Host
	clone.URL = &u
	return s.next.RoundTrip(clone)
}

// TestDocumentProtocolAcrossReaders saves a judged MongoDB driver report
// through the real scanner path (a local stub judge answers every value data
// only, so the record is protected) and reads it with the agent reader. The
// scanner and agent packages cannot import each other's internal readers, so
// the two public CLIs meet here: a protocol or contract ID that only one side
// accepts fails this test.
func TestDocumentProtocolAcrossReaders(t *testing.T) {
	root, out := t.TempDir(), t.TempDir()
	for name, body := range map[string]string{
		"package.json": `{"dependencies":{"express":"4.18.0","mongodb":"6.0.0"}}`,
		"server.js": `const express = require("express");
const { MongoClient } = require("mongodb");
const items = new MongoClient("mongodb://x").db("d").collection("items");
const app = express();
app.use(express.json());
app.post("/find", async (req, res) => {
  const { name } = req.body;
  if (typeof name !== "string") return res.status(400).end();
  return res.json(await items.findOne({ name }));
});
app.listen(3000);
`,
	} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	var protocols []string
	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		raw, _ := io.ReadAll(req.Body)
		var p struct {
			Questions []struct {
				Name    string                   `json:"name"`
				Choices []struct{ Value string } `json:"choices"`
			} `json:"questions"`
		}
		if err := json.Unmarshal(raw, &p); err != nil {
			t.Error(err)
		}
		want := map[string]string{"operation": "database_query", "request_control": "data_only"}
		var answers []map[string]any
		for _, q := range p.Questions {
			choice, ok := want[q.Name]
			if !ok && len(q.Choices) > 0 {
				choice = q.Choices[0].Value
			}
			answers = append(answers, map[string]any{"type": "choice", "name": q.Name, "choice": choice,
				"probabilities": []map[string]any{{"value": choice, "probability": 1}}})
		}
		json.NewEncoder(w).Encode(map[string]any{"model": "fixture-model", "answers": answers})
	}))
	defer stub.Close()
	target, _ := url.Parse(stub.URL)
	previous := http.DefaultTransport
	http.DefaultTransport = documentJudgeTransport{target, previous, t}
	defer func() { http.DefaultTransport = previous }()
	t.Setenv("OPENAI_API_KEY", "offline-key")
	t.Setenv("SCAN_FINDINGS_DIR", "")
	t.Setenv("JUDGE_DECISION_MODEL", "")

	var log bytes.Buffer
	if code := scancli.Run([]string{"--analyze", "--run-manifest", "--output-dir", out, "--judge", "openai", "--judge-model", "fixture-model", root}, &log, &log); code != 0 {
		t.Fatalf("scan exit %d: %s", code, log.String())
	}
	files, err := filepath.Glob(filepath.Join(out, "*", "*", "findings.json"))
	if err != nil || len(files) != 1 {
		t.Fatal(err, files)
	}
	dir := filepath.Dir(files[0])
	_, report := savedScanObject(t, dir, "findings.json")
	for _, raw := range report["uses"].([]any) {
		u := raw.(map[string]any)
		model, _ := u["api_model"].(map[string]any)
		if u["kind"] != "nosql_query_candidate" || model == nil || model["id"] != "mongodb-document-query-v1" {
			continue
		}
		a := u["assessment"].(map[string]any)
		protocols = append(protocols, fmt.Sprint(a["question_version"]))
		if a["status"] != "completed" || a["finding_status"] != "protected_for_claim" {
			t.Fatalf("the stub's data-only answers did not protect the record: %v", a)
		}
	}
	if len(protocols) != 1 || !strings.HasPrefix(protocols[0], "document-operation-v") {
		t.Fatalf("judged document records: %v", protocols)
	}
	// The agent reader accepts the scanner's protected document record.
	result := runScanInspect(t, intakeRequest(dir), 0)
	if result["binding"] != "inspection" {
		t.Fatal("inspection became bound")
	}
	// A protocol the agent reader does not know is rejected, so the check above
	// is not vacuous.
	_, m := savedScanObject(t, dir, "scan-run.json")
	for _, raw := range report["uses"].([]any) {
		if a, _ := raw.(map[string]any)["assessment"].(map[string]any); a != nil && slices.Contains(protocols, fmt.Sprint(a["question_version"])) {
			a["question_version"] = "document-operation-v999"
		}
	}
	runScanInspect(t, intakeRequest(writeScanPair(t, scanJSON(t, report), m)), 1)
}
