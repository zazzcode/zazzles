package judge

import (
	"context"
	"encoding/json"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/lang"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// pageCallRecord is a record as the reader of any language makes it for a call that names one
// page of the project and gets request values.
func pageCallRecord(code, page string) analysis.CandidateUse {
	at := analysis.Span{File: code, StartLine: 9, EndLine: 9}
	u := analysis.CandidateUse{Kind: "xss_candidate", Sink: analysis.Evidence{Kind: analysis.TemplateRender, Text: "show('p', q)", Span: at},
		XSS:          &analysis.XSSFacts{Type: "reflected", OriginResolved: true, OutputContext: "unknown", Protection: "unknown", ProtectionReason: "The page was not read.", ContentType: "unknown"},
		Dependencies: []analysis.Dependency{{Source: analysis.Evidence{Kind: "input_source", Text: "q", Span: analysis.Span{File: code, StartLine: 8, EndLine: 8}}}},
		APIModel:     analysispacks.XSSContract(analysispacks.PageCallContract, ""),
		Gaps:         []analysis.Gap{analysis.OperationFromNameGap("show", at)},
		Context: []analysis.Evidence{{Kind: "render_binding", Text: "show('p', q)", Span: at},
			{Kind: analysis.TemplateSource, Text: "<p>${q}</p>", Span: analysis.Span{File: page, StartLine: 1, EndLine: 1}}}}
	r := analysis.AnalysisReport{Uses: []analysis.CandidateUse{u}}
	parse.AssembleXSSClaims(&r)
	analysispacks.Attach(&r.Uses[0])
	return r.Uses[0]
}

// TestPageCallIsAskedBothQuestions: the request of a page call asks whether the call renders
// the page and what the page does with the value. The records of Java and Go are made by hand:
// they have the gate, both questions and the policy of today. A whole request comes when the
// language is listed in the XSS family (analysispacks/families.go) with its guidance, which every
// record of a new language needs and not only this one.
func TestPageCallIsAskedBothQuestions(t *testing.T) {
	c, err := New("gemini", "", "key")
	if err != nil {
		t.Fatal(err)
	}
	for code, page := range map[string]string{"a.js": "v/p.eta", "a.ts": "v/p.mst", "a.py": "v/p.pt", "a.php": "v/p.tpl", "A.java": "v/p.jsp", "a.go": "v/p.tmpl"} {
		u := pageCallRecord(code, page)
		if _, held := resolutionGate(u); held || !asksRenderOutput(u) || !analysispacks.NamedOperation(u.APIModel.ID) {
			t.Fatalf("%s: held back or not asked", code)
		}
		answered := analysis.Assessment{Status: "completed", QuestionVersion: xssQuestionVersion, Answers: maps.Clone(unsafePage), Resolutions: []analysis.Resolution{
			{Question: renderQuestion, Answer: analysispacks.OutputWrittenRaw}, {Question: namedQuestion, Answer: "renders_page"}}}
		if applyPolicy(u, &answered); answered.FindingStatus != "confirmed_vulnerability" {
			t.Errorf("%s: %s (%s)", code, answered.FindingStatus, answered.Reason)
		}
		if l, _ := lang.Detect(code); l == lang.Java || l == lang.Go {
			continue
		}
		payload, err := c.payload(u)
		if err != nil {
			t.Fatalf("%s: %v", code, err)
		}
		text := strings.ReplaceAll(string(payload), `\"`, `"`)
		for _, want := range []string{namedQuestion, renderQuestion, "renders_page", analysispacks.NotThisOperation, page + ":1-1"} {
			if !strings.Contains(text, want) {
				t.Errorf("%s: the request does not have %s", code, want)
			}
		}
	}
}

// TestPageCallOutcomes: only a call that renders the page, with an unsafe output, is Confirmed.
// Nothing is Protected.
func TestPageCallOutcomes(t *testing.T) {
	high, low := 0.99, 0.50
	safe := map[string]string{"xss_exposure": "protected", "xss_all_paths_protected": "yes", "encoding_adequacy": "adequate", "sanitizer_effectiveness": "effective"}
	for _, tt := range []struct {
		name, named, output string
		p                   *float64
		change              map[string]string
		want                string
	}{
		{"renders, raw", "renders_page", analysispacks.OutputWrittenRaw, nil, nil, "confirmed_vulnerability"},
		{"renders, safe", "renders_page", analysispacks.OutputMadeSafe, nil, safe, "needs_evidence"},
		{"renders, cannot tell", "renders_page", analysispacks.OutputUnknown, nil, nil, "needs_evidence"},
		{"not a render, sure", analysispacks.NotThisOperation, analysispacks.OutputWrittenRaw, &high, nil, "not_applicable"},
		{"not a render, weak", analysispacks.NotThisOperation, analysispacks.OutputWrittenRaw, &low, nil, "needs_evidence"},
		{"unknown, raw", analysispacks.OperationUnknown, analysispacks.OutputWrittenRaw, nil, nil, "needs_evidence"},
		{"no answer, raw", "", analysispacks.OutputWrittenRaw, nil, nil, "needs_evidence"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			u := pageCallRecord("a.py", "v/p.pt")
			a := analysis.Assessment{Status: "completed", QuestionVersion: xssQuestionVersion, Answers: map[string]string{}}
			for k, v := range unsafePage {
				a.Answers[k] = v
			}
			for k, v := range tt.change {
				a.Answers[k] = v
			}
			a.Resolutions = []analysis.Resolution{{Question: renderQuestion, Answer: tt.output}}
			if tt.named != "" {
				r := analysis.Resolution{Question: namedQuestion, Answer: tt.named, Probability: tt.p}
				if tt.named == analysispacks.NotThisOperation && (tt.p == nil || *tt.p < documentProtectedFloor) {
					r.Rejection = "too weak"
				}
				a.Resolutions = append(a.Resolutions, r)
			}
			applyPolicy(u, &a)
			if a.FindingStatus != tt.want {
				t.Fatalf("%s (%s)", a.FindingStatus, a.Reason)
			}
		})
	}
}

// TestPageCallOfAnUnknownContentType: a page call says itself that its content type is unknown,
// and the question about the operation settles it. Another record of that kind stays held back.
func TestPageCallOfAnUnknownContentType(t *testing.T) {
	other := pageCallRecord("a.go", "v/p.tmpl")
	other.APIModel = analysispacks.XSSContract("html-output-v1", "any")
	other.Context = append(slices.Clone(other.Context), analysis.Evidence{Kind: parse.PageCallKind, Text: "show('p', q)"}) // the code sets a type that is not read
	if asksRenderOutput(other) || !asksRenderOutput(pageCallRecord("a.go", "v/p.tmpl")) {
		t.Error("the content type decides for the wrong record")
	}
}

// TestPageCallShowsTheCodeThatNamesThePage: an earlier call, a decorator or an attribute can hold
// the name. The question shows it, and a record without it has no such field.
func TestPageCallShowsTheCodeThatNamesThePage(t *testing.T) {
	c, err := New("gemini", "", "key")
	if err != nil {
		t.Fatal(err)
	}
	u := pageCallRecord("a.py", "v/p.pt")
	named := u
	named.Context = append(slices.Clone(u.Context), analysis.Evidence{Kind: parse.PageCallKind, Text: "@shown(p)", Span: analysis.Span{File: "a.py", StartLine: 4, EndLine: 4}})
	for want, u := range map[bool]analysis.CandidateUse{true: named, false: u} {
		payload, err := c.payload(u)
		if err != nil {
			t.Fatal(err)
		}
		if got := strings.Contains(string(payload), "page_named_by") && strings.Contains(string(payload), "a.py:4"); got != want {
			t.Errorf("the code that names the page is shown: %v, want %v", got, want)
		}
	}
	// An output can write the results of two page calls.
	two := pageCallRecord("a.py", "v/p.pt")
	for line, text := range map[int]string{4: "first()", 6: "second()"} {
		two.Context = append(two.Context, analysis.Evidence{Kind: parse.PageCallKind, Text: text, Span: analysis.Span{File: "a.py", StartLine: line, EndLine: line}})
	}
	payload, err := c.payload(two)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"first()", "second()", "a.py:4", "a.py:6"} {
		if _, by, _ := strings.Cut(string(payload), "page_named_at"); !strings.Contains(by, want) {
			t.Errorf("the request does not show %s", want)
		}
	}
}

// TestNameThroughACall: when the name of the page went through a call, the request asks what comes out of it. Every
// other request keeps its words.
func TestNameThroughACall(t *testing.T) {
	c, err := New("gemini", "", "key")
	if err != nil {
		t.Fatal(err)
	}
	u := pageCallRecord("a.py", "v/p.pt")
	through := u
	through.Context = append(slices.Clone(u.Context), analysis.Evidence{Kind: parse.PageNameCallKind, Text: "themed(1)"}, analysis.Evidence{Kind: parse.PageNameCallKind, Text: "found(2)"})
	for want, u := range map[bool]analysis.CandidateUse{true: through, false: u} {
		payload, err := c.payload(u)
		if err != nil {
			t.Fatal(err)
		}
		for _, text := range []string{"page_name_goes_through", `themed(1)\\nfound(2)`, "First follow that text through them", "renders another page than render_output shows"} {
			if strings.Contains(string(payload), text) != want {
				t.Errorf("%q in the request: %v, want %v", text, !want, want)
			}
		}
	}
}

// TestOutputOfAPageCall: an output that writes the result of a page call is asked both questions, in
// every language, also when the code sets no content type. When the call is no render, the output is
// judged as one without a page, and stays in Review when nothing says that it is HTML.
func TestOutputOfAPageCall(t *testing.T) {
	high := 0.99
	for content, asked := range map[string]bool{"text/html": true, "": true, "unknown": false} {
		for code, page := range map[string]string{"a.js": "v/p.ejs", "a.php": "v/p.tpl", "A.java": "v/p.ftl"} {
			call := pageCallRecord(code, page)
			at := analysis.Span{File: code, StartLine: 10, EndLine: 10}
			u := analysis.CandidateUse{Kind: "xss_candidate", Sink: analysis.Evidence{Kind: "html_response", Text: "send(out)", Span: at}, APIModel: analysispacks.XSSContract("html-output-v1", "any"),
				XSS: &analysis.XSSFacts{Type: "reflected", OriginResolved: true, OutputContext: "unknown", Protection: "unknown", ContentType: content}, Context: []analysis.Evidence{{Kind: "render_binding", Text: "send(out)", Span: at}}}
			u.Dependencies = []analysis.Dependency{{Source: call.Dependencies[0].Source, Transfers: []analysis.Evidence{{Kind: "call_argument_dependency", Span: call.Sink.Span}}}}
			r := analysis.AnalysisReport{Uses: []analysis.CandidateUse{call, u}}
			parse.AssembleXSSClaims(&r)
			if !asked {
				if len(r.Uses) != 2 || asksRenderOutput(r.Uses[1]) || namedOperation(r.Uses[1]) {
					t.Errorf("%s %q: %+v", code, content, r.Uses)
				}
				continue
			}
			if len(r.Uses) != 1 || !asksRenderOutput(r.Uses[0]) || namedContract(r.Uses[0]) != analysispacks.PageCallContract {
				t.Errorf("%s %q: %+v", code, content, r.Uses)
				continue
			}
			notIt := "needs_evidence"
			if content != "" {
				notIt = "confirmed_vulnerability" // as without the page
			}
			for answer, want := range map[string]string{"renders_page": "confirmed_vulnerability", analysispacks.NotThisOperation: notIt, analysispacks.OperationUnknown: "needs_evidence"} {
				a := analysis.Assessment{Status: "completed", QuestionVersion: xssQuestionVersion, Answers: maps.Clone(unsafePage), Resolutions: []analysis.Resolution{
					{Question: renderQuestion, Answer: analysispacks.OutputWrittenRaw}, {Question: namedQuestion, Answer: answer, Probability: &high}}}
				if applyPolicy(r.Uses[0], &a); a.FindingStatus != want {
					t.Errorf("%s %q %s: %s (%s)", code, content, answer, a.FindingStatus, a.Reason)
				}
			}
		}
	}
}

// TestPageCallReplay: a saved record with its saved answers gives the same result again.
func TestPageCallReplay(t *testing.T) {
	answers := maps.Clone(unsafePage)
	answers[namedQuestion], answers[renderQuestion], answers[neededQuestion] = "renders_page", analysispacks.OutputWrittenRaw, citeNone
	stub := fixedAnswerStub(t, answers)
	defer stub.Close()
	c, _ := New("openai", "fixture-model", "key")
	c.UseEndpoint(stub.URL, stub.Client())
	use, _ := familyFixtureUse(t, map[string]string{
		"app.js":       "const express=require('express');const show=require('made-up-pages');const app=express();\napp.get('/s',(req,res)=>{ show.fill(res,'found.mu',{q:req.query.q}); });app.listen(1);",
		"web/found.mu": "<p>[[raw q]]</p>"}, "xss_candidate")
	if !pageCall(use) {
		t.Fatalf("no page call: %+v", use.APIModel)
	}
	a, trace := c.AssessTrace(context.Background(), use)
	if a.FindingStatus != "confirmed_vulnerability" || len(a.Resolutions) != 2 {
		t.Fatalf("%s (%s), resolutions %+v", a.FindingStatus, a.Reason, a.Resolutions)
	}
	if !strings.Contains(string(trace.Request), "[[raw q]]") {
		t.Error("the request does not show the page")
	}
	data, err := json.Marshal(use)
	if err != nil {
		t.Fatal(err)
	}
	var saved analysis.CandidateUse
	if err := json.Unmarshal(data, &saved); err != nil {
		t.Fatal(err)
	}
	again := use
	again.Context, again.Completeness, again.Gaps = saved.Context, saved.Completeness, saved.Gaps
	if replay := c.Replay(again, trace); replay.RequestDigest != a.RequestDigest || replay.FindingStatus != a.FindingStatus || !sameJSON(replay.Resolutions, a.Resolutions) {
		t.Errorf("replay %s (%s)", replay.FindingStatus, replay.Reason)
	}
}
