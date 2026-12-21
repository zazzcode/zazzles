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

// documentJudgedScan scans one Express server with the real scanner and a
// local stub judge that gives the named answers, and returns the output
// directory and its findings.json.
func documentJudgedScan(t *testing.T, server string, want map[string]string) (string, map[string]any) {
	t.Helper()
	root, out := t.TempDir(), t.TempDir()
	for name, body := range map[string]string{
		"package.json": `{"dependencies":{"express":"4.18.0","mongodb":"6.0.0"}}`,
		"server.js":    server,
	} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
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
	return dir, report
}

// documentRecords returns the judged records of the MongoDB driver contract.
func documentRecords(report map[string]any) []map[string]any {
	var out []map[string]any
	for _, raw := range report["uses"].([]any) {
		u := raw.(map[string]any)
		model, _ := u["api_model"].(map[string]any)
		if u["kind"] == "nosql_query_candidate" && model != nil && model["id"] == "mongodb-document-query-v1" {
			out = append(out, u)
		}
	}
	return out
}

// TestDocumentProtocolAcrossReaders saves a judged MongoDB driver report
// through the real scanner path (a local stub judge answers every value data
// only, so the record is protected) and reads it with the agent reader. The
// scanner and agent packages cannot import each other's internal readers, so
// the two public CLIs meet here: a protocol or contract ID that only one side
// accepts fails this test.
func TestDocumentProtocolAcrossReaders(t *testing.T) {
	dir, report := documentJudgedScan(t, `const express = require("express");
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
`, map[string]string{"operation": "database_query", "request_control": "data_only"})
	var protocols []string
	for _, u := range documentRecords(report) {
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

// TestStoredDocumentContradictionIsTriage: when the model answers that a
// MongoDB insert only stores a document and also that the request adds an
// operator, the scanner saves Review, not Not applicable, and the agent reader
// turns the record into an item to investigate and a packet for it.
func TestStoredDocumentContradictionIsTriage(t *testing.T) {
	dir, report := documentJudgedScan(t, `const express = require("express");
const { MongoClient } = require("mongodb");
const items = new MongoClient("mongodb://x").db("d").collection("items");
const app = express();
app.use(express.json());
app.post("/add", async (req, res) => {
  const { name } = req.body;
  return res.json(await items.insertOne({ name }));
});
app.listen(3000);
`, map[string]string{"operation": "stores_document", "request_control": "operator"})
	records := documentRecords(report)
	if len(records) != 1 {
		t.Fatalf("judged document records: %d", len(records))
	}
	use := records[0]
	a := use["assessment"].(map[string]any)
	if a["status"] != "completed" || a["finding_status"] != "needs_evidence" || !strings.Contains(fmt.Sprint(a["reason"]), "do not fit together") {
		t.Fatalf("a stored document with an operator answer is not Review: %v", a)
	}
	var findingID string
	for _, raw := range report["findings"].([]any) {
		f := raw.(map[string]any)
		if f["use_id"] == use["id"] {
			findingID = fmt.Sprint(f["id"])
			if f["status"] != "needs_evidence" {
				t.Fatalf("finding status %v", f["status"])
			}
		}
	}
	if findingID == "" {
		t.Fatal("the Review record has no finding")
	}
	var workID string
	for _, raw := range runScanInspect(t, intakeRequest(dir), 0)["items"].([]any) {
		if item := raw.(map[string]any); item["finding_id"] == findingID {
			workID = fmt.Sprint(item["work_id"])
			if item["action"] != "investigate" {
				t.Fatalf("intake action %v, want investigate", item["action"])
			}
		}
	}
	if workID == "" {
		t.Fatal("the agent reader lists no item for the Review record")
	}
	packets := packetsByFinding(runScanPacket(t, packetRequest(intakeRequest(dir), "work_ids", workID), 0))
	p, ok := packets[findingID]
	if !ok || p["status"] != "needs_evidence" || p["action"] != "investigate" {
		t.Fatalf("packet %v", p)
	}
}
