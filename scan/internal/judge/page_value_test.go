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
)

// earlierValue is a page call as the reader of any language records it for one value that an earlier line gave.
func earlierValue(code string) analysis.CandidateUse {
	u := pageCallRecord(code, "v/p.x")
	at := func(kind, text string, line int) analysis.Evidence {
		return analysis.Evidence{Kind: kind, Text: text, ModelText: text, Span: analysis.Span{File: code, StartLine: line, EndLine: line, StartByte: line * 10, EndByte: line*10 + 5}}
	}
	u.Context = append(slices.Clone(u.Context), at(analysis.PageValueName, "q", 3), at(analysis.PageValueGiven, "view.put('q', q)", 3),
		at(analysis.PageValueLine, "view.log(1)", 4), at(analysis.PageValueAgain, "view.put('q', 'all')", 5))
	return u
}

func judgeEarlier(u analysis.CandidateUse, value, output string, change map[string]string) analysis.Assessment {
	a := analysis.Assessment{Status: "completed", QuestionVersion: xssQuestionVersion, Answers: maps.Clone(unsafePage)}
	maps.Copy(a.Answers, change)
	for question, answer := range map[string]string{renderQuestion: output, namedQuestion: "renders_page", pageValueQuestion: value} {
		if answer != "" {
			a.Resolutions = append(a.Resolutions, analysis.Resolution{Question: question, Answer: answer})
		}
	}
	applyPolicy(u, &a)
	return a
}

// TestPageValueAnswers: only a value that arrives, in a page that writes it unsafely, is Confirmed. Nothing is
// Protected. The languages without a reader need no change here.
func TestPageValueAnswers(t *testing.T) {
	raw, safe := analysispacks.OutputWrittenRaw, map[string]string{"xss_exposure": "protected", "xss_all_paths_protected": "yes", "encoding_adequacy": "adequate", "sanitizer_effectiveness": "effective"}
	for _, code := range []string{"a.js", "a.py", "a.php", "A.java", "a.go"} {
		for _, tt := range []struct {
			value, output string
			change        map[string]string
			confirmed     bool
			reason        string
		}{
			{analysispacks.PageValueArrives, raw, nil, true, ""},
			{analysispacks.PageValueArrives, analysispacks.OutputNotEnough, map[string]string{"encoding_adequacy": "inadequate"}, true, ""},
			{analysispacks.PageValueReplaced, raw, nil, false, "`q` has another value"},
			{analysispacks.PageValueNotHere, raw, nil, false, "`q` does not go to the page"},
			{analysispacks.PageValueUnknown, raw, nil, false, "not known whether the page still has"},
			{"", raw, nil, false, "not known whether the page still has"},
			{analysispacks.PageValueArrives, analysispacks.OutputMadeSafe, nil, false, "the page"},
			{analysispacks.PageValueArrives, analysispacks.OutputMadeSafe, safe, false, "the page"},
			{analysispacks.PageValueReplaced, raw, safe, false, "`q` has another value"},
			{analysispacks.PageValueReplaced, analysispacks.OutputMadeSafe, safe, false, "`q` has another value"},
		} {
			a := judgeEarlier(earlierValue(code), tt.value, tt.output, tt.change)
			if (a.FindingStatus == "confirmed_vulnerability") != tt.confirmed || !tt.confirmed && a.FindingStatus != "needs_evidence" || !strings.Contains(a.Reason, tt.reason) {
				t.Errorf("%s: %q with %q: %s (%s)", code, tt.value, tt.output, a.FindingStatus, a.Reason)
			}
		}
	}
	// A record without such a value needs no answer about it.
	if a := judgeEarlier(pageCallRecord("a.js", "v/p.x"), "", raw, nil); a.FindingStatus != "confirmed_vulnerability" {
		t.Errorf("another record: %s (%s)", a.FindingStatus, a.Reason)
	}
}

// TestPageValueRequest: the facts of the question, in the order of the code. Every question of the request is about the
// one value, and the evidence for the facts stands in no other part.
func TestPageValueRequest(t *testing.T) {
	c, _ := New("gemini", "", "key")
	text := func(u analysis.CandidateUse) string {
		payload, err := c.payload(u)
		if err != nil {
			t.Fatal(err)
		}
		return strings.ReplaceAll(string(payload), `\"`, `"`)
	}
	u := earlierValue("a.js")
	got := text(u)
	for _, want := range []string{
		`"page_value":{"given_by":{"at":"a.js:3","code":"view.put('q', q)"},"lines_between":[{"at":"a.js:4","code":"view.log(1)"},{"at":"a.js:5","code":"view.put('q', 'all')","gives_this_name":true}],"name":"q","shown_by":{`,
		pageValueQuestion, "This record is about one value only: the one that page_value.given_by gives the page under the name `q`", "Answer only for the one that page_value.given_by gives the page under the name `q`",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("the request does not have %s", want)
		}
	}
	for _, not := range []string{`"page_value_`, "NAME", "name_stands_inside\":", "answer for the least protected one.", "every question for the one place"} {
		if strings.Contains(got, not) {
			t.Errorf("the request has %s", not)
		}
	}
	u.Context = append(u.Context, analysis.Evidence{Kind: analysis.PageValueInside, Text: "error"})
	if got := text(u); !strings.Contains(got, `"name_stands_inside":"the data that this call hands over next to the text`) {
		t.Error("the text beside the data is missing")
	}
	if got := text(pageCallRecord("a.js", "v/p.x")); strings.Contains(got, "page_value") {
		t.Error("another record is asked about a value")
	}
}

// TestPageValueReplay: a record that the reader made, judged and judged again from the saved report, gives the same result.
func TestPageValueReplay(t *testing.T) {
	answers := maps.Clone(unsafePage)
	answers[renderQuestion], answers[neededQuestion], answers[namedQuestion], answers[pageValueQuestion] = analysispacks.OutputWrittenRaw, citeNone, "renders_page", analysispacks.PageValueArrives
	stub := fixedAnswerStub(t, answers)
	defer stub.Close()
	c, _ := New("openai", "fixture-model", "key")
	c.UseEndpoint(stub.URL, stub.Client())
	use, _ := familyFixtureUse(t, map[string]string{
		"app.js":          "const express=require('express');const pages=require('made-up');const app=express();\napp.get('/s',(req,res)=>{ const v=pages.open(res);\n v.put('q',req.query.q);\n v.show('found'); });",
		"views/found.mst": "<p>{{{ q }}}</p>"}, "xss_candidate")
	a, trace := c.AssessTrace(context.Background(), use)
	i := slices.IndexFunc(a.Resolutions, func(r analysis.Resolution) bool { return r.Question == pageValueQuestion })
	if a.FindingStatus != "confirmed_vulnerability" || i < 0 || a.Resolutions[i].QuestionVersion != analysispacks.PageValueVersion {
		t.Fatalf("%s (%s), resolutions %+v", a.FindingStatus, a.Reason, a.Resolutions)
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

// TestPageValueFactsStay: a request that is too large leaves out other code, never the lines of the value.
func TestPageValueFactsStay(t *testing.T) {
	u := earlierValue("a.js")
	for i := range u.Context {
		if u.Context[i].Kind == analysis.PageValueGiven {
			u.Context[i].Text, u.Context[i].ModelText = "", "view.put('q', q, "+strings.Repeat("1, ", requestLimit)+")" // the longest one
		}
	}
	// The function around the lines has the same code, so they are the first that could go.
	u.Context = append(u.Context, analysis.Evidence{Kind: "function_definition", Text: "function s() { }", Span: analysis.Span{File: "a.js", StartLine: 1, EndLine: 8, StartByte: 1, EndByte: 85}},
		analysis.Evidence{Kind: "invoked_callable", Text: strings.Repeat("log(1); ", requestLimit/4), Span: analysis.Span{File: "b.js", StartLine: 1, EndLine: 9, EndByte: requestLimit}})
	c, _ := New("gemini", "", "key")
	payload, omitted, err := c.budgetedPayload(u)
	if err != nil || len(omitted) == 0 {
		t.Fatalf("nothing was left out: %v", err)
	}
	if got := strings.ReplaceAll(string(payload), `\"`, `"`); !strings.Contains(got, "view.log(1)") || slices.ContainsFunc(omitted, func(o analysis.EvidenceOmission) bool { return strings.HasPrefix(o.Kind, "page_value") }) {
		t.Errorf("left out: %+v", omitted)
	}
	a := analysis.Assessment{EvidenceOmissions: []analysis.EvidenceOmission{{Kind: analysis.PageValueGiven, Span: analysis.Span{File: "a.js", StartLine: 3, EndLine: 3, StartByte: 30, EndByte: 35}}},
		Status: "completed", QuestionVersion: xssQuestionVersion, Answers: maps.Clone(unsafePage), Resolutions: []analysis.Resolution{{Question: renderQuestion, Answer: analysispacks.OutputWrittenRaw}, {Question: namedQuestion, Answer: "renders_page"}, {Question: pageValueQuestion, Answer: analysispacks.PageValueArrives}}}
	if applyPolicy(u, &a); a.FindingStatus != "needs_evidence" {
		t.Errorf("without the line that gives the value: %s", a.FindingStatus)
	}
}
