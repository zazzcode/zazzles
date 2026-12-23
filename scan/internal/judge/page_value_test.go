package judge

import (
	"context"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// pageValueRecord is a page call after two calls on the same object: the first hands over a request
// value, the second a fixed one.
func pageValueRecord(code, page string, names ...string) analysis.CandidateUse {
	u := pageCallRecord(code, page)
	for i, e := range []analysis.Evidence{{Kind: parse.PageSetKind, Text: "v.put('q', q)"}, {Kind: parse.PageSetOtherKind, Text: "v.put('q', 'all')"}} {
		e.Span = analysis.Span{File: code, StartLine: 5 + i, EndLine: 5 + i, StartByte: 50 + i, EndByte: 60 + i}
		u.Context = append(u.Context, e)
	}
	u.Dependencies[0].Transfers = []analysis.Evidence{{Kind: "call_argument_dependency", Span: u.Context[len(u.Context)-2].Span}}
	for _, name := range names {
		u.Context = append(u.Context, analysis.Evidence{Kind: parse.PageNameKind, Text: name, Span: u.Sink.Span})
	}
	return u
}

// TestPageValueQuestion: the request names what the page writes, lists the calls in their order, and
// offers each as an answer. A page without such calls keeps its request.
func TestPageValueQuestion(t *testing.T) {
	c, err := New("gemini", "", "key")
	if err != nil {
		t.Fatal(err)
	}
	for code, page := range map[string]string{"a.js": "v/p.eta", "a.py": "v/p.pt", "a.php": "v/p.tpl"} {
		payload, err := c.payload(pageValueRecord(code, page, "q", "title"))
		if err != nil {
			t.Fatal(err)
		}
		text := strings.ReplaceAll(string(payload), `\"`, `"`)
		for _, want := range []string{pageValueQuestion, `"names":["q","title"]`, "names `q`, `title`", `"entry":"call_1","hands_over_request_value":true`, `"entry":"call_2","hands_over_request_value":false`, `"entry":"operation","hands_over_request_value":false`, code + ":6", "v.put('q', 'all')"} {
			if !strings.Contains(text, want) {
				t.Errorf("%s: the request does not have %s", code, want)
			}
		}
		for name, use := range map[string]analysis.CandidateUse{"no calls": pageCallRecord(code, page), "no names": pageValueRecord(code, page)} {
			if payload, err = c.payload(use); err != nil || strings.Contains(string(payload), pageValueQuestion) {
				t.Errorf("%s, %s: asked (%v)", code, name, err)
			}
		}
	}
	if got := analysispacks.PageValueInstructions([]string{"q"}); !strings.Contains(got, "the name `q`.") {
		t.Error(got)
	}
}

// TestPageValueOutcomes: an unsafe page is Confirmed only when the answer names an entry that hands over
// a request value. The rule names no language, so the records of Java and Go have it too.
func TestPageValueOutcomes(t *testing.T) {
	for _, code := range []string{"a.js", "a.py", "a.php", "A.java", "a.go"} {
		own := pageValueRecord(code, "v/p.x", "q")
		own.Dependencies = append(slices.Clone(own.Dependencies), analysis.Dependency{Source: analysis.Evidence{Kind: "input_source", Text: "r"}})
		for name, tt := range map[string]struct {
			use            analysis.CandidateUse
			answer, output string
			want, gap      string
		}{
			"the request value":              {pageValueRecord(code, "v/p.x", "q"), "call_1", analysispacks.OutputWrittenRaw, "confirmed_vulnerability", ""},
			"the fixed value":                {pageValueRecord(code, "v/p.x", "q"), "call_2", analysispacks.OutputWrittenRaw, "needs_evidence", pageValueUnresolved},
			"the operation, no value":        {pageValueRecord(code, "v/p.x", "q"), analysispacks.PageValueOperation, analysispacks.OutputWrittenRaw, "needs_evidence", pageValueUnresolved},
			"the operation, a request value": {own, analysispacks.PageValueOperation, analysispacks.OutputWrittenRaw, "confirmed_vulnerability", ""},
			"none":                           {pageValueRecord(code, "v/p.x", "q"), analysispacks.PageValueNone, analysispacks.OutputWrittenRaw, "needs_evidence", pageValueUnresolved},
			"cannot tell":                    {pageValueRecord(code, "v/p.x", "q"), analysispacks.PageValueUnknown, analysispacks.OutputWrittenRaw, "needs_evidence", pageValueUnresolved},
			"no answer":                      {pageValueRecord(code, "v/p.x", "q"), "", analysispacks.OutputWrittenRaw, "needs_evidence", pageValueUnresolved},
			"an answer off the list":         {pageValueRecord(code, "v/p.x", "q"), "call_9", analysispacks.OutputWrittenRaw, "needs_evidence", pageValueUnresolved},
			"a safe output":                  {pageValueRecord(code, "v/p.x", "q"), "call_1", analysispacks.OutputMadeSafe, "needs_evidence", renderUnresolved},
			"not asked":                      {pageCallRecord(code, "v/p.x"), "", analysispacks.OutputWrittenRaw, "confirmed_vulnerability", ""},
		} {
			a := analysis.Assessment{Status: "completed", QuestionVersion: xssQuestionVersion, Answers: maps.Clone(unsafePage), Resolutions: []analysis.Resolution{
				{Question: renderQuestion, Answer: tt.output}, {Question: namedQuestion, Answer: "renders_page"}}}
			if tt.answer != "" {
				a.Resolutions = append(a.Resolutions, analysis.Resolution{Question: pageValueQuestion, Answer: tt.answer})
			}
			applyPolicy(tt.use, &a)
			if a.FindingStatus != tt.want || tt.gap != "" && !slices.ContainsFunc(a.BlockingGaps, func(g analysis.Gap) bool { return g.Kind == tt.gap }) {
				t.Errorf("%s, %s: %s (%s) %v", code, name, a.FindingStatus, a.Reason, a.BlockingGaps)
			}
		}
	}
}

// TestPageValueReplay: the reader's record is asked, its answer is saved once, and a saved record gives the
// same result again.
func TestPageValueReplay(t *testing.T) {
	for answer, want := range map[string]string{"call_1": "confirmed_vulnerability", "call_2": "needs_evidence"} {
		answers := maps.Clone(unsafePage)
		answers[namedQuestion], answers[renderQuestion], answers[neededQuestion], answers[pageValueQuestion] = "renders_page", analysispacks.OutputWrittenRaw, citeNone, answer
		stub := fixedAnswerStub(t, answers)
		c, _ := New("openai", "fixture-model", "key")
		c.UseEndpoint(stub.URL, stub.Client())
		use, _ := familyFixtureUse(t, map[string]string{
			"app.js":       "const express=require('express');const show=require('made-up-pages');const app=express();\napp.get('/s',(req,res)=>{ const v=show.open(res); v.put('q',req.query.q); v.put('q','all'); return v.end('found.mu'); });app.listen(1);",
			"web/found.mu": "<p>[[raw q]]</p>"}, "xss_candidate")
		a, trace := c.AssessTrace(context.Background(), use)
		stub.Close()
		if a.FindingStatus != want || len(a.Resolutions) != 3 {
			t.Fatalf("%s: %s (%s), resolutions %+v", answer, a.FindingStatus, a.Reason, a.Resolutions)
		}
		if replay := c.Replay(use, trace); replay.RequestDigest != a.RequestDigest || replay.FindingStatus != want || !sameJSON(replay.Resolutions, a.Resolutions) {
			t.Errorf("%s: replay %s (%s)", answer, replay.FindingStatus, replay.Reason)
		}
	}
}
