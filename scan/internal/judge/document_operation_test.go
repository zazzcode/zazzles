package judge

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/pipeline"
)

func documentUse() analysis.CandidateUse {
	ev := func(kind, file, text string, line int) analysis.Evidence {
		return analysis.Evidence{Kind: kind, Text: text, Span: analysis.Span{File: file, StartLine: line, EndLine: line, StartByte: line * 100, EndByte: line*100 + len(text)}}
	}
	sink := ev("nosql_query_candidate", "app.js", "users.findOne({ name })", 9)
	return analysis.CandidateUse{
		Kind: "nosql_query_candidate", Sink: sink, APIModel: analysispacks.NoSQLContract(analysispacks.MongoDBDocumentContract),
		InputFacts:   &analysis.InputFacts{Framework: "nextjs-pages"},
		Dependencies: []analysis.Dependency{{Source: ev("input_source", "app.js", "req.body.name", 7)}},
		Context:      []analysis.Evidence{ev("handler", "app.js", "{ const name = req.body.name; return users.findOne({ name }) }", 6), ev("authorization_context", "lib.js", "if (!ok) return", 2)},
		Completeness: &analysis.Completeness{ClaimKind: "injection", Evidence: map[string][]analysis.Evidence{"sink_binding": {
			ev("sink_binding", "db.js", "import { MongoClient } from 'mongodb'", 1), ev("sink_binding", "db.js", "users = new MongoClient(u).db().collection('users')", 2), sink}}},
	}
}

// TestDocumentOperationRequest keeps the request of a database package operation
// small: its own task and two questions, and none of the general NoSQL text.
func TestDocumentOperationRequest(t *testing.T) {
	c, err := New("openai", "gpt-6-luna", "offline-no-key")
	if err != nil {
		t.Fatal(err)
	}
	use := documentUse()
	payload, err := c.payloadForm(use, true)
	if err != nil {
		t.Fatal(err)
	}
	var request struct {
		Input     string `json:"input"`
		Questions []struct {
			Name string `json:"name"`
		} `json:"questions"`
	}
	if err := json.Unmarshal(payload, &request); err != nil {
		t.Fatal(err)
	}
	if len(request.Questions) != 2 || request.Questions[0].Name != "operation" || request.Questions[1].Name != "request_control" {
		t.Fatalf("questions: %+v", request.Questions)
	}
	var input map[string]json.RawMessage
	if err := json.Unmarshal([]byte(request.Input), &input); err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{"task", "query_language", "entry", "call", "receiver_path", "request_values", "source"} {
		if len(input[field]) == 0 {
			t.Errorf("request has no %s", field)
		}
	}
	if len(input) != 7 {
		t.Errorf("request has %d fields, want 7", len(input))
	}
	for _, absent := range []string{"analysis_guidelines", "compact_wire", "authorization_context", "if (!ok) return"} {
		if strings.Contains(request.Input, absent) {
			t.Errorf("request contains %q", absent)
		}
	}
	if protocolVersion(use) != analysispacks.DocumentOperationProtocol {
		t.Errorf("protocol %q", protocolVersion(use))
	}
	// Another contract of the family keeps the family's own protocol.
	other := use
	other.APIModel = analysispacks.NoSQLContract("marsdb-collection-v1")
	if protocolVersion(other) == analysispacks.DocumentOperationProtocol || len(questionsFor(other)) == 2 {
		t.Error("the protocol is selected for a record of another contract")
	}
}

// TestDocumentOperationPolicy: a request control is a finding; protected needs a
// strong data_only answer and no reading limit left to the model.
func TestDocumentOperationPolicy(t *testing.T) {
	limit := []analysis.Gap{{Kind: "unsupported_callback"}}
	for _, tt := range []struct {
		name, operation, control string
		dataOnly                 float64
		judged, blockers         []analysis.Gap
		want, injection          string
	}{
		{"operator", "database_query", "operator", 0.1, nil, nil, "confirmed_vulnerability", "vulnerable"},
		{"operator with a reading limit", "database_query", "operator", 0.1, limit, nil, "confirmed_vulnerability", "vulnerable"},
		{"written fields of a stored document", "stores_document", "written_fields", 0.1, nil, nil, "confirmed_vulnerability", "vulnerable"},
		{"strong data only", "database_query", "data_only", 0.97, nil, nil, "protected_for_claim", "protected"},
		{"weak data only", "database_query", "data_only", 0.9, nil, nil, "needs_evidence", "unknown"},
		{"data only with a reading limit", "database_query", "data_only", 0.99, limit, nil, "needs_evidence", "unknown"},
		{"cannot tell", "database_query", "cannot_tell", 0, nil, nil, "needs_evidence", "unknown"},
		{"not a database operation", "not_database_operation", "operator", 0, nil, nil, "not_applicable", "not_applicable"},
		{"stored data", "stores_document", "data_only", 0.99, nil, nil, "not_applicable", "not_applicable"},
		{"entry not established", "database_query", "operator", 0, nil, []analysis.Gap{{Kind: "unresolved_wrapper"}}, "needs_evidence", "unknown"},
	} {
		use := documentUse()
		use.Completeness.Judged, use.Completeness.Blockers = tt.judged, tt.blockers
		a := analysis.Assessment{Status: "completed", Answers: map[string]string{"operation": tt.operation, "request_control": tt.control},
			AnswerDetails: map[string]analysis.AnswerDetail{"request_control": {Choice: tt.control, Probabilities: []analysis.ChoiceProbability{{Value: "data_only", Probability: tt.dataOnly}}}}}
		applyPolicy(use, &a)
		if a.FindingStatus != tt.want || a.Answers["injection_protection"] != tt.injection {
			t.Errorf("%s: %s, injection %s; want %s, %s", tt.name, a.FindingStatus, a.Answers["injection_protection"], tt.want, tt.injection)
		}
	}
}

// TestDocumentOperationRequestGemini builds the same two questions for the
// Gemini adapter, which names them in a map.
func TestDocumentOperationRequestGemini(t *testing.T) {
	c, err := New("gemini", "gemini-decision-1", "offline-no-key")
	if err != nil {
		t.Fatal(err)
	}
	payload, err := c.payloadForm(documentUse(), true)
	if err != nil {
		t.Fatal(err)
	}
	var request struct {
		Input     string `json:"input"`
		Questions map[string]struct {
			Criteria map[string]string `json:"criteria"`
		} `json:"questions"`
	}
	if err := json.Unmarshal(payload, &request); err != nil {
		t.Fatal(err)
	}
	if len(request.Questions) != 2 || len(request.Questions["operation"].Criteria) != 4 || len(request.Questions["request_control"].Criteria) != 7 {
		t.Fatalf("questions: %+v", request.Questions)
	}
	if !strings.Contains(request.Input, "query_language") || strings.Contains(request.Input, "analysis_guidelines") {
		t.Error("the Gemini request is not the document operation request")
	}
}

// TestDocumentOperationScannerFacts sends the scanner's operand facts as their
// own field with a cited line, adds one task sentence only when there are
// facts, and leaves the policy unchanged: a fact moves no outcome by itself.
func TestDocumentOperationScannerFacts(t *testing.T) {
	c, err := New("openai", "gpt-6-luna", "offline-no-key")
	if err != nil {
		t.Fatal(err)
	}
	plain := documentUse()
	base, err := c.payloadForm(plain, true)
	if err != nil {
		t.Fatal(err)
	}
	use := documentUse()
	fact := analysis.Evidence{Kind: analysis.DocumentOperandFacts, Text: "if (typeof name !== 'string') res.status(400);",
		ModelText: "`if (typeof name !== 'string') res.status(400);` (line 8) answers the request but neither returns nor throws",
		Span:      analysis.Span{File: "app.js", StartLine: 8, EndLine: 8}}
	use.Completeness.Evidence[analysis.DocumentOperandFacts] = []analysis.Evidence{fact}
	payload, err := c.payloadForm(use, true)
	if err != nil {
		t.Fatal(err)
	}
	var request, baseRequest struct {
		Input string `json:"input"`
	}
	if json.Unmarshal(payload, &request) != nil || json.Unmarshal(base, &baseRequest) != nil {
		t.Fatal("payload is not JSON")
	}
	var input struct {
		Task  string `json:"task"`
		Facts []struct {
			File string `json:"file"`
			Line int    `json:"line"`
			Text string `json:"text"`
		} `json:"scanner_facts"`
	}
	if err := json.Unmarshal([]byte(request.Input), &input); err != nil {
		t.Fatal(err)
	}
	if len(input.Facts) != 1 || input.Facts[0].File != "app.js" || input.Facts[0].Line != 8 || input.Facts[0].Text != fact.ModelText {
		t.Errorf("scanner_facts: %+v", input.Facts)
	}
	if !strings.HasSuffix(input.Task, documentFactsTask) {
		t.Error("the task does not introduce scanner_facts")
	}
	if strings.Contains(baseRequest.Input, "scanner_facts") || strings.Contains(baseRequest.Input, documentFactsTask) {
		t.Error("a record without facts changed its request")
	}
	if protocolVersion(use) != analysispacks.DocumentOperationProtocol {
		t.Errorf("protocol %q", protocolVersion(use))
	}
	for _, control := range []string{"operator", "data_only"} {
		with, without := use, documentUse()
		for i, u := range []analysis.CandidateUse{with, without} {
			a := analysis.Assessment{Status: "completed", Answers: map[string]string{"operation": "database_query", "request_control": control},
				AnswerDetails: map[string]analysis.AnswerDetail{"request_control": {Choice: control, Probabilities: []analysis.ChoiceProbability{{Value: "data_only", Probability: 0.97}}}}}
			applyPolicy(u, &a)
			want := map[string]string{"operator": "confirmed_vulnerability", "data_only": "protected_for_claim"}[control]
			if a.FindingStatus != want {
				t.Errorf("%s (facts %v): %s, want %s", control, i == 0, a.FindingStatus, want)
			}
		}
	}
}

// TestRequestIgnoresProtectionForms is AC-4: protection forms are reported
// only. A use with the field builds the same request bytes as without it, and
// attaching the field changes no Use ID.
func TestRequestIgnoresProtectionForms(t *testing.T) {
	c, err := New("openai", "gpt-6-luna", "offline-no-key")
	if err != nil {
		t.Fatal(err)
	}
	use := documentUse()
	use.ID, use.EntryID, use.InvocationContextID = "use:fixed", "entry", "context"
	before, err := c.payloadForm(use, true)
	if err != nil {
		t.Fatal(err)
	}
	report := &analysis.AnalysisReport{Entries: []analysis.EntryPoint{{ID: "entry", Kind: "http"}},
		DispatchBindings:   []analysis.DispatchBinding{{ID: "dispatch", EntryID: "entry", CallableID: "callable"}},
		Callables:          []analysis.Callable{{ID: "callable", Language: "javascript"}},
		InvocationContexts: []analysis.InvocationContext{{ID: "context", EntryID: "entry", DispatchBindingID: "dispatch"}},
		Uses:               []analysis.CandidateUse{use}}
	analysispacks.AttachProtectionForms(report, analysispacks.ProtectionProject{})
	with := report.Uses[0]
	if with.ProtectionForms == nil || len(with.ProtectionForms.Judged) != 1 || with.ID != use.ID {
		t.Fatalf("fixture did not get the field: %+v", with.ProtectionForms)
	}
	after, err := c.payloadForm(with, true)
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) || strings.Contains(string(after), "protection_forms") || strings.Contains(string(after), "mongodb-data-only") {
		t.Fatal("protection forms changed the request bytes")
	}
}

// TestRequestIgnoresProtectionFormsAnalyzed runs the same check over the uses
// the analyzer records for a synthetic app, a file read and an SQL text call
// among them, and over an SQL statement-text record.
func TestRequestIgnoresProtectionFormsAnalyzed(t *testing.T) {
	c, err := New("openai", "gpt-6-luna", "offline-no-key")
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	app := "const express = require('express');\nconst fs = require('fs');\nconst db = require('./db');\nconst app = express();\n" +
		"app.get('/file', (req, res) => { fs.readFile('/srv/files/' + req.query.name, () => res.end()); });\n" +
		"app.get('/item', (req, res) => { db.query('SELECT * FROM items WHERE id = ' + req.query.id).then(r => res.json(r)); });\n" +
		"app.get('/greet', (req, res) => { res.send(`<p>${req.query.name}</p>`); });\n"
	if err := os.WriteFile(filepath.Join(root, "app.js"), []byte(app), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "db.js"), []byte("module.exports = { query: (sql) => Promise.resolve([]) };\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	report, err := pipeline.Analyze(root, "")
	if err != nil {
		t.Fatal(err)
	}
	sql := sqlTextUse(false)
	sql.ID, sql.EntryID, sql.InvocationContextID = "use:sql-text", report.Uses[0].EntryID, report.Uses[0].InvocationContextID
	report.Uses = append(report.Uses, sql)
	type sent struct {
		id      string
		payload []byte
	}
	var before []sent
	var ids []string
	built := map[string]bool{}
	for _, u := range report.Uses {
		ids = append(ids, u.ID)
		payload, err := c.payloadForm(u, true)
		if err != nil {
			continue
		}
		before = append(before, sent{u.ID, payload})
		built[u.Kind] = true
	}
	analysispacks.AttachProtectionForms(report, analysispacks.ProtectionProject{})
	kinds := map[string]bool{}
	for i, u := range report.Uses {
		if u.ProtectionForms != nil {
			kinds[u.Kind] = true
		}
		if u.ID != ids[i] {
			t.Fatalf("Use ID changed at %d", i)
		}
	}
	for _, want := range []string{"path_traversal_candidate", "sql_query_candidate", "xss_candidate"} {
		if !kinds[want] || !built[want] {
			t.Fatalf("no %s use has protection forms: %v", want, kinds)
		}
	}
	for _, b := range before {
		for _, u := range report.Uses {
			if u.ID != b.id {
				continue
			}
			after, err := c.payloadForm(u, true)
			if err != nil || string(after) != string(b.payload) {
				t.Fatalf("%s (%s): protection forms changed the request bytes", u.ID, u.Kind)
			}
		}
	}
}
