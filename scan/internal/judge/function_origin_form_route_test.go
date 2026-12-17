package judge

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// formRouteUse is a record of a route that is known only by the form of its registration:
// a path beside a function, which also hands a function to a pool of threads.
func formRouteUse(framework string) analysis.CandidateUse {
	at := func(line int, text string) analysis.Evidence {
		return analysis.Evidence{Kind: "source", Text: text, Span: analysis.Span{File: "app.py", StartLine: line, EndLine: line}}
	}
	registration := at(15, "pool.submit(process, '/data/in.csv')")
	registration.Kind = "entry_registration"
	e := analysis.EntryPoint{ID: "entry:r", Kind: "http", Name: "ALL /data/in.csv", Location: registration,
		HTTP: &analysis.HTTPEntryMetadata{Framework: framework, Method: "ALL", Path: "/data/in.csv"},
		Gaps: []analysis.Gap{{Kind: "framework_unknown", Detail: "the route is known by its shape only", At: registration.Span}}}
	return analysis.CandidateUse{EntryID: e.ID, EntryKind: e.Kind, EntryFacts: &e,
		Sink: at(7, "os.system('gzip ' + path)"), Dependencies: []analysis.Dependency{{Source: at(6, "path")}}}
}

// A record of a route that is known only by its form gets the question about who can set
// its values, with the registration as the line that hands the function over. A route of a
// framework that a reader knows does not.
func TestFormRouteRecordsGetTheOriginQuestion(t *testing.T) {
	for provider, model := range map[string]string{"openai": "gpt-6-luna", "gemini": "", "jev": "jev-1.14.0"} {
		c, err := New(provider, model, "key")
		if err != nil {
			t.Fatal(err)
		}
		known, err := c.payload(formRouteUse("flask"))
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(known), "function_origin") {
			t.Errorf("%s: a route of a known framework gets the question", provider)
		}
		p, err := c.payload(formRouteUse("unknown"))
		if err != nil {
			t.Fatal(err)
		}
		var body map[string]any
		if err := json.Unmarshal(p, &body); err != nil {
			t.Fatal(err)
		}
		text, _ := body["input"].(string)
		if provider == "jev" {
			text, _ = body["state"].(string)
		}
		var input struct {
			Origin struct {
				Function   string              `json:"function"`
				HandedOver []map[string]string `json:"handed_over"`
				Values     []map[string]string `json:"values"`
			} `json:"function_origin"`
		}
		if err := json.Unmarshal([]byte(text), &input); err != nil {
			t.Fatalf("%s: %v", provider, err)
		}
		o := input.Origin
		if o.Function != "ALL /data/in.csv" || len(o.HandedOver) != 1 || o.HandedOver[0]["text"] != "pool.submit(process, '/data/in.csv')" || len(o.Values) != 1 {
			t.Errorf("%s: facts %+v", provider, o)
		}
		if asked, _ := json.Marshal(body["questions"]); !strings.Contains(string(asked), originQuestion) {
			t.Errorf("%s: no question", provider)
		}
	}
}

// The status table holds for such a record too; its limit is framework_unknown. An answer
// that would close it does not count as long as the record shows the registration only
// (TestFormRouteRecordsDoNotCloseWithoutEveryUse).
func TestFormRouteRecordsFollowTheOriginTable(t *testing.T) {
	use := formRouteUse("unknown")
	use.Kind = "command_execution_candidate"
	open := analysis.Assessment{FindingStatus: "confirmed_vulnerability", Resolutions: []analysis.Resolution{{Question: originQuestion, Answer: "cannot_tell"}}}
	applyFunctionOrigin(use, &open)
	if open.FindingStatus != "needs_evidence" || !slices.ContainsFunc(open.BlockingGaps, func(g analysis.Gap) bool { return g.Kind == "framework_unknown" }) ||
		slices.ContainsFunc(open.BlockingGaps, func(g analysis.Gap) bool { return g.Kind == analysis.FunctionOriginGap }) {
		t.Errorf("open answer: %+v", open)
	}
	known := analysis.Assessment{FindingStatus: "confirmed_vulnerability", Resolutions: []analysis.Resolution{{Question: originQuestion, Answer: "operator"}}}
	other := formRouteUse("flask")
	other.Kind = use.Kind
	if applyFunctionOrigin(other, &known); known.FindingStatus != "confirmed_vulnerability" {
		t.Error("an answer changed a record of a known framework")
	}
}

// The record of a route known only by its form shows its registration, not the other uses
// of its handler: pool.submit(process, '/data/in.csv') beside channel.basic_consume('jobs',
// process). So an answer that nobody outside sets the values does not close it: it counts as
// cannot_tell, and the record stays in Review (issue 328). outside keeps its effect, and a
// function entry that shows every call can still be closed.
func TestFormRouteRecordsDoNotCloseWithoutEveryUse(t *testing.T) {
	c, err := New("gemini", "", "key")
	if err != nil {
		t.Fatal(err)
	}
	use := formRouteUse("unknown")
	use.Kind = "command_execution_candidate"
	for answer, want := range map[string]string{"project_code_only": "cannot_tell", "operator": "cannot_tell", "outside": "outside", "cannot_tell": "cannot_tell"} {
		r := c.originResolution(use, nil, map[string]string{originQuestion: answer}, "m")
		if len(r) != 1 || r[0].Answer != want || (answer != want) != strings.Contains(r[0].Rejection, "the other uses of this function were not read") {
			t.Fatalf("%s: %+v, want %s", answer, r, want)
		}
		a := analysis.Assessment{FindingStatus: "confirmed_vulnerability", Reason: "The command is built from the value.", Resolutions: r}
		applyFunctionOrigin(use, &a)
		if wantStatus := map[string]string{"outside": "confirmed_vulnerability"}[want]; wantStatus == "" && a.FindingStatus != "needs_evidence" ||
			wantStatus != "" && a.FindingStatus != wantStatus || strings.HasPrefix(a.Reason, analysis.NotFromOutside) {
			t.Errorf("%s: %+v", answer, a)
		}
	}
	function := functionUse()
	if r := c.originResolution(function, nil, map[string]string{originQuestion: "project_code_only"}, "m"); len(r) != 1 || r[0].Answer != "project_code_only" || r[0].Rejection != "" {
		t.Errorf("a function entry that shows every call: %+v", r)
	}
}

// A use that was not read can only make the answer outside, and every answer keeps the
// status of a weakness that needs no value from outside, or of a record that showed no
// value. There a closing answer is saved as given and the status stays; cannot_tell still
// gives Review. The same holds for a function entry with calls left out (issue 328).
func TestUnreadUsesStopOnlyAClose(t *testing.T) {
	c, err := New("gemini", "", "key")
	if err != nil {
		t.Fatal(err)
	}
	route := formRouteUse("unknown")
	calls := make([]analysis.Evidence, 9)
	for i := range calls {
		calls[i] = analysis.Evidence{Text: "resize('a')", Span: analysis.Span{File: "app.js", StartLine: i + 1}}
	}
	function := functionUse()
	e := analysis.NewFunctionEntry("entry:1", "app", "resize", function.EntryFacts.Location, nil, calls)
	function.EntryFacts, function.EntryKind = &e, e.Kind
	for name, base := range map[string]analysis.CandidateUse{"form route": route, "calls left out": function} {
		for kind, values := range map[string]bool{"log_sink_candidate": true, analysis.PasswordHashKind: true, "command_execution_candidate": false} {
			use := base
			use.Kind = kind
			if !values {
				use.Dependencies = nil
			}
			for answer, wantStatus := range map[string]string{"operator": "confirmed_vulnerability", "project_code_only": "confirmed_vulnerability", "outside": "confirmed_vulnerability", "cannot_tell": "needs_evidence"} {
				r := c.originResolution(use, nil, map[string]string{originQuestion: answer}, "m")
				if len(r) != 1 || r[0].Answer != answer || r[0].Rejection != "" {
					t.Fatalf("%s, %s, %s: %+v", name, kind, answer, r)
				}
				a := analysis.Assessment{FindingStatus: "confirmed_vulnerability", Reason: "The family's reason.", Resolutions: r}
				if applyFunctionOrigin(use, &a); a.FindingStatus != wantStatus {
					t.Errorf("%s, %s, %s: %+v", name, kind, answer, a)
				}
			}
		}
	}
}
