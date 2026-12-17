package judge

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// formRouteReport is a route known only by its form, with its handler, as the scanner saves
// it: the handler is the callable of the route's dispatch binding.
func formRouteReport(t *testing.T, handler analysis.Callable) *analysis.AnalysisReport {
	t.Helper()
	use := formRouteUse("unknown")
	e := *use.EntryFacts
	use.ID, use.InvocationContextID, use.EntryFacts = "use:1", "invocation:1", nil
	handler.ID = "callable:1"
	r := &analysis.AnalysisReport{Entries: []analysis.EntryPoint{e},
		DispatchBindings:   []analysis.DispatchBinding{{ID: "dispatch:1", EntryID: e.ID, CallableID: handler.ID, Mechanism: "decorator_registration", Resolution: "resolved"}},
		Callables:          []analysis.Callable{handler},
		InvocationContexts: []analysis.InvocationContext{{ID: "invocation:1", EntryID: e.ID, DispatchBindingID: "dispatch:1"}},
		Uses:               []analysis.CandidateUse{use}}
	if err := r.BindUses(); err != nil {
		t.Fatal(err)
	}
	return r
}

// The question about a route known only by its form names its handler and shows its whole
// source, in each language; the registration is the line that hands it over, and a sentence
// says how the route was found (review 1 of pull request 309, and review 2 of pull request
// 315 for JavaScript and PHP). The answer is saved with the fifth wording.
func TestFormRouteRecordsShowTheirHandler(t *testing.T) {
	c, err := New("gemini", "", "key")
	if err != nil {
		t.Fatal(err)
	}
	at := func(file, text string) analysis.Evidence {
		return analysis.Evidence{Kind: "invoked_callable", Text: text, Span: analysis.Span{File: file, StartLine: 5, EndLine: 7}}
	}
	for _, tt := range []struct {
		language, name, definition, want, source string
	}{
		{"python", "", "def process(path):\n    # only a fixed path comes here\n    os.system('gzip ' + path)", "process", "os.system('gzip ' + path)"},
		{"python", "Jobs.get", "def get(self, path):\n    os.system('gzip ' + path)", "Jobs.get", "def get(self, path):"},
		{"javascript", "ctrl.show", "show(ctx) { exec('cat ' + ctx.query.f); }", "ctrl.show", "show(ctx) { exec("},
		{"javascript", "", "async function declared(ctx) { exec('host ' + ctx.query.h); }", "declared", "async function declared(ctx)"},
		{"javascript", "", "async (ctx) => { exec('ping ' + ctx.query.h); }", noHandlerName, "async (ctx) =>"},
		{"php", "PingCtl::show", "public function show($request, $response) {\n    system('ping ' . $request->getQueryParams()['h']);\n}", "PingCtl::show", "public function show("},
		{"php", "", "function ($request, $response) {\n    system('ping ' . $request->getQueryParams()['h']);\n}", noHandlerName, "function ($request, $response)"},
	} {
		file := map[string]string{"python": "app.py", "javascript": "app.js", "php": "index.php"}[tt.language]
		report := formRouteReport(t, analysis.Callable{Name: tt.name, Language: tt.language, Definition: at(file, tt.definition)})
		use := report.Uses[0]
		p, err := c.payload(use)
		if err != nil {
			t.Fatal(err)
		}
		var body map[string]any
		if err := json.Unmarshal(p, &body); err != nil {
			t.Fatal(err)
		}
		text, _ := body["input"].(string)
		var input struct {
			Origin struct {
				Function   string              `json:"function"`
				At         string              `json:"at"`
				Source     string              `json:"source"`
				Registered string              `json:"registered_by_form"`
				HandedOver []map[string]string `json:"handed_over"`
			} `json:"function_origin"`
		}
		if err := json.Unmarshal([]byte(text), &input); err != nil {
			t.Fatal(err)
		}
		o := input.Origin
		if o.Function != tt.want || o.At != file+":5" || !strings.Contains(o.Source, tt.source) || strings.Contains(o.Source, "fixed path") {
			t.Errorf("%s %q: function %q at %q, source %q", tt.language, tt.definition, o.Function, o.At, o.Source)
		}
		if len(o.HandedOver) != 1 || o.HandedOver[0]["text"] != "pool.submit(process, '/data/in.csv')" || o.HandedOver[0]["at"] != "app.py:15" || !strings.Contains(o.Registered, "only by the form of the line in handed_over") {
			t.Errorf("%s: handed over %q, registered %q", tt.language, o.HandedOver, o.Registered)
		}
	}
	report := formRouteReport(t, analysis.Callable{Language: "python", Definition: at("app.py", "def process(path):\n    os.system('gzip ' + path)")})
	use := report.Uses[0]
	r := c.originResolution(use, nil, map[string]string{originQuestion: "outside"}, "m")
	if len(r) != 1 || r[0].QuestionVersion != "function-origin-v4" || r[0].Blocker == nil || r[0].Blocker.Kind != "framework_unknown" {
		t.Errorf("resolution %+v", r)
	}
	// A function entry has no such sentence.
	fn := analysis.NewFunctionEntry("entry:f", "app", "process", report.Callables[0].Definition, nil, nil)
	use.EntryFacts, use.EntryKind = &fn, fn.Kind
	if facts := originFacts(use, functionEntry(use)); facts["registered_by_form"] != nil {
		t.Errorf("a function entry: %v", facts["registered_by_form"])
	}
}

// A handler that two routes known only by their form register, as app.get('/a', show) and
// app.post('/b', show) do, has two records with the same values. When the answer for one
// says that they come from outside, the other is not closed either: one value has one
// origin, whatever entry its record has (review 2 of pull request 315).
func TestFormRouteRecordsOfOneHandlerAgree(t *testing.T) {
	route := func(id, path, answer string) analysis.CandidateUse {
		u := formRouteUse("unknown")
		e := *u.EntryFacts
		e.ID, e.Name, e.HTTP = "entry:"+id, "GET "+path, &analysis.HTTPEntryMetadata{Framework: "unknown", Method: "GET", Path: path}
		u.ID, u.Kind, u.EntryID, u.EntryFacts = id, "command_execution_candidate", e.ID, &e
		u.Assessment = analysis.Assessment{Status: "completed", FindingStatus: "confirmed_vulnerability", Reason: "The command is built from the value.",
			Resolutions: []analysis.Resolution{{Question: originQuestion, Answer: answer}}}
		applyFunctionOrigin(u, &u.Assessment)
		return u
	}
	uses := []analysis.CandidateUse{route("a", "/a", "project_code_only"), route("b", "/b", "outside")}
	if uses[0].Assessment.FindingStatus != "not_applicable" {
		t.Fatalf("the first route is not closed: %+v", uses[0].Assessment)
	}
	reopenFunctionRecords(uses)
	for i, want := range []string{"needs_evidence", "confirmed_vulnerability"} {
		if got := uses[i].Assessment.FindingStatus; got != want {
			t.Errorf("record %s: %s, want %s", uses[i].ID, got, want)
		}
	}
}
