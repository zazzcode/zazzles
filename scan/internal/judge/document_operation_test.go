package judge

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/langjs"
	"github.com/zazzcode/zazzles/scan/internal/parse"
	"github.com/zazzcode/zazzles/scan/internal/pipeline"
	"github.com/zazzcode/zazzles/scan/internal/walk"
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

// operandPositionApp is a synthetic Express application: one route per
// document-operation shape of the operand position tests, and one route for
// each projected family.
func operandPositionApp(t *testing.T) string {
	t.Helper()
	bodies := []string{
		"c.find({ k: req.body.k })",
		"const { k } = req.body; c.find({ k })",
		"c.find({ k: { $eq: req.body.k } })",
		"c.find(req.body)",
		"const q = req.body; c.find(q)",
		"const f = { k: req.body.k }; c.find(f)",
		"c.find({ [req.query.f]: 1 })",
		`const w = req.body.w; c.find({ $where: "this.a == '" + w + "'" })`,
		"c.find({ k: { $regex: req.query.q } })",
		"const q = req.query.q; c.find({ k: new RegExp(q) })",
		"c.aggregate([{ $match: { $expr: { $eq: ['$k', req.body.k] } } }])",
		"c.aggregate([{ $match: { $expr: { $eq: ['$k', { $literal: req.body.k }] } } }])",
		"const u = req.body; c.updateOne({ _id: 1 }, { $set: u })",
		"c.insertOne(req.body)",
		"c.distinct(req.query.f)",
		"const v = req.body.v; c.updateOne({ _id: v }, { $set: { owner: v } })",
	}
	var b strings.Builder
	b.WriteString("import express from 'express'\nimport { MongoClient } from 'mongodb'\nimport { exec } from 'child_process'\nimport fs from 'fs'\n" +
		"const db = new MongoClient('mongodb://x').db('d')\nconst app = express()\napp.use(express.json())\n")
	for i, body := range bodies {
		fmt.Fprintf(&b, "app.post('/d%d', async (req, res) => {\n  const c = db.collection('items')\n  %s\n  res.json({})\n})\n", i, body)
	}
	b.WriteString("app.get('/page', (req, res) => { res.send('<p>' + req.query.q + '</p>') })\n" +
		"app.get('/cmd', (req, res) => { exec('ping ' + req.query.h); res.json({}) })\n" +
		"app.get('/file', (req, res) => { res.json(fs.readFileSync(req.query.p)) })\n" +
		"app.listen(3000)\n")
	root := t.TempDir()
	for name, text := range map[string]string{"package.json": `{"type":"module","dependencies":{"express":"5.1.0","mongodb":"7.0.0"}}`, "app.js": b.String()} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// TestRequestIgnoresOperandPositions: operand positions are reported only.
// Request bytes and Use IDs equal those of the same records without them.
func TestRequestIgnoresOperandPositions(t *testing.T) {
	root := operandPositionApp(t)
	report, err := pipeline.Analyze(root, "")
	if err != nil {
		t.Fatal(err)
	}
	analysis.ProjectOperandPositions(report)
	if err := analysis.ValidateOperandPositions(report); err != nil {
		t.Fatal(err)
	}
	c, err := New("openai", "gpt-6-luna", "offline-no-key")
	if err != nil {
		t.Fatal(err)
	}
	located, families := 0, map[string]int{}
	for _, u := range report.Uses {
		if len(u.OperandPositions) == 0 {
			continue
		}
		located++
		families[u.Kind]++
		bare := u
		bare.OperandPositions = nil
		for _, compact := range []bool{true, false} {
			with, err := c.payloadForm(u, compact)
			if err != nil {
				t.Fatal(err)
			}
			without, err := c.payloadForm(bare, compact)
			if err != nil {
				t.Fatal(err)
			}
			if string(with) != string(without) {
				t.Errorf("%s %s: request bytes depend on operand positions", u.Kind, u.Sink.Text)
			}
		}
	}
	if families["nosql_query_candidate"] != 16 {
		t.Errorf("document operations with positions: %d, want one per route", families["nosql_query_candidate"])
	}
	for _, kind := range []string{"xss_candidate", "command_execution_candidate", "path_traversal_candidate"} {
		if families[kind] == 0 {
			t.Errorf("no %s record carries operand positions; records with positions: %d", kind, located)
		}
	}
	// Use IDs are assigned after the walk. Two independent analyses, one with
	// the positions removed before assembly, give the same IDs.
	ids := func(clear bool) []string {
		files, err := walk.Walk(root, walk.Options{})
		if err != nil {
			t.Fatal(err)
		}
		js, err := langjs.Run(parse.Inventory{Root: root, Files: files.Files}, "", nil, parse.Options{})
		if err != nil {
			t.Fatal(err)
		}
		positions := 0
		for i := range js.Uses {
			positions += len(js.Uses[i].OperandPositions)
			if clear {
				js.Uses[i].OperandPositions = nil
			}
		}
		if positions == 0 {
			t.Fatal("the walk recorded no positions before assembly")
		}
		out, err := parse.Assemble("", js, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		var list []string
		for _, u := range out.Uses {
			list = append(list, u.ID)
		}
		return list
	}
	if with, without := ids(false), ids(true); strings.Join(with, ",") != strings.Join(without, ",") {
		t.Error("Use IDs depend on operand positions")
	}
}
