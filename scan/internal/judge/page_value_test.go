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
	const all = "view.put('q', q); // all\nviewer.log(1)\nview.reset()\nlog(q)\nview.show()"
	at := func(kind, text string, line int) analysis.Evidence {
		return analysis.Evidence{Kind: kind, Text: text, ModelText: text, Span: analysis.Span{File: code, StartLine: line, EndLine: line, StartByte: line * 10, EndByte: line*10 + 5}}
	}
	u.Context = append(slices.Clone(u.Context), at(analysis.PageValueName, "q", 3), at(analysis.PageValueObject, "$view", 3), at(analysis.PageValueGiven, "view.put('q', q)", 3),
		at(analysis.PageValueCode, all, 3), at(analysis.PageValueBefore, "const view = open()", 1))
	u.Context[len(u.Context)-2].ModelText = strings.Replace(all, "// all", "      ", 1)
	u.Context[len(u.Context)-3].Span.EndByte = 30 + len("view.put('q', q)")
	u.Sink.Span.StartByte, u.Sink.Span.EndByte = 30+strings.Index(all, "view.show()"), 30+len(all)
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
			// What the page does with a value that is not in it says nothing about this record.
			if tt.value != analysispacks.PageValueArrives && !slices.ContainsFunc(a.BlockingGaps, func(g analysis.Gap) bool { return g.Kind == "render_protection_unresolved" }) {
				t.Errorf("%s: %q with %q: the output counts, %+v", code, tt.value, tt.output, a.BlockingGaps)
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
		`"page_value":{"all_code":{"at":"a.js:3-3","code":"view.put('q', q);       \\nviewer.log(1)\\nview.reset()\\nlog(q)\\nview.show()"},"called_functions":[],"code_before":{"at":"a.js:1-1","code":"const view = open()"},"given_by":{"at":"a.js:3","code":"view.put('q', q)"},"lines_to_check":[{"at":"a.js:5","code":"view.reset()"},{"at":"a.js:6","code":"log(q)"}],"name":"q","shown_by":{`,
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
	// The functions that the handler calls stand beside it, all of them and whole.
	long := "function b() { " + strings.Repeat("log(1); ", 1500) + "}"
	helper := func(i int, code string) analysis.Evidence {
		return analysis.Evidence{Kind: "helper_definition", Text: code, Span: analysis.Span{File: "a.js", StartLine: i, EndLine: i, StartByte: i * 100000, EndByte: i*100000 + len(code)}}
	}
	u.Context = append(u.Context, helper(10, long), helper(11, "function a() { view.clear() }"))
	if got := text(u); !strings.Contains(got, `"called_functions":[{"at":"a.js:10-10","code":"`+long+`"},{"at":"a.js:11-11","code":"function a() { view.clear() }"}]`) {
		t.Error("the called functions are not as expected")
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
	u.Context = append(u.Context, analysis.Evidence{Kind: "function_definition", Text: "function s() { }", Span: analysis.Span{File: "a.js", StartLine: 1, EndLine: 8, StartByte: 1, EndByte: 200}},
		analysis.Evidence{Kind: "invoked_callable", Text: strings.Repeat("log(1); ", requestLimit/4), Span: analysis.Span{File: "b.js", StartLine: 1, EndLine: 9, EndByte: requestLimit}})
	c, _ := New("gemini", "", "key")
	payload, omitted, err := c.budgetedPayload(u)
	if err != nil || len(omitted) == 0 {
		t.Fatalf("nothing was left out: %v", err)
	}
	if got := strings.ReplaceAll(string(payload), `\"`, `"`); !strings.Contains(got, "view.reset()") || slices.ContainsFunc(omitted, func(o analysis.EvidenceOmission) bool { return strings.HasPrefix(o.Kind, "page_value") }) {
		t.Errorf("left out: %+v", omitted)
	}
	a := analysis.Assessment{EvidenceOmissions: []analysis.EvidenceOmission{{Kind: analysis.PageValueGiven, Span: analysis.Span{File: "a.js", StartLine: 3, EndLine: 3, StartByte: 30, EndByte: 35}}},
		Status: "completed", QuestionVersion: xssQuestionVersion, Answers: maps.Clone(unsafePage), Resolutions: []analysis.Resolution{{Question: renderQuestion, Answer: analysispacks.OutputWrittenRaw}, {Question: namedQuestion, Answer: "renders_page"}, {Question: pageValueQuestion, Answer: analysispacks.PageValueArrives}}}
	if applyPolicy(u, &a); a.FindingStatus != "needs_evidence" {
		t.Errorf("without the line that gives the value: %s", a.FindingStatus)
	}
}

// TestPageValueCalledFunctions: when a function that the handler calls does not fit into the request, the finding stays in Review.
func TestPageValueCalledFunctions(t *testing.T) {
	u := earlierValue("a.js")
	u.Context = append(u.Context, analysis.Evidence{Kind: "helper_definition", Text: strings.Repeat("log(1); ", requestLimit/8), Span: analysis.Span{File: "b.js", StartLine: 1, EndLine: 9, EndByte: requestLimit}})
	c, _ := New("gemini", "", "key")
	// One that fits once, but not twice, stands in the other part of the request only.
	fits := u
	fits.Context = slices.Clone(u.Context)
	code := "function check() { " + strings.Repeat("log(1); ", requestLimit/14) + "}"
	fits.Context[len(fits.Context)-1].Text = code
	payload, omitted, err := c.budgetedPayload(fits)
	if text := string(payload); err != nil || len(omitted) != 0 || len(payload) > requestLimit || strings.Count(text, code) != 1 || !strings.Contains(text, "see use.source_excerpts") {
		t.Errorf("a function that fits once: %d bytes, left out %+v, %v", len(payload), omitted, err)
	}
	_, omitted, err = c.budgetedPayload(u)
	if err != nil || len(omitted) == 0 {
		t.Fatalf("nothing was left out: %v", err)
	}
	a := analysis.Assessment{EvidenceOmissions: omitted, Status: "completed", QuestionVersion: xssQuestionVersion, Answers: maps.Clone(unsafePage),
		Resolutions: []analysis.Resolution{{Question: renderQuestion, Answer: analysispacks.OutputWrittenRaw}, {Question: namedQuestion, Answer: "renders_page"}, {Question: pageValueQuestion, Answer: analysispacks.PageValueArrives}}}
	if applyPolicy(u, &a); a.FindingStatus != "needs_evidence" {
		t.Errorf("without the function: %s", a.FindingStatus)
	}
}

// TestPageValueLines: the pointers start after the call that gives the value, also on the same line, and name the variable only before the page call.
func TestPageValueLines(t *testing.T) {
	for code, want := range map[string]string{
		"v.put('q', a); v.clear(); return v.show('list')":                     "7: ; v.clear(); return v.show('list')",
		"v.put('q', a); log(1); return v.show('list')":                        "",
		"v.put('q', a)\nreturn v.show('list',\n { n: 1 })":                    "",
		"v.put('q', a)\nreturn v.show('list',\n { q: 'all' })":                "9: { q: 'all' })",
		"v.put('q', a)\nif (b) {\n v.clear() }\nviewer.log()\nv.show('list')": "9: v.clear() }",
	} {
		e := analysis.Evidence{Text: code, Span: analysis.Span{File: "a.js", StartLine: 7, StartByte: 50}}
		got := []string{}
		for _, l := range linesToCheck("q", "v", e, 50+len("v.put('q', a)"), 50+strings.Index(code, "v.show(")) {
			got = append(got, strings.TrimPrefix(l["at"].(string), "a.js:")+": "+l["code"].(string))
		}
		if strings.Join(got, " | ") != want {
			t.Errorf("%s: %q, want %q", code, got, want)
		}
	}
}

// TestPageValueKnownOutput: also when a reader knows that the output is unsafe, only a value that arrives is Confirmed.
func TestPageValueKnownOutput(t *testing.T) {
	known := earlierValue("a.go")
	facts, c := *known.XSS, *known.Completeness
	facts.Protection, facts.OutputContext, facts.ContentType = "raw", "html_text", "text/html"
	c.Blockers = nil
	known.XSS, known.Completeness, known.Gaps = &facts, &c, nil
	if asksRenderOutput(known) {
		t.Fatal("the output is not known")
	}
	for answer, want := range map[string]string{analysispacks.PageValueArrives: "confirmed_vulnerability", analysispacks.PageValueReplaced: "needs_evidence", "": "needs_evidence"} {
		if a := judgeEarlier(known, answer, "", nil); a.FindingStatus != want || want == "needs_evidence" && a.Protection != "uncertain" {
			t.Errorf("%q: %s, %s (%s)", answer, a.FindingStatus, a.Protection, a.Reason)
		}
	}
}
