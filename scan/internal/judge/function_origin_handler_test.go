package judge

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// formRouteReport is a route known only by its form, with its handler, as the scanner saves
// it: the handler is the callable of the route's dispatch binding.
func formRouteReport(t *testing.T) *analysis.AnalysisReport {
	t.Helper()
	use := formRouteUse("unknown")
	e := *use.EntryFacts
	handler := analysis.Evidence{Kind: "invoked_callable", Text: "def process(path):\n    # only a fixed path comes here\n    os.system('gzip ' + path)",
		Span: analysis.Span{File: "app.py", StartLine: 5, EndLine: 7}}
	use.ID, use.InvocationContextID, use.EntryFacts = "use:1", "invocation:1", nil
	r := &analysis.AnalysisReport{Entries: []analysis.EntryPoint{e},
		DispatchBindings:   []analysis.DispatchBinding{{ID: "dispatch:1", EntryID: e.ID, CallableID: "callable:1", Mechanism: "decorator_registration", Resolution: "resolved"}},
		Callables:          []analysis.Callable{{ID: "callable:1", Language: "python", Definition: handler}},
		InvocationContexts: []analysis.InvocationContext{{ID: "invocation:1", EntryID: e.ID, DispatchBindingID: "dispatch:1"}},
		Uses:               []analysis.CandidateUse{use}}
	if err := r.BindUses(); err != nil {
		t.Fatal(err)
	}
	return r
}

// The question about a route known only by its form names its handler and shows its source;
// the registration is the line that hands it over, and a sentence says how the route was
// found (review 1 of pull request 309). The answer is saved with the fifth wording.
func TestFormRouteRecordsShowTheirHandler(t *testing.T) {
	c, err := New("gemini", "", "key")
	if err != nil {
		t.Fatal(err)
	}
	report := formRouteReport(t)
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
	if o.Function != "process" || o.At != "app.py:5" || !strings.Contains(o.Source, "os.system('gzip ' + path)") || strings.Contains(o.Source, "fixed path") {
		t.Errorf("function %q at %q, source %q", o.Function, o.At, o.Source)
	}
	if len(o.HandedOver) != 1 || o.HandedOver[0]["text"] != "pool.submit(process, '/data/in.csv')" || o.HandedOver[0]["at"] != "app.py:15" || !strings.Contains(o.Registered, "only by the form of the line in handed_over") {
		t.Errorf("handed over %q, registered %q", o.HandedOver, o.Registered)
	}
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
